---
id: building/connections
title: Connections
area: building
also_called: [connect a service, link Paystack, connect my Google Sheets, API key, secret key, add a key, integrations, connected apps, connect link, link expired, webhook for the money log, webhook address, contract drift, main connection, disconnect a service, replace a key, change my Paystack key, key pair, Check and save]
for: [owner, staff]
who_can_see: [owner, admin]
who_can_change: [owner, admin]
needs: []
on: [web, phone, chat]
sources: [web/src/pages/Connections.tsx, web/src/lib/connections.ts, web/src/pages/MadeWebhooks.tsx, web/src/pages/Connect.tsx, web/src/lib/navGroups.ts, mobile/lib/chat/connect.dart, api/admin.go, api/oauthconnections.go, api/connection_webhooks.go, api/connect_links.go, api/drift.go, api/limits.go, api/ops_work.go, api/advanced.go, engine/secrets/connections.go, engine/access/access.go, engine/runtime/limits.go, engine/lang/messages/en.json, deploy/plans.yaml]
verified: 593a35549
---

# Connections

## What it is

A connection lets Taskiem use an account you already have at another service: Paystack, Google Sheets, Slack, your bank's gateway. You connect the account once. After that, the jobs Taskiem does for you can use it.

For example, Ada's Kitchen connects its Paystack account. When a customer pays ₦15,000 on Paystack, Taskiem writes it in the money log and can text the customer a thank-you.

The keys you give are locked away when you save them. Nobody can read them in Taskiem again, not even you.

## When to use it

- A template or a workflow says it needs a service, such as Google Sheets.
- You want payments on your own Paystack or Flutterwave account to show in Taskiem.
- You want to see if a service still lets Taskiem in.
- You changed a key at the service, or a member of staff who knew it has left.
- You no longer want Taskiem to use an account.

## Words you will see

- **Service**: the other company, such as Paystack.
- **Workflow**: a job Taskiem does by itself, step by step. A **run** is one time it did the job.
- **Key** (also **secret key** or **API key**): a long code the service gives you, like a password for programs. Treat it like a password.
- **Live** and **Test**: a live key moves real money. A test key is for practice. A test connection shows **Test: no real money**.
- **main**: the name a connection gets when you do not name it.
- **prod** and **dev**: the real workspace, and one for trying things. See Environments (`building/environments`).
- **Ok**: the service accepted the connection when it was saved. It does not say that the service was asked today. **Check** does that.
- **Not checked**: the details are saved, but Taskiem cannot ask this service if they are right. OPay is one.
- **Expired**: the service no longer lets Taskiem in. Press **Connect again** or **Change the key**.
- **Webhook address**: a web address you paste into the service, so it can tell Taskiem when something happens.
- **Contract drift**: a service answered in a way Taskiem did not expect.
- **kept by Taskiem**: a connection Taskiem made for itself, for your tables or your wallet. You cannot change or remove it.

## Where to find it

- **Web:** in the menu, open **Build**, then **Connections**.
- **Phone:** there is no Connections page in the app. You can connect a service from the chat with Taskiem. For the rest, open Taskiem in a browser.
- **Chat:** type `connect` and the service's name to Taskiem, for example `connect paystack`.

## Who can use it

An owner and an admin. So can somebody with a role of your own making that may manage connections.

Only the owner can connect or disconnect **Payrolla**.

**Everybody else** does not have **Connections** in the menu. If they open the page by its address, it says "You do not have access to this. An owner can give it to you, under Team." In chat they read "Only someone who manages connections in Ada's Kitchen can connect services. Ask the owner."

Taskiem on WhatsApp, Telegram and Slack may not be on yet for every business. Where it is not, use the chat on the web or in the app.

## How to

### See what is connected

**On the web**

1. In the menu, open **Build**, then **Connections**.
2. Each line shows the service, **Ok**, **Not checked** or **Expired**, the connection's name, the environment, when it was last used and when it was added.

**On the phone**

The app has no list of connections. Open Taskiem in a browser.

**In chat**

The chat does not list connections. See them on the web.

**What happens next:** nothing changes by looking. The keys are never shown.

**To undo it:** there is nothing to undo.

### Connect a service by signing in

Some services let you sign in and agree, with no key to copy: Gmail, Google Sheets, Slack, QuickBooks, Zoho, Mailchimp, Xenibase, Payrolla, Facebook Messenger and Instagram. This way may not be on yet for each of them. When it is not, the window says "One-click connecting to Slack is not set up on this Taskiem yet, so paste its details below."

