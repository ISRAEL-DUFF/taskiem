---
id: team/hand-a-shift-over
title: Hand a shift over
area: team
also_called: [handover, hand over, close shift, end of shift, close the till, count the cash, cash up, cash short, cash over, change of shift, "/handover", till balance, note for next shift]
for: [owner, staff]
who_can_see: [owner, admin, shift_manager, cashier, builder, operator, auditor, viewer]
who_can_change: [owner, admin, shift_manager, operator]
needs: [stock]
on: [web, phone, chat]
sources: [api/chat_briefing.go, api/chat_actions.go, api/chat_office_find.go, api/staff_clock.go, api/staff_figures.go, api/bills.go, api/server.go, engine/stock/sales.go, engine/access/access.go, web/src/pages/ChatStaff.tsx, web/src/pages/TaskiemChat.tsx, web/src/lib/staff.ts, web/src/lib/tools.ts, web/src/lib/team.ts, mobile/lib/chat/sell_sheet.dart, mobile/lib/chat/taskiem.dart, mobile/lib/chat/tools.dart]
verified: 983da2648
---

# Hand a shift over

## What it is

When a shift ends, you count the cash and hand the shop over. Taskiem shows what was sold since the last handover and how it was paid. You type the cash you counted and a short note. Taskiem sends it all to those who run the business.

They see at once if the cash is right, short or over.

## When to use it

- Your shift is ending and another person takes the shop.
- You are closing for the day, and the owner wants the figures.
- You want to tell the next shift manager something, such as "the gas is almost finished".

## Words you will see

- **Sold since the last handover**: all sales recorded in Taskiem after the last person handed over, by everybody. It is not only your own sales. The time of that handover is beside it.
- **Sold today**: shown in its place when nobody has handed over in your business before. It counts from midnight.
- **Replaces your handover of**: you handed over a short time ago, and this one takes its place.
- **waiting for their money**: transfer and POS sales whose money Taskiem has not seen yet.
- **Cash counted**: the cash you have in hand after counting.
- **As sold**: the cash counted is the same as the cash sales.
- **short**: the cash counted is less than the cash sales. **over**: it is more.
- **Orders still open**: orders not finished yet.
- **Low**: items that are running low.

## Where to find it

- **Web:** a shift manager opens **Chat**, then **Taskiem**, presses the four small squares beside the message box, and chooses **Handover**. Anybody else who may do it types `menu` there, then presses **Sales** and **Hand over a shift**.
- **Phone:** a shift manager taps the **Chats** tab, then **Taskiem**, then the four small squares, then **Handover**. Anybody else types `menu`, then taps **Sales** and **Hand over a shift**.
- **Chat:** write `hand over my shift` to Taskiem on WhatsApp or Telegram. It answers with a link to the form.

## Who can use it

**A shift manager, an owner, an admin and an operator** can hand a shift over.

**A cashier, a builder, an auditor and a viewer** are not offered it. If one of them still opens the form and presses **Hand over**, they see "Only the owner, an admin or a shift manager can hand a shift over", and nothing is sent. An approver does not have it.

An operator does not see the orders still open or the deliveries.

The business must use the **Stock** part, and **Chat tools** must be on in Settings. An owner or an admin turns it on. WhatsApp and Telegram may not be on yet for every business.

## How to

### Count the cash and hand over

Before you start, record every sale that is not yet in Taskiem. Then count the cash.

This sends a message to the people who run the business, and it clocks you out. It cannot be taken back, but you can count again.

**On the web**

1. Open **Chat**, then **Taskiem**. Press the four small squares, then **Handover**. If you are not a shift manager, type `menu`, then press **Sales** and **Hand over a shift**.
2. Read **Sold since the last handover** and the cash, POS and transfer under it.
3. Under **Cash counted (₦)**, type the cash you counted. Under the box you see "As sold", or how much is short or over.
4. If you like, write under **A note for the next shift (optional)**.
5. Press **Hand over**.

**On the phone**

1. Tap **Chats**, then **Taskiem**. Tap the four small squares, then **Handover**. If you are not a shift manager, type `menu`, then tap **Sales** and **Hand over a shift**.
2. Read **Sold since the last handover** at the top.
3. Under **Cash counted**, type the cash you counted. Under the box you see "As sold", or how much is short or over.
4. If you like, write under **A note for the next shift (optional)**.
5. Tap **Hand over**.

