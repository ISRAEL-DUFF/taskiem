---
id: building/connect-each-service
title: Connect each service
area: building
also_called: [which key do I paste, where is my API key, connect Paystack, connect Flutterwave, connect Moniepoint, connect Monnify, connect OPay, connect Google Sheets, connect Gmail, connect Slack, connect WhatsApp, connect Termii, connect QuickBooks, connect Zoho, secret key, bot token, webhook secret, sandbox, live key, sender ID]
for: [owner, staff]
who_can_see: [owner, admin]
who_can_change: [owner, admin]
needs: []
on: [web, phone, chat]
sources: [web/src/pages/Connections.tsx, web/src/lib/connections.ts, web/src/pages/Connect.tsx, mobile/lib/chat/connect.dart, api/connect_links.go, api/admin.go, api/oauthconnections.go, engine/access/access.go, engine/lang/messages/en.json, connectors/africastalking/manifest.yaml, connectors/anchor/manifest.yaml, connectors/breet/manifest.yaml, connectors/brevo/manifest.yaml, connectors/dojah/manifest.yaml, connectors/flutterwave/manifest.yaml, connectors/gmail/manifest.yaml, connectors/googlesheets/manifest.yaml, connectors/interswitch/manifest.yaml, connectors/iswallet/manifest.yaml, connectors/lenco/manifest.yaml, connectors/mailchimp/manifest.yaml, connectors/meta/instagram.yaml, connectors/meta/messenger.yaml, connectors/moniepoint/manifest.yaml, connectors/moniepointpos/manifest.yaml, connectors/mono/manifest.yaml, connectors/mpesa/manifest.yaml, connectors/mtnmomo/manifest.yaml, connectors/mysql/manifest.yaml, connectors/opay/manifest.yaml, connectors/opaybusiness/manifest.yaml, connectors/payrolla/manifest.yaml, connectors/paystack/manifest.yaml, connectors/postgres/manifest.yaml, connectors/prembly/manifest.yaml, connectors/quickbooks/manifest.yaml, connectors/remita/manifest.yaml, connectors/resend/manifest.yaml, connectors/s3/manifest.yaml, connectors/sftp/manifest.yaml, connectors/slack/manifest.yaml, connectors/telegram/manifest.yaml, connectors/termii/manifest.yaml, connectors/whatsapp/manifest.yaml, connectors/xenibase/manifest.yaml, connectors/youverify/manifest.yaml, connectors/zohobooks/manifest.yaml, connectors/zohocrm/manifest.yaml, connectors/zohomail/manifest.yaml]
verified: 98fa5d1ab
---

# Connect each service

## What it is

This page lists every service you can connect, and what Taskiem asks for each one. Use it to get your keys ready before you start.

For example, to connect Paystack you need one thing: the **Secret key** from your Paystack dashboard. To connect Termii you need its **API key**, and the sender name your texts come from.

You do not need them all. Find yours in the tables and skip the rest. Some services, such as M-Pesa or a database, are for a developer. If you do not know what they are, you do not need them.

## When to use it

- You are about to connect a service and want to know what to bring.
- The window asks for something and you do not know where it is.
- You pasted a key and Taskiem said it is the wrong one.
- Somebody else holds the account, and you must ask them for the right thing.

## Words you will see

- **API key**, **Secret key**, **API token**: the long code that lets Taskiem use your account. Treat it like a password.
- **Public key**: the other code beside the secret one. It is usually not the one Taskiem wants.
- **Live** and **sandbox**: live is your real account. A sandbox is the service's practice area.
- **Webhook**: news the service sends to Taskiem at once, such as "a customer paid".
- **Webhook secret**, **secret hash**, **signing secret**: a code that proves the news is really from that service.
- **Callback token**: a long random value you make up yourself. For Africa's Talking and Remita, each address you paste in the service ends in it. The workflow's page shows `{callback_token}` where it goes. For M-Pesa, Taskiem adds it to each address it gives M-Pesa.
- **Sender ID**: the name or number people see on your text message.
- **Optional**: you can leave it empty.
- **Workflow**: a job Taskiem does by itself, step by step.

## Where to find it

