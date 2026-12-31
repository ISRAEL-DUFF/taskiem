---
id: building/connector-catalogue
title: Connector catalogue
area: building
also_called: [list of services, what can Taskiem connect to, integrations list, app store, does it work with, connector, install a connector, uninstall, upgrade a connector, verified publisher, Published by other organisations, Built in nothing to connect]
for: [owner, staff]
who_can_see: [owner, admin, builder, operator, approver, auditor, viewer]
who_can_change: [owner, admin]
needs: []
on: [web]
sources: [web/src/pages/Catalogue.tsx, web/src/lib/catalogue.ts, web/src/lib/navGroups.ts, web/src/App.tsx, web/src/lib/connections.ts, api/catalogue.go, api/server.go, engine/catalogue/revoke.go, engine/catalogue/diff.go, engine/access/access.go, schemas/capabilities-v1.json]
verified: 593a35549
---

# Connector catalogue

## What it is

The connector catalogue is the list of every service Taskiem can work with. Each card says what Taskiem can do with that service. An owner or an admin can connect a service from its card.

For example, Ada wants a text message sent to each customer who pays. She opens the catalogue, types "sms", and finds Termii, Africa's Talking and Brevo.

Below that list is a second one, **Published by other organisations**. It holds connectors made by other companies and checked by Taskiem. Most businesses never need it.

## When to use it

- You want to know if Taskiem works with a service you already use.
- You are choosing between two payment companies and want to see what each can do in Taskiem.
- Your developer told you to install a connector from another company.

## Words you will see

- **Connector**: the part of Taskiem that knows how to talk to one service.
- **Connect**: give Taskiem your account at that service.
- **Built in: nothing to connect.**: a part of Taskiem itself. It works without an account anywhere.
- **Can pay bank accounts, …**: the money jobs Taskiem can do with that service.
- **Workflow**: a job Taskiem does by itself, step by step.
- **Install**: allow your business to use a connector another company made.
- **Hosts**: the web addresses that connector will send your data to.
- **Verified publisher**: Taskiem checked who the company is.
- **Version**: connectors are numbered, such as 1.0.0. You keep the version you installed until you upgrade.
- **Revoked**: its maker took that version back. Steps that use it fail.

## Where to find it

- **Web:** in the menu, open **Build**, then **Connector catalogue**.
- **Phone:** it is not in the app. Open Taskiem in a browser.
- **Chat:** the chat does not show the list. If you know the name, type `connect` and the service, for example `connect termii`.

## Who can use it

- **See it:** an owner, an admin, a builder, an operator, an approver, an auditor and a viewer.
- **Connect a service:** an owner and an admin. The others see the cards with no **Connect** button.
- **Install, upgrade or uninstall:** an owner and an admin.

A person who is only a cashier or a shift manager does not have it in the menu.

## How to

### Find a service

**On the web**

1. In the menu, open **Build**, then **Connector catalogue**.
2. Under **Find a service**, type a name, such as `paystack`, or a job, such as `sms` or `payroll`.
3. Read the card. For a money service, the line that starts with "Can" lists what it can do.

**What happens next:** only the cards that match stay. If none does, you read "Nothing matches" and your words.

**To undo it:** clear the box to see them all.

### Connect a service from its card

**On the web**

1. On the **Connector catalogue**, find the card.
2. Press **Connect**. The page **Connections** opens with the window for that service.
3. Fill in the window. See Connections (`building/connections`).

**What happens next:** the service is on **Connections**, and workflows can use it.

**To undo it:** on **Connections**, press **Disconnect**.

### Install a connector from another organisation

The connector gets the data your workflows send it, and the keys you give it. Install one only if you trust the company named on it.

**On the web**

1. On the **Connector catalogue**, go down to **Published by other organisations**.
2. Under **Available**, read the card: who made it, the addresses it reaches and what it does.
3. Press **Install** and its name.
4. Read the window. It lists where your data goes, and what it can change there.
5. Tick **I agree to these hosts and changes for this organisation**, then press **Install**.

**What happens next:** you read "Connector installed". It shows under **Installed**, and it is in the list of services on **Connections**. Connect your account there before a workflow uses it.

**To undo it:** press **Uninstall**.

### Upgrade an installed connector

Nothing changes until you upgrade. **Upgrade to** and the new number shows on the line when there is a newer version.

**On the web**

1. Under **Installed**, press **Upgrade to** and the number.
2. Read "What changes from" and the list: new addresses, new things it can change, and things removed.
3. If it reaches new addresses or can change new things, tick **I agree to these hosts and changes for this organisation**.
4. Press **Upgrade**.

**What happens next:** you read "Connector upgraded". Your workflows use the new version. If something was removed, open the workflows that use it and check them.

**To undo it:** there is no button to go back to the older version.

### Uninstall a connector

Workflows that use it stop working at that step. Change those workflows first.

**On the web**

1. Under **Installed**, press **Uninstall**.
2. Read the window. It names the live workflows that will fail, or says "No live workflow uses it."
3. Press **Cancel** to stop, or **Uninstall**. If workflows are named, the button is **Uninstall anyway**.

**What happens next:** you read "Connector removed". Your connections to it and their keys stay. A workflow with a step on it cannot be published until it is installed again.

**To undo it:** install it again.

## Every setting

There is nothing to set here. These are the services on the cards, by group.

**Payments and banking**