**In chat**

You cannot send the figures by message. Write `hand over my shift` and open the link Taskiem sends. Sign in if it asks, and fill the form there.

In the Taskiem chat on the web or the phone, anybody who may hand over can also type `/handover` and press **Handover** when it shows.

**What happens next:**

- You see "Handed over".
- If you were clocked in, you are clocked out. Orders you were working on are let go, so another person can take them.
- The owner, the admins, the shift managers and the operators are told. You do not get the message yourself.
- Your Taskiem chat keeps a line, such as "Handed the shift over: ₦118,500 sold".
- The cash counted is kept on your staff page, as short or over.
- The next shift starts from this moment. The next person answers only for what is sold after it.

**To undo it:** you cannot take it back, but you can put a wrong count right. See the next part. If you are still working, clock in again.

### Put a wrong count right

Do this within 30 minutes, before anybody else hands over.

**On the web**

1. Open the form again. It says **Replaces your handover of** and the time.
2. Type the right figure under **Cash counted (₦)**, and press **Hand over**.

**On the phone**

1. Open the form again. It says **Replaces your handover of** and the time.
2. Type the right figure under **Cash counted**, and tap **Hand over**.

**In chat**

You cannot do it by message. Write `hand over my shift` and open the link.

**What happens next:** the same shift is counted again, with anything sold since. The people who run the business get a new message: "Sam counted again. This replaces the handover of 18:02." Only the last count stays on your staff page.

**To undo it:** count again in the same way.

After 30 minutes, or once another person has handed over, the form starts a new shift. Tell the owner the right figure yourself.

### Hand over without counting the cash

**On the web**

1. Open the form, and leave **Cash counted (₦)** empty.
2. Write why in the note, and press **Hand over**.

**On the phone**

1. Open the form, and leave **Cash counted** empty.
2. Write why in the note, and tap **Hand over**.

**In chat**

You cannot do it by message. Write `hand over my shift` and open the link.

**What happens next:** the message says "The cash was not counted". The next shift still starts from this moment, so nobody will be asked about this cash later. Do not type 0 for this: 0 says you counted and there was no cash.

**To undo it:** open the form again within 30 minutes and type the cash you counted.

## Every setting

### Cash counted

- **What it does:** says how much cash you have in hand. Taskiem compares it with the cash sales since the last handover.
- **Choices:** empty, 0 or any amount in naira, such as 45,000.
- **Starts as:** empty.
- **When you change it:** the words under the box change as you type. Nothing is sent until you press **Hand over**.
- **Who can change it:** the owner, admin, shift manager or operator handing over.
- **Where:** the form, on the web and on the phone.

### A note for the next shift (optional)

- **What it does:** adds your words at the end of the message.
- **Choices:** up to 300 characters.
- **Starts as:** empty.
- **When you change it:** nothing is sent until you press **Hand over**. The note cannot be changed after that.
- **Who can change it:** the owner, admin, shift manager or operator handing over.
- **Where:** the form, on the web and on the phone.

**Cashiers do not get the note.** It goes only to an owner, an admin, a shift manager and an operator. If a cashier takes the next shift, tell them yourself.

## Messages it sends

One message, to every owner, admin, shift manager and operator except the person handing over:

> Sam handed the shift over.
> Sold ₦118,500 in 7 sales since the last handover, 14:05
> ₦38,500 cash · ₦38,800 transfer · ₦41,200 POS
> Cash counted: ₦38,000, ₦500 short of the ₦38,500 sold
> 1 orders still open
> Low: Chapman, Moi moi, Palm oil 25L
> Note: The gas is almost finished

It goes to the bell on the web, and to WhatsApp, Telegram and Slack for those who linked them. Somebody who has none of these linked sees it in the bell, not in their Taskiem chat. On their phone it can show as a notification, if they turned on **Alerts**. Customers are told nothing.

It cannot be turned off.

## If something goes wrong

### I can't see Handover

- Only a shift manager has the **Handover** tool in the box. An owner, an admin or an operator types `/handover` in the Taskiem chat, or `menu`, then presses **Sales** and **Hand over a shift**.
- If there are no four small squares, **Chat tools** is off. Ask an owner or an admin.
- If **Hand over a shift** is not under **Sales**, the business may not use the **Stock** part.

### What Taskiem says, and what to do

