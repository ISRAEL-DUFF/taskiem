---
id: payroll/connect-payrolla
title: Connect Payrolla
area: payroll
also_called: [Payroll settings, link Payrolla, join Payrolla to Taskiem, set up payroll, start payroll, reconnect Payrolla, disconnect Payrolla, remove Payrolla, Payrolla key, "I'm not on Payrolla yet", "Payrolla is no longer connected", "Payroll isn't connected right now", "Use a key instead", salary software, Which Payrolla]
for: [owner, staff]
who_can_see: [owner, a role of your own with "See the payroll" or "Approve and pay the payroll"]
who_can_change: [owner]
needs: [an account with Payrolla (you can sign up on the way)]
on: [web, phone, chat]
sources: [web/src/pages/PayrollSettings.tsx, web/src/pages/Payroll.tsx, web/src/pages/Connections.tsx, web/src/pages/Connect.tsx, web/src/lib/payroll.ts, web/src/lib/connections.ts, web/src/lib/navGroups.ts, mobile/lib/chat/payroll_settings.dart, mobile/lib/chat/payroll_page.dart, mobile/lib/chat/payments_page.dart, mobile/lib/chat/connect.dart, api/payroll.go, api/payroll_connect.go, api/oauthconnections.go, api/connect_links.go, api/server.go, api/chat_actions.go, engine/access/access.go, engine/lang/messages/en.json, connectors/payrolla/manifest.yaml]
verified: f03e7c9a9
---

# Connect Payrolla

## What it is

Payrolla is a separate company's service. It works out your staff's pay, tax and pension, holds the money for it, and pays them. Taskiem does none of that itself.

Connecting joins your business's Payrolla to Taskiem. After that you can see your payroll in Taskiem, prepare it, have it approved with a code from Payrolla, and give each person their payslip.

You connect once. You sign in at Payrolla and allow Taskiem there, so Taskiem never sees your Payrolla password.

## When to use it

- You pay your staff with Payrolla and want to see it in Taskiem.
- You want to start paying salaries through Payrolla and have no account there yet.
- Taskiem says "Payrolla is no longer connected."
- You connected with a key before, and want to prepare and approve payroll in Taskiem too.
- You want Taskiem to stop seeing your payroll.

## Words you will see

- **Payroll settings**: the page where Payrolla is connected and disconnected.
- **connected**: Taskiem can reach your Payrolla. Your company's name in Payrolla is beside it.
- **connected with a key**: joined with a key copied from Payrolla. Taskiem can show payroll, but cannot run it.
- **Test**: Payrolla's practice side. Nobody is paid from it. **Live** is real money.
- **Reconnect Payrolla**: join it again after it ended, or in place of a key.
- **RC number**: your company's registration number with the CAC.

## Where to find it

- **Web:** in the menu, under Money, choose **Payroll**. When nothing is connected, press **Connect Payrolla** there. When it is connected, choose **Payroll settings** there.
- **Phone:** open the **Chats** tab, then **Taskiem**. Type `menu`, tap **Pay**, then **Payroll**. Tap **Connect Payrolla**, or go down to **Payroll settings**.
- **Chat:** type `payroll settings` to see how your payroll is set up, with a link to the page.

## Who can use it

Only an owner connects, reconnects or disconnects Payrolla.

Payroll is the owner's alone unless the business has a role of its own with a payroll permission. People with "See the payroll" or "Approve and pay the payroll" can open **Payroll settings**, but see no connect or disconnect button. Before Payrolla is connected they read "Ask the owner to connect Payrolla." Roles of your own come only with some plans. See Members and roles (`team/members-and-roles`).

Somebody with only "Prepare payroll" sees there how payroll is set up, and nothing about the connection. Anybody else reads "You do not have access to this. An owner can give it to you, under Team."

Connecting to Payrolla may not be on yet for every business, and neither may WhatsApp.

## How to

### Connect the Payrolla you already have

You need your sign-in for Payrolla.

**On the web**

1. In the menu, under Money, choose **Payroll**, then press **Connect Payrolla**. **Payroll settings** opens.
2. If you are asked **Which Payrolla**, choose **Live (real money)**, or **Test (practice)** to try it.
3. Press **Connect Payrolla**. Payrolla opens.
4. Sign in there and allow Taskiem. Finish within 10 minutes, in the same browser.

**On the phone**

1. Open **Payroll** and tap **Connect Payrolla**, then **Connect Payrolla** again on **Payroll settings**.
2. Your browser opens Taskiem on the web. Sign in there if it asks.
3. Follow the steps for the web. It cannot be finished inside the app.

**In chat**

1. On WhatsApp, type `connect payrolla` to Taskiem.
2. Open the link that comes back. It works once, for 15 minutes, and only for you.
3. If it asks **Which kind?**, choose **Live (real money)**, or **Test (practice)** to try it.
4. Press **Continue to Payrolla**, sign in there and allow Taskiem.