| Service | What Taskiem can do with it |
| --- | --- |
| **Anchor** | Pay bank accounts and wallets, check the balance and account names |
| **Breet** | Crypto addresses, withdrawals to a bank, news of trades |
| **Flutterwave** | Pay bank accounts, take payments by bank transfer, give customers account numbers, check the balance and account names |
| **Interswitch** | Pay bank accounts, check account names, check a web payment |
| **iswallet** | Pay bank accounts and wallets, take payments by bank transfer, give customers account numbers, pay bills, check the balance and account names |
| **Lenco** | Pay bank accounts, account numbers, check the balance and account names |
| **M-Pesa (Daraja)** | Ask for and send M-Pesa payments, reverse one, check the balance |
| **Moniepoint (Monnify)** | Pay bank accounts, take payments by link, give customers account numbers, check the balance and account names |
| **Moniepoint POS terminals** | See each sale on your terminals, send a payment request to a terminal |
| **Mono** | Read a bank account its owner linked, take direct debits |
| **MTN MoMo** | Ask for and send mobile money, check the balance |
| **OPay** | Take payments by OPay and by bank transfer, refund |
| **OPay Business (terminals)** | See each payment on your account and terminals, check the balance, send a payment request to a terminal |
| **Paystack** | Pay bank accounts, take payments by link and by bank transfer, give customers account numbers, refund, check the balance and account names |
| **Remita** | Make a Remita invoice (RRR) and see if it is paid, pay bank accounts |

**Apps**

| Service | What Taskiem can do with it |
| --- | --- |
| **Payrolla** | Payroll: start work when a payroll is ready, approved or paid, read staff and pay status |
| **QuickBooks** | Write customers, invoices, payments, takings, expenses and supplier bills in your books |
| **Zoho Books** | The same jobs in Zoho Books |

**Messages, records and other tools**

| Service | What Taskiem can do with it |
| --- | --- |
| **Africa's Talking** | Text messages, airtime |
| **Amazon S3** | Keep and fetch files |
| **Brevo** | Email and text messages, contact lists, campaigns |
| **Dojah**, **Prembly**, **Youverify** | Check a person's identity, such as a BVN or NIN |
| **Facebook Messenger** | Answer people who write to your Facebook Page |
| **Gmail** | Send, draft, search and label email |
| **Google Sheets** | Read and write rows in a sheet, make a sheet |
| **Instagram** | Answer people who message your Instagram account |
| **Mailchimp** | Keep your list, send campaigns |
| **MySQL**, **PostgreSQL** | Read and write a database |
| **Resend** | Send email from your own domain |
| **SFTP** | Send and fetch files on a file server |
| **Slack** | Send messages and files, start work from Slack |
| **Telegram** | Send messages from your own bot |
| **Termii** | Text messages |
| **WhatsApp** | Send and receive on your business's own WhatsApp number |
| **Xenibase** | Read and write tables in your own Xenibase project |
| **Zoho CRM** | Add and update leads, contacts and deals |
| **Zoho Mail** | Send, read and file email |

**Built in, nothing to connect:** **Bills**, **Email received**, **Forms**, **Invoices**, **Linked businesses**, **Order desk**, **Payments**, **Riders**, **Schools**, **Stock**, **Storefront** and **Tell me** (messages to your own people).

## Messages it sends

| Who gets it | When | What it says |
| --- | --- | --- |
| The people your business set to get alerts (`building/alerts`) | The maker, or Taskiem, takes back a version you installed | "Connector … was revoked", and the reason |

Connecting, installing and removing tell nobody else. An install, an upgrade and an uninstall are written in the **Audit log**.

## If something goes wrong

| What you see | Why | What to do |
| --- | --- | --- |
| "Nothing matches" and your words | No service has that word. | Try a shorter word, or the job, such as `email`. |
| "Nothing is published yet." | No other company has a connector there today. | Nothing. Taskiem's own services are above. |
| **Install** is grey | The box "I agree" is not ticked. | Read the list, then tick it. |
| "is already installed; upgrade it instead" | Somebody installed it before you. | Use **Upgrade to** under **Installed**. |
| "consent to the version's hosts" … "and writes is required" | It changed while the window was open. | Close the window, reload the page and read it again. |
| "is revoked" after the name and number | Its maker took it back. | Choose another version. |
| "Revoked:" and a reason, then "Steps using it fail until you upgrade or uninstall." | The version you use was taken back. | Upgrade, or uninstall it and change the workflow. |

**There is no Connect button on the cards.** You are not an owner or an admin. Ask one of them.

**I can't see Connector catalogue in the menu.** Your role does not include it.

## What it does not do

- It is not on the phone app.
- It does not list the connectors your own team uploaded. Those are on **Connections**, under **Your connectors**.
- It does not sell you an account at any service. You open that yourself.
- You cannot ask for a new service here.

## Questions people ask

**Does Taskiem work with my bank?**
Look for the bank by name. If it is not there, a payment company such as Paystack or Moniepoint may do the job. You can also bring in the bank's statement as a file.

**Must I connect all of them?**
No. Connect only what a workflow or a payment needs.

**Does a service cost extra?**
The catalogue shows no prices. The service itself may charge you. Ask them.

**What is the difference between WhatsApp here and linking my WhatsApp?**
This one is your business's own number, for your customers. Linking is for you to write to Taskiem.

**My service is not in the list. What can I do?**
A developer can make a connector for it.

## Related

- Connections (`building/connections`): connecting, checking and removing.
- Connect each service (`building/connect-each-service`): what each one asks for.
- Make your own connector (`building/make-your-own-connector`): when a service is not here.
- Steps for each service (`building/service-steps`): using a service inside a workflow.
- Templates (`building/templates`): ready-made workflows for these services.
- Add a bank statement (`money/add-a-bank-statement`): bringing in payments without a connection.
- Your business's own WhatsApp number (`settings/whatsapp-number`): the number customers write to.