QuickBooks, Zoho, Facebook Messenger and Instagram can only be connected by signing in. Where that is not set up, the window says so, and there is nothing to paste. Ask Taskiem's support.

**On the web**

1. On **Connections**, press the button with the service's name, such as **Connect Slack**. Or press **New connection** and choose it under **Service**.
2. If you are asked **Which kind?**, choose real or practice.
3. Press **Connect** and the service's name. The service's own page opens.
4. Sign in there and agree. Finish within 10 minutes, in the same browser.

You can press **Paste details instead** to use keys.

**On the phone**

1. Tap the **Chats** tab, then **Taskiem**.
2. Type `connect` and the service's name, and send.
3. Tap the link. The phone's browser opens. Tap **Continue to** and the service's name.
4. Sign in there and agree.

**In chat**

1. Type `connect google sheets` to Taskiem.
2. Tap the link or button that comes back.
3. Press **Continue to Google Sheets**, sign in and agree.

**What happens next:** on the web you come back to **Connections**, which says "Google Sheets is connected as `main` in prod". From a chat, Taskiem tells the chat "Google Sheets is connected to Ada's Kitchen." and carries on with what was waiting.

**To undo it:** press **Disconnect** on the web.

### Connect a service with its keys

You copy one or more keys from the service and paste them into Taskiem's form. **Never send a key in a chat, an email or a workflow.** Paste it only in this form.

**On the web**

1. On **Connections**, press **New connection**. If you have none yet, press **Connect a service**.
2. Choose the **Service**.
3. If you are asked **Which kind?**, choose **Live (real money)** or **Test (practice)**.
4. Fill in each box. Under most boxes a line says where to find the value, with **open it** to go there.
5. To give the connection a name, open **More options** and fill in **Name**. Most people leave it empty.
6. Press **Check and save**.

**On the phone**

1. Tap the **Chats** tab, then **Taskiem**.
2. Type `connect` and the service's name, and send.
3. Tap the link. A form opens in the app.
4. Paste each value into its box.
5. Tap **Connect** and the service's name.

**In chat**

1. Type `connect paystack` to Taskiem.
2. Tap the link or button that comes back. It opens a safe form. On WhatsApp the form may open inside WhatsApp.
3. Paste each value into its box and press **Connect Paystack**.

**What happens next:** Taskiem asks the service if the keys work, and saves them only if it says yes. A few services cannot be asked, such as OPay, Youverify and Google Sheets keys. The window then says so, its button is **Save**, and the line shows **Not checked**. Copy those with care. On the web you read "Connected". If the service was connected already, the window says so before you save, and after it there are two. In chat you read "Paystack is connected to Ada's Kitchen." If the service needs an address from Taskiem, it is shown now, and only once.

**To undo it:** press **Disconnect** on the web.

### Use the link Taskiem sends in the chat

When you type `connect` and a service in chat, the answer is a link made for you. It works once and for 15 minutes. Do not pass it on.

**On the web**

1. Open the link. The page says "Connect Paystack to Ada's Kitchen". You do not sign in to Taskiem on it.
2. Press **Continue to** and the service's name, or fill in the boxes and press **Connect Paystack**.
3. Read "Paystack is connected". Press **Back to the chat** if it is there.

**On the phone**

1. In the app, tap the link in the chat with Taskiem. The form opens over the chat.
2. Fill it in and tap **Connect Paystack**, then **Done**.

**In chat**

1. Tap the link or the button under Taskiem's message.
2. After it, come back to the chat. Taskiem has told it already.

**What happens next:** the link stops working. The foot of the page shows until when it works: "This link works once, until 3:44 PM."

**To undo it:** a link you did not use ends by itself. A connection you made with it is removed on the web, with **Disconnect**.

### Copy the address to paste into the service

Some services can tell Taskiem about news only if you give them an address. For some, Taskiem makes a private address when you connect, and shows it **only once**.

**On the web**

1. Connect the service. The window says "Prembly is connected".
2. Under **Copy this address now**, press **Copy the address**.
3. Paste it into the service, where the window says.
4. Press **Done**.

**On the phone**

1. Connect the service from the chat with Taskiem.
2. Under **Copy this address now**, tap **Copy the address**. It says **Copied**.
3. Paste it into the service, then tap **Done**.

**In chat**

The address shows on the page the link opens, after you connect. It is never written in the chat.

**What happens next:** the service can now send news to Taskiem.