**What happens next:** you come back to Taskiem and read "Payrolla is connected." Your company's name, how your payroll is set up and who can approve it now show on **Payroll settings**. If you started from WhatsApp, the page says Payrolla is connected to your business, and Taskiem tells you in the chat too. Nobody is paid and your staff are told nothing.

**To undo it:** press **Disconnect Payrolla** on **Payroll settings** on the web.

### Sign up to Payrolla and connect

**On the web**

1. In the menu, under Money, choose **Payroll**, then press **Connect Payrolla**.
2. Press **I'm not on Payrolla yet**.
3. Type your **RC number (if you have one)**, or leave it empty.
4. Press **Sign up and connect**. Payrolla opens with your business's name filled in, and your email if Taskiem has it.
5. Check them, finish signing up there, and allow Taskiem.

**On the phone**

It is done on the web. Tap **Connect Payrolla** on **Payroll settings**: your browser opens the page where **I'm not on Payrolla yet** is.

**In chat**

It cannot be done in chat. Use the web.

**What happens next:** you come back to Taskiem and read "Payrolla is connected." What Payrolla charges, and what it asks for when you sign up, is Payrolla's own.

**To undo it:** press **Disconnect Payrolla** on **Payroll settings**. That does not close your Payrolla account.

### Connect with a key instead

Use this only if you cannot connect by signing in. With a key, Taskiem shows your payroll but you cannot prepare or approve it in Taskiem.

A key opens your payroll to whoever has it. Never write it to anybody or in a chat, Taskiem's staff included.

**On the web**

1. In Payrolla, open Settings, then Connected apps, and make a key that may read payroll and employees.
2. In Taskiem, open **Payroll settings** and press **Use a key instead**. **Connections** opens.
3. Press **Paste details instead**.
4. Under **Which kind?**, choose **Live (real money)** or **Test (practice)**.
5. Paste the key into **API key** and press **Check and save**.

**On the phone**

It is done on the web.

**In chat**

It is done on the web. Do not send a key in a chat.

**What happens next:** **Payroll settings** shows your company, "connected with a key", with **Reconnect Payrolla** for when you want to run payroll here too.

**To undo it:** press **Disconnect Payrolla** on **Payroll settings**. Then delete the key in Payrolla.

### Reconnect Payrolla

Do this when Taskiem says "Payrolla is no longer connected.", to stop using a key, or to allow something Payrolla would not let Taskiem do. Your payroll and the linked people stay.

**On the web**

1. In the menu, under Money, choose **Payroll**, then **Payroll settings**. If the page says Payrolla is no longer connected, press **Reconnect Payrolla** there instead: it opens the same page.
2. On **Payroll settings**, press **Reconnect Payrolla**.
3. Sign in at Payrolla and allow Taskiem.

**On the phone**

Open **Payroll** and tap **Reconnect Payrolla**, then **Reconnect Payrolla** on **Payroll settings**. Your browser opens Taskiem on the web, where you finish.

**In chat**

Type `connect payrolla` and open the link. It mends the connection you have.

**What happens next:** you read "Payrolla is connected." and your payroll shows again. If you had used a key, Taskiem tells the owners to delete it, because it still works in Payrolla until you do: in Payrolla, Settings, Connected apps.

**To undo it:** press **Disconnect Payrolla** on **Payroll settings**.

### Disconnect Payrolla

This stops payroll in Taskiem for everybody in the business at once. Anything your business built in Taskiem that uses Payrolla stops too. You can also do it for a Payrolla connected with a key, or one that is no longer connected.

**On the web**

1. In the menu, under Money, choose **Payroll**, then **Payroll settings**.
2. Press **Disconnect Payrolla** and read the warning.
3. Press **Disconnect**, or **Keep it** to leave it as it is.
4. If workflows of your business use Payrolla, you see their names. Press **Disconnect anyway** only if they may stop.

**On the phone**

Open **Payroll**, then **Payroll settings**, and tap **Disconnect Payrolla**. Your browser opens the page on the web, where you finish.

**In chat**

It cannot be done in chat. Use the web.

**What happens next:** Taskiem stops seeing your payroll, and Payrolla is told to forget Taskiem. Your payroll and its history stay in Payrolla. The other owners are told. Nobody else is, so tell the people who prepare and approve your payroll.

**To undo it:** press **Connect Payrolla** on the same page, and allow Taskiem again.

## Every setting

### Which Payrolla

- **What it does:** says which side of Payrolla you join.
- **Choices:** **Live (real money)** or **Test (practice)**. It shows only where both are offered.
- **Starts as:** the first one offered.
- **When you change it:** it counts for the connection you are about to make. To move later, disconnect and connect again.
- **Who can change it:** an owner.
- **Where:** web only, **Payroll settings**, before you connect.

### RC number (if you have one)

