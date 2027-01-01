---
id: chat/talking-to-taskiem
title: Talking to Taskiem
area: chat
also_called: [Taskiem chat, ask Taskiem, chat with Taskiem, assistant, type a sale, commands, what can I type, Taskiem did not understand me, Yes or No, shall I do it, which one, WhatsApp messages, Telegram, Slack, record by typing]
for: [owner, staff]
who_can_see: [owner, admin, shift_manager, cashier, builder, operator, approver, auditor, viewer]
who_can_change: [owner, admin, shift_manager, cashier, builder, operator, approver, auditor, viewer]
needs: []
on: [web, phone, chat]
sources: [api/chat_history.go, api/whatsapp_chat.go, api/chat_menus.go, api/chat_actions.go, api/chat_understand.go, api/chat_window.go, api/chat_diary.go, api/chat_changes.go, api/chat_tables_files.go, api/chat_tool_requests.go, api/chat_tools.go, api/chat_everyday.go, api/chat_everyday_answers.go, api/chat_expense.go, api/chat_said.go, api/chat_voice_note.go, api/staff_tasks.go, api/whatsapp_storefront.go, api/datatables_rows.go, engine/notices/notices.go, engine/access/access.go, engine/lang/messages/en.json, engine/lang/intents/en.json, web/src/pages/TaskiemChat.tsx, web/src/pages/ChatComposer.tsx, web/src/pages/ChatMenu.tsx, web/src/pages/RequestChip.tsx, web/src/pages/AttachMenu.tsx, web/src/pages/Tables.tsx, web/src/lib/intents.ts, web/src/lib/notifications.ts, mobile/lib/chat/taskiem.dart, mobile/lib/chat/menu_card.dart, mobile/lib/chat/composer.dart, mobile/lib/chat/attach_tray.dart, mobile/lib/chat/table_tool.dart]
verified: 32c4c5d3b
---

# Talking to Taskiem

## What it is

Taskiem has its own chat in your business. You type what happened, or what you want to know, and Taskiem does it or answers. `sold 3 jollof rice 9,000 cash` records a sale. `who owes me` shows your debtors.

Before it saves something, Taskiem nearly always reads it back and waits for your **Yes**.

The chat is yours alone. Each person on the team has their own, and nobody else sees it, not even the owner. What you record goes into the business's own records, where others can see it.

If you also write to Taskiem on WhatsApp, Telegram or Slack, it is the same conversation. Those messages show in this chat too.

## When to use it

- A customer has just paid and you want to write the sale in a few seconds.
- You bought fuel and want it in the books.
- You want one fact now: how many bags are left, who owes you, what you sold today.
- You want to give somebody a task.
- You do not know where a thing is in the menu.

## Words you will see

- **Ask Taskiem**: the words in the empty box. On the web it says "Ask Taskiem, or @ to tag" when **Chat tools** is on.
- **Yes**, **No**, **Cancel**: buttons under a question. Typing `yes`, `no` or `cancel` does the same.
- "Shall I do it?": Taskiem has read back what you want and waits for you.
- **Change**: puts one detail right before you say **Yes**.
- **skip**: a word that leaves out an answer Taskiem does not need.
- **same**: a word that keeps the answer you gave before.
- **typing…**: Taskiem is working on its answer.
- "on WhatsApp": you wrote this message on WhatsApp.
- **Topics**: the menu of things you can do. A menu you left alone becomes one line, such as "Topics · Not used".
- **Chat tools**: a switch for your whole business. It starts off for a new business.

## Where to find it

- **Web:** in the menu, choose **Chat**, then **Taskiem** at the top of the list. The box is at the bottom.
- **Phone:** tap the **Chats** tab, then **Taskiem** at the top.
- **Chat:** on WhatsApp, Telegram or Slack, write to Taskiem there. Your own number or account must be linked first: see Link your WhatsApp (`settings/link-whatsapp`).

## Who can use it

Everyone on the team who has **Chat**. Gate staff and field sales staff do not have it.

Taskiem does for you only what your role lets you do. The same words can work for the owner and be refused for a cashier:

| You ask to | A cashier | A shift manager | Owner or admin |
| --- | --- | --- | --- |
| Record a sale, or stock that came in | Yes | Yes | Yes |
| See orders, debtors and the day's sales | Yes | Yes | Yes |
| Record money spent, cash in or cash out | No: "You cannot record money in" your business | Yes | Yes |
| Record a debt or a payment | No: "You cannot record debts or payments" | Yes | Yes |
| Send an invoice | No: "You cannot make invoices" | Yes | Yes |
| Change a price, hide a product, add a product | No: "Your role in" your business "does not include this. Ask an owner or an admin." | No, the same words | Yes |

It also depends on the parts your business uses. An owner turns them on and off in **Settings**, **What your business uses**.

WhatsApp, Telegram, Slack and voice notes may not be on yet for every business.

## How to

### Ask Taskiem for something

**On the web**

1. In the menu, choose **Chat**, then **Taskiem**.
2. Type what you want in the box, such as `sold 2 jollof rice cash`.
3. Press **Enter**, or the arrow.

**On the phone**

1. Tap the **Chats** tab, then **Taskiem**.
2. Type what you want in the box.
3. Tap the arrow.

**In chat**

Send Taskiem the same words on WhatsApp, Telegram or Slack.

**What happens next:** a question is answered at once. For something to save, Taskiem reads it back, such as "Sold 2 plates Jollof rice for ₦7,000, in cash?", with **Yes** and **Cancel**. If Taskiem does not understand, it says "Sorry, I did not understand that." and shows the topics to pick from.

**To undo it:** a message you sent cannot be taken back. What it recorded can often be undone, but not by typing. Type `undo` and Taskiem tells you where: a sale in **Stock**, money in **Money**, a debt in **Customers**.

**How to write it**

- Capital letters, extra spaces and a question mark or full stop at the end do not matter.
- Write how many in figures or in small numbers in words: `sold 2 jollof rice cash` or `sold two jollof rice cash`.
- Write money as `45,000`, `45000`, `45k`, `1.5k`, `₦7,000` or `N7,000`.
- Spell the names of your goods as you saved them. If you type `sold 2 jolof rice 7000 cash`, Taskiem says "Not in your products yet: jolof rice. The money is recorded; no stock is counted for it." Cancel, and type it again.
- Say one thing in each message.
- Do not start a message meant for Taskiem with a linked business's `@` name. With **Chat tools** on, that message is sent to them. If their name comes later in the message, Taskiem asks who it is for.

If Taskiem's AI reading is on for your business, it also understands words that are not in the list below. It then shows what it understood, "I think you mean", and asks "Shall I do it?" It looks back at the last 15 minutes of your chat, at most 10 messages, so `they paid 17,000` can follow the customer's name. It may not be on yet for every business.

**Examples that work**

