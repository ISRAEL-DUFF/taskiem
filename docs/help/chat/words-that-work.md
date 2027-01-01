---
id: chat/words-that-work
title: Words that work
area: chat
also_called: [commands, shortcuts, list of commands, help, menu, topics, hi, cancel, stop, skip, same, undo, status, approvals, tools, slash, what can I type, briefing, clock in by typing, keywords]
for: [owner, staff]
who_can_see: [owner, admin, shift_manager, cashier, builder, operator, approver, auditor, viewer]
who_can_change: [owner, admin, shift_manager, cashier, builder, operator, approver, auditor, viewer]
needs: []
on: [web, phone, chat]
sources: [engine/lang/intents/en.json, engine/lang/messages/en.json, engine/access/access.go, api/whatsapp_chat.go, api/whatsapp_approvals.go, api/chat_menus.go, api/chat_actions.go, api/chat_tool_requests.go, api/chat_doors.go, api/chat_signin.go, api/chat_said.go, api/chat_expense.go, api/chat_office_find.go, api/saved_reminders.go, api/staff_clock.go, api/staff_tasks.go, api/auth.go, web/src/lib/staff.ts, web/src/pages/TaskiemChat.tsx, mobile/lib/chat/alerts.dart, mobile/lib/chat/taskiem.dart]
verified: bdc756d52
---

# Words that work

## What it is

A few short words work at any time in your chat with Taskiem. `menu` shows what you can do. `cancel` stops what is going on. `yes` agrees.

This page lists them, with every other way of writing each one that Taskiem takes. They work the same on the web, on the phone, and on WhatsApp, Telegram and Slack.

The words for your daily work, such as `sold` and `who owes me`, are in Talking to Taskiem (`chat/talking-to-taskiem`).

## When to use it

- You do not know what to type.
- Taskiem keeps asking something and you want it to stop.
- You want to know what waits for you.
- You want to open a tool without looking for it.
- You are at the shop and want to clock in.

## Words you will see

- **Topic**: one part of the work, such as Stock or Debtors.
- **Menu**: the list of things you can press, in one topic or all of them.
- **Tool**: a small screen that opens inside the chat, such as Sell or Stock.
- "run": one time that an automation did its work. `status` talks of runs.
- "approval": something that waits until a person says yes.

## Where to find it

- **Web:** in the menu, choose **Chat**, then **Taskiem**. Type in the box at the bottom.
- **Phone:** tap the **Chats** tab, then **Taskiem**. Type in the box at the bottom.
- **Chat:** write to Taskiem on WhatsApp, Telegram or Slack.

## Who can use it

Everyone on the team who has **Chat**. Gate staff and field sales staff do not have it. Where a word is only for some people, the tables say so.

Capital letters, extra spaces, and a full stop, question mark or exclamation mark at the end do not matter: `HELP`, `Help.` and `help` are the same. You may put `please`, `pls` or `kindly` in front of `help` and the other short words, but not after them. Spelling matters: `cancle` and `helo` are not understood.

WhatsApp, Telegram and Slack may not be on yet for every business.

## How to

### See what you can do

| Type | Other words that do the same | What it does |
| --- | --- | --- |
| `menu` | `help`, `topics`, `hi`, `hello`, `start` | Shows the topics. Press one to see what is in it. |
| `help` and a topic, such as `help stock` | | Shows that topic's menu |
| `help all` | | A long list of things to type, for what your role may do |

These are the topic words. Type `help` in front to be sure of the menu, or the word alone.

| Topic | Its words |
| --- | --- |
| Sales | `sales`, `sell`, `selling` |
| Stock | `stock`, `inventory` |
| Products | `products`, `product`, `services` |
| Your page | `page`, `shop`, `my shop` |
| Orders | `orders` |
| Riders | `riders`, `rider`, `deliveries`, `delivery`, `dispatch` |
| Bookings | `bookings`, `appointments` |
| Suppliers | `suppliers`, `supplier`, `buying` |
| Money | `money`, `expenses`, `invoices` |
| Pay | `pay`, `payments`, `transfers` |
| Debtors | `debtors`, `debts`, `credit` |
| Staff and tasks | `staff`, `tasks`, `team` |
| Your lists | `lists`, `tables` |
| Automations | `automations`, `automation`, `workflows` |
| Smarto | `smarto`, `smartos` |
| Saved things | `saved` |
| Your account | `account`, `settings` |
| School (in a school) | `school`, `students`, `fees` |