- **What it does:** fills in your company's registration number on Payrolla's sign-up page.
- **Choices:** up to 20 characters, or empty.
- **Starts as:** empty.
- **When you change it:** it goes to Payrolla when you press **Sign up and connect**. It does not change your business in Taskiem.
- **Who can change it:** an owner.
- **Where:** web only, **Payroll settings**, after **I'm not on Payrolla yet**.

## Messages it sends

| Message | Who gets it | When |
| --- | --- | --- |
| "Payrolla is no longer connected" | Every owner, by email and in **Notifications** | Payrolla ended the connection, or somebody removed Taskiem there |
| "Payrolla was disconnected", with who did it | Every other owner, in **Notifications** and by email | An owner disconnected it in Taskiem |
| "Delete Taskiem's old Payrolla key" | Every owner, by email and in **Notifications** | You reconnected by signing in, after using a key |
| "Payrolla is connected to" your business | You, on WhatsApp | You connected from a link in that chat |

An owner whose WhatsApp or Telegram is linked can get the first two there as well. Staff get no message about the connection.

## If something goes wrong

| You see | Why | What to do |
| --- | --- | --- |
| "You didn't allow Taskiem in Payrolla. Nothing changed" | You said no on Payrolla's page | Press **Connect Payrolla** again and allow it |
| "The connection request is unknown, already used or expired; start again" | More than 10 minutes passed, or the page was opened twice | Go back to **Payroll settings** and press **Connect Payrolla** |
| "Finish linking in the browser where you started it (start again from Connections)" | You started in one browser and finished in another | Start again on **Payroll settings** and stay in one browser |
| "Payrolla is no longer connected." | Taskiem was removed in Payrolla, or Payrolla ended the connection | An owner presses **Reconnect Payrolla** |
| "Payroll isn't connected right now. The owner has been told." | You are not the owner, and the connection ended | Tell the owner yourself too. Only an owner can reconnect it |
| "Ask the owner to connect Payrolla." | Payrolla was never connected, and you are not the owner | Ask the owner |
| "Only the owner can connect Payrolla." | You are not an owner | Ask the owner |
| "Payrolla isn't connected yet." and what to do | Payrolla was never connected | An owner presses **Connect Payrolla** on the **Payroll** page |
| "Connect again in one step so you can run payroll here." | You connected with a key | Press **Reconnect Payrolla** |
| "Payrolla no longer accepts the key" | The key was deleted in Payrolla | Open **Payroll settings** and press **Reconnect Payrolla** |
| "These workflows use Payrolla. They will stop at that step:" | You are disconnecting it, and something your business built still uses it | Press **Keep it**, or **Disconnect anyway** |
| "Payrolla did not accept these details. Check you copied the whole value from the right page, then try again" | The key is wrong or cut short, or Live and Test were mixed | Copy the whole key again and check **Which kind?** |
| "Payrolla hasn't allowed Taskiem to do this. Reconnect Payrolla and allow Approve and pay." | When you connected, not everything was allowed | On **Payroll settings**, press **Reconnect Payrolla**, and allow everything Payrolla asks |
| "Payrolla did not answer just now; try again in a minute." | Payrolla is not answering | Wait a minute and open the page again |
| "Connecting in one step is not set up on this Taskiem yet." | Signing in to connect is not on yet | Use a key, or ask a person at Taskiem |
| "the company's name, RC number or email is too long" | One of them is longer than Payrolla's form takes | Shorten the RC number |

If none of these help, press **Help** in Settings or on You, or type `talk to a person` in the Taskiem chat.

## What it does not do

- It does not pay anybody or prepare a payroll.
- It does not move your staff list into Payrolla.
- It cannot join another payroll company in Payrolla's place on this page.
- It does not close your Payrolla account when you disconnect.
- It does not change your password, your wallet or your prices in Payrolla. Those are changed there.

## Questions people ask

**Is Payrolla the same company as Taskiem?** No. Payrolla works out and pays your payroll. Taskiem shows it and lets you prepare and approve it.

**Can my manager connect or disconnect it for me?** No. Only an owner can, on any page and in chat.

**Do I need an RC number?** Taskiem lets you leave it empty. What Payrolla needs after that is Payrolla's own rule.

**If I disconnect, do I lose my old payrolls?** No. They stay in Payrolla, and show in Taskiem again when you reconnect the same company.

**How do I know it is not practice?** On the **Payroll** page and on **Payroll settings**, a **Test** mark beside your company's name means practice, and nobody is paid. No mark means live.

**What does Payrolla cost?** This page does not know. Ask Payrolla.

## Related

- Link your Payrolla account (`payroll/link-payrolla-account`): the next step, before you can approve payroll in Taskiem.
- How your payroll is set up (`payroll/payroll-setup`): pay days, tax and pension as Payrolla has them.
- Staff in Payrolla (`payroll/staff-in-payrolla`): say who each of your staff is there.
- Payroll (`payroll/payroll-page`): see each payroll once you are connected.
- Members and roles (`team/members-and-roles`): let somebody else see, prepare or approve payroll.
- Talk to a person (`you/talk-to-a-person`): when you are stuck.