- **Web:** in the menu, open **Build**, then **Connections**. Press **New connection** and choose the **Service**.
- **Phone:** tap the **Chats** tab, then **Taskiem**. Type `connect` and the service's name, and tap the link.
- **Chat:** type `connect` and the service's name to Taskiem.

## Who can use it

An owner and an admin. So can somebody with a role of your own making that may manage connections. Only the owner can connect **Payrolla**.

**Everybody else** does not have **Connections** in the menu. In chat they read "Only someone who manages connections in Ada's Kitchen can connect services. Ask the owner."

Signing in to a service with one click may not be on yet for every service. The window then says so and asks for keys.

## How to

### Get the keys ready

**On the web**

1. Find the service in the tables under "Every setting" on this page.
2. Open the service's own website in another tab and sign in as the owner of the account.
3. Copy each value just before you paste it. Do not keep keys in a note, a chat or an email.

**On the phone**

1. Open the service's own website or app and sign in.
2. Copy one value, go back to Taskiem and paste it. Do the same for the next.

**In chat**

Do not send any key in the chat. Paste keys only in the form the link opens.

**What happens next:** nothing is sent until you press the button to save.

**To undo it:** if you showed a key to somebody by mistake, make a new one at the service.

### Connect a service from the list

**On the web**

1. In the menu, open **Build**, then **Connections**.
2. Press **New connection** and choose the **Service**.
3. If you see **Which kind?**, choose the real account or practice.
4. Fill in the boxes. The ones you may leave empty are under **More options**.
5. Press **Check and save**, or **Save** for a service Taskiem cannot ask.

**On the phone**

1. Tap the **Chats** tab, then **Taskiem**.
2. Type `connect` and the service's name, such as `connect termii`.
3. Tap the link. Fill in the boxes. The rest are under **More options**.
4. Tap **Connect** and the service's name.

**In chat**

1. Type `connect` and the name of the service. Big or small letters and spaces do not matter.
2. If more than one service has that name, Taskiem asks "Which one?". Send one of the lines it lists, such as `connect opay business`.
3. Tap the link, fill in the form and press the button at its foot.

Monnify is Moniepoint's service for online payments, so `connect monnify` finds it. `connect moniepoint` asks if you mean that or the POS terminals.

**What happens next:** Taskiem asks the service if the keys work, then saves them. **OPay**, **Youverify** and **Google Sheets** keys cannot be asked about, so copy those with care. Their line on **Connections** shows **Not checked**.

**To undo it:** on the web, open **Connections** and press **Disconnect**.

### Let the service tell Taskiem its news

Some workflows start when something happens at a service: a customer pays, a text is delivered. For most, the service needs an address from Taskiem and a code to prove itself.

**On the web**

1. Connect the service first.
2. Get the address. For money services it is on **Connections**, under **Webhook for the money log**. For a workflow that starts from the service, it shows on the workflow's page once the workflow is published.
3. Paste the address in the service, at the place in the table below.
4. If the service gives you a secret for it, go back to **Connections**. Press the button that names it, such as **Set webhook secret**, paste it and press **Save**.

For any other box you left out, such as a **Callback token** or WhatsApp's **App secret** and **Verify token**, press **Change the key** and fill in only that box.

**On the phone**

The app shows an address only for a service that needs it at once. For the rest, open Taskiem in a browser.

**In chat**

The chat does not show these addresses. Use the web.

**What happens next:** Taskiem takes only news that carries the right proof.

**To undo it:** take the address out at the service.

| Service | Where its own page takes the address | What proves the news |
| --- | --- | --- |
| **Anchor** | A webhook in Anchor, with a token you also give Taskiem | **Webhook token** |
| **Flutterwave** | Flutterwave dashboard, Settings, Webhooks | **Webhook secret hash** |
| **Moniepoint (Monnify)** | Monnify dashboard, Developer, Webhook URLs: the Transaction Completion, Disbursement and Settlement ones | The secret key you gave |
| **Moniepoint POS terminals** | Moniepoint Business, Settings, POS Apps Developer, Webhooks, New Subscription | **Webhook secret** (Get API Secret) |
| **OPay Business (terminals)** | OPay Business dashboard, Integration, Developer Tools, POS & Others, Add Webhook URL. A Super Admin adds it | **OPay's public key** |
| **Paystack** | Paystack dashboard, Settings, API Keys & Webhooks, Live Webhook URL. Taskiem also checks every 5 minutes | The secret key you gave |
| **Prembly** | Prembly dashboard, Settings, Webhook URL. Taskiem shows the address once, when you connect | It is inside the address |

