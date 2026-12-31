---
id: building/service-steps
title: Steps for each service
area: building
also_called: [connector steps, what can a step do, Paystack step, WhatsApp step, Google Sheets step, Slack step, QuickBooks step, send an email step, send SMS step, stock step, invoice step, BVN check, NIN check, Mono, Termii, Tell me, action, connector]
for: [owner, staff]
who_can_see: [owner, admin, builder]
who_can_change: [owner, admin, builder]
needs: [a connection for every service outside Taskiem]
on: [web]
sources: [web/src/builder/catalog.ts, web/src/canvas/StepPanel.tsx, web/src/forms/SchemaForm.tsx, web/src/forms/ConnectionPicker.tsx, api/readiness.go, engine/access/access.go, connectors/africastalking/manifest.yaml, connectors/anchor/manifest.yaml, connectors/bills/manifest.yaml, connectors/breet/manifest.yaml, connectors/brevo/manifest.yaml, connectors/desk/manifest.yaml, connectors/dojah/manifest.yaml, connectors/email/manifest.yaml, connectors/flutterwave/manifest.yaml, connectors/form/manifest.yaml, connectors/gmail/manifest.yaml, connectors/googlesheets/manifest.yaml, connectors/interswitch/manifest.yaml, connectors/invoices/manifest.yaml, connectors/iswallet/manifest.yaml, connectors/lenco/manifest.yaml, connectors/link/manifest.yaml, connectors/mailchimp/manifest.yaml, connectors/moniepoint/manifest.yaml, connectors/moniepointpos/manifest.yaml, connectors/mono/manifest.yaml, connectors/mpesa/manifest.yaml, connectors/mtnmomo/manifest.yaml, connectors/mysql/manifest.yaml, connectors/notify/manifest.yaml, connectors/opay/manifest.yaml, connectors/opaybusiness/manifest.yaml, connectors/payments/manifest.yaml, connectors/payrolla/manifest.yaml, connectors/paystack/manifest.yaml, connectors/postgres/manifest.yaml, connectors/prembly/manifest.yaml, connectors/quickbooks/manifest.yaml, connectors/remita/manifest.yaml, connectors/resend/manifest.yaml, connectors/riders/manifest.yaml, connectors/s3/manifest.yaml, connectors/schools/manifest.yaml, connectors/sftp/manifest.yaml, connectors/slack/manifest.yaml, connectors/stock/manifest.yaml, connectors/storefront/manifest.yaml, connectors/telegram/manifest.yaml, connectors/termii/manifest.yaml, connectors/whatsapp/manifest.yaml, connectors/xenibase/manifest.yaml, connectors/youverify/manifest.yaml, connectors/zohobooks/manifest.yaml, connectors/zohocrm/manifest.yaml, connectors/zohomail/manifest.yaml, connectors/meta/instagram.yaml, connectors/meta/messenger.yaml]
verified: 593a35549
---

# Steps for each service

## What it is

A **workflow** is a job Taskiem does for you by itself. It is made of steps, one after another. Most steps do one thing in one service: send a WhatsApp message, add a row to Google Sheets, make an invoice, pay a bank account.

For example, a shop in Aba wants to know each morning what to buy. The workflow has two steps. The first is **List low items**, from **Stock**. The second is **Tell the owner or the team**, from **Tell me**. Every day at 7am the owner gets the list on WhatsApp. That one time it did the job is a **run**.

This page lists every service and every step it has. Find your service, read its table, and skip the rest.

## When to use it

- You are building a workflow and want to know what a service can do.
- You want to know what to have ready before you add a step.
- You want to check if a step sends a message, moves money or only looks.

If you are new, do not start here. Use a template, or say what you want and let the AI draft it. See "Templates" (`building/templates`) and "Build with AI" (`building/build-with-ai`).

## Words you will see

- **Connector**: the service, such as Paystack.
- **Action**: the one thing the step does there, such as **Send transfer**.
- **Connection**: your own account with that service, linked to Taskiem.
- **Input**: what you fill in for the step. A star means it must be filled.
- **What came out**: what the step gives back, for later steps to use.
- **Kobo**: a hundredth of a naira. You do not type it: a box with **₦** takes naira. In the tables here, a word with **kobo** in it is an amount that a step passes on in kobo.
- **Id** or **Reference**: the code that names one thing, such as one order. Take it from the step before. You do not type it.

The **Kind** column in the tables says what the step does to the world:

| Kind | What it means |
| --- | --- |
| Reads | It only looks. Nothing changes |
| Writes | It adds or changes something. No message goes, and no money leaves |
| Messages | Somebody gets a message |
| **Pays** | Money leaves your account |
| **Takes money** | Money leaves your customer's account and comes to you |
| **Deletes** | Something is removed, and Taskiem cannot bring it back |

## Where to find it

- **Web:** open the workflow, stay on the **Build** tab and press **Add a step**. Search, or open a group.
- **Phone:** not on the phone. Workflows are built on the web.
- **Chat:** you cannot add a step there. Type `build` and what you want, and the AI chooses the steps.

| Group under **What happens next?** | Services in it |
| --- | --- |
| **Messages** | Tell me, WhatsApp, Telegram, Slack, Instagram, Facebook Messenger, Termii, Africa's Talking, Brevo, Mailchimp, Resend, Gmail, Email received |
| **Tables and sheets** | Google Sheets, Xenibase, PostgreSQL, MySQL |
| **Invoices and orders** | Invoices, Storefront, Schools |
| **Other services** | Everything else on this page |

### Your own records in Taskiem

These need no connection and no account anywhere else. The step's window says "This is part of Taskiem: nothing to connect."

**Tell me**

**Tell me** is the easiest step in Taskiem. Use it to tell yourself or your staff anything.

| Step | What it does | You must fill in | It gives back | Kind |
| --- | --- | --- | --- | --- |
| **Tell the owner or the team** | Tells your owner, a role or named staff, on WhatsApp or Telegram, or by email. | Message | Chat, Email, Nobody, People | Messages |
| **Message a person** | Messages a customer or a person outside by their phone: WhatsApp or Telegram if they asked for updates there, else a text, else email. | Message, and Phone or Email | Over allowance, Via | Messages |
| **Text a customer** | Texts a customer from your business's name. It counts in your plan's texts. | Message, To | Over allowance, Queued | Messages |

**Invoices**

| Step | What it does | You must fill in | It gives back | Kind |
| --- | --- | --- | --- | --- |
| **Create an invoice** | Makes an invoice as a draft, with your next number. It is not sent yet. | Customer, and Amount kobo or Lines | Number, Status, Total | Writes |
| **Send an invoice** | Sends an invoice to its customer by text and email, with the link to pay. | Number | Number, Queued, Status | Messages |
| **Read an invoice** | Reads one invoice: the total, what is paid and what is left. | Number | Customer name, Due, Due on, Due time and more | Reads |
| **Void an invoice** | Cancels an invoice that is not paid. | Number, Reason | Number, Status | Writes |
| **List overdue or paid invoices** | Lists invoices past their date, or paid in the last hours. | Status | Count, Customers, Invoices | Reads |
| **Message the invoice's customer** | Sends the invoice's customer your own words by text, and by email if they gave one. | Number, Text | Number, Queued, Reason, Sent | Messages |
| **The customer's payment link** | Gives one link where the customer sees and pays all they owe. | Number | Due, Link | Reads |
| **Give a customer their own account number** | Gives a customer their own account number. What they pay in counts to their invoices. | Connection, Customer | Account number, Bank name, Connection, Customer name and more | Writes |

**Stock**

| Step | What it does | You must fill in | It gives back | Kind |
| --- | --- | --- | --- | --- |
| **List items and their stock** | Lists your items and how many are left. | Nothing | Count, Items | Reads |
| **Read an item's stock** | Reads one item. | Id | Cost kobo, Id, Low, Material and more | Reads |
| **Adjust an item's stock** | Adds to an item's stock or takes from it, such as for spoilt goods. | Change, Id | After, At, Before, Change and more | Writes |
| **Record goods received** | Adds goods that came in. | Id, Quantity | After, At, Before, Change and more | Writes |
| **Record a count** | Sets an item's stock to what was counted. | Count, Id | After, At, Before, Change and more | Writes |
| **Record a sale** | Records a sale and takes the items off your stock. | Lines, Paid how | Amount kobo, Id, Paid how, Reference and more | Writes |
| **List low items** | Lists items at or below their reorder level. | Nothing | Count, Items | Reads |
| **Draft purchase orders** | Writes orders to your suppliers for the low items. It sends nothing. | Nothing | Count, No supplier, Purchases | Writes |
| **Send a purchase order** | Sends one of those orders to its supplier. | Reference | Id, Items, Lines, Owed kobo and more | Messages |
| **List purchase orders** | Lists your orders to suppliers. | Nothing | Count, Purchases | Reads |
| **Add up a day's sales** | Adds up a day's sales. | Nothing | Cash kobo, Count, Day, Pos kobo and more | Reads |
| **List stock movements** | Lists what went in and out of stock. | Nothing | Count, Movements | Reads |

**Storefront**

These work on an order or booking from your order form. The boxes ask for its reference.

