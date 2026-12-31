---
id: you/their-tools
title: Their tools
area: you
also_called: [business tools, a business's tools for customers, order status tool, track my order tool, ask the business for something, extra buttons in the chat, forms in the chat, mini app, wetin be their tools, yes ask them, reference number]
for: [customer, owner, staff]
who_can_see: [everyone]
who_can_change: [everyone]
needs: []
on: [web, phone]
sources: [web/src/pages/PersonTools.tsx, web/src/pages/PersonChats.tsx, web/src/pages/MadeToolSheet.tsx, web/src/lib/personchat.ts, web/src/lib/theirRuns.ts, web/src/lib/toolanswer.ts, mobile/lib/chat/my_chat_tools.dart, mobile/lib/chat/my_chat_their_tools.dart, api/tools_customers.go, api/tools_customers_door.go]
verified: 081b02417
---

# Their tools

## What it is

**Their tools** are extra things a business lets its customers ask for in the chat. You pick one, fill in a short form and say yes. The answer comes into the chat by itself.

Each business makes its own. One may have "Where is my order". Another may have "Ask for a price list". Many have none.

This is on **You**, your own side of Taskiem, not in a business.

Example: Tolu opens **Where is my order** at Ada's Kitchen and types AD-YDDYBC. A card comes back: "On its way".

## When to use it

- You want a quick answer without waiting for a person.
- You see **Their tools** in a chat and wonder what it is.
- A tool did not finish, or says you tried too many times.

## Words you will see

- **Their tools**: the part of the tools list that the business made.
- **Next**: shows you what you are about to ask. Nothing is sent to do yet.
- **Yes, go ahead** (web) or **Yes, ask them** (phone): this starts it.
- **Working on it**: the answer is not ready.
- **Reference**: 8 letters and numbers to tell the business if you need help. Each answer has its own.

## Where to find it

- **Web:** if you are in a business, press its name at the top of the menu, and under **Switch to** press **You**. Press **Chats**, then the business. Beside the message box, press the four squares, **Open tools**, and look under **Their tools**.
- **Phone:** if you are in a business, tap **Chats**, the three dots, **Switch to You or a business**, then **You**. Tap **Chats**, then the business. Tap the four squares beside the message box, and look under **Their tools**.
- **Chat:** no. You cannot start one by typing in the Taskiem app. Some businesses also offer their tools on their own WhatsApp number: send it the word `menu`.

If you do not see **Their tools**, this business offers none.

## Who can use it

Any customer who has a chat with the business, unless the business blocked them. If you own a business or work in one, you use other businesses' tools the same way, on **You**.

## How to

### Use one of their tools

**On the web**

1. In the chat, open the tools. Under **Their tools**, press the one you want.
2. Fill in the form. A star marks what you must fill in. Press **Next**.
3. Read "Check what you're asking for, then say yes." **Back** lets you change it.
4. Press **Yes, go ahead**.

**On the phone**

1. In the chat, open the tools. Under **Their tools**, tap the one you want.
2. Fill in the form. What you may leave empty says "(optional)". Tap **Next**.
3. Check it. **Change** takes you back.
4. Tap **Yes, ask them**.

**What happens next:** the form closes and a card appears in the chat. It says it is working on it, then shows the answer and often a reference. What the tool does with your answers is up to the business.

**To undo it:** you cannot stop it after you say yes. Write to the business in the chat. Before you say yes, close the form and nothing happens.

### Press a button on an answer

**On the web**

1. On the answer, press the button, such as **Track it**.
2. Another of their tools opens, already filled in. Check it and press **Next**.
3. Press **Yes, go ahead**.

**On the phone**

1. On the answer, tap the button.
2. Another of their tools opens, already filled in. Check it and tap **Next**.
3. Tap **Yes, ask them**.

**What happens next:** a new answer comes into the chat. The button only opens the form. Nothing starts until you say yes. A button works for 7 days.

**To undo it:** close the form before you say yes.

## Every setting

There is nothing to set up. The business decides which tools it offers and what they ask.

## Messages it sends

The answer shows on a card in the chat, only to you. It sends you no text message or email.

| What the card says | Where | What it means |
| --- | --- | --- |
| "Working on it…" | Web | It has started |
| **Working on it**, "The answer shows here when it's ready." | Phone | It has started |
| "waiting on" and the business's name | Phone | Somebody at the business must do something first |
| "Done." | Both | It finished. This tool gives no other answer |
| "It did not finish." | Web | It failed. Try again, or write to the business |
| **Didn't go through** | Phone | It failed. Try again, or write to the business |

## If something goes wrong

| What you see | What it means and what to do |
| --- | --- |
| "Some answers do not fit:" and the box, such as "Order number is missing" | That box is empty or wrong. Fill it in and try again. |
| "Too many tries just now. Try again in a while." (web), or "Too many requests just now. Try again later." (phone) | You can use this business's tools 3 times one after another. After that you get one more use every 20 minutes. So after an hour of waiting you have 3 again. If you cannot wait, write to the business. |
| "This business is busy right now. Try again later." | Too much is going on at the business. Try later. |
| "This can't be done from here. Ask them here in the chat." | The tool cannot be used by customers now. Write to the business. |
| "This isn't available any more." | The business took the tool away. |
| "That confirmation has expired; start the tool again" | You waited more than 10 minutes to say yes. Start again. |
| "The tool changed since you started it; start it again" | The business changed it while you were filling it in. Start again. |
| "You blocked" the business. "Unblock them to use this." | Press **Unblock**, then try again. |
| "This business is not taking messages from you." | The business blocked you. |

**I said yes and the network went.** Look in the chat for the card before you try again.

**The answer is wrong.** Taskiem does not write the answer. Tell the business.

**My answers are gone on another computer or phone.** The cards are kept only on the browser or phone where you asked. Signing out removes them in a browser.

## What it does not do

- It never takes money from you and never sends money.
- You do not talk to a person in it. To talk to a person, write in the chat.
- The answers are not shown on your other devices.
- You cannot make tools here. A business makes its own: its owners, admins and builders do it in the business, not on **You**. See Your own tools (`chat/your-own-tools`).
- There is no list of all businesses' tools. Look in each chat.

## Questions people ask

**Is it safe to fill in?** The business gets what you type. Never type a password, a PIN or a code in a tool, whatever it says.

**Why does one shop have it and another not?** Each business chooses. If you see none, write to the business.

**Do I pay to use it?** No. Taskiem does not charge you for it.

**Can I see where my order is without a tool?** Yes. On **You**, open **Orders**.

**It has been working on it for a long time. What do I do?** Somebody at the business may need to act. Write to the business, with the reference.

**What will this tool do with my details?** The business decides. Ask it in the chat before you say yes.

**Where can I get help?** For the tool, the business. For Taskiem itself: on **You**, open **Settings**, go to **Help**, and ask a person at Taskiem.

## Related

- Chat with a business (`you/chat-with-a-business`): write to a person there.
- Your orders (`you/your-orders`): see your orders and where they are.
- Order in a chat (`you/order-in-a-chat`): buy from the business.
- Your own tools (`chat/your-own-tools`): tools for the people in your own business.