**Nothing to paste:** Taskiem sets this up by itself for **iswallet**, **Payrolla**, **Brevo**, **Mailchimp**, **Resend**, **Xenibase** and **Zoho CRM**. It asks **Zoho Books** every 15 minutes and **Zoho Mail** every 5 minutes.

## Every setting

The boxes for each service are in the tables below. "Find it" is what Taskiem's own window says. Where it says nothing, ask the service's support for the value by its name.

### Environment (live or sandbox)

- **What it does:** tells Taskiem if the keys are for your real account or the service's practice area.
- **Choices:** you type `live` or `sandbox`. M-Pesa, MTN MoMo and Breet use `production`. Remita's practice word is `demo`. For Dojah the box is **Use the sandbox**, and you type `true` or `false`.
- **Starts as:** empty, which means the real one.
- **When you change it:** it must match the keys. It is fixed once you save.
- **Who can change it:** an owner or an admin.
- **Where:** web, phone and the form from the chat: **More options**. Only for Africa's Talking, Anchor, Breet, Dojah, Interswitch, Lenco, Moniepoint (both), M-Pesa, MTN MoMo, OPay, Remita and Youverify.

**Services you sign in to**

Press **Connect** and the name, then agree on the service's own page. If signing in is not on yet, some can also take keys.

| Service | If signing in is not on yet |
| --- | --- |
| **Facebook Messenger** | It cannot be connected. The window says so. |
| **Gmail** | **Service account key** and **Mailbox**, made by whoever runs your Google Workspace. The rest, under More options, you can leave empty. |
| **Google Sheets** | **Service account key**. Share each sheet with the address the key calls client_email. The rest, under More options, you can leave empty. |
| **Instagram** | It cannot be connected. |
| **Mailchimp** | **API key**. Find it: Mailchimp, Profile, Extras, API keys, Create A Key. |
| **Payrolla** | **API key**. Find it: Payrolla, Settings, Connected apps, Connect an app. Also optional: **Signing secret of a webhook you made yourself in Payrolla**. |
| **QuickBooks** | It cannot be connected. |
| **Slack** | **Bot token**. Find it: api.slack.com, Your Apps, your app, OAuth & Permissions, Bot User OAuth Token. Optional: **Signing secret**, to hear from Slack. |
| **Xenibase** | **API token** for the one project, with read and write, and **Project ID**. To write: **Project secret key** and **Data API URL**. |
| **Zoho Books**, **Zoho CRM**, **Zoho Mail** | They cannot be connected. When you sign in, Taskiem fills in the rest, such as **Zoho data centre**. If your Zoho login has several organisations, Taskiem uses the one Zoho marks as default. |

**Payments and banking**