| Step | What it does | You must fill in | It gives back | Kind |
| --- | --- | --- | --- | --- |
| **Accept, decline or complete an order or booking** | Accepts, declines or completes an order or a booking. | Decision, Reference | Reference, Refund, Refund due, Short and more | Writes |
| **Make the order's payment link** | Makes the page where the customer pays for the order. | Reference | Amount kobo, Balance kobo, Reference, Total and more | Writes |
| **Message the customer** | Sends the order's customer your words by text, and by email if they gave one. | Reference | Queued, Reference | Messages |
| **Refund the customer** | Sends the money back for a paid order that was declined or cancelled, through Paystack. | Reference | By hand, Note, Reference, Status and more | **Pays** |
| **Mark a hire returned** | Ends a hire when the things are back, and adds a late fee if there is one. | Reference | Balance, Late days, Late fee, Reference | Writes |
| **Issue tickets** | Makes the ticket codes of a paid order. | Reference | Codes, Count, Event, Reference and more | Writes |
| **Offer a waiting-list place** | Gives a person on the waiting list a place. | Reference | Reference, Status, Total | Writes |
| **Customers who ordered lately** | Lists who ordered or booked in the last days, 31 at most. | Nothing | Count, Customers, Truncated | Reads |
| **Read a booking** | Reads one booking. | Reference | Auto confirm, Deposit kobo, Ends at, Paid and more | Reads |

**Order desk**

| Step | What it does | You must fill in | It gives back | Kind |
| --- | --- | --- | --- | --- |
| **Give an order to a sales person** | Gives an order to a sales person: the one you name, or the next in turn. | Reference | Person, Reference, Status | Writes |

**Riders**

| Step | What it does | You must fill in | It gives back | Kind |
| --- | --- | --- | --- | --- |
| **List riders** | Lists your riders, where they work and if they are free. | Nothing | Count, Riders | Reads |
| **Read a rider** | Reads one rider. | Id | Active, Already, Busy until, Fee and more | Reads |
| **Add a rider** | Adds a rider and sends them the link to get your deliveries. | Name, Phone | Active, Already, Busy until, Fee and more | Messages |
| **Retire a rider** | Stops offering a rider anything more. | Id | Active, Already, Busy until, Fee and more | Writes |
| **Offer an order to a rider** | Offers an order to a rider in their chat, or to the next one free. | Reference | Delivery id, Reference, Rider, Status | Messages |
| **Take an order back from its rider** | Takes an order back from a rider and tells them. | Reference | Reference, Rider, Status | Messages |
| **Record a delivery's proof** | Keeps the photo or place a rider sent as proof of delivery. | Reference | Mark, Reference | Writes |
| **Add up what each rider is due** | Adds up what each rider is due since the last time. It pays nobody. | Nothing | Batch id, Count, Not paid, Payouts and more | Writes |
| **Record how the payout went** | Records which riders were paid. | Batch id | Batch id, Failed, Paid | Writes |

**Linked businesses**

For businesses you are linked with in chat.

| Step | What it does | You must fill in | It gives back | Kind |
| --- | --- | --- | --- | --- |
| **Read a bill from a linked supplier** | Reads a bill a linked supplier sent you. | Reference | Amount kobo, Business, Due kobo, Due on and more | Reads |
| **List bills from linked suppliers still to pay** | Lists the bills from linked suppliers you have still to pay. | Nothing | Bills, Count, Due kobo | Reads |
| **Pay a bill from a linked supplier** | Starts paying a linked supplier's bill. Your approver still approves it first. | Reference | Amount kobo, Payment id, Reference, Run id and more | **Pays** |
| **Read an order between linked businesses** | Reads an order between you and a linked business. | Reference | Business, Lines, Link, Over limit and more | Reads |
| **Move an order a linked customer placed with us** | Accepts, declines, or marks ready or sent an order a linked customer placed. | Reference, Step | Reference, Status | Writes |
| **Price of an item on a linked supplier's list** | Gives the price of an item on a linked supplier's list. | Business, Item | Available, Item, Item id, Min quantity and more | Reads |
| **What the low list would order from linked suppliers** | Says what your low items would cost from linked suppliers. It orders nothing. | Nothing | Count, Not listed, Orders | Reads |
| **Order from a linked supplier** | Sends an order to a linked supplier at the prices on its list. | Business, Items | Business, Paid, Pay, Reason and more | Writes |
| **Write to a linked business** | Writes to a linked business in your chat with it. | Text, and Business or Reference | Link, Message id | Messages |

**Schools**

These need the Schools area. See "Schools" in the menu.

| Step | What it does | You must fill in | It gives back | Kind |
| --- | --- | --- | --- | --- |
| **List students** | Lists students, of the school or of one class. | Nothing | Count, Students, Total | Reads |
| **Read a student** | Reads one student, with their class and guardians. | Student | Admission number, Class, Class id, Date of birth and more | Reads |
| **List classes** | Lists the classes, with how many students each has. | Nothing | Classes, Count | Reads |
| **The current term** | Says which term it is, with its dates. | Nothing | Ends on, Enrolled, Fees due on, Found and more | Reads |
| **List fee items** | Lists the fees of a term, by class. | Nothing | Classes, Term, Term id | Reads |
| **List a term's invoices** | Lists each student's invoice for a term. No names. | Nothing | Count, Invoices, Total | Reads |
| **Invoice the term** | Makes the term's invoices for every student, and sends them if you tick **Send**. | Nothing | Already invoiced, Created, Enrolled, Failed and more | Writes |
| **Issue a student's account number** | Gives a student their own account number. | Student | Account name, Account number, Bank name, Connection and more | Writes |
| **A family's fees page link** | Makes a link to a family's fees page. It works for a few days. | Family or Student | Expires at, Link | Reads |
| **List debtors** | Lists students who owe, with how late they are. | Nothing | Balance kobo, Count, Debtors, Total and more | Reads |
| **Send fee reminders** | Sends families a fee reminder. | Nothing | By rung, Results, Sent, Skipped | Messages |
| **List payment plan decisions** | Lists payment plans that were answered. | Nothing | Count, Decisions | Reads |
| **Tell a family its plan's decision** | Tells a family the answer to their payment plan, once. | Plan | Admission number, Channels, Nobody, Plan id and more | Messages |
| **Send a family a receipt** | Sends a family a receipt, once. | Receipt | Admission number, Amount kobo, Channels, Invoice number and more | Messages |
| **Send a family a student's account number** | Sends a family their child's account number. | Student | Account name, Account number, Admission number, Bank name and more | Messages |
| **A student's clearance** | Says if a student is cleared for the term. | Student or Class | Admission number, Balance kobo, Class, Class id and more | Reads |
| **Clearance lists for teachers** | Lists who is cleared in each class, for teachers. No amounts. | Nothing | Classes, Cleared, Count, Not paid and more | Reads |
| **The daily close** | Adds up a school day's money. | Nothing | At the desk, Claim list, Claims, Date and more | Reads |

**Payments**

The list of steps does not offer these. They are for Taskiem's own payment workflows. To pay from a workflow of yours, see "Payment and books steps" (`building/payment-and-books-steps`).

| Step | What it does | You must fill in | It gives back | Kind |
| --- | --- | --- | --- | --- |
| **Prepare a payment** | Gets a payment to a saved bank account ready. A person still confirms it in **Payments**. | Amount kobo, Payee, Purpose | Amount kobo, First payment, Needs ok, Payee and more | Writes |
| **Check a payment before it is paid** | For Taskiem's own payment workflows only: checks a payment before it goes. | Account number, Amount kobo, Bank code, Needs ok, Payment id | Payment id, Status | Writes |
| **Record a payment's outcome** | For Taskiem's own payment workflows only: keeps how a payment ended. | Payment id, Status | Payment id, Status | Writes |

**Bills**

The list does not offer this one either. It is refused in any workflow of your own.

| Step | What it does | You must fill in | It gives back | Kind |
| --- | --- | --- | --- | --- |
| **Record a linked bill's outcome** | For Taskiem's own bill workflow only: keeps how a bill from a linked supplier ended. | Payment id, Status | Bill, Payment id, Status | Writes |

**Forms**

You choose these in a step's window under **Connector**. They are not in the list of steps.

| Step | What it does | You must fill in | It gives back | Kind |
| --- | --- | --- | --- | --- |
| **Tell the respondent** | Sets the words the person who filled in the form sees after sending it. | Message | Message, Reference | Messages |
| **Get a link to a file from a form** | Makes a short-lived link to a file someone sent in a form. | File | Expires at, Name, Size, Type and more | Reads |

**Email received**

For a workflow that starts from an email.

| Step | What it does | You must fill in | It gives back | Kind |
| --- | --- | --- | --- | --- |
| **Get a link to an attachment** | Makes a short-lived link to a file that came with the email that started the run. | File | Expires at, Name, Size, Type and more | Reads |

### Messages and email

**WhatsApp**

For your own WhatsApp Business number.

| Step | What it does | You must fill in | It gives back | Kind |
| --- | --- | --- | --- | --- |
| **Get the business phone number** | Gives the WhatsApp number you connected. | Nothing | Code verification status, Display phone number, Id, Quality rating and more | Reads |
| **List approved message templates** | Lists the message templates WhatsApp approved for you. | Nothing | Templates | Reads |
| **Send a text message** | Sends a message. Only within 24 hours of the person's last message to you. | Body, To | Input, Message id, Message status, Wa id | Messages |
| **Send a template message** | Sends an approved template. This can go at any time. | Language, Name, To | Input, Message id, Message status, Wa id | Messages |
| **Send an image, document, audio, video or sticker** | Sends a picture, a file, a sound or a video. | Media type, To, and Link or Media id | Input, Message id, Message status, Wa id | Messages |
| **Send an interactive message (buttons or list)** | Sends a message with buttons, or a list to choose from. | Interactive, To | Input, Message id, Message status, Wa id | Messages |
| **Mark a message as read** | Marks a message as read. | Message id | Success | Writes |

