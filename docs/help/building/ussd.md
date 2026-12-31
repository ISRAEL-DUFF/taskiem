---
id: building/ussd
title: USSD
area: building
also_called: [USSD code, short code, service code, star hash code, dial a code, "*384*123#", USSD menu, USSD channel, Africa's Talking USSD, aggregator, callback URL, no internet phone, button phone, airtime menu]
for: [owner, staff, customer]
who_can_see: [owner, admin]
who_can_change: [owner, admin]
needs: [Africa's Talking]
on: [web]
sources: [web/src/pages/USSDChannels.tsx, web/src/pages/Settings.tsx, web/src/pages/Editor.tsx, web/src/lib/home.ts, api/ussd.go, api/ussd_admin.go, api/ussd_lang.go, api/ussd_notify.go, engine/ussd/menu.go, engine/ussd/walk.go, engine/access/access.go, engine/lang/messages/en.json, flows/examples/ussd-airtime-topup.wd.json, docs/ussd.md]
verified: 593a35549
---

# USSD

## What it is

USSD is the menu people get when they dial a code such as `*384*123#`. It works on any phone, with no internet and no app.

With it, your customer dials your code, answers a few questions and presses 1 to confirm. That starts a **workflow**: a job Taskiem does by itself. Each time it does the job is called a **run**.

For example, a cooperative in Enugu gives its members the code `*384*123#`. A member dials it, types ₦5,000 as the savings she wants to take out, and presses 1. The office sees the request at once.

**Setting it up needs a developer.** You also need a code from a company that sells them. If you do not have a USSD code, you do not need this page.

## When to use it

- Many of your customers have small phones or no data.
- You want people to ask for something simple: a balance, a top-up, a booking, a payout request.

If your customers have WhatsApp or the internet, a form is easier to make and to fill in. See Forms (`building/forms`).

## Words you will see

- **Service code**: the code people dial, such as `*384*123#`.
- **The company that runs your code**: it rents you the code and passes each dial to Taskiem. Today this is Africa's Talking only.
- **USSD channel**: the link between that company and your business in Taskiem.
- **Callback URL**: the web address you give to Africa's Talking, so that it can reach Taskiem.
- **The secret in the address**: its last part. Anybody who has it could send calls to your menu.
- **Environment**: a separate copy of your workflows. **prod** is the real one. **dev** is for practice.
- **Screen**: one message the caller sees, with its choices.
- **Session**: one call to the code, from dialling to the end.

## Where to find it

- **Web, the link to Africa's Talking:** in the menu, open **Settings**, then **Secrets & settings**. Go down to **USSD channels**.
- **Web, the menu itself:** open the workflow, then its **Code** or **JSON** tab. These tabs show only when the technical parts are on. See Settings for the whole business (`settings/business-settings`).
- **Phone:** you cannot set it up in the app.
- **Chat:** you cannot set it up in the chat.
- **Callers:** they dial the code on any phone.

## Who can use it

- **USSD channels:** an owner and an admin. Everybody else does not see the card. It shows when the technical parts are on. Once a channel is connected, it shows with them off too.
- **The menu in the workflow:** whoever may change workflows, such as an owner, an admin or a builder.
- **Calling:** anybody with a phone on a network where your code works.

USSD may not be on yet for every business. Africa's Talking must first give you a code. Until then you can write the menu, but nobody can dial it.

With the technical parts off, you still see "Someone dials your USSD code" on a workflow that has it, but not the tabs where the menu is written.

## How to

### Connect Africa's Talking

**On the web**

1. In the menu, open **Settings**, then **Secrets & settings**. Go down to **USSD channels**. If it is not there, turn on the technical parts first.
2. Leave **Who runs your code** on **Africa's Talking**.
3. Under **Environment for the code**, leave **prod**, unless you are practising.
4. Leave **Allowed addresses** empty, unless your developer gives you a list.
5. Press **Connect**. You see an address in a box.
6. Copy the address into your Africa's Talking account as the callback URL of your code. **It is shown only once.** Do not send it in a chat or an email.
7. Press **I have copied it**.

**What happens next:** you read "Connected", and Africa's Talking shows as **Active**. Until a workflow with a menu is published, callers read "This service is not available."

**To undo it:** press **Disconnect** on the channel.

### Make the menu

This is for a developer. The menu is part of a workflow.

**On the web**

1. Turn on the technical parts.
2. Open the workflow and its **JSON** tab.
3. Under `trigger`, put the type `ussd` and the menu. There is an example in "What a menu looks like", further down.
4. Put each thing the menu asks for in the workflow's `inputs` too, with the same name.
5. Save. Read the problems list and mend what it says.
6. Press **Publish**.

**What happens next:** saving keeps a draft that no caller sees. Publishing makes it live. The code then shows in **USSD channels**, under **Service codes**, with the workflow that answers it.

**To undo it:** publish an earlier version, or stop the workflow. See Publish a workflow (`building/publish-a-workflow`).

### Send the caller an SMS when it is done

Each SMS is sent from your own Africa's Talking account, which charges you for it.

**On the web**

1. Connect Africa's Talking on **Connections**. This is a second link, beside the USSD channel. See Connect each service (`building/connect-each-service`).
2. In the menu, add `notify` with `sms` set to true. Write your words in `completed` and `failed`, or leave them out.
3. Publish.

**What happens next:** the caller gets one SMS when the run ends. If Africa's Talking is not connected, the workflow's page says so before you publish: "The menu tells callers an SMS is coming, but Africa's Talking is not connected, or needs connecting again, so none can be sent." Connect it, or take the SMS out.

**To undo it:** take `notify` out and publish again.

### Make a new address

Do this if somebody else may have seen the address. **The old address stops at once, so callers cannot use your code until you finish.**

**On the web**

1. In **USSD channels**, press **Make a new address**.
2. You are asked "Make a new address? The one in use stops working at once, and people who dial get no answer until you give them the new one." Confirm.
3. Copy the new address into your Africa's Talking account.
4. Press **I have copied it**.

**What happens next:** calls work again once Africa's Talking has the new address.

**To undo it:** you cannot bring the old address back.

### Stop taking calls

**On the web**

1. In **USSD channels**, tick **Turned off: people who dial get no answer**.
2. Press **Save**.

To remove the link completely, press **Disconnect** and confirm. If you connect again later you get a new address.

**What happens next:** callers can no longer use the menu. Runs that have started go on. Callers are not told by Taskiem.

**To undo it:** take off the tick and press **Save**. The address stays the same. After **Disconnect**, connect again.

### If you are a customer: use the code

Use the dial pad of any phone. No app or internet is needed.

**On the web**

There is no web page for this. On your phone:

1. Dial the code, such as `*384*123#`.
2. Type the number of your choice, or the answer, and press send.
3. On any later screen, type **0** to go back one screen, or **00** to go to the start.
4. If the first screen says **0. Language**, type 0 there to choose your language.
5. On the last screen, read what you are asking for. Type **1** to confirm or **2** to cancel. The words beside them may differ.

**What happens next:** you see a message, which may have a reference, such as "Ref 4E21D99F". Keep it: the business can find your request with it. Nothing starts until you confirm. If the call drops before that, dial again.

**To undo it:** you cannot cancel on the phone once you have confirmed. Call the business.

## Every setting

### Who runs your code

- **What it does:** which company passes the calls to Taskiem.
- **Choices:** Africa's Talking.
- **Starts as:** Africa's Talking.
- **When you change it:** it cannot be changed; there is only one.
- **Who can change it:** an owner or an admin.
- **Where:** web, **Secrets & settings**, **USSD channels**.

### Environment for the code

- **What it does:** which copy of your workflows answers the calls. Once connected, it is called **Environment for africastalking**.
- **Choices:** your environments, such as prod and dev.
- **Starts as:** prod.
- **When you change it:** new calls go to the workflow published there.
- **Who can change it:** an owner or an admin.
- **Where:** web, **Secrets & settings**, **USSD channels**.

### Allowed addresses

- **What it does:** takes calls only from the computers you list. Ask Africa's Talking for the list.
- **Choices:** up to 32 addresses or ranges, one on each line.
- **Starts as:** empty: any address that carries the secret.
- **When you change it:** calls from any other address are refused. A wrong list stops your code.
- **Who can change it:** an owner or an admin.
- **Where:** web, **Secrets & settings**, **USSD channels**.

### Turned off: people who dial get no answer

- **What it does:** stops the code without losing the address.
- **Choices:** ticked or not.
- **Starts as:** not ticked.
- **When you change it:** it works once you press **Save**.
- **Who can change it:** an owner or an admin.
- **Where:** web, **Secrets & settings**, **USSD channels**.

**What a menu looks like**

This small menu has the four kinds of screen: a choice, a question, a confirm and an end.

```json
"trigger": {
  "type": "ussd",
  "config": {
    "service_code": "*384*123#",
    "max_chars": 160,
    "screens": [
      { "id": "main", "type": "menu", "text": "Umoja Cooperative",
        "options": [
          { "label": "Take out savings", "next": "amount" },
          { "label": "Help", "next": "help" } ] },
      { "id": "amount", "type": "input", "text": "Amount in naira",
        "input": "amount", "next": "confirm",
        "validate": { "type": "integer", "min": 500, "max": 50000 } },
      { "id": "confirm", "type": "confirm", "text": "Ask for N{{amount}}?" },
      { "id": "help", "type": "end", "text": "Visit our office, 9 to 4." }
    ]
  }
}
```

| Part | What it does | Limits |
| --- | --- | --- |
| `service_code` | The code this menu answers | Like `*384*123#`. One workflow for each code in an environment |
| `max_chars` | The most letters on a screen | 60 to 182. It is 182 if you leave it out. Use 160 in Nigeria |
| `start` | The first screen | The first in the list, if you leave it out |
| `screens` | The screens | Up to 50 |
| A `menu` screen | Words and numbered choices. With `input`, the choice is kept | 1 to 9 choices. Each choice has a `label` and `next`, and may have a `value` |
| An `input` screen | A question. What is typed is checked and kept under the `input` name | `validate` can hold `type` (text, number or integer), `min`, `max`, `min_length`, `max_length`, `pattern` and `when`. `error` holds your own words for a wrong answer |
| A `confirm` screen | Shows what was asked, with 1 for yes and 2 for cancel. Pressing 1 starts the run | `confirm_label`, `cancel_label` and `done` change the words. A menu needs at least one |
| An `end` screen | Last words. Nothing is started | |
| `when` on a choice | Shows the choice only if a condition is true, such as `=trigger.body.amount > 1000` | It can read only what the caller has answered so far |
| `{{amount}}` in a text | Puts in what the caller answered. `{{reference}}` puts in the reference | The reference works in `done` and in the SMS only |
| `notify` | The SMS at the end: `sms`, `completed`, `failed`, and `connection` when you have more than one | 160 letters each |

In the steps, `trigger.body` holds the answers and `trigger.caller.phone_number` holds the caller's number. A session lasts at most 4 minutes in Taskiem. The network may end it sooner, so ask few questions.

## Messages it sends

**On the caller's screen.** Your own words show on each screen. These are the words Taskiem adds, and you can change most of them:

| When | Words |
| --- | --- |
| Confirmed | "Thank you. Your request has been received. Ref: …" |
| Cancelled | "Cancelled. Nothing was done." |
| A wrong choice | "Invalid choice. Try again." |
| A wrong answer | "Invalid input. Try again." |
| Another screen before it | "0. Back" |
| More than one language is on | "0. Language" on the first screen, then "Choose your language:" |

Phone numbers and other private answers show with only the last four characters, such as `****4567`.

**By SMS, only if the menu asks for it.** The caller gets one:

| How the run ended | Words, unless you write your own |
| --- | --- |
| Done | "Your request … is complete." |
| Failed, stopped or could not start | "Your request … could not be completed." |
| Taskiem could not tell if a payment went through | "Your request … is being checked. We will let you know." These words cannot be changed |

An SMS that fails is not sent again.

**To you:** if an SMS the menu promised could not be sent, the owners get an alert, "A caller did not get their SMS", with the reference. Tell the caller yourself. It comes at most once a day for each menu. Each confirmed call is a run in **Activity**, marked `ussd:` and the reference.

## If something goes wrong

What a caller may see:

| What the caller sees | Why | What to do |
| --- | --- | --- |
| "This service is not available." | No workflow is published for that code. | Publish the workflow, and check the channel's environment. |
| "This service is busy. Please try again shortly." | Taskiem could not answer just then. | Dial again. |
| "Your session has expired. Please dial again." | It took too long. | Dial again. |
| "This session has ended. Please dial again." | That call is over. | Dial again. |
| "Too many requests from this number. Please try again later." | The same phone has called many times in a short while. | Wait, then dial again. |
| "Sorry, we could not take your request. Nothing was started. Please try again." | The request was not taken. | Dial again. |
| An error from the network | Africa's Talking cannot reach Taskiem, or was refused. | Check that it has the newest address, that the channel is not turned off, and that **Allowed addresses** is right. |

What you may see:

| What you see | Why | What to do |
| --- | --- | --- |
| "is not an address or range" | Something under **Allowed addresses** is mistyped. | Correct it, or leave the box empty. |
| "USSD service code" … "is already used by workflow" … | Two workflows have the same code in one environment. | Change the code, or stop the other workflow. |
| "The screen can reach 195 characters … the limit is 160." | The screen is too long, counting its choices and error line. | Shorten the words. |
| "cannot be reached from the start" | No choice leads to that screen. | Link to it, or remove it. |
| "no confirm screen: the menu could never start the workflow" | The menu has no place to press 1. | Add a confirm screen. |
| "Texts are plain ASCII and newlines (what every handset shows)." | You used ₦, a letter with marks or an emoji. | Write N5000, and plain letters. |
| "is not a property of the workflow's inputs schema" | The menu asks for something the workflow does not expect. | Add it under `inputs`. |
| "requires" … "but no screen collects it" | The workflow needs something the menu never asks. | Add a question. |

## What it does not do

- It does not give you a code. You get one from Africa's Talking.
- It does not take payment. The caller can only ask for something. A step in the workflow does the rest.
- It works with no other company than Africa's Talking today.
- It cannot send pictures, links to press or long text.
- The caller cannot type `*` in an answer.
- It does not translate your own words. Only the words Taskiem adds change with the language.

## Questions people ask

**Does the caller pay to dial?**
That depends on the network and on your deal with Africa's Talking. Taskiem does not charge the caller.

**Can I have two menus?**
Yes, one workflow for each code. One code can have only one workflow in an environment.

**How do I practise before customers dial?**
Set the channel to **dev**, and publish the workflow there. Africa's Talking has its own way to try a code. Turn it back to **prod** when you are ready.

**What if the caller's phone cuts off after pressing 1?**
The request was taken. Dialling again and confirming makes a second request, so look in **Activity** first.

**Can the menu show a customer's balance?**
No. The screens show your words and what the caller typed. A step can send the balance by SMS afterwards.

## Related

- What starts a workflow (`building/what-starts-a-workflow`): every other way to start one.
- Code and JSON (`building/code-and-json`): the tabs where the menu is written.
- Publish a workflow (`building/publish-a-workflow`): making the menu live.
- Connect each service (`building/connect-each-service`): Africa's Talking for the SMS.
- Environments (`building/environments`): what prod and dev are.
- Activity (`building/activity`): finding a caller's request.
- Forms (`building/forms`): an easier way for customers with internet.
- Settings for the whole business (`settings/business-settings`): turning on the technical parts.