| Service | You must fill in | Optional, under More options |
| --- | --- | --- |
| **Anchor** | **API key**. Find it: Anchor dashboard, Developers, API keys | **Account to pay from**, **Webhook token** |
| **Breet** | **App ID**, **App secret**. Find them: Breet dashboard, Settings, For Developer | **Withdrawal PIN**, **Webhook secret**, **Unit of bank withdrawal amounts** (`local` or `usd`: withdrawals to a bank are refused until you set it) |
| **Flutterwave** | **Secret key**. Find it: Flutterwave dashboard, Settings, API Keys. It starts with FLWSECK | **Webhook secret hash**. Find it: Settings, Webhooks |
| **Interswitch** | **Client ID**, **Secret key**. Find them: Quickteller Business, Developer tools | To pay out: **Payout wallet ID** and **Payout wallet PIN**. To check a web payment: **Merchant code**. **Webhook secret key** |
| **iswallet** | **API key (client scope)** | **Wallets this connection may use**, **Shared client**, **Webhook signing secret** (only if you made the webhook yourself) |
| **Lenco** | **API token** | **Account to pay from** |
| **Moniepoint (Monnify)** | **API key** (starts MK_), **Secret key**. Find them: Monnify dashboard, Settings, API Keys and Webhooks | **Contract code**, for customers' account numbers and payments. **Wallet account number to pay from** |
| **Moniepoint POS terminals** | **API client ID** and **API client secret**. Find them: Moniepoint Business, Settings, POS Terminal Configuration (turn on ERP Integration), then POS Apps Developer, API Clients, create a client. The secret is shown once | **Webhook secret**, needed to see your terminals' sales. You get it after you connect |
| **Mono** | **Secret key**. Find it: Mono dashboard, Apps, your app, Keys | **Webhook secret** |
| **M-Pesa (Daraja)** | **Consumer key**, **Consumer secret**. Find them: Daraja portal, your app | **Business short code**, **Lipa na M-Pesa Online passkey**, **B2C short code**, **API operator (initiator) username**, **Security credential** or **Initiator password** with **Safaricom's public key certificate**, **Taskiem trigger base URL**, **Callback token** |
| **MTN MoMo** | **API user**, **API key** | A subscription key for each product you have (**Collection**, **Disbursement**, **Remittance**), and its own API user and key if it has one. **X-Target-Environment**, **Default currency**, **Taskiem trigger base URL**, **Taskiem environment of the callbacks**, **This connection's name**, **Callback token** |
| **OPay** | **Merchant ID**, **Public key** (starts OPAYPUB), **Secret key** (starts OPAYPRV). Find the keys: OPay merchant dashboard, API Keys & Webhooks | **Address OPay tells about refunds** |
| **OPay Business (terminals)** | **Business ID**, **Client auth key**, **OPay's public key** (all of it, from BEGIN to END), and **Your business's private key**: press **Make a key pair for me**. Find them: OPay Business dashboard, Integration, Developer Tools | **Branch ID**, only for a branch under a head business. **Sub-scene for payment requests**: ask your OPay representative |
| **Paystack** | **Secret key**. Find it: Paystack dashboard, Settings, API Keys & Webhooks. It starts with sk_ | **Bank for customers' account numbers**: `wema-bank` or `titan-paystack`. Empty means the first bank Paystack offers you |
| **Remita** | To send money: **Secret key for transfers**. To make Remita invoices: **Merchant ID for invoices** and **API key for invoices**. Leave empty the ones you do not need. Find them: Remita, API Credentials, and API Keys and Webhooks | To send money: **Account number to pay transfers from**, **Its bank code**, **Its account name**. For invoices: **Service type for invoices**. **Callback token** |

**Messages**

| Service | You must fill in | Optional, under More options |
| --- | --- | --- |
| **Africa's Talking** | **Application username** and **API key**. Find them: Africa's Talking dashboard, your app, Settings | **Default sender ID or short code**, **Callback token** |
| **Brevo** | **API key** (starts xkeysib-). Find it: Brevo, your name, SMTP & API, API keys | Nothing |
| **Resend** | **API key** with Full access (starts re_). Find it: resend.com, API Keys, Create API Key | Nothing |
| **Telegram** | **Bot token**. In Telegram, message @BotFather, send /newbot, and copy the token it sends | **Webhook secret token**, needed to receive messages |
| **Termii** | **API key**. Find it: on the first page of your Termii dashboard | **Default sender ID**: the name texts come from, once Termii approves it |
| **WhatsApp** | **System user access token**, **Phone number ID** (this is not the phone number) | **App secret** and **Verify token**, to receive messages. **WhatsApp Business Account ID**, to choose your message templates by name |

For your business's own WhatsApp number there is a simpler page: Your business's own WhatsApp number (`settings/whatsapp-number`).

**Identity checks**

| Service | You must fill in | Optional, under More options |
| --- | --- | --- |
| **Dojah** | **App ID**, **Secret key** | **Use the sandbox** |
| **Prembly** | **Secret key**. Find it: Prembly dashboard, API Integrations | Nothing. After you connect, copy the address shown once |
| **Youverify** | **API secret key**. Find it: Youverify, Settings, API Keys | The environment |

**Files and databases (for a developer)**