**Telegram**

| Step | What it does | You must fill in | It gives back | Kind |
| --- | --- | --- | --- | --- |
| **Get the bot** | Checks that the connection works. | Nothing | First name, Id, Is bot, Username | Reads |
| **Get a chat** | Reads one chat's details. | Chat id | Chat, First name, Id, Last name and more | Reads |
| **Send a message** | Sends a message from your own bot. | Chat id, Text | Chat id, Date, Message, Message id | Messages |
| **Send a photo** | Sends a photo from your bot. | Chat id, Photo | Chat id, Date, Message, Message id | Messages |
| **Send a document** | Sends a file from your bot. | Chat id, Document | Chat id, Date, Message, Message id | Messages |
| **Edit a message's text** | Changes a message it sent before. | Text, and Chat id with Message id | Chat id, Message, Message id, Modified | Writes |
| **Answer a button press** | Answers a person who pressed a button. | Callback query id | Answered | Writes |
| **Set the webhook** | Tells Telegram where to send your bot's messages. Once, when setting up. | Url | Set | Writes |
| **Delete the webhook** | Stops Telegram sending them there. | Nothing | Deleted | **Deletes** |
| **Get the webhook's status** | Says if that is working. | Nothing | Allowed updates, Has custom certificate, Ip address, Last error date and more | Reads |

**Slack**

| Step | What it does | You must fill in | It gives back | Kind |
| --- | --- | --- | --- | --- |
| **Check the token** | Checks that the connection works. | Nothing | Bot id, Team, Team id, Url and more | Reads |
| **Post a message** | Writes in a channel, or to a person. | Channel, and Text | Channel, Message key, Thread key, Ts | Messages |
| **Update a message** | Changes a message it sent before. | Channel, Ts | Channel, Text, Ts | Writes |
| **Post an ephemeral message** | Writes in a channel so that only one person sees it. | Channel, User, and Text | Message ts | Messages |
| **Add a reaction** | Puts an emoji on a message. | Channel, Name, Timestamp | Already reacted | Writes |
| **List channels** | Lists the channels. | Nothing | Channels, Next cursor | Reads |
| **Get a channel** | Reads one channel's details. | Channel | Channel | Reads |
| **Find a user by email** | Finds a person by their email. | Email | Display name, Found, Id, Is bot and more | Reads |
| **Get a user** | Reads one person. | User | Deleted, Display name, Email, Found and more | Reads |
| **List the workspace's people** | Lists the people in your Slack. | Nothing | Members, Next cursor | Reads |
| **Open a direct message** | Finds the private chat with a person, to write to. | Users | Channel | Reads |
| **Schedule a message** | Sets a message to go later, 120 days ahead at most. | Channel, Post at, and Text | Channel, Post at, Scheduled message id | Messages |
| **Upload a file** | Shares a file in a channel. | Filename, and Content | File id, Title | Messages |

**Instagram**

| Step | What it does | You must fill in | It gives back | Kind |
| --- | --- | --- | --- | --- |
| **Get the account** | Gives the Instagram account you connected. | Nothing | Instagram id, Page id, Username | Reads |
| **Send a message** | Answers a person who wrote to you. Within 24 hours of their last message, unless Instagram allows more. | Recipient id, and Text or Attachment url | Message id, Recipient id, Window ends at | Messages |
| **Show typing** | Shows the person that you are typing. | Recipient id | Recipient id | Writes |
| **Mark as seen** | Marks their messages as seen. | Recipient id | Recipient id | Writes |
| **Get the person's name** | Gives the name of a person who wrote to you. | Person id | Name, Person id, Profile pic, Username | Reads |
| **Read the conversation** | Reads the last messages with a person, 20 at most. | Person id | Conversation id, Last from person at, Messages, Window ends at | Reads |

**Facebook Messenger**

| Step | What it does | You must fill in | It gives back | Kind |
| --- | --- | --- | --- | --- |
| **Get the Page** | Gives the Facebook Page you connected. | Nothing | Name, Page id | Reads |
| **Send a message** | Answers a person who wrote to your Page. Within 24 hours of their last message, unless Facebook allows more. | Recipient id, and Text or Attachment url | Message id, Recipient id, Window ends at | Messages |
| **Show typing** | Shows the person that you are typing. | Recipient id | Recipient id | Writes |
| **Mark as seen** | Marks their messages as seen. | Recipient id | Recipient id | Writes |
| **Get the person's name** | Gives the name of a person who wrote to you. | Person id | First name, Last name, Name, Person id and more | Reads |
| **Read the conversation** | Reads the last messages with a person, 20 at most. | Person id | Conversation id, Last from person at, Messages, Window ends at | Reads |

**Termii**

| Step | What it does | You must fill in | It gives back | Kind |
| --- | --- | --- | --- | --- |
| **Send SMS** | Sends a text from your sender name. | Sms, To | Balance, Message, Message id | Messages |
| **Check balance** | Says how much you have left with Termii. | Nothing | Balance, Currency | Reads |

**Africa's Talking**

| Step | What it does | You must fill in | It gives back | Kind |
| --- | --- | --- | --- | --- |
| **Send SMS** | Sends one text to one or more phone numbers. | Message, To | Accepted, Recipients, Rejected, Summary | Messages |
| **Fetch incoming messages** | Gets the texts people sent to your short code. | Nothing | Messages | Reads |
| **Send airtime** | Buys airtime for one or more phone numbers from your balance there. | Recipients | Error message, Num sent, Responses, Total amount and more | **Pays** |
| **Get an airtime transaction's status** | Says if an airtime top-up went through. | Transaction id | Status | Reads |
| **Get the application balance** | Says how much you have left with them. | Nothing | Amount, Balance, Currency | Reads |

**Brevo**

| Step | What it does | You must fill in | It gives back | Kind |
| --- | --- | --- | --- | --- |
| **Get the account** | Gives your Brevo account and the web names you send from. | Nothing | Company name, Domains, Email | Reads |
| **Send an email** | Sends an email from your own address, with your words or a Brevo template. | Sender email, To, and Subject with Text or Html, or Template id | Message id | Messages |
| **Send an SMS** | Sends a text from your sender name. A marketing text needs the person's consent. | Content, Recipient, Sender | Message id | Messages |
| **Add or update a contact** | Adds a contact, or changes the one with that email. | Email | Contact id, Created | Writes |
| **Add contacts to a list** | Puts contacts who agreed on one of your lists. | Consent, Emails, List id | Added, Failed | Writes |
| **List your contact lists** | Lists your contact lists. | Nothing | Lists | Reads |
| **Send an email campaign** | Sends, now, an email campaign you made in Brevo. | Campaign id | Campaign id, Status | Messages |

**Mailchimp**

| Step | What it does | You must fill in | It gives back | Kind |
| --- | --- | --- | --- | --- |
| **Get the account** | Gives your Mailchimp account. | Nothing | Account id, Account name, Email, Server | Reads |
| **List audiences** | Lists your audiences, with how many people are in each. | Nothing | Audiences | Reads |
| **Add or update a member** | Adds a person who agreed to an audience, or changes them. | Audience id, Consent, Email | Member id, Status | Writes |
| **Tag a member** | Puts tags on a person, or takes them off. | Audience id, Email | Member id | Writes |
| **Create a campaign** | Makes an email campaign, ready to send. It is not sent yet. | Audience id, From name, Html, Reply to, Subject, Title | Campaign id, Created, Status | Writes |
| **Send a campaign** | Sends a campaign now. | Campaign id | Campaign id, Status | Messages |

**Resend**

| Step | What it does | You must fill in | It gives back | Kind |
| --- | --- | --- | --- | --- |
| **List your domains** | Lists the web names you send from. | Nothing | Domains | Reads |
| **Send an email** | Sends an email from your own address. | From, Subject, To, and Text or Html | Email id | Messages |
| **Get an email** | Says what became of an email: delivered, opened or bounced. | Email id | Created at, Email id, From, Last event and more | Reads |

**Gmail**

| Step | What it does | You must fill in | It gives back | Kind |
| --- | --- | --- | --- | --- |
| **Get the mailbox profile** | Gives the address of the mailbox. | Nothing | Email address, History id, Messages total, Threads total | Reads |
| **Send an email** | Sends an email from your Gmail. | To, Subject, and Text or Html | Id, Label ids, Thread id | Messages |
| **Create a draft** | Writes an email and leaves it in Drafts for you to send. | To, Subject, and Text or Html | Draft id, Message id, Thread id | Writes |
| **Search messages** | Finds emails, by the words you would type in Gmail's search. | Nothing | Messages, Next page token, Result size estimate | Reads |
| **Get a message** | Opens one email: who sent it, its words and its files. | Id | Attachments, Date, From, Headers and more | Reads |
| **Add or remove labels** | Adds or takes off labels. This also marks an email read or puts it away. | Id | Id, Label ids, Thread id | Writes |
| **List labels** | Lists your labels. | Nothing | Labels | Reads |

**Zoho Mail**

| Step | What it does | You must fill in | It gives back | Kind |
| --- | --- | --- | --- | --- |
| **Get the mailbox** | Gives the mailbox you connected. | Nothing | Account id, Display name, Email address | Reads |
| **Send an email** | Sends an email from your Zoho mailbox. | Subject, To, and Text or Html | Message id | Messages |
| **Reply to an email** | Answers an email. | Message id, To, and Text or Html | Message id | Messages |
| **List emails** | Lists the emails in a folder. | Nothing | Messages | Reads |
| **Search emails** | Finds emails. | Search key | Messages | Reads |
| **Read an email** | Opens one email. | Folder id, Message id | Cc, From, Html, Message id and more | Reads |
| **Mark, file or label an email** | Marks emails read, moves them, or labels them. | Change, Message ids | Updated | Writes |
| **List folders** | Lists your folders. | Nothing | Folders | Reads |
| **List labels** | Lists your labels. | Nothing | Labels | Reads |
| **Read new mail** | Lists emails that came in since a time. | Since | Messages | Reads |