**To undo it:** disconnect the service. The address stops working. To get a new address, connect again.

### Let Taskiem make a key pair

You need this only for **OPay Business (terminals)**. That service wants a pair of keys. Taskiem keeps the private one, and you give OPay the public one.

**On the web**

1. Press **New connection** and choose **OPay Business (terminals)**.
2. Under **Your business's private key**, press **Make a key pair for me**.
3. Press **Copy the public key**. It is shown only once.
4. Paste it into OPay, where the line under the box says.
5. Fill in the other boxes and press **Check and save**.

**On the phone**

The form in the app cannot make a pair itself. Under **Your business's private key**, tap **Open the page**. The page opens in the browser, with **Make a key pair for me** on it. Finish connecting there.

**In chat**

1. Type `connect opay business` to Taskiem and tap the link.
2. On the page, under **Your business's private key**, press **Make a key pair for me**.
3. Press **Copy the public key** and give it to OPay.
4. Fill in the other boxes and press **Connect OPay Business (terminals)**.

**What happens next:** the private key is kept by Taskiem when you save. If you close the window before you save, that pair is lost: make another.

**To undo it:** press **Change the key** on the web and make a new pair. Give the new public key to OPay.

### Check that a connection still works

**On the web**

1. On **Connections**, find the service.
2. Press **Check**.

**On the phone**

This is not in the app. Open Taskiem in a browser.

**In chat**

The chat cannot check a connection. Do it on the web.

**What happens next:** you read one of these.

| What you read | What it means |
| --- | --- |
| "Paystack accepts this connection's details." | It works. |
| "Paystack did not accept this connection's details: …" | The key was changed or removed at Paystack. Press **Change the key**. |
| "OPay has no check of its own: a step that uses it is the test." | Taskiem cannot ask this service. The first job that uses it will show if it works. |

**To undo it:** there is nothing to undo.

### Add a key a connection still misses

Some services give you one of the keys only after you are connected. The line then has a button that names the key, such as **Set webhook secret**, or **Add fields**.

**On the web**

1. On **Connections**, press that button on the service's line.
2. Fill in the box. "The fields you leave empty are not changed."
3. Press **Save**.

**On the phone**

This is not in the app. Open Taskiem in a browser.

**In chat**

The chat cannot add a key to a saved connection. Do it on the web.

**What happens next:** you read "Credentials saved". The other keys stay as they were.

**To undo it:** a saved key cannot be taken out alone. To put another in its place, press **Change the key**.

### Change a key, or connect again after it expired

You change the key on the connection you have. It keeps its name, so your workflows, your shop and your forms carry on with it.

**On the web**

1. On **Connections**, find the service.
2. If you pasted a key for it, press **Change the key**. If you signed in to it, press **Connect again**, sign in there and agree. You are done.
3. Fill in only the boxes that change. A box you leave empty keeps what is saved. An optional box you left out before is here too.
4. Press **Check and save**. For a service Taskiem cannot ask, the button is **Save**.

**On the phone**

This is not in the app. Open Taskiem in a browser.

**In chat**

The chat cannot change a saved key. If you type `connect paystack` while Paystack is connected, Taskiem makes a second connection and tells you there are two, with their names.

**What happens next:** Taskiem asks the service about the new key first. If the service does not accept it, you read why, and the old key stays. If it does, you read "Key changed". A run that failed before is not done again by itself.

The new key must be for the same account, and of the same kind, real or practice. For another account, make a new connection.

**To undo it:** press **Change the key** and put the old key back, if the service still takes it.

### Disconnect a service

**This cannot be undone.** Taskiem forgets the keys. If you only have a new key, do not disconnect: press **Change the key**.

**On the web**

1. On **Connections**, press **Disconnect** on the service's line.
2. Read the window, then press **Disconnect**.
3. If something still uses it, Taskiem names it and removes nothing yet. You see the live workflows that will fail at that step, and what customers pay through it: your shop, invoices still to be paid, and students' account numbers.
4. Press **Cancel** to stop, or **Disconnect anyway**.

**On the phone**

This is not in the app. Open Taskiem in a browser.

**In chat**

The chat cannot disconnect a service. Do it on the web.

**What happens next:** you read "Connection deleted". For a service you signed in to, Taskiem also gives up its access there when the service has a way to do that. For Payrolla, the other owners are told. For other services nobody is told. Your account at the service stays as it is, and money already recorded in Taskiem stays.

**To undo it:** you cannot get it back. Connect the service again. If the old name was not `main`, give it the same name.