| Type this | What Taskiem does | Explained in |
| --- | --- | --- |
| `sold 3 rice 45,000 cash` | Asks, then records the sale | Recording sales (`stock/recording-sales`) |
| `I just sold 2 plates of jollof rice for 7k cash` | The same | Recording sales (`stock/recording-sales`) |
| `I don sell 2 jollof rice cash` | The same, at your saved price | Recording sales (`stock/recording-sales`) |
| `sold 2 parfait 5k and 3 jollof rice 9k transfer` | One sale of two things | Recording sales (`stock/recording-sales`) |
| `how did we do today`, `sales yesterday` | The day's sales, against the same day last week | Cards that need you (`chat/cards-that-need-you`) |
| `wetin we sell today`, `who sold the most today` | What sold, or who sold most | Recording sales (`stock/recording-sales`) |
| `how much profit did we make this month` | What came in, less what went out | Spending by label and profit (`money/spending`) |
| `add 50 cartons of Indomie at 8,500` | Asks, then adds them to your stock | Goods in and corrections (`stock/goods-in-and-corrections`) |
| `we received 10 bags of rice` | Asks which rice, then adds it | Goods in and corrections (`stock/goods-in-and-corrections`) |
| `2 moi moi got spoilt`, `jollof rice don finish` | Asks, then corrects the count | Goods in and corrections (`stock/goods-in-and-corrections`) |
| `how many jollof rice do we have left`, `stock indomie` | How many are left | The Stock page (`stock/stock-page`) |
| `what is low` | What to buy again | Running out (`stock/running-out`) |
| `how much is jollof rice`, `price of jollof rice` | Your price | Products (`shop/products`) |
| `change the price of jollof rice to 3600` | Asks, then changes it | Products (`shop/products`) |
| `any new orders?`, `orders today` | Your open orders, or today's | The Orders page (`orders/orders-page`) |
| `who owes me`, `who dey owe me` | Your debtors | Debtors (who owes you) (`invoices/who-owes-you`) |
| `how much is Funmi owing` | What one customer owes | Debtors (who owes you) (`invoices/who-owes-you`) |
| `Bisi owes 5,000` | Asks which Bisi, then writes the debt | Debtors (who owes you) (`invoices/who-owes-you`) |
| `Funmi don pay 5k` | Asks cash or transfer, then records it | Debtors (who owes you) (`invoices/who-owes-you`) |
| `remind everyone who owes me` | Shows who will be told, then asks | Debtors (who owes you) (`invoices/who-owes-you`) |
| `spent 12,000 on diesel`, `I paid 15k for fuel today` | Shows a card to check, then saves it | Cash and expenses (`money/expenses`) |
| `cash in 20,000 till`, `cash out 3,000 float` | Asks, then writes it in your money log | Cash and expenses (`money/expenses`) |
| `wetin I spend this week` | What you spent, by kind | Spending by label and profit (`money/spending`) |
| `invoice Chidi 25,000 for 5 bags of rice` | Asks for Chidi's number or email, then asks before sending. With the number in the words, `invoice Chidi 0803 123 4567 25,000 for 5 bags of rice`, it only asks before sending | Sending an invoice (`invoices/send-an-invoice`) |
| `which invoices have not been paid?` | Your unpaid invoices | Sending an invoice (`invoices/send-an-invoice`) |
| `@Tunde count the float by 7am`, `tell Tunde to wash the van by 5pm` | Asks, then gives them the task | Give a task (`team/give-a-task`) |
| `remind me tomorrow at 10 to call Bisi` | Asks, then sets the reminder | Words that work (`chat/words-that-work`) |

**What people type that does not work**

| Typed | What happens | Type this instead |
| --- | --- | --- |
| `undo` | "I can't undo by typing. Open it and undo it there" | Open the sale, the money or the debt |
| `record a sale` | Not understood | `sold` with the goods, the amount and how they paid, or `menu`, then **Sales** |
| `jollof rice`, or `2 jollof rice` alone | Not understood | `how much is jollof rice`, `stock jollof rice` or `sold 2 jollof rice cash` |
| `we need rice` | Not understood | `what is low`, or `order from` and your supplier's name |
| `sold 3 rice cash`, when many goods have "rice" in the name | "More than one item matches" | The full name of the item |
| `ok` after a sale | The question comes again | `yes` |

### Say Yes or No to what Taskiem read back

Read the message before you say **Yes**. Some answers send a message to a customer or a member of staff, and that cannot be called back.

**On the web**

1. Read what Taskiem wrote: the goods, the amount, the name and how they paid.
2. Press **Yes** if it is right. Press **No** or **Cancel** if it is not. You can type `yes`, `no` or `cancel` instead.

For money you spent, you get a card and not a question. Press the button on the card to save it, or type `yes` while it is the last message.

**On the phone**

1. Read what Taskiem wrote.
2. Tap **Yes**, **No** or **Cancel**, or type the word.

For money you spent, save it from its card.

**In chat**

On WhatsApp, Telegram and Slack, tap the button or send `yes`, `no` or `cancel`.

**What happens next:** after **Yes**, Taskiem does it and says so, such as "Recorded S-7KM2QX: 1 bowl Moi moi, ₦1,000 in cash." After **No**, it says "Nothing was changed.", "Not recorded." or "Cancelled."

Most questions wait 30 minutes for you. A task or a reminder waits 15. After that, a `yes` does nothing.