### Payment companies and banks

To pay, collect or check a balance with whichever company you use, there is one simpler set of steps, under **Payments**. See "Payment and books steps" (`building/payment-and-books-steps`). Use the steps below when you need something only that company does.

**Paystack**

| Step | What it does | You must fill in | It gives back | Kind |
| --- | --- | --- | --- | --- |
| **Check balance** | Says what is in your Paystack balance. | Nothing | Balances | Reads |
| **List successful payments** | Lists successful payments since a time. | From | Data, Through | Reads |
| **List transfers** | Lists transfers since a time. | From | Data, Through | Reads |
| **List Nigerian banks** | Lists the banks, with the code of each. | Nothing | Banks | Reads |
| **Find an account's name** | Gives the name on a bank account. | Account number, Bank code | Account name, Account number | Reads |
| **Save a person or business to pay** | Saves a bank account in Paystack, so you can pay it. | Account number, Name, and Bank | Name, Recipient code | Writes |
| **Send transfer** | Pays somebody you saved. | Amount, Recipient | Reference, Status, Transfer code | **Pays** |
| **Verify transfer** | Says how a transfer ended. | Reference | Reference, Status, Transfer code | Reads |
| **Create a payment page** | Makes a page where a customer pays an amount. | Amount, Email | Access code, Authorization url, Reference | Writes |
| **Open an account number for one payment** | Opens an account number for one payment, from 15 minutes to 8 hours. Paystack must turn this on for you. | Amount, Email | Account name, Account number, Amount, Bank name and more | Writes |
| **Verify charge** | Says if a customer's payment is successful. | Reference | Amount, Reference, Status | Reads |
| **Refund a payment** | Sends a customer's money back, all or part. | Reference | Amount, Reference, Refund id, Status | **Pays** |
| **Give a customer their own account number** | Gives a customer an account number of their own to keep. | Email | Account name, Account number, Bank name, Customer code and more | Writes |
| **List successful payments in a window** | Lists successful payments between two times. | From | Data, Truncated | Reads |
| **List payouts to your bank** | Lists what Paystack paid to your bank between two times. | From | Data, Truncated | Reads |
| **List the payments in a payout** | Lists the payments inside one of those. | Id | Data, Truncated | Reads |
| **Check whether a payment was refunded** | Says if a payment was sent back. | Reference | Reference, Status | Reads |

**Flutterwave**

| Step | What it does | You must fill in | It gives back | Kind |
| --- | --- | --- | --- | --- |
| **Get wallet balance** | Says what is in your Flutterwave wallet. | Nothing | Available balance, Currency, Ledger balance, Scale | Reads |
| **List banks** | Lists the banks, with the code of each. | Nothing | Banks | Reads |
| **Resolve account name** | Gives the name on a bank account. | Account number, Bank code | Account name, Account number | Reads |
| **Quote a transfer fee** | Says what a payout would cost. | Amount | Currency, Fee | Reads |
| **Pay out to a Nigerian bank account** | Pays a Nigerian bank account. Whole naira only. | Account number, Amount, Bank code | Account name, Amount, Bank name, Complete message and more | **Pays** |
| **Get transfer** | Says how a payout ended. | Transfer id | Account name, Amount, Bank name, Complete message and more | Reads |
| **Get transfer by reference** | The same, by your own reference. | Reference | Account name, Amount, Bank name, Complete message and more | Reads |
| **Verify a payment** | Says if a customer's payment is successful, and how much it was. | Transaction id or Tx ref | Amount, Charged amount, Currency, Customer email and more | Reads |
| **Open an account number for one payment** | Opens an account number for one customer to pay one amount into. It closes after a while. | Amount, Email | Account number, Amount, Bank name, Expires at and more | Writes |
| **Give a customer their own account number** | Gives a customer an account number of their own to keep. | Email, and Bvn or Nin | Account number, Bank name, Flw ref, Note and more | Writes |
| **List successful collections** | Lists the payments customers made between two days. | From | Transactions, Truncated | Reads |
| **List payouts to you** | Lists what Flutterwave paid to your bank between two days. | From | Settlements, Truncated | Reads |
| **List the payments in a payout** | Lists the payments inside one of those. | Id | Transactions, Truncated | Reads |

**Moniepoint (Monnify)**

Money going out uses your Monnify wallet.

| Step | What it does | You must fill in | It gives back | Kind |
| --- | --- | --- | --- | --- |
| **Get wallet balance** | Says what is in your Monnify wallet. | Nothing | Available balance, Ledger balance, Wallet account number | Reads |
| **List banks** | Lists the banks, with the code of each. | Nothing | Banks | Reads |
| **Resolve account name** | Gives the name on a bank account. | Account number, Bank code | Account name, Account number, Bank code | Reads |
| **Transfer to a bank account** | Pays a bank account. | Account number, Amount, Bank code, Narration | Account name, Account number, Amount, Bank code and more | **Pays** |
| **Get transfer by reference** | Says how a transfer ended. | Reference | Account name, Account number, Amount, Bank code and more | Reads |
| **Reserve a bank account for a customer** | Gives a customer an account number of their own to keep. | Customer email | Account name, Account reference, Accounts, Customer email and more | Writes |
| **Get reserved account** | Reads that account number again. | Account reference | Account name, Account reference, Accounts, Customer email and more | Reads |
| **Start a checkout payment** | Makes a page where a customer pays by card or transfer. It works for 40 minutes. | Amount, Customer email, Customer name, Description | Checkout url, Payment reference, Status, Transaction reference | Writes |
| **Get payment status** | Says if a customer's payment is paid, and how much. | Payment reference or Transaction reference | Amount paid, Currency, Customer email, Paid on and more | Reads |
| **List the payments in a payout** | Lists the payments inside one payout to you. | Settlement reference | Transactions, Truncated | Reads |

**Moniepoint POS terminals**

| Step | What it does | You must fill in | It gives back | Kind |
| --- | --- | --- | --- | --- |
| **Check the connection** | Checks that the connection works. | Nothing | Expires in, Ok | Reads |
| **Ask a terminal to take a payment** | Puts an amount on one of your terminals, for the customer to pay there. | Amount, Terminal serial | Actual amount, Actual payment method, Business owner id, Merchant reference and more | Writes |
| **Get a payment request** | Says if the customer paid on the terminal. | Merchant reference | Actual amount, Actual payment method, Business owner id, Merchant reference and more | Reads |

**OPay**

| Step | What it does | You must fill in | It gives back | Kind |
| --- | --- | --- | --- | --- |
| **Create a Cashier payment** | Makes a page where a customer pays. | Amount, Product description, Product name, Return url | Account number, Amount, Bank name, Cashier url and more | Writes |
| **Create a bank-transfer payment** | Opens an account number for one payment. | Amount, Product name | Account number, Amount, Bank name, Cashier url and more | Writes |
| **Get payment status** | Says if the customer paid. | Reference or Order no | Account number, Amount, Bank name, Cashier url and more | Reads |
| **Cancel an unpaid payment** | Cancels a payment nobody has made yet. | Reference or Order no | Amount, Order no, Reference, Status | Writes |
| **Refund a payment** | Sends a customer's money back, all or part. | Amount, Original reference | Amount, Currency, Error code, Error message and more | **Pays** |
| **Get refund status** | Says how a refund ended. | Reference | Amount, Currency, Error code, Error message and more | Reads |
| **Verify a payment callback's signature** | Checks that a message from OPay is really from OPay. | Payload, Sha512 | Reference, Refunded, Status, Transaction id and more | Reads |

**OPay Business (terminals)**

| Step | What it does | You must fill in | It gives back | Kind |
| --- | --- | --- | --- | --- |
| **Get the account balance** | Says what is in your OPay business account. | Nothing | Account number, Available balance, Currency, Merchant id and more | Reads |
| **Get a transaction** | Reads one payment by OPay's order number. | Order no | Additional information, Amount, Completed time, Currency and more | Reads |
| **Get a terminal's account** | Gives the account number of one terminal. | Terminal serial | Bank, Bound at, Recipient name, Status and more | Reads |
| **List a terminal's successful transactions** | Lists what a terminal took between two days, 7 days apart at most. | From, Terminal serial, To | Next page, Page, Records, Terminal serial and more | Reads |
| **Ask a terminal to take a payment** | Puts an amount on one of your terminals, for the customer to pay there. | Amount, Terminal serial | Additional information, Amount, Completed time, Currency and more | Writes |
| **Get a payment request** | Says if the customer paid on the terminal. | Out order no or Order no | Additional information, Amount, Completed time, Currency and more | Reads |

**Interswitch**

| Step | What it does | You must fill in | It gives back | Kind |
| --- | --- | --- | --- | --- |
| **List receiving banks** | Lists the banks, with the code of each. | Nothing | Banks | Reads |
| **Resolve account name** | Gives the name on a bank account. | Account number, Bank code | Account name, Account number, Bank code | Reads |
| **Pay out to a bank account** | Pays a bank account from your Interswitch wallet. | Account number, Amount, Bank code, Narration | Account name, Account number, Amount, Bank code and more | **Pays** |
| **Get payout by reference** | Says how a payout ended. | Reference | Account name, Account number, Amount, Bank code and more | Reads |
| **Confirm a Web Checkout payment** | Says if a customer's payment on the web is successful and the right amount. | Amount, Reference | Amount, Amount matches, Payment reference, Reference and more | Reads |