### Copy the webhook for the money log

You need this only if you connected your own payment account, such as Paystack or Flutterwave, and want every payment on it to show in Taskiem at once.

**On the web**

1. On **Connections**, go down to **Webhook for the money log**. It shows only when a service that carries money is connected in prod.
2. Find the service and press **Copy**.
3. Paste the address in the service, at the place written after "Where to paste it:".

**On the phone**

This is not in the app. Open Taskiem in a browser.

**In chat**

The chat does not give these addresses. Copy them on the web.

**What happens next:** the service tells Taskiem of each payment and transfer, and each goes in the money log, whether or not a workflow uses it. For Paystack this is optional, because Taskiem also checks every 5 minutes. With the address, money shows at once.

**To undo it:** take the address out at the service.

### Mark a changed answer as seen

**Contract drift** shows on the page only when a service answered in a way Taskiem did not expect. Your runs carried on. If you do not build workflows, show it to the person who built yours.

**On the web**

1. On **Connections**, go to **Contract drift**.
2. Read which service it was, the field, what was expected and what was seen.
3. Check that the workflows using that service still do the right thing.
4. Press **Acknowledge**.

**On the phone**

This is not in the app. Open Taskiem in a browser.

**In chat**

The chat does not show this. Use the web.

**What happens next:** you read "Marked as seen", and the line says it was seen. Nothing in your workflows changes.

**To undo it:** it cannot be marked unseen.

## Every setting

These are in the **New connection** window. The keys themselves are different for each service: see Connect each service (`building/connect-each-service`).

### Service

- **What it does:** says which service you are connecting.
- **Choices:** every service in the connector catalogue that needs a connection. Taskiem's own parts, such as Bills or Invoices, need none and are not in the list.
- **Starts as:** the first in the list, or the one you came for.
- **When you change it:** the boxes below change to what that service asks for.
- **Who can change it:** an owner or an admin.
- **Where:** web: Connections, New connection. In chat it is the name you type after `connect`.

### Which kind?

- **What it does:** says if the account is the real one or for practice.
- **Choices:** **Live (real money)** or **Test (practice)** for most. QuickBooks asks for your company or a practice one.
- **Starts as:** live.
- **When you change it:** the key you paste must be of that kind. It cannot be changed after you save: make a new connection.
- **Who can change it:** an owner or an admin.
- **Where:** web: Connections, New connection. Phone and chat: the form the link opens. It shows only for services that have both.

### Name

- **What it does:** tells two connections of the same service apart, such as two Paystack accounts.
- **Choices:** any name you do not use already for that service. Not a name Taskiem keeps for itself.
- **Starts as:** empty, which saves it as **main**. If there is a **main** already, it becomes `main_2`.
- **When you change it:** it cannot be changed after you save. Templates and the AI look for **main**.
- **Who can change it:** an owner or an admin.
- **Where:** web only: Connections, New connection, More options.

### Environment

- **What it does:** says if the connection is for the real workspace or for trying things.
- **Choices:** **prod (the real one)** or **dev (for trying things)**.
- **Starts as:** prod. A connection made from chat is always for prod.
- **When you change it:** only workflows in that environment can use the connection. It cannot be changed after you save.
- **Who can change it:** an owner or an admin.
- **Where:** web only: Connections, New connection, More options. It shows only when **Show the technical parts** is on. See Settings for the whole business (`settings/business-settings`).

## Messages it sends

| Who gets it | When | What it says |
| --- | --- | --- |
| The chat where you typed `connect` | The service is connected | "Paystack is connected to Ada's Kitchen." |
| The same chat | A workflow was waiting for the service | "Carrying on with" and the workflow's name |
| Owners and admins | Taskiem support saw that a service stopped letting Taskiem in, and reminds you | "Connect Paystack again" |

The service is not told by Taskiem, and customers are told nothing. Each connection made or removed is written in the **Audit log**.

## If something goes wrong