| Service | You must fill in | Optional, under More options |
| --- | --- | --- |
| **Amazon S3** | **Access key ID**, **Secret access key** | **Session token**, **Region**, **Default bucket**, **Endpoint host** and **Endpoint port** for another company's store, **Path-style addressing on AWS** |
| **MySQL** | **Host**, **Database**, **User**, **Password** | **Port**, **SSL mode**, **CA certificate** |
| **PostgreSQL** | **Host**, **Database**, **User**, **Password** | **Port**, **SSL mode** |
| **SFTP** | **Host**, **Username**, and **Password** or **Private key**. **Server host key**: leave it empty and press **Check and save** once. Taskiem shows the server's key. Check it with whoever runs the server, then paste it | **Port**, **Private key passphrase** |

## Messages it sends

Taskiem tells the chat where you typed `connect` that the service is connected. It sends nothing to your customers.

## If something goes wrong

| What you see | Why | What to do |
| --- | --- | --- |
| "That is your public key. Copy the secret key from the same page: it starts with sk_.." or "FLWSECK.." | You pasted the public one. | Copy the secret one beside it. |
| "That is a user token. Copy the Bot User OAuth Token: it starts with xoxb-." | The wrong Slack token. | Copy the one named Bot User OAuth Token. |
| "That is a test (practice) secret key, but you chose live (real money); copy the live (real money) secret key instead." | The key is for practice. | Copy the live key, or choose **Test (practice)**. |
| "did not accept these details. Check you copied the whole value from the right page, then try again" | The key is wrong, cut short, switched off, or for the other environment. | Copy it again. Check **Environment** under **More options**. |
| "One-click connecting to QuickBooks is not set up on this Taskiem yet, so paste its details below." | Signing in to that service is not on yet. | There is nothing to paste for QuickBooks, whatever the message says. See "Services you sign in to" on this page. |
| "(not set up on this Taskiem yet)" beside a kind | Only the other kind can be used. | Choose the other one. |
| "is connected by signing in, and that is not set up on this Taskiem yet" | The service has no keys to paste, and Taskiem cannot sign you in to it yet. | Ask Taskiem's support. |
| "Taskiem has no service called" and the name | The name is not in the list, or is spelt another way. | Type it as in the tables, or look in the connector catalogue. |
| "is part of Taskiem: there is nothing to connect" | You typed `connect` and one of Taskiem's own parts, such as Bills. | Use it as it is. |
| "The Server host key box is empty, so the server was not trusted" | You left **Server host key** empty for SFTP. | Check the key shown with whoever runs the server, then paste it in the box. |
| Payments do not show at once | The service was not given Taskiem's address, or the secret for it is missing. | See "Let the service tell Taskiem its news" on this page. |

## What it does not do

- It does not open an account for you at a service, and it does not know what the service charges.
- It does not show you a key after you save it.
- The form in the phone app does not make a key pair itself. For **OPay Business (terminals)** it opens the page in the browser that does.
- It does not connect a service that is not in the list. A developer can make a connector for it.

## Questions people ask

**What do I need for Paystack?**
Only the **Secret key**. Taskiem works with your own Paystack account.

**Which Moniepoint is mine?**
For the POS machine in your shop, choose **Moniepoint POS terminals**. For online payments through Monnify, choose **Moniepoint (Monnify)**.

**And for OPay?**
For your POS terminals and business account, choose **OPay Business (terminals)**. For online payments on your website, choose **OPay**.

**Must I add the webhook secret now?**
No. You can add it later on **Connections**, with the button **Set webhook secret** or **Change the key**.

**My sheet says permission denied. Why?**
If you used a service account key, share the sheet with the email address inside that key, as you would share it with a person.

**Can I send the key to Taskiem's support so they do it for me?**
No. Never send a key to anybody. Paste it yourself in the form.

## Related

- Connections (`building/connections`): checking, changing and disconnecting.
- Connector catalogue (`building/connector-catalogue`): what each service can do.
- Make your own connector (`building/make-your-own-connector`): a service that is not here.
- Start from a service (`building/start-from-a-service`): workflows that begin with the service's news.
- Connect Payrolla (`payroll/connect-payrolla`): payroll.
- Link Slack (`settings/link-slack`): working with Taskiem from Slack.
- Paid to your bank (`money/paid-to-your-bank`): payments on your own accounts.