If you type something new while Taskiem waits, such as `balance` or another sale, Taskiem leaves the question and does the new thing. It says "I left what I asked you before. Nothing was done for it." Some questions keep waiting: a menu's form, a workflow's questions, setting up a shop and counting the shelf. To leave any question, send `cancel`.

A few words act at once, with no question, such as `in` and `out` for your shift. Words that work (`chat/words-that-work`) says which.

**To undo it:** before you answer, send `cancel`. After **Yes**, open the thing Taskiem made and undo it there. On a card for money spent, `cancel` answers "Nothing to cancel." Send `no`, or leave the card: nothing is recorded until you save it.

### Choose which one you meant

If two things or two people have nearly the same name, Taskiem shows a list with numbers: "More than one matches. Which one?"

**On the web**

1. Read the list.
2. Type the number, such as `1`, and send it. For goods, you can type the full name on the list instead.
3. Read what Taskiem says next, and press **Yes**.

**On the phone**

1. Type the number and send it.
2. Read what Taskiem says next, and tap **Yes**.

**In chat**

Send the number. On WhatsApp and Telegram, some lists have buttons you can tap instead.

**What happens next:** Taskiem goes on with the one you chose. For a person, the list ends with "Someone new". Choose it when none of them is the right person, and Taskiem asks for their phone number.

If it is none of them, send `no` or `cancel`. If you type a new request instead, Taskiem leaves the list.

**To undo it:** send `cancel`. Nothing is saved.

### Change a detail before you say Yes

Some questions look like this: "Add a rider: Musa. Shall I do it?" with **Yes**, **Change** and **No**. You see them most on WhatsApp, Telegram and Slack, where Taskiem asks for one detail at a time. On the web and the phone you usually fill in a form instead.

**On the web**

1. Press **Change**, or type `change`. A menu comes, with what you were doing at the top, such as **Add a rider: Musa**.
2. Press it. A form opens with what you said already in it.
3. Put the detail right, and press the button at the bottom.

**On the phone**

1. Tap **Change**. A menu comes, with what you were doing at the top.
2. Tap it. The form has what you said.
3. Put the detail right and tap the button at the bottom.

**In chat**

1. On WhatsApp, Telegram or Slack, tap **Change**. Taskiem says "Let's change it." and asks each question again.
2. For each one, it shows what you said: "Now: Musa. Send same to keep it." Send `same` to keep it, or the new answer.
3. Read what it says at the end, and tap **Yes**.

**What happens next:** the form's button saves at once, with no other question. In chat, nothing is saved until you say **Yes**.

A question that has no **Change**, such as one about a sale, cannot be changed. Send `cancel` and type it again.

**To undo it:** close the form, or send `cancel`.

### Open a form filled in from your words

This saves typing in a form. It works for a new price, stock that came in, a new service, and an order from a linked business. **Chat tools** must be on. Anyone who may change stock can use it for stock. The other three are for an owner or an admin.

**On the web**

1. In your chat with Taskiem, write one of these in the box and do not send it:
   - `change the price of jollof rice to 3600`
   - `20 indomie came in`, or `received 20 indomie`
   - `add a service: rice milling, 30 min, 2500`
   - `accept order` and the number of a linked business's order
2. Over the box you see **Open the form, filled in**, and what it will do.
3. Check the name of the item. If you wrote only part of a name, it can pick another item. With **Jollof rice** and **Rice, 25kg bag** in stock, "20 bags of rice came in" picks Jollof rice.
4. Press it. The form opens with your words in it.
5. Check it and press the button at the bottom, such as **Save changes**.

**On the phone**

This is not on the phone. Send the words for a price or for stock, and Taskiem asks for your **Yes**. Accept an order in the **Orders** tab.

**In chat**

Send the words for a price or for stock. Taskiem reads them back and asks for your **Yes**. An order from a linked business cannot be accepted by typing.

**What happens next:** the form saves only when you press its button. A line in the chat then says what changed, such as "Price of Jollof rice: ₦3,500 → ₦3,600".

**To undo it:** before you save, press **Cancel**. After, change it back the same way.

### Add a product with a photo

For an owner or an admin. The product shows on your shop page as soon as you say **Yes**.

