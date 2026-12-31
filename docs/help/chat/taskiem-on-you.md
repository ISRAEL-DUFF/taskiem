---
id: chat/taskiem-on-you
title: Taskiem's chat on You
area: chat
also_called: [personal Taskiem chat, my own Taskiem chat, Taskiem without a business, chat for myself, You chat, my balance in chat, my account number, send money by typing, "That is for a business", personal side chat, chat with Taskiem as a person]
for: [person, owner, staff]
who_can_see: [person]
who_can_change: [person]
needs: []
on: [web, phone]
sources: [api/you_chat.go, api/chat_actions.go, api/chat_menus.go, api/chat_understand.go, api/chat_voice_note.go, api/whatsapp_voice.go, api/voice_commands.go, api/you_wallet.go, engine/lang/messages/en.json, web/src/pages/You.tsx, web/src/pages/TaskiemChat.tsx, web/src/pages/ChatMenu.tsx, web/src/pages/Wallet.tsx, web/src/lib/taskiemvoice.ts, mobile/lib/chat/you_taskiem.dart, mobile/lib/chat/taskiem.dart, mobile/lib/chat/menu_card.dart, mobile/lib/chat/voice_note_card.dart, mobile/lib/chat/chats.dart, mobile/lib/screens/you.dart, mobile/lib/screens/switcher.dart]
verified: 32c4c5d3b
---

# Taskiem's chat on You

## What it is

**You** is your own side of Taskiem, away from any business. It has its own chat with Taskiem. There you type to see your own balance, send your own money, buy airtime, and find your own saved things.

You do not need a business to use it. If you have a business, this chat is separate from your business's chat with Taskiem. Nothing you do here goes into a business's records.

Only you see this chat.

## When to use it

- You want your own balance or account number.
- You want to send money to your mother or a friend from your own wallet.
- You want to save a person's account or phone number for yourself.
- You typed a sale and Taskiem said "That is for a business."

## Words you will see

- **You**: your own side of Taskiem, with **Chats**, **Wallet**, **Orders** and **Discover**.
- **Wallet**: your own Taskiem wallet, with its own account number. It is not your business's wallet.
- **Saved things**: people, accounts and numbers you keep under a short name, such as `@mum`.
- **Smarto**: one name for everything you know about somebody.
- **Topics**: the menu of what this chat can do: **Pay**, **Smarto** and **Saved things**.
- **Check and pay**: the button on a payment Taskiem has made ready. Nothing has been paid yet.
- **Start something**: opens the page to start a business of your own.

## Where to find it

- **Web:** press the name of your business at the top of the menu and choose **You**. Then press **Taskiem**, at the top. If you have no business, you are on **You** already.
- **Phone:** in a business, open the **Chats** tab, tap the three dots, then **Switch to You or a business**, then **You**. On **You**, tap **Taskiem** at the top of **Chats**. If you have no business, you are on **You** already.
- **Chat:** it is not on WhatsApp, Telegram or Slack. It is only on the web and in the phone app.

## Who can use it

Everybody with a Taskiem account, for themselves. Roles in a business change nothing here. An owner cannot see a staff member's chat on **You**.

You can use the chat before you open a wallet. But your balance, your account number, sending money and buying airtime need your own wallet first. The Taskiem wallet and voice notes may not be on yet for everybody.

## How to

### See your balance or your account number

**On the web**

1. Open **You**, then **Taskiem**.
2. Type `balance` and press Enter. Taskiem answers "Your Taskiem wallet holds ₦500,000 now."
3. For the account number people can pay into, type `my account number`.

**On the phone**

1. On **You**, tap **Taskiem**.
2. Type `balance`, or `my account number`, and send it.

**What happens next:** the answer comes in the chat. The account number comes with the bank and the name on it. You can copy the message and send it to who is paying you.

**To undo it:** nothing to undo. Asking changes nothing.

### Send money or buy airtime by typing

Money you send cannot be called back. Check the name before you confirm.

**On the web**

1. Type how much and to whom: `send 5k to @mum`, or `send 5k to 0123456789 gtbank`.
2. For airtime, always add the phone number: `recharge 500 MTN to 08031234567`.
3. Taskiem shows a card, such as "Ready to pay ₦5,000 to Mum". Read it, then press **Check and pay**.

**On the phone**

1. Type the same words in the chat, and send them.
2. Read the card, then tap **Check and pay**.
3. Or tap **Attach**, then **Send money** or **Pay a bill**.

**What happens next:** nothing leaves your wallet until you confirm on the payment's own page. If you do not confirm, nothing is paid. Never give your PIN, a password or a code to anybody, Taskiem included. Send money from You (`you/send-money`) explains the rest.