**Remita**

| Step | What it does | You must fill in | It gives back | Kind |
| --- | --- | --- | --- | --- |
| **List banks** | Lists the banks, with the code of each. | Nothing | Banks | Reads |
| **Resolve account name** | Gives the name on a bank account. | Account number, Bank code | Account name, Account number, Bank code | Reads |
| **Transfer to a bank account (single payment)** | Pays one bank account. | Account name, Account number, Amount, Bank code, Narration | Amount, Authorization id, Debit completed, Payment identifier and more | **Pays** |
| **Get a single payment's status** | Says how that payment ended. | Payment identifier | Amount, Authorization id, Debit completed, Payment identifier and more | Reads |
| **Transfer to several bank accounts (bulk payment)** | Pays many bank accounts in one go. | Narration, Transfers | Batch payment identifier, Failed transactions, More transfers, Remita batch identifier and more | **Pays** |
| **Get a bulk payment's status** | Says how each of them ended. | Batch payment identifier | Batch payment identifier, Failed transactions, More transfers, Remita batch identifier and more | Reads |
| **Generate an invoice (RRR)** | Makes an RRR a person can pay with. | Amount, Description, Payer email, Payer name, Payer phone | Amount, Message, Order id, Payment date and more | Writes |
| **Get an invoice's payment status** | Says if an RRR is paid. | Rrr or Order id | Amount, Message, Order id, Payment date and more | Reads |
| **Cancel an unpaid invoice** | Cancels an RRR nobody has paid. | Rrr | Message, Rrr, Status code | Writes |

**Lenco**

| Step | What it does | You must fill in | It gives back | Kind |
| --- | --- | --- | --- | --- |
| **List accounts and balances** | Lists your Lenco accounts and what is in each. | Nothing | Accounts | Reads |
| **Get account balance** | Says what is in one account. | Nothing | Account id, Available balance, Currency, Current balance | Reads |
| **List banks** | Lists the banks, with the code of each. | Nothing | Banks | Reads |
| **Resolve account name** | Gives the name on a bank account. | Account number, Bank code | Account name, Account number, Bank code, Bank name | Reads |
| **Transfer to a bank account** | Pays a bank account. | Amount, Narration, and Account number with Bank code, or Recipient id | Account name, Amount, Fee, Nip session id and more | **Pays** |
| **Get transfer by reference** | Says how a transfer ended. | Reference | Account name, Amount, Fee, Nip session id and more | Reads |
| **Create a virtual account** | Opens an account number to be paid into, for a while or to keep. | Account name | Account name, Account number, Account reference, Bank code and more | Writes |

**Anchor**

| Step | What it does | You must fill in | It gives back | Kind |
| --- | --- | --- | --- | --- |
| **Get deposit account balance** | Says what is in your Anchor account. | Nothing | Account id, Available balance, Hold, Ledger balance and more | Reads |
| **List banks** | Lists the banks, with the code of each. | Nothing | Banks | Reads |
| **Resolve account name** | Gives the name on a bank account. Use it before you pay a new one. | Account number, Bank code | Account name, Account number, Bank code, Bank name | Reads |
| **Transfer to a bank account (NIP)** | Pays a bank account. It stops if the name you gave is not the name at the bank. | Amount, Reason, and Account number, Bank code and Account name, or Counterparty id | Amount, Currency, Failure reason, Reference and more | **Pays** |
| **Transfer between Anchor accounts** | Moves money to another Anchor account. | Amount, Destination account id, Reason | Amount, Currency, Failure reason, Reference and more | **Pays** |
| **Get transfer status** | Says how a transfer ended. | Transfer id | Amount, Currency, Failure reason, Reference and more | Reads |
| **Get transfer by reference** | The same, by your own reference. | Reference | Amount, Currency, Failure reason, Reference and more | Reads |

**iswallet**

| Step | What it does | You must fill in | It gives back | Kind |
| --- | --- | --- | --- | --- |
| **Get wallet balance** | Says what is in a wallet. | Wallet id | Balances, Wallet id | Reads |
| **Transfer between wallets** | Moves money from one wallet to another at once. | Amount, From wallet id, To wallet id | Amount, Completed at, Currency, Status and more | **Pays** |
| **Pay out to a bank account** | Pays a bank account from a wallet, plus a fee. | Account name, Account number, Amount, Bank code, Wallet id | Amount, Fee, Idempotency key, Net amount and more | **Pays** |
| **Get payout status** | Says how a payout ended. | Outflow id | Amount, Confirmed at, Fee, Outflow id and more | Reads |
| **Find what a payment became** | Finds what a payment became, when nobody is sure it went. | Reference | Amount, Bill payment id, Currency, Fulfillment token and more | Reads |
| **Resolve account name** | Gives the name on a bank account. | Account number, Bank code | Account name, Account number, Bank code | Reads |
| **List banks** | Lists the banks, with the code of each. | Nothing | Banks | Reads |
| **Issue a customer's account number** | Gives one customer an account number to keep. | Wallet id | Account name, Account number, Bank name, Reference and more | Writes |
| **Issue many customers' account numbers** | Gives up to 500 customers their account numbers at once. | Accounts, Wallet id | Accounts, Created, Existing, Failed and more | Writes |
| **Open an account number for one payment** | Opens an account number for one payment. | Amount | Account name, Account number, Amount, Bank name and more | Writes |
| **List the partners that issue account numbers** | Lists the partners that give account numbers. | Nothing | Providers | Reads |
| **Create a wallet** | Makes a wallet for a customer or a business. | Owner ref, Owner type | Internal reference, Owner type, Tier, Wallet id | Writes |
| **List a wallet's transactions** | Lists what went in and out of a wallet. | From, Wallet id | Transactions, Truncated, Wallet id | Reads |
| **List billers** | Lists the networks, light companies or TV companies. | Category | Billers | Reads |
| **List a biller's plans** | Lists a company's plans, such as data plans. | Biller code | Plans | Reads |
| **Check a bill's customer** | Gives the name on a phone, meter or smartcard before you pay. | Biller code, Customer ref | Address, Current product, Customer name, Min amount kobo and more | Reads |
| **Pay a bill** | Pays for airtime, data, light or TV from a wallet. | Amount, Biller code, Customer ref, Wallet id | Amount, Bill payment id, Completed at, Failure reason and more | **Pays** |
| **Get a bill payment** | Says how a bill payment ended, with the token for light. | Bill payment id | Amount, Bill payment id, Completed at, Failure reason and more | Reads |

**Breet**

Bank withdrawals are refused until the connection says which money Breet counts in.

| Step | What it does | You must fill in | It gives back | Kind |
| --- | --- | --- | --- | --- |
| **List deposit assets** | Lists the coins you can be paid in. | Nothing | Assets | Reads |
| **Get fiat balances** | Says what is in your Breet wallets. | Nothing | Balances | Reads |
| **Generate a deposit address** | Makes a permanent address where one person can send you a coin. | Asset id, Label | Address, Asset id, Label, Wallet id | Writes |
| **Get a deposit (trade)** | Says what became of a coin payment to you. | Trade id | Address, Amount usd, Crypto received, Currency and more | Reads |
| **List banks** | Lists the banks, with the code of each. | Nothing | Banks | Reads |
| **Resolve account name** | Gives the name on a bank account. | Account number, Bank id | Account name, Account number, Bank name | Reads |
| **Save a bank account for withdrawals** | Saves a bank account you can withdraw to. Breet keeps three at most. | Account number, Bank id | Account name, Account number, Bank name, Currency and more | Writes |
| **Withdraw stablecoins or crypto** | Sends coins from your Breet balance to an address. | Token, Wallet address, and Amount usd or Crypto amount | Amount, Crypto amount, Currency, External id and more | **Pays** |
| **Withdraw to a bank account** | Sends money from Breet to a bank account you saved there. | Amount, Currency, Saved bank id | Amount, Crypto amount, Currency, External id and more | **Pays** |
| **Get a withdrawal** | Says how a withdrawal ended. | Withdrawal id or External id | Amount, Crypto amount, Currency, External id and more | Reads |

**Mono**

Ask each customer before you look at their bank account.