**On the web**

1. In your chat with Taskiem, press **Attach**, the paper clip, and choose the photo.
2. In the box, write the name and the price: `Ofada rice 3500`.
3. Press the arrow.
4. Taskiem asks "Add this product?" Press **Yes, add it**.

**On the phone**

1. In your chat with Taskiem, tap **Attach**, then **Photo** or **Camera**.
2. Write the name and the price in the box, and tap the arrow.
3. Tap **Yes, add it**.

**In chat**

Send the photo on WhatsApp or Telegram, with the name and the price as its caption. Then answer **Yes**.

**What happens next:** "Added Ofada rice at ₦3,500. It is on your page now." The chat shows the word "Photo" and your words, not the picture.

**To undo it:** before **Yes**, press **Cancel**. After, hide or delete the product: see Products (`shop/products`).

### Bring in a list from an Excel or CSV file

This makes one of your own lists, called a table, from a file. You need a role that may change tables: owner, admin, shift manager, cashier or builder.

**On the web**

The chat with Taskiem does not take these files. In the menu, open **Build**, then **Tables**, and import a CSV file there. See Table rows (`building/table-rows`). For an Excel file, save it as CSV first.

**On the phone**

The chat with Taskiem does not take these files. Open the list in **Tables**, tap **More**, then **Import CSV**.

**In chat**

1. On WhatsApp or Telegram, send the file to Taskiem as a document. It must be CSV or Excel (.xlsx), with the headings in the first row.
2. Taskiem says how many rows it has. Tap **New table** to make a list from it, **Add to table** to add the rows to the list it names, or **Not now**. For another list, send `add to` and its name.
3. If Taskiem does not know where a heading goes, it asks. Send the number, or `0` to leave it out.
4. Read the first rows it shows, and send `yes`.

Slack cannot do this yet. Taskiem says "I cannot open files sent on Slack yet."

**What happens next:** Taskiem says how many rows it added. It does not keep the file. If you send the same file for the same list again, nothing is added twice.

**To undo it:** before `yes`, send `cancel` or tap **Not now**. After, remove the rows on the web, in **Tables**.

### See what you wrote on WhatsApp, Telegram or Slack

**On the web**

1. Open your chat with Taskiem.
2. Scroll up for older messages. A message you sent from another app says "on WhatsApp", "on Telegram" or "on Slack" beside its time.

**On the phone**

1. Open your chat with Taskiem and scroll up. The same words are beside the time.

**In chat**

What you write here on the web or the phone does not show on WhatsApp, Telegram or Slack.

**What happens next:** you can go on here where you stopped there. Taskiem's answer goes to the place you wrote from.

**To undo it:** nothing to undo when you look. You cannot delete the conversation.

## Every setting

There is no setting for this chat itself. Two others touch it:

- **Chat tools**, in **Settings**, turns on the forms over the box, the cards that need you and the tools. See Tools (`chat/tools`).
- **Changes you make**, in **Settings**, **Notifications**, tells you on WhatsApp or Telegram what you changed in Taskiem. See Notifications (`settings/notifications`).

## Messages it sends

| Message | Who gets it |
| --- | --- |
| Taskiem's answers | Only you |
| A short line of what you changed, such as "Price of Jollof rice: ₦3,500 → ₦3,600" | You, in this chat. Also on your WhatsApp or Telegram, unless you turned **Changes you make** off. Changes made close together come as one message. **Chat tools** must be on. |
| "Tunde did: wash the van", or "Tunde can't" and why | The person who gave the task |

Your customer is not told that you typed something. They hear from the business only when what you did sends them a message, such as an invoice or a reminder.

## If something goes wrong