**To undo it:** before you confirm, leave the card alone. After the money has gone, it cannot be undone in Taskiem.

### Save somebody's details for yourself

**On the web**

1. Type `save`, a short name, two dots and the details: `save mum: GTBank 0123456789`.
2. Read what Taskiem will save, then press **Save**.
3. Next time, type `@mum` to see it.

**On the phone**

1. Type the same words in the chat, and send them.
2. Tap **Save**.

**What happens next:** Taskiem says "Saved as @mum. Type @mum any time to call it up." It goes in your own saved things, which only you see. The person is not told.

**To undo it:** before you save, press **Cancel**. After that, take it off your saved things: see Saved things (`paying/saved-things`).

### Do something from the menu

**On the web**

1. Type `menu`, or `help`.
2. Press **Pay**, **Smarto** or **Saved things**.
3. Press what you want, such as **Save something**. A form opens beside the chat.
4. Fill the form and press its button.

**On the phone**

1. Type `menu` and send it.
2. Tap a topic, then what you want.
3. Fill what it asks and tap the button.

**What happens next:** what you filled goes into the chat as your message, and Taskiem answers it. **Save something** still asks you to press **Save**. **Pay someone** still asks you to check and confirm.

**To undo it:** to leave a menu without choosing, press the ✕ on it, **Close this menu**. It becomes one line: "Closed, nothing done". Type `menu` to get a new one.

### Send a voice note, and delete its recording

**On the web**

1. When the box is empty, press the microphone, **Record a voice note**. Speak, then send it.
2. To delete the recording later, open the menu on your voice note and press **Delete the recording**. Then press **Delete**.

**On the phone**

1. When the box is empty, hold the microphone beside it and speak. Let go to send. To throw it away, slide left before you let go.
2. To delete the recording later, hold your voice note and tap **Delete the recording**. Then tap **Delete recording**.

**What happens next:** Taskiem turns your voice into words, then reads them as if you typed them. It keeps the recording for 90 days so that you can play it. If you delete it, your note stays in the chat but nobody can play it again.

**To undo it:** a deleted recording cannot be brought back.

### Type words this chat understands

**On the web**

Type one of these in the box and press Enter.

**On the phone**

Type one of these in the box and send it.

Capital letters do not matter.

| Type this | What Taskiem does |
| --- | --- |
| `balance`, `my balance`, `check my balance`, `how much do i have`, `how much is in my wallet` | Tells you what your own wallet holds. |
| `my account number`, `account number`, `pay me`, `my wallet number` | Gives your wallet's account number, bank and name. |
| `send 5k to @mum`, `pay @mum 5k`, `transfer 5k to @mum` | Makes a payment ready for you to check. |
| `send 5000 to @mum for school fees` | The same, with what it is for. |
| `send 5k to 0123456789 gtbank` | Checks the name with the bank and makes the payment ready. |
| `recharge 500 MTN to 08031234567`, `buy 1k airtime for 08031234567` | Makes airtime ready for you to check. |
| `buy 1GB data for 08031234567` | Makes data ready for you to check. |
| `pay 5k electricity for meter 45012345678` | Asks which electricity company, then goes on. |
| `save mum: GTBank 0123456789` | Reads it back and asks you to **Save**. |
| `@mum` | Shows what you saved as `@mum`. |
| `what's @bola's account number` | Gives the last four digits. The full number is with your saved things. |
| `smarto` | Shows your Smartos. |
| `my reminders` | Shows the saved dates you asked to be told of. |
| `my orders`, `where is my order` | Tells you to look in **Orders**, on **You**. |
| `menu`, `help`, `topics` | Shows the topics. |
| `cancel`, `stop` | Leaves the question Taskiem is asking. |

These did not work when we tried them. If Taskiem's AI reading is on, it may understand some of them.

| If you type | What happens | Do this |
| --- | --- | --- |
| `recharge N500 MTN` | "Sorry, I did not understand that." | Add the phone number: `recharge 500 MTN to 08031234567`. |
| `send @mum 5k` | "Sorry, I did not understand that." | Put the amount first: `send 5k to @mum`. |
| `send 5k to mum` | It asks "Who is mum?" | Type `@mum`, with the @. |
| `wetin be my balance` | "Sorry, I did not understand that." | Type `balance`. |
| `sold 2 rice`, `who owes me`, `my tasks` | "That is for a business. Start something to have one." | Open your business's own chat with Taskiem. |
| `remind me tomorrow at 10 to call Bisi` | "Sorry, I did not understand that." | Reminders here are for dates in your saved things. In a business's chat these words work. |