| Step | What it does | You must fill in | It gives back | Kind |
| --- | --- | --- | --- | --- |
| **Start linking a bank account** | Makes a link where a customer connects their bank account. | Redirect url | Created at, Customer id, Mono url, Ref | Writes |
| **Start re-authorising a linked account** | Makes a link where they sign in to their bank again. | Account id, Redirect url | Account id, Created at, Customer id, Mono url | Writes |
| **Exchange a Connect code for an account id** | Finishes connecting an account, for a website that shows Mono itself. | Code | Account id | Writes |
| **Unlink an account** | Ends your access to a customer's account. | Account id | Account id, Unlinked | **Deletes** |
| **Get account details** | Gives the details of a connected account. | Account id | Account id, Account number, Auth method, Balance and more | Reads |
| **Get account balance** | Says what is in a connected account. | Account id | Account id, Account number, Balance, Currency and more | Reads |
| **Get the account holder's identity** | Gives the names, address and BVN the bank holds. | Account id | Address, Bvn, Date of birth, Email and more | Reads |
| **List account transactions** | Lists what went in and out, newest first. | Account id | Has more, Page, Total, Transactions | Reads |
| **Get a bank statement** | Gets a bank statement of 1 to 12 months. | Account id, Months | Job id, Pdf url, Status, Transactions | Reads |
| **Get a PDF statement's status** | Says if the PDF of a statement is ready. | Account id, Job id | Job id, Pdf url, Status | Reads |
| **Request an income analysis** | Asks Mono to work out a person's income. The answer comes later. | Account id | Accepted, Message | Reads |
| **Get income reports** | Reads the income reports made before. | Account id | Has more, Records, Total | Reads |
| **Request a creditworthiness assessment** | Asks if a person can afford a loan. The answer comes later. | Account id, Bvn, Interest rate, Principal, Run credit check, Term | Accepted, Message | Reads |
| **List banks** | Lists the banks, with the code of each. | Nothing | Banks | Reads |
| **Start a one-time DirectPay payment** | Makes a link where a customer pays you straight from their bank. | Amount, Description, Reference | Amount, Customer id, Id, Mono url and more | Writes |
| **Verify a payment by reference** | Says if that payment is successful. | Reference | Account name, Account number, Amount, Bank code and more | Reads |
| **Create a customer** | Adds a customer in Mono, before a debit order. | Address, Bvn, Email, First name, Last name, Phone | Email, Id, Name | Writes |
| **Create a Direct Debit mandate** | Sets up a debit order. The customer must agree to it. | Amount, Customer id, Debit type, Description, End date, Mandate type, Reference, Start date | Account name, Account number, Amount, Approved and more | Writes |
| **Start a Mono-hosted mandate authorisation** | Makes a link where the customer agrees to a debit order. | Amount, Customer id, Debit type, Description, End date, Mandate type, Reference, Start date | Account name, Account number, Amount, Approved and more | Writes |
| **Get a mandate** | Reads a debit order. | Mandate id or Reference | Account name, Account number, Amount, Approved and more | Reads |
| **Pause a mandate** | Pauses a debit order. | Mandate id | Mandate id, Message, Status | Writes |
| **Reinstate a paused mandate** | Starts a paused debit order again. | Mandate id | Mandate id, Message, Status | Writes |
| **Cancel a mandate** | Ends a debit order for good. | Mandate id | Mandate id, Message, Status | **Deletes** |
| **Check a mandated account's balance** | Says if the customer's account has enough. Mono charges for it. | Mandate id | Account name, Account number, Balance, Bank code and more | Reads |
| **Debit an account under a mandate** | Takes an amount from the customer's account under a debit order. | Amount, Mandate id, Narration, Reference | Account name, Account number, Amount, Bank name and more | **Takes money** |
| **Get a mandate debit** | Says how that debit ended. | Mandate id, Reference | Amount, Currency, Date, Mandate id and more | Reads |

**M-Pesa (Daraja)**

For Kenya. Amounts are in Kenyan cents: 100 is KES 1.

| Step | What it does | You must fill in | It gives back | Kind |
| --- | --- | --- | --- | --- |
| **Check the Daraja app's keys** | Checks that the connection works. | Nothing | Environment, Ok | Reads |
| **Request a payment by STK push (M-Pesa Express)** | Asks a customer to approve a payment on their phone. In Kenya. | Account reference, Amount, Phone | Checkout request id, Customer message, Merchant request id, Response description | Writes |
| **Get an STK push's outcome** | Says if they approved it. | Checkout request id | Checkout request id, Merchant request id, Result code, Result desc and more | Reads |
| **Register C2B confirmation and validation URLs** | Tells Safaricom where to send news of payments. Once, when setting up. | Nothing | Already registered, Originator conversation id, Registered, Response description | Writes |
| **Pay a customer (B2C)** | Sends money to an M-Pesa number. | Amount, Phone, Remarks | Conversation id, Duplicate, Originator conversation id, Response description and more | **Pays** |
| **Ask for a transaction's status** | Asks how a payment ended. The answer comes later. | Transaction id or Original conversation id | Conversation id, Correlation, Originator conversation id, Response description | Reads |
| **Ask for the account balance** | Asks for your balance. The answer comes later. | Nothing | Conversation id, Correlation, Originator conversation id, Response description | Reads |
| **Reverse a transaction** | Asks M-Pesa to send a customer's payment back. | Amount, Transaction id | Conversation id, Correlation, Originator conversation id, Response description | **Pays** |

**MTN MoMo**

| Step | What it does | You must fill in | It gives back | Kind |
| --- | --- | --- | --- | --- |
| **Get the account balance** | Says what is in your MoMo account. | Nothing | Available balance, Currency, Product | Reads |
| **Check that a customer is active** | Says if a number is on MoMo and working. | Msisdn | Active, Msisdn | Reads |
| **Get an account holder's name** | Gives the name on a MoMo number. | Msisdn | Family name, Given name, Status | Reads |
| **Request a payment (request to pay)** | Asks a customer to approve a payment on their phone. | Amount, Msisdn | Amount, Currency, External id, Financial transaction id and more | Writes |
| **Get a request to pay's status** | Says if they approved it. | Reference id | Amount, Currency, External id, Financial transaction id and more | Reads |
| **Send money to a customer (transfer)** | Sends money to a MoMo number. | Amount, Msisdn | Amount, Currency, External id, Financial transaction id and more | **Pays** |
| **Get a transfer's status** | Says how that ended. | Reference id | Amount, Currency, External id, Financial transaction id and more | Reads |

### Books, customers and payroll

**QuickBooks**

| Step | What it does | You must fill in | It gives back | Kind |
| --- | --- | --- | --- | --- |
| **Get the company** | Gives the company you connected. | Nothing | Company id, Company name, Country, Email and more | Reads |
| **Find a customer** | Finds a customer by email or name. | Email or Display name | Customer, Found | Reads |
| **Add a customer** | Adds a customer, or finds the one already there. | Display name | Created, Customer, Customer id | Writes |
| **Find a supplier** | Finds a supplier by name. | Display name | Found, Vendor | Reads |
| **Add a supplier** | Adds a supplier, or finds the one already there. | Display name | Created, Vendor, Vendor id | Writes |
| **Record an invoice** | Puts an invoice in the books, once for each number. | Customer id, Doc number, Lines | Created, Invoice, Invoice id | Writes |
| **Get an invoice** | Reads an invoice in the books. | Invoice id | Balance kobo, Currency, Customer id, Doc number and more | Reads |
| **Find invoices** | Finds invoices by number, customer or time. | Nothing | Invoices | Reads |
| **Record a payment** | Records that a customer paid. No money moves. | Amount kobo, Reference | Amount kobo, Created, Customer id, Payment id and more | Writes |
| **Record a sale** | Records a sale already paid, such as a day's takings. | Doc number, Lines | Created, Doc number, Sales receipt id, Total kobo | Writes |
| **Record an expense** | Records an expense already paid. | Doc number, Lines, Paid from account id | Created, Purchase id, Total kobo | Writes |
| **Record a supplier's bill** | Records a supplier's bill to pay later. | Doc number, Lines, Vendor id | Balance kobo, Bill id, Created, Total kobo | Writes |
| **List products and services** | Lists your products and services there. | Nothing | Items | Reads |
| **List accounts** | Lists your accounts there. | Nothing | Accounts | Reads |
| **List tax codes** | Lists the taxes there, such as VAT. | Nothing | Tax codes | Reads |
| **Read a record** | Reads any one record. | Entity, Id | Entity, Record | Reads |
| **Read what changed** | Lists what changed since a time, 30 days back at most. | Entities, Since | Changes | Reads |

**Zoho Books**

| Step | What it does | You must fill in | It gives back | Kind |
| --- | --- | --- | --- | --- |
| **List organisations** | Lists your organisations there. | Nothing | Current, Organizations | Reads |
| **Find a customer or supplier** | Finds a customer or supplier. | Email, Phone or Contact name | Contact, Found | Reads |
| **Add a customer or supplier** | Adds a customer or supplier, or finds the one already there. | Contact name | Contact, Contact id, Created | Writes |
| **Record an invoice** | Puts an invoice in the books, once for each reference. | Customer id, Lines, Reference number | Created, Invoice, Invoice id | Writes |
| **Get an invoice** | Reads an invoice in the books. | Invoice id | Balance kobo, Currency, Customer id, Date and more | Reads |
| **Find invoices** | Finds invoices, 200 at most. | Nothing | Invoices | Reads |
| **Record a payment** | Records that a customer paid. No money moves. | Amount kobo, Reference | Amount kobo, Created, Customer id, Payment id | Writes |
| **Record a sale** | Records a sale already paid, such as a day's takings. | Lines, Receipt number | Created, Receipt number, Sales receipt id, Total kobo | Writes |
| **Record an expense** | Records an expense already paid. | Account id, Amount kobo, Paid through account id, Reference number | Created, Expense id, Total kobo | Writes |
| **Record a supplier's bill** | Records a supplier's bill to pay later. | Bill number, Lines, Vendor id | Balance kobo, Bill id, Created, Total kobo | Writes |
| **List items** | Lists your items there. | Nothing | Items | Reads |
| **List accounts** | Lists your accounts there. | Nothing | Accounts | Reads |
| **List taxes** | Lists the taxes there, such as VAT. | Nothing | Taxes | Reads |
| **Read what changed** | Lists invoices and payments that changed since a time. | Since | Changes | Reads |

**Zoho CRM**