Some of these words alone give an answer first. `stock` tells what is low, `orders` lists open orders, `sales` gives the last 7 days, `invoices` lists the unpaid ones, `my shop` gives your page's address. `pay` opens the menu to pay people; while there is something to pay for your Taskiem plan, it talks about that, and `help pay` gives the menu.

**On the web**

1. Open your chat with Taskiem and type `menu`.
2. Press a topic, then what you want to do.

**On the phone**

1. Open your chat with Taskiem and type `menu`.
2. Tap a topic, then what you want to do.

**In chat**

Send `menu`. On WhatsApp, Telegram and Slack the topics come as buttons or as a list with numbers. Tap one, or send its number.

**What happens next:** you see only what your role may do, in the parts your business uses. If a topic is not for you, `help` with its word shows all your topics instead.

**To undo it:** press **✕** on the menu, or leave it. A menu changes nothing.

### Answer Taskiem, or stop it

| Type | Other words that do the same | What it does |
| --- | --- | --- |
| `yes` | `y`, `confirm`, `go`, `run it` | Agrees. Taskiem does what it read back. |
| `no` | `n` | Refuses. Nothing is saved. |
| `cancel` | `stop` | Drops the question Taskiem is asking, or the card of money you spent. |
| `skip` | | Leaves out an answer, where Taskiem says "Send skip" |
| `same` | | Keeps the answer you gave before, after you pressed **Change** on WhatsApp, Telegram or Slack |
| A number, such as `2` | | Chooses that line of a list |

`ok` works for some questions, such as a task, but not for a sale or cash. For these, Taskiem only asks again. `yes` always works, and so do `yes please` and `yeah` for a sale and cash. "sure", "nope" and a thumbs-up do not.

For the card of money you spent, `yes please`, `save`, `save it`, `record` and `record it` work too.

**On the web**

1. Read what Taskiem asks.
2. Press the button under it, or type the word.

**On the phone**

1. Read what Taskiem asks.
2. Tap the button under it, or type the word.

**In chat**

Tap the button, or send the word.

**What happens next:** after `yes`, Taskiem says what it did. After `cancel`, "Cancelled." If nothing was waiting, `cancel` says "Nothing to cancel." and `yes` is not understood.

**To undo it:** `cancel` before you agree. After, undo it on the page of the thing itself. See the next task.

### Find out how to undo something

**On the web**

1. Type `undo`. Taskiem does not undo it for you. It tells you where.
2. Open that place: a sale in **Stock**, with **Undo this sale**; money in **Money**, with **Take it out**; a debt in **Customers**.

**On the phone**

Type `undo`, and go where it says.

**In chat**

Send `undo`, then open Taskiem on the web or the phone.

**What happens next:** nothing changes until you press the button there.

**To undo it:** typing `undo` changes nothing.

### See what needs you

| Type | Other words that do the same | What it shows | Who can use it |
| --- | --- | --- | --- |
| `approvals` | | Up to 3 requests that wait for your yes, each with **Approve** and **Reject** | People who may approve |
| `my tasks` | `tasks`, `my task`, `to do`, `todo`, `what are my tasks` | The tasks on you, with numbers | Everyone |
| `my reminders` | | What you asked to be reminded of | Everyone |
| `status` | `what failed`, `what failed today`, `failed`, `failures` | What your automations did in the last 24 hours, and what went wrong | Everyone but a cashier |
| `briefing` | `show me the briefing`, `today's briefing`, `morning briefing` | The card with yesterday's sales and what waits today. Only on the web and the phone, with **Chat tools** on. | Owner, admin, shift manager, operator |

**On the web**

1. Open your chat with Taskiem and type the word.
2. For a request, read it and press **Approve** or **Reject**. Typing `yes` does not approve it.

**On the phone**

1. Open your chat with Taskiem and type the word.
2. For a request, tap **Approve** or **Reject**.

**In chat**

Send the word. For a request, tap **Approve** or **Reject**.

**What happens next:** if no request waits, Taskiem says "Nothing is waiting for you." If nothing failed, `status` says "Nothing failed."

**To undo it:** looking changes nothing. An approval cannot be taken back in chat.

### Open a tool by its name

You need **Chat tools** on for the whole business.