| What it says | What to do |
| --- | --- |
| "Only the owner, an admin or a shift manager can hand a shift over" | Your role may not send it. Ask a shift manager or the owner. |
| "the shift was handed over a moment ago" | You handed over 3 times in 10 minutes. Wait, then try again. |
| "chat tools are off" | An owner or an admin turns on **Chat tools** in Settings. |
| "the cash counted is 0 or more, the note 300 characters at most" | Type an amount with no minus sign, and shorten the note. |
| "Type only an amount, like 45,000. No minus sign and no letters." | What you typed as cash is not an amount, and **Hand over** cannot be pressed. Type numbers only. |
| "a sales person sees the order desk only" | You work only on the Desk, and cannot use this form. |
| "To hand over, open the page and count the cash. Write in the note that Sam takes over." | You wrote a name. There is nobody to choose on the form, so the note says it. |
| A link after `/handover`, not the form | You sent the word in place of pressing **Handover**. Press the link. |
| "You're offline. Try again when you're back online." | Find network and open the form again. |

### The cash looks short or over

The cash counted is set against the cash sales since the last handover, for the whole business. For example, cash sales since then are ₦38,500:

| You count | The message says |
| --- | --- |
| ₦38,500 | "Cash counted: ₦38,500, as sold" |
| ₦38,000 | "Cash counted: ₦38,000, ₦500 short of the ₦38,500 sold" |
| ₦40,000 | "Cash counted: ₦40,000, ₦1,500 over the ₦38,500 sold" |

These can make the cash look short or over when nobody did wrong:

- **Money you started with**, such as change in the drawer, is not counted as sold.
- **Cash taken out** during the shift, for diesel or for the bank, is not taken away from the figure.
- **Cash left from the shift before you.** Count only what came in after the last handover.
- **A long time since the last handover.** Every sale since then is counted, even if it was days ago. If the cash went to the bank in between, the count looks short.
- **A sale recorded late** counts in the shift when somebody records it, even if it was sold before.
- **An old sale undone** after its shift was handed over. The customer's cash came out of the drawer now.
- **Cash paid for an invoice, or for an order on your page or the Desk**, is not in this figure. Only sales recorded as a sale are.
- **A sale nobody recorded**, or one recorded with the wrong way of paying.

The form says under the box that cash for invoices and orders, and cash taken out, are not in the figure. Say any of these in the note.

### The sales look wrong

If a sale is missing, record it first, then hand over. If a sale was recorded twice, undo it first. See Recording sales (`stock/recording-sales`).

## What it does not do

- It does not choose who takes the next shift, and it does not clock them in.
- It does not count each cashier's cash apart. It is one figure for the whole shop.
- It does not move money, or record cash taken to the bank.
- It does not stop anybody selling after it.
- It does not count the stock. It only says what is low.
- It does not take money from anybody's pay when cash is short.

## Questions people ask

**Must I clock out too?** No. Handing over clocks you out.

**Cash short by ₦500. Dem go remove am from my pay?** Taskiem does not take it from your pay. The owner sees that it is short, and may ask you.

**Two shift managers work the same day. Will the second one look short?** No. The second one answers only for what was sold after the first one handed over. If the first one left cash in the drawer, do not count it as yours.

**Does a night shift lose its sales at midnight?** No. It counts from the last handover, even past midnight.

**The first shift manager forgot to hand over. What happens?** Their sales are added to yours. Say so in the note.

**Where can I see old handovers?** Open the staff member's page. **Handovers** on the web, or **Till** on the phone, shows how much was short or over in the period. The notes are not there. They are only in the messages.

**Can I hand over from WhatsApp?** You can ask there, and Taskiem sends a link. The form opens in your browser.

**I am the owner and I work alone. Do I need this?** No. Your day's sales are in Stock without it.

## Related

- Clock in and out (`team/clock-in-and-out`): starting and ending a shift.
- A staff member's page (`team/a-staff-members-page`): handovers and cash short or over in a period.
- What each role may do (`team/what-each-role-may-do`): who can hand over.
- Tools (`chat/tools`): the four small squares and **Chat tools**.
- Menus (`chat/menus`): the topics under `menu`.
- Recording sales (`stock/recording-sales`): recording a sale, and undoing a wrong one.
- Give a task (`team/give-a-task`): asking the next person to do something.