| Step | What it does | You must fill in | It gives back | Kind |
| --- | --- | --- | --- | --- |
| **List modules** | Lists the kinds of record, such as Leads and Contacts. | Nothing | Modules | Reads |
| **Add or update a record** | Adds a record, or changes the one already there. | Module, Record | Action, Duplicate field, Id | Writes |
| **Update a record** | Changes a record. | Id, Module, Record | Id | Writes |
| **Read a record** | Reads a record. | Id, Module | Id, Record | Reads |
| **Find records** | Finds records, 200 at most. | Module, and Email, Phone, Word or Criteria | Records | Reads |
| **Add a note** | Writes a note on a record. | Content, Id, Module | Created, Note id | Writes |

**Payrolla**

| Step | What it does | You must fill in | It gives back | Kind |
| --- | --- | --- | --- | --- |
| **Check the connection** | Checks the connection, and what the key may do. | Nothing | Company, Key | Reads |
| **Find payroll runs** | Lists your payrolls, newest first. | Nothing | Next cursor, Runs | Reads |
| **Get a payroll run** | Reads one payroll. | Run id | Run | Reads |
| **Get each employee's pay in a run** | Says what each employee is paid, and how each payment went. | Run id | Lines | Reads |
| **Get a run's approval link** | Gives the link where an approver looks at a payroll. They approve in Payrolla. | Run id | Awaiting approval, Status, Url | Reads |
| **Find employees** | Lists your employees. No pay and no bank details. | Nothing | Employees, Next cursor | Reads |
| **Get an employee** | Reads one employee. No pay and no bank details. | Employee id | Employee, Taskiem payslips | Reads |
| **Get a payslip link for an employee** | Makes a link to one payslip. It works for 7 days. | Payslip id | Expires at, Url | Writes |
| **Replay events** | Lists what happened in Payrolla in the last 30 days. | Nothing | Events, Next cursor | Reads |

### Sheets, databases and files

**Xenibase** is also where your own tables in Taskiem are kept. For those, choose the connection **data_tables**, which is there already. The other databases and file stores are for a developer. If you do not know what they are, you do not need them.

**Google Sheets**

| Step | What it does | You must fill in | It gives back | Kind |
| --- | --- | --- | --- | --- |
| **Read a range** | Reads cells, such as `Sales!A1:D50`. | Range, Spreadsheet id | Headers, Major dimension, Objects, Range and more | Reads |
| **Read several ranges** | Reads several groups of cells at once. | Ranges, Spreadsheet id | Value ranges | Reads |
| **Append rows** | Adds rows under the last one. | Range, Spreadsheet id, Values | Table range, Updated cells, Updated columns, Updated range and more | Writes |
| **Write a range** | Writes over cells. | Range, Spreadsheet id, Values | Updated cells, Updated columns, Updated range, Updated rows | Writes |
| **Clear a range** | Empties cells. The colours and borders stay. | Range, Spreadsheet id | Cleared range | **Deletes** |
| **Create a spreadsheet** | Makes a new spreadsheet. | Title | Sheets, Spreadsheet id, Spreadsheet url, Title | Writes |
| **Add a sheet** | Adds a tab to a spreadsheet. | Spreadsheet id, Title | Index, Sheet id, Title | Writes |
| **Get a spreadsheet's sheets** | Lists the tabs of a spreadsheet. | Spreadsheet id | Sheets, Spreadsheet id, Spreadsheet url, Title | Reads |

**Xenibase**

| Step | What it does | You must fill in | It gives back | Kind |
| --- | --- | --- | --- | --- |
| **Check the connection** | Checks that the connection works. | Nothing | Api url, Expires at, Organisation, Project and more | Reads |
| **Query rows** | Lists a table's rows, 1,000 at a time. | Table | Columns, Key columns, Next, Order and more | Reads |
| **Get a row by its key** | Reads one row. | Key, Table | Found, Row | Reads |
| **Read rows (data API)** | Lists a table's rows, another way. It needs a key that may change data. | Table | Count, Next cursor, Rows | Reads |
| **Insert rows** | Adds one row or many. | Table, and Row or Rows | Affected, Rows | Writes |
| **Upsert rows** | Adds a row, or changes the one already there. | On conflict, Table, and Row or Rows | Affected, Rows | Writes |
| **Update rows** | Changes one row, or all that match. | Set, Table, and Key or Filters | Affected, Rows | Writes |
| **Delete rows** | Deletes one row, or all that match. | Table, and Key or Filters | Affected | **Deletes** |
| **Call a database function** | Runs a function kept in the database. | Function | Data | Writes |

**PostgreSQL**

| Step | What it does | You must fill in | It gives back | Kind |
| --- | --- | --- | --- | --- |
| **Run a read-only query** | Reads rows from your database with a query you write. | Sql | Row count, Rows, Truncated | Reads |
| **Run a statement that changes data** | Runs a statement that adds, changes or deletes rows. | Sql | Rows affected | **Deletes** |

**MySQL**

| Step | What it does | You must fill in | It gives back | Kind |
| --- | --- | --- | --- | --- |
| **Run a read-only query** | Reads rows from your database with a query you write. | Sql | Row count, Rows, Truncated | Reads |
| **Run a statement that changes data** | Runs a statement that adds, changes or deletes rows. | Sql | Last insert id, Rows affected | **Deletes** |

**Amazon S3**

| Step | What it does | You must fill in | It gives back | Kind |
| --- | --- | --- | --- | --- |
| **Put an object** | Saves a file, 10 MB at most. | Body, Key | Bucket, Etag, Key, Size and more | Writes |
| **Get an object** | Opens a file. | Key | Body, Bucket, Cache control, Content disposition and more | Reads |
| **Get an object's details** | Says if a file is there, and its size. | Key | Bucket, Cache control, Content disposition, Content type and more | Reads |
| **List objects** | Lists files. | Nothing | Common prefixes, Is truncated, Key count, Next continuation token and more | Reads |
| **Delete an object** | Deletes a file. | Key | Bucket, Delete marker, Deleted, Key and more | **Deletes** |
| **Copy an object** | Copies a file. | Key, Source key | Bucket, Etag, Key, Last modified and more | Writes |
| **Make a presigned link** | Makes a link that opens one file for a while, for anyone who has it. | Key | Expires at, Headers, Method, Url | Reads |

**SFTP**

| Step | What it does | You must fill in | It gives back | Kind |
| --- | --- | --- | --- | --- |
| **Upload a file** | Puts a file on the server, 10 MB at most. | Content, Path | Atomic, Path, Sha256, Size and more | Writes |
| **Download a file** | Opens a file. | Path | Content, Encoding, Mode, Modified and more | Reads |
| **List a directory** | Lists the files in a folder. | Nothing | Count, Entries, Truncated | Reads |
| **Get file details** | Says if a file is there, and its size. | Nothing | Exists, Mode, Modified, Path and more | Reads |
| **Rename or move a file** | Renames or moves a file. | From, To | Already done, Atomic, From, To | Writes |
| **Delete a file or empty directory** | Deletes a file, or an empty folder. | Path | Deleted, Path | **Deletes** |
| **Create a directory** | Makes a folder. | Path | Created, Path | Writes |

### Checking who somebody is

These companies charge for most checks. Get the person's agreement before you check their BVN, NIN or photo.

**Dojah**

| Step | What it does | You must fill in | It gives back | Kind |
| --- | --- | --- | --- | --- |
| **Look up BVN** | Gives the names, birth date and phone on a BVN. | Bvn | Bvn, Date of birth, First name, Gender and more | Reads |
| **Look up NIN** | Gives the names and birth date on a NIN. | Nin | Date of birth, First name, Last name, Nin | Reads |
| **Check wallet balance** | Says how much you have left with Dojah. | Nothing | Wallet balance | Reads |

**Prembly**

| Step | What it does | You must fill in | It gives back | Kind |
| --- | --- | --- | --- | --- |
| **Look up a BVN (advanced)** | Gives the full record of a BVN. | Bvn | Address, Blocked, Bvn, Date of birth and more | Reads |
| **Validate a BVN (basic)** | Gives the names, birth date and phone of a BVN. | Bvn | Address, Blocked, Bvn, Date of birth and more | Reads |
| **Verify a BVN against a face** | Says if a photo is the person on a BVN. | Bvn, Image | Address, Blocked, Bvn, Date of birth and more | Reads |
| **Find a BVN by phone number** | Finds the BVN of a phone number. | Phone number | Address, Blocked, Bvn, Date of birth and more | Reads |
| **Look up a NIN (advanced)** | Gives the full record of a NIN. | Nin | Address, Blocked, Bvn, Date of birth and more | Reads |
| **Look up a NIN (basic)** | Gives a shorter record of a NIN. | Nin | Address, Blocked, Bvn, Date of birth and more | Reads |
| **Verify a NIN against a face** | Says if a photo is the person on a NIN. | Image, Nin | Address, Blocked, Bvn, Date of birth and more | Reads |
| **Look up a phone number (advanced)** | Gives the NIN record of a phone number. | Phone number | Address, Blocked, Bvn, Date of birth and more | Reads |
| **Look up a phone number (basic)** | Gives a shorter record of a phone number. | Phone number | Address, Blocked, Bvn, Date of birth and more | Reads |
| **Verify a driver's licence** | Checks a driver's licence against the names you give. | First name, Last name, License number | Address, Blocked, Bvn, Date of birth and more | Reads |
| **Verify a Nigerian passport** | Checks a Nigerian passport. | Date of birth, Passport number | Address, Blocked, Bvn, Date of birth and more | Reads |
| **Verify a voter's card** | Checks a voter's card. | Date of birth, Last name, State, Vin | Address, Blocked, Bvn, Date of birth and more | Reads |
| **Look up a company (CAC)** | Finds a company by its CAC number. | Rc number | Address, Company name, Company status, Company type and more | Reads |
| **Resolve a bank account name** | Gives the name on a bank account. | Account number, Bank code | Account name, Account number, Found, Message | Reads |
| **Compare two faces** | Says if two photos show the same person. | Image one, Image two | Confidence, Match, Message | Reads |
| **Check a face for liveness** | Says if a photo is of a live person, not a picture of a picture. | Image | Confidence, Live, Message, Reference | Reads |
| **Get wallet balance** | Says how much you have left with Prembly. | Nothing | Wallet | Reads |