| Type | What it does |
| --- | --- |
| `tools`, `/tools` or `/` | Links to all the tools your role may open |
| `/` and a name, such as `/products`, `/stock`, `/orders`, `/bills` | A link to that one. The start of the name is enough: `/pro`. |

**On the web**

1. In your chat with Taskiem, type `/`, or `/` and the start of a name, such as `/sto`. Your tools show over the box.
2. Press the one you want. It opens over the chat.
3. For links instead, type `tools` and send it.

**On the phone**

1. Tap **Open tools**, the four small squares beside the box, and choose one.
2. Or type `/products` and send it for a link to the web.

**In chat**

Send `tools`, or `/products`. Each link opens the tool on the web.

**What happens next:** a cashier gets Sell, Stock and Orders. A shift manager gets those, Handover and Bills. In a school, people who may see the school also get its pages: Students, Debtors, Clearance and Receipts.

**To undo it:** close the tool. Opening one changes nothing.

### Clock in, and finish a task

These act at once. Taskiem does not ask first.

| Type | Other words that do the same | What it does | Who can use it |
| --- | --- | --- | --- |
| `in` | `clock in`, `clocking in`, `i'm in`, `i am in`, `start shift`, `start my shift` | Starts your shift | Everyone |
| `out` | `clock out`, `clocking out`, `i'm out`, `i am out`, `end shift`, `end my shift` | Ends your shift | Everyone |
| `my day`, `my week`, `my month` | | Your own hours, sales and tasks | Everyone |
| `who is in` | `who's in`, `who is at work`, `who is working` | Who is at work now | Owner, admin, shift manager, operator |
| `done` | `finished`, `it's done`, `task done` | Marks your task done, when you have only one | Everyone |
| `done 2` | | Marks the second task on your list done | Everyone |
| `can't 1` and why, such as `can't 1 no water` | `cannot 1` | Sends that task back to the person who gave it, with your reason | Everyone |

**On the web**

Open your chat with Taskiem and type the word.

**On the phone**

Open your chat with Taskiem and type the word.

**In chat**

Send the word.

**What happens next:** Taskiem says the time, such as "Clocked in at 07:58." When you finish a task or send it back, the person who gave it is told.

**To undo it:** you cannot undo these in chat. Ask the person who looks after your shifts or your tasks.

### Be reminded to do something

**On the web**

1. In your chat with Taskiem, type `remind me`, when, and what: `remind me tomorrow at 10 to call Bisi`, or `remind me to buy gas at 6pm`.
2. Taskiem reads it back: "Remind you tomorrow at 10:00: call Bisi?" Press **Yes**.
3. If you did not say when, it asks. Press **In an hour**, **This evening** or **Tomorrow morning**.

**On the phone**

Type the same words in your chat with Taskiem, and tap **Yes**.

**In chat**

Send the same words, then `yes`.

**What happens next:** it is on your list with `my reminders`, and on `my tasks` too. If you gave only a day, the time is 09:00. Taskiem can remind you once, every day or every week, but not every month. For something monthly, set the next one each time.

**To undo it:** type `stop reminding me about` and what, such as `stop reminding me about buy gas`, or `done` when you have done it.

For the date on something you saved, such as when a van's insurance ends, see Reminders for saved dates (`paying/reminders`).

### Look after your account

| Type | Other words that do the same | What it does | Explained in |
| --- | --- | --- | --- |
| `sign in` | `signin`, `log in`, `login`, `web link`, `sign in link`, `web app` | Gives you a link to sign in on the web. It works once, for 10 minutes. Send it to nobody. | Signing in (`settings/signing-in`) |
| `password` | `set password`, `set a password`, `change password`, `new password` | Gives you a link to choose your password. It works once, for an hour. Send it to nobody. | Forgotten password (`settings/forgotten-password`) |
| `sign out everywhere` | `log out everywhere`, `sign out all`, `sign out of the web` | Signs you out of Taskiem on every computer and phone, this one too. It asks first | Signing in (`settings/signing-in`) |
| `pin` | `set pin`, `set my pin`, `change pin`, `chat pin` | Tells you where to set your PIN. Never type the PIN itself here, and give it to nobody, Taskiem included. | Passkeys and codes (`settings/passkeys-and-codes`) |
| `email` | `my email`, `add email`, `add my email` | Shows your email, or tells you how to add one | Your account (`settings/your-account`) |
| `switch` and a business's name | `organisations` lists them | Works in another of your businesses | Switching business (`settings/switching`) |
| `language` and a language | `lang` | Changes the language Taskiem answers you in, where others are offered | Languages (`settings/languages`) |
| `plan` | `my plan`, `subscription`, `trial` | What you pay for Taskiem, for people who look after billing | Billing (`settings/billing`) |