| What you see | Why, and what to do |
| --- | --- |
| "Sorry, I did not understand that." | Taskiem does not know those words. Pick a topic under it, or type it another way. |
| The same question comes again and again | Taskiem did not find an answer in your words. Send `cancel`, then type what you want. |
| "I left what I asked you before. Nothing was done for it." | You typed something new while a question waited. If you still want the first thing, type it again. |
| "That button was for something earlier, so nothing was done." | You pressed an old button while another question waits. Send `yes` for the one waiting now, or `cancel`. |
| "That button was for something earlier. Nothing is waiting for an answer now." | It was answered, cancelled, or left for more than 30 minutes. Type it again. |
| "Nothing to cancel." | No question is waiting. |
| "Let's leave it for now." | Three answers in a row did not fit the question. Start it again. |
| "Send an amount, like 12,000 or 12k." | Taskiem asked for money. Write only the amount. |
| "That doesn't look like a phone number. Try one like 0803 123 4567." | Check the number and send it again. |
| "That's too long. Say it in fewer words." | One answer to a menu's question can have 150 letters. |
| "That isn't something you can do here. Send help to see what you can." | Your role may not do it, or that part of Taskiem is off. |
| "slow down: a moment between messages" | You sent too many too fast. Your words stay in the box. Wait a few seconds and send them again. On WhatsApp it says "You are sending messages too quickly. Wait a minute, then try again." |
| "I cannot take a photo now. Finish what we were doing, or reply cancel." | A question is waiting. Answer it, or send `cancel`, then send the photo again. |
| "To add a product with this photo, send it again with the name and price as its caption" | You sent a photo with no words. |
| "That file is over 2 MB." | Send a smaller file, or import it as a CSV file in **Tables** on the web. |
| "That file has more than 5000 rows" | Split it into smaller files. |
| "I can read CSV and Excel (.xlsx) files." | Save your list as one of these and send it again. |
| "You cannot bring lists into tables" | Your role may not change tables. Ask the owner. |
| No **Open the form, filled in** over the box | **Chat tools** is off, or the item or order is not found. Send the words instead. |
| You pressed **Open the form, filled in** and nothing opened | Your role may not change that thing. Ask an owner or an admin. |
| On the phone: "You’re offline. Send it again when you’re back online." | There is no network. Your message was not sent. |

## What it does not do

- It does not undo by typing.
- It does not take PDFs, Word or Excel files in this chat on the web or the phone. Photos and voice notes only.
- It does not show your chat to anybody else on the team.
- It does not keep a photo you sent, or some messages with long numbers in them, such as a card number.
- It keeps the conversation for 90 days, unless the company that runs your Taskiem set another time. The sales, money and debts you recorded stay.
- One message can have 4,000 letters. The box takes no more.
- It never needs your PIN, password or a code in a message. Do not type one here or give one to anybody.

## Questions people ask

**Can my staff see what I ask Taskiem?** No. Each person has their own chat. They can see what you recorded, such as a sale, if their role lets them.

**Do I have to learn special words?** No, many ways of saying it work. But short and plain is best: `sold`, `spent`, `who owes me`. If it does not understand, type `menu` and pick.

**Can I write Pidgin?** Some of it works, such as `who dey owe me` and `wetin we sell today`. If yours does not, say it in plain English.

**I typed yes twice. Is the sale there two times?** No. The second `yes` has nothing to answer, and Taskiem says it did not understand.

**Taskiem asked me something and I closed the app. Is it saved?** No. Nothing is saved without your **Yes**. Open the chat and answer within 30 minutes, or type it again.

**Why did my new message only bring the old question?** Taskiem still waits for that answer, and did not see a new request in your words. Send `cancel` first.

## Related

- Words that work (`chat/words-that-work`): every short word, and what it does.
- Menus (`chat/menus`): do the same by pressing.
- Tools (`chat/tools`): the forms you open in a chat.
- Cards that need you (`chat/cards-that-need-you`): what waits at the bottom of this chat.
- Writing and sending in a chat (`chat/writing-and-sending`): the box, photos and tags.
- Taskiem's chat on You (`chat/taskiem-on-you`): Taskiem's chat for your own money.
- Voice notes (`voice/voice-notes`): say it instead of typing it.
- Pay from messages (`paying/pay-from-messages`): pay by typing.
- Saved things (`paying/saved-things`): names such as `@van` that Taskiem knows.
- Reminders for saved dates (`paying/reminders`): be told when a date comes.
- Link your WhatsApp (`settings/link-whatsapp`): write to Taskiem from your phone number.