**Youverify**

| Step | What it does | You must fill in | It gives back | Kind |
| --- | --- | --- | --- | --- |
| **Verify a BVN** | Gives the record of a BVN, and says if the names match. | Bvn, Subject consent | Address, All validation passed, Data validation, Date of birth and more | Reads |
| **Verify a NIN** | Gives the record of a NIN, and says if the names match. | Nin, Subject consent | Address, All validation passed, Data validation, Date of birth and more | Reads |
| **Verify a driver's licence** | Checks a driver's licence. | License number, Subject consent | Address, All validation passed, Data validation, Date of birth and more | Reads |
| **Verify a phone number's owner** | Says whose name a phone number is in. | Phone, Subject consent | Address, All validation passed, Data validation, Date of birth and more | Reads |
| **Find the NIN record for a phone number** | Finds the NIN record of a phone number. | Phone, Subject consent | Address, All validation passed, Data validation, Date of birth and more | Reads |
| **Resolve a bank account name** | Gives the name on a bank account. | Account number, Bank code, Subject consent | Account name, Account number, Bank name, Found and more | Reads |
| **Compare two faces** | Says if two photos show the same person. | Image1, Image2, Subject consent | Confidence, Id, Match, Reason and more | Reads |
| **Verify a Nigerian business (CAC)** | Finds a company by its CAC number. | Registration number, Subject consent | Company status, Found, Id, Name and more | Reads |
| **Get a business verification** | Gives the full record of a company checked before. | Verification id | Company status, Found, Id, Name and more | Reads |
| **Search businesses by name** | Finds companies by name. | Query | Businesses | Reads |
| **Screen a name for PEP, sanctions and adverse media** | Looks for a name on watch lists. | Query, Subject consent | Category count, Id, Record, Status and more | Reads |
| **Get an AML screening** | Reads one of those checks again. | Verification id | Category count, Id, Record, Status and more | Reads |
| **Create an address-verification candidate** | Adds the person whose address will be visited. | First name, Image, Last name, Mobile | Candidate id | Writes |
| **Request a physical address verification** | Sends somebody to visit an address. Youverify charges for it. | Building number, Candidate id, City, Landmark, State, Street, Subject consent | Completed at, Download url, Flagged, Id and more | Writes |
| **Get an address verification** | Says what the visit found. | Id | Completed at, Download url, Flagged, Id and more | Reads |

## Who can use it

- **Add and change steps:** an owner, an admin and a builder.
- **Connect the service:** an owner and an admin. A builder can choose a connection that is there, but cannot add one.
- **Publish:** an owner and an admin.
- **Everybody else:** an operator, an approver, an auditor and a viewer can open a workflow and read its steps, but not change them. A shift manager and a cashier cannot open it.

WhatsApp, Telegram, Slack, text messages and email may not be on yet for every business. A step for one that is not on fails, or its connection cannot be made.

## How to

### Add a step for a service

**On the web**

1. Open the workflow and press **Add a step**.
2. Type the service or what you want, such as "paystack" or "low items". Press the step.
3. A window opens. Check **Connector** and **Action**.
4. Under **Connection**, choose your account. Taskiem's own services, such as **Stock** or **Invoices**, have nothing to connect.
5. Under **Input**, fill every box with a star. Type the value, or press **Use a value from an earlier step**, or **Add a field** to put one among your words.
6. For money, a box with **₦** takes naira. Type 5,000 and read "₦5,000" under it. If the value comes from an earlier step, the box says that it reads kobo, and shows what the last test comes to in naira.
7. Press **Test this step**. It uses sample data: no message is sent and no money moves. If something is missing, the window says what.
8. Press **Done**, then **Save draft**.

**On the phone**

You cannot do this on the phone. Open the workflow on the web.

**In chat**

You cannot add a step there.

**What happens next:** the step is in the draft. It runs for real only after somebody publishes the workflow. If the step pays, put **Ask for approval** before it, so that a person says yes each time.

**To undo it:** press **Undo** at the top, or open the step and press **Delete this step**.

### Connect the service from the step

**On the web**

1. Open the step. Under **Connection**, press **Connect**, or choose **Connect another…**.
2. Fill in what the window asks for, or sign in to the service. "Connect each service" (`building/connect-each-service`) says what each one asks for.
3. Press **Check and save**.

Paste a key only in this window. Never put a password, a key or a PIN in a step's boxes, a message or a chat.

**On the phone**

You cannot do it from a step there. You can connect most services from the chat.

**In chat**

Type `connect` and the service's name, such as `connect paystack`, and open the link.

**What happens next:** the step uses that account from its next run. If you have one connection to the service, the step finds it by itself.

**To undo it:** choose another connection in the step. To remove the account, disconnect it on the **Connections** page.

## Every setting

These four are in the window of every step on this page. The boxes under **Input** are different for each step and are in the tables.

### Connector

- **What it does:** says which service the step uses.
- **Choices:** every service on this page.
- **Starts as:** the service of the step you pressed.
- **When you change it:** the action and everything under **Input** are cleared.
- **Who can change it:** an owner, an admin and a builder.
- **Where:** web, the step's window.

### Action

- **What it does:** says what the step does there.
- **Choices:** the steps in that service's table.
- **Starts as:** the step you pressed.
- **When you change it:** everything under **Input** is cleared.
- **Who can change it:** an owner, an admin and a builder.
- **Where:** web, the step's window.

### Connection

- **What it does:** says which of your accounts with the service to use.
- **Choices:** the ones you connected, and **Connect another…** if you may.
- **Starts as:** the only one, if you have one. With two or more, you must choose.
- **When you change it:** it counts after you publish. Runs already going end on the account they started with.
- **Who can change it:** an owner, an admin and a builder.
- **Where:** web, the step's window.

### Idempotency seed

- **What it does:** stops the step from doing the same thing twice when the workflow is started twice for one thing, such as one salary. You do not need it for most work.
- **Choices:** an expression, such as `=trigger.body.payroll_id`.
- **Starts as:** empty. Then Taskiem makes sure of it inside each run by itself.
- **When you change it:** it counts after you publish.
- **Who can change it:** an owner, an admin and a builder.
- **Where:** web, the step's window, with the technical parts on (**Advanced** in **Settings**). Steps that only read do not have it.

## Messages it sends

Every step marked **Messages** in the tables sends to somebody: your staff, your customer or a supplier. It sends each time the workflow runs, with no question first. Texts by **Tell me**, **Invoices**, **Storefront** and **Schools** count in your plan's texts for the month. Texts by Termii, Africa's Talking or Brevo are paid from your account with them.

**Test this step** and **Test workflow** send nothing.

## If something goes wrong

| What you see | Why | What to do |
| --- | --- | --- |
| "this workflow is not ready to publish yet" with "Connect Paystack." | The step has no account to use. | Connect the service, then publish again. |
| **Choose a connection…** | You have more than one account with that service. | Choose one. |
| The wrong amount went out | It came from an earlier step that counts in naira, and the box reads kobo from a step. | Stop the workflow by typing `stop` and its name. Fix the amount, and publish again. |
| "It cannot be tested yet. Put this right first:" | Something in the step is missing. | Read the lines under it. |
| A WhatsApp message did not go | The person last wrote to you more than 24 hours ago. | Use **Send a template message**. |
| An Instagram or Messenger answer did not go | The same 24 hours. | Wait until they write again. |
| The run says **Needs Checking** | The service did not say if it paid or sent. Taskiem will not do it twice. | Look in the service, then press **Say what happened** on the run's page. See "One run" (`building/one-run`). |
| A part says "Set up by hand. Turn on Advanced in Settings to change it." | Somebody technical wrote it. | Ask them, or turn on the technical parts. |

## What it does not do

- A step that pays does not ask you first. Add **Ask for approval** before it.
- Taskiem does not open an account with any of these companies for you.
- A step for books only writes in the books. It does not move money.
- It does not hide what a service charges. Each company bills you by its own prices.

## Questions people ask

**My service is not here. What can I do?**
Ask somebody technical to use **Call a web address**, or to make a connector. See "Make your own connector" (`building/make-your-own-connector`).

**What is the difference between Paystack's Send transfer and Pay a bank account?**
**Pay a bank account** works with any payment company you connected, and you can change company later. **Send transfer** is only for Paystack.

**Which step should I use to tell my staff something?**
**Tell the owner or the team**. It needs no connection.

**Which one do I use for customers?**
**Message a person** sends on WhatsApp or Telegram if the customer asked for updates there, and by text or email if not.

**Can a step change my rows in my own Taskiem tables?**
Yes. Use **Xenibase** with the connection **data_tables**.

**Does Payrolla get paid from here?**
No. Taskiem reads your payroll and sends the link. Approving and paying stay in Payrolla.

## Related

- Payment and books steps (`building/payment-and-books-steps`): one set of steps that works with any payment company or books.
- Connect each service (`building/connect-each-service`): what to bring from each company.
- Steps (`building/steps`): approvals, choices, waits and the other kinds of step.
- The step window (`building/step-window`): every part of the window.
- Connections (`building/connections`): adding, checking and removing accounts.