**On the web**

Type the word in your chat with Taskiem. `sign in` and `password` give no link here, because you are signed in already. To set a password, open **Account**.

**On the phone**

Type the word in your chat with Taskiem.

**In chat**

Send the word.

**What happens next:** Taskiem answers at once. For `sign out everywhere` it asks "Shall I do it?" Press **Yes**, or **No** to stay signed in. A link you got earlier stops showing its code when you open the chat again. Ask for a new one.

**To undo it:** after `sign out everywhere`, sign in again. On WhatsApp, Telegram and Slack your chat goes on as before. If you lost the phone they are on, also unlink them on the web: press your name at the foot of the menu, then **Unlink**. See Link your WhatsApp (`settings/link-whatsapp`).

## Every setting

These words have no settings. **Chat tools**, in **Settings**, must be on for `tools`, `/` and `briefing`: see Tools (`chat/tools`).

## Messages it sends

| Message | Who gets it |
| --- | --- |
| Taskiem's answers | Only you |
| "Tunde did: wash the van", or "Tunde can't: count the float" and your reason | The person who gave the task |

No customer is told about any word on this page.

## If something goes wrong

| What you see | Why, and what to do |
| --- | --- |
| "Sorry, I did not understand that." | The spelling is different, or there are extra words. "help me", "commands", "menu please" and "good morning" are not known. Type `menu`. |
| The same question again | Taskiem did not find an answer in your words. Type `cancel`. |
| "I left what I asked you before. Nothing was done for it." | You typed something new while a question waited. Type the first thing again if you still want it. |
| "Nothing to cancel." | Nothing is going on. |
| `yes` is not understood | No question waits, or it waited too long. Type what you want again. |
| "You cannot see runs in" your business. "An owner can give it to you, under Team." | Your role may not use `status`. |
| "You can't open Approvals in" your business. "Ask the owner." | Your role does not approve things. |
| "Only those who run the business see who is in." | `who is in` is not for your role. |
| `tools` or `/products` is not understood, or shows a menu | **Chat tools** is off, or that tool is not for your role. An owner or an admin turns Chat tools on in **Settings**. |
| "Your role does not include this. Ask an owner or an admin." | You typed a word for a part your role may not open. |
| "I have sent you several sign-in links in the last hour. …" after `sign in` | You asked for 3 links in an hour. Open the newest one, or wait an hour. |
| "You have no tasks open." | You typed `done` or `can't`, but no task is on you. |
| "You clocked in at 07:58. Send out when you finish." | You are in already. Your first time stays. |

## What it does not do

- `undo` does not undo anything. It tells you where.
- `stop` does not stop reminders or automations. It is the same as `cancel`.
- These words are for you and your staff. A customer who writes to your business does not use them.
- They do not work in a chat with a customer or a linked business.

## Questions people ask

**What is the first thing to type?** `menu`. Everything else can be pressed from there.

**Is `help` the same as `menu`?** Yes.

**It will not stop asking me. What do I type?** `cancel`.

**I typed ok and it asked again. Why?** For a sale and for cash, only `yes`, `yes please`, `yeah`, `y`, `confirm`, `go` or the button works.

**How do I see all my commands?** Type `help all`. The list is long, and shows only what your role may do.

**I type `out` by mistake. Wetin go happen?** Your shift ends at once. Type `in` to start again, and tell the person who looks after your shifts.

## Related

- Talking to Taskiem (`chat/talking-to-taskiem`): the words for sales, stock, debts and money.
- Menus (`chat/menus`): what each topic's menu holds.
- Tools (`chat/tools`): the screens that `/` opens.
- Your own tools (`chat/your-own-tools`): words of your own that open your own tool.
- Cards that need you (`chat/cards-that-need-you`): the briefing and the cards.
- Taskiem's chat on You (`chat/taskiem-on-you`): the words that work for your own money.
- Clock in and out (`team/clock-in-and-out`): your shift and your hours.
- Do and follow tasks (`team/do-and-follow-tasks`): your tasks.
- Approvals (`building/approvals`): answering a request.
- What you can say (`voice/what-you-can-say`): the same things by voice.