| What you see | Why | What to do |
| --- | --- | --- |
| "Paystack did not accept these details. Check you copied the whole value from the right page, then try again" | The key is wrong, cut short or switched off. Nothing was saved. | Copy it again from the service. |
| "That is your public key. Copy the secret key from the same page: it starts with sk_.." | You pasted the wrong one of two keys. | Copy the secret key. |
| "That is a test (practice) secret key, but you chose live (real money); copy the live (real money) secret key instead." | The key and **Which kind?** do not match. | Change one of them. |
| "That does not look like your secret key: it starts with sk_live_." | It is some other text. | Copy the whole key. |
| **Check and save** is grey | A box has a value that cannot be right. | Read the line under that box. |
| "you already have a connection to Paystack called "main" in prod" | The name is taken for that service. | Leave **Name** empty, or type another. |
| "is kept for the account Taskiem holds for you: choose another name" | Taskiem uses that name itself. | Choose another name. |
| "This link has ended" | The link was used already, or 15 minutes passed. | Send `connect` and the service again. |
| "you can no longer connect services for" and the business | Your role changed after the link was made. | Ask an owner. |
| "too many tries: wait a minute" | You tried many times. | Wait, then try again. |
| "the connection request is unknown, already used or expired; start again" | You took more than 10 minutes at the service, or went back. | Start again on **Connections**. |
| "finish linking in the browser where you started it (start again from Connections)" | You changed browser or phone in the middle. | Start again and stay in one browser. |
| "you did not approve the connection in" and the service | You pressed No there. | Start again and agree. |
| "Taskiem has no service called nothing. Check the name, like connect paystack." | The name you typed is not in the list. | See Connect each service for the names. |
| "That looks like a secret key, so Taskiem did not keep or use it…" | You sent a key in the chat. | Change the key at the service, because the chat app has it now. Then send `connect` and the service. If it is connected already, do not do that: press **Change the key** on the web. |
| "Only the owner can connect Payrolla." | You are not the owner. | Ask the owner. |
| "You’re offline. Try again when you’re back online." | The phone has no internet. | Try again later. |
| **Expired** | The service ended Taskiem's access. | Press **Connect again**, or **Change the key**. |
| "that is another Paystack account than the one this connection was made with" | You changed the key to one of a different account. Nothing was changed. | Make a new connection for the other account. |
| "live workflows or payments use this connection" | You pressed **Disconnect** on one in use. | Read what is named, then choose. |
| "Which one?" in chat | More than one service has that name, such as OPay and OPay Business. | Send one of the lines Taskiem lists. |
| "is part of Taskiem: there is nothing to connect" | You typed `connect` and one of Taskiem's own parts. | Use it as it is. |
| "Paystack must turn on Pay with Transfer for this business: ask Paystack support…" | A note on a Paystack line. It goes when a transfer has come in. | Ask Paystack only if customers pay you by transfer into account numbers. |

**I can't see Connections in the menu.** Your role does not include it. Ask an owner. On the phone app there is no such page.

## What it does not do

- It never shows a saved key again.
- It does not open an account for you at the service.
- It does not change a key at the service when you change it here.
- It does not move a connection from dev to prod. Connect again.
- It does not limit how many you connect: no plan sets a number today.
- The phone app cannot list, check or disconnect. Those are on the web.

## Questions people ask

**Is it safe to give Taskiem my key?**
The form is the right place for it. The key is locked away when you save and never shown again. Nobody from Taskiem will ask you for a key, a password or a PIN.

**What is the difference between a test key and a live key?**
A test key is for practice and moves no money. A live key is your real account.

**Do I need a connection to be paid?**
Not always. A Taskiem wallet needs none. See Open a Taskiem wallet to be paid into.

**I have two Paystack accounts. Can I connect both?**
Yes. Give the second one its own **Name**. A workflow that does not say which one it uses stops at that step until you choose.

**My accountant should connect QuickBooks. Can she?**
Yes, if an owner makes her an admin, or gives her a role that may manage connections.

**Who disconnected my Paystack?**
An owner or an admin can see it in the **Audit log**.

**Why does it say Ok when nothing works?**
**Ok** means the service accepted it when it was saved. Press **Check** to ask again now. **Not checked** means Taskiem cannot ask that service at all.

## Related

- Connect each service (`building/connect-each-service`): what each service asks for.
- Connector catalogue (`building/connector-catalogue`): every service Taskiem knows, and what it can do.
- Make your own connector (`building/make-your-own-connector`): for a service that is not in the list.
- Templates (`building/templates`): ready-made workflows that use these services.
- Environments (`building/environments`): what prod and dev are.
- Connect Payrolla (`payroll/connect-payrolla`): connecting for payroll.
- Open a Taskiem wallet to be paid into (`money/receive-money`): being paid with no other service.
- Your business's own WhatsApp number (`settings/whatsapp-number`): the number your customers write to.
- Settings for the whole business (`settings/business-settings`): showing the technical parts.
- Audit log (`team/audit-log`): who connected or removed a service.