**What happens next:** Taskiem answers in the chat. Money goes only after **Check and pay**, and details are kept only after **Save**.

**To undo it:** type `cancel` while Taskiem is asking you something.

## Every setting

This chat has no settings of its own.

## Messages it sends

Taskiem answers only you, in this chat. Nothing you type here sends a message to another person.

## If something goes wrong

| What you see | What it means | What to do |
| --- | --- | --- |
| "Open your Taskiem wallet first: Wallet, on You." | You have no wallet of your own yet. A business's wallet does not count here. | Open **Wallet** on **You** and press **Open my wallet**. |
| "Not prepared: Open your Taskiem wallet first." | You asked to send money before you have a wallet. Nothing was paid. | Open **Wallet** on **You** and press **Open my wallet**. Then type it again. |
| "Your wallet's account number is not ready yet: open Wallet, on You, and press Finish." | The wallet is open, but the bank has not given it a number. | Open **Wallet** and press **Finish**. |
| "We could not get your balance just now. Please try again in a few minutes." | The balance could not be read. Your money has not changed. | Wait, then type `balance` again. |
| "Your Taskiem wallet is on hold: nothing can be paid or bought from it for now. Write to Taskiem's support to know why." | Money cannot leave the wallet now. | Type `talk to a person` in this chat, or open **Help**. |
| "Your Taskiem wallet is closed: nothing can be paid or bought from it." | The wallet is closed. | The rest of the chat still works. |
| "That is for a business. Start something to have one." | You typed business work, such as a sale. | If you have a business, go to it and type it in its own chat with Taskiem. On the web, press the name at the top of the menu and choose the business. On the phone, tap the three dots on **Chats**, then **Switch to a business**. If not, press **Start something**. |
| "Airtime and data aren't available on Taskiem yet: nothing was bought." | Airtime is not on, or you have no wallet of your own yet. | Open your wallet first. If it still says this, airtime is not on yet. |
| "Taskiem does not read photos here. Type what you want instead." | You sent a photo on the web. It was not sent. | Type the details. |
| "Photos are not read here. Write it instead." | You sent a photo on the phone. It was not sent. | Type the details. |
| "Tap Save to keep it as @bola, or Cancel." | Taskiem is still waiting for an earlier answer. | Press **Save** or **Cancel**, then type your new message. |
| "Who is mum? Send their account number and bank" again and again | Taskiem is waiting for that answer, and did not see one or a new request in your words. | Type `@mum`, or their account number and bank. To leave it, type `cancel`. |
| "Voice notes are not available here yet. Please type your message." | Voice notes are not on. | Type it. |
| "Please type your answer: voice notes only start something new." | Taskiem was asking you something when you sent the voice note. | Type the answer, or type `cancel` first. |

## What it does not do

- It does not record sales, stock, invoices, tasks or anything else of a business.
- It does not read photos, not even of an account number.
- It does not show where your order is. **Orders**, on **You**, does.
- It does not pay by itself. You always confirm.
- It is not on WhatsApp, Telegram or Slack.

## Questions people ask

**Why does it say my balance needs a wallet, when my business has one?** This chat reads only your own wallet. For the business's money, open the business and use its chat or its **Wallet**.

**Do I need a business to use this chat?** No. A Taskiem account is enough.

**Can my boss see what I type here?** No. Only you see it.

**I sold something. Can I type it here?** No. Open your business first, then **Chat**, then **Taskiem**.

**If I save `@mum` here, will my staff see it?** No. It goes in your own saved things, which only you see.

**I fit send my friend account number as photo?** No, not here. Type it: `send 5k to 0123456789 gtbank`.

**I pressed the ✕ on the menu. Did I lose something?** No. Nothing was done. Type `menu` for a new one.

**It keeps asking the same thing. How do I get out?** Type `cancel`. Or type a new request, such as `balance`: Taskiem leaves the question and does that.

## Related

- Talking to Taskiem (`chat/talking-to-taskiem`): the chat for your business's work.
- Menus (`chat/menus`): how menus and forms in the chat work.
- Your side of Taskiem (`you/your-side`): everything else on **You**.
- Your wallet (`you/your-wallet`): open it, add money, take money out.
- Send money from You (`you/send-money`): confirm a payment, and what happens after.
- Your orders (`you/your-orders`): see where an order is.
- Start a business (`you/starting-a-business`): what **Start something** opens.
- Saved things (`paying/saved-things`): change or remove what you saved.
- Smartos (`paying/smartos`): one name for everything about a person.
- Reminders for saved dates (`paying/reminders`): be told on a saved date.
- Voice notes (`voice/voice-notes`): more on recording.
