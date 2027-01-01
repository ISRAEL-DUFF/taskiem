---
id: schools/school-in-chat
title: School in chat
area: schools
also_called: [ask Taskiem about school fees, school on WhatsApp, school on Telegram, school menu, who owes school fees, balance of a student, remind the parents, today's collections, record school fees in chat, is he cleared, how many students, school fees by voice, words for school]
for: [owner, staff]
who_can_see: [owner, admin, operator, auditor, viewer, bursar, exam officer, head teacher]
who_can_change: [owner, admin, operator, bursar]
needs: [schools, money and invoices]
on: [web, phone, chat]
sources: [api/chat_school_words.go, api/chat_school_said.go, api/chat_school_loose.go, api/chat_actions.go, api/chat_tool_requests.go, engine/lang/messages/en.json, engine/schools/cash.go, engine/schools/clearance.go, mobile/lib/chat/taskiem.dart, engine/access/access.go]
verified: bdc756d52
---

# School in chat

## What it is

You can ask Taskiem about the school by writing to it, as you write to a person. It tells you who owes, what one child owes, and what came in today. It can also remind families and record a payment.

It works in your chat with Taskiem on the web, in the Taskiem app, and on WhatsApp or Telegram if you have linked them.

This is there once **Schools** is turned on.

## When to use it

- A parent is in front of you and you want the child's balance fast.
- You are away and want to know what came in today.
- You want to remind a class, or one family, about fees.
- Somebody gave you cash and you want to record it from your phone.
- You want to know who may sit exams.

## Words you will see

- **School**: the topic in the menu with everything about the school.
- **Overdue**: the day to pay has passed.
- **Cleared**: the child's fees for the term are settled. See Clearance.
- **Into their account**: a transfer into the child's own account number.

## Where to find it

- **Web:** in the menu, open the chat with **Taskiem**. Type `school` for the buttons.
- **Phone:** tap **Chats**, then **Taskiem**. Type `school`. When tools are on for your business, the tools also show **Students**, **Record a payment**, **Debtors** and **Clearance**. Staff who may see the school can also type `tools`: Taskiem answers with links to the school's pages.
- **Chat, on WhatsApp or Telegram:** write `school` to Taskiem.
- **By voice:** say the same words. In the app, hold the microphone and speak. On WhatsApp or Telegram, send a voice note.

## Who can use it

**To ask:** an owner, an admin, an operator, the bursar, an auditor, a viewer, an exam officer and a head teacher.

**To remind families and record payments:** an owner, an admin, an operator and the bursar.

**Others:** a cashier has no **School** in the menu. A person at the gate has no chat with Taskiem on their screen.

The answers have children's names and what they owe. Look at who is near you, and do not send them on.

WhatsApp, Telegram and messages to families may not be on yet for every school.

## How to

You type the same words on the web, on the phone and in chat.

### Ask who owes

**On the web**

Open the chat with Taskiem and write, for example, "who owes" or "who owes in JSS 2". If your business also sells and people owe it, write "who owes school fees".

**On the phone**

Write the same in the chat with **Taskiem**.

**In chat**

Write the same on WhatsApp or Telegram.

**What happens next:** Taskiem gives the total, how many students, how many are overdue, and the three who owe the most. The rest are on the **Debtors** page.

**To undo it:** there is nothing to undo.

### Ask about one child

**On the web**

Write one of these to Taskiem:

- "balance Ada Obi"
- "how much does Ada Obi owe"
- "is Ada Obi cleared for exams"

**On the phone**

Write the same in the chat with **Taskiem**.

**In chat**

Write the same on WhatsApp or Telegram.

**What happens next:** you get what the child owes, the last payment, any payment plan, and the family. If two children fit the name, Taskiem asks "Which Obi? Reply with the number." Send the number, such as 1.

**To undo it:** there is nothing to undo.

### Ask about the day or a class

**On the web**

| Write | What you get |
| --- | --- |
| "today's collections" | The fees that came in today, by how they were paid |
| "how many students are in Primary 1" | The number |
| "show me students in JSS 2" | The names |
| "who is cleared" | Who may sit exams |
| "who is not cleared in JSS 2" | Who may not, and what is left |
| "how did JSS 2 do?" | The class's average and the subject most failed, when there are results |

**On the phone**

Write the same in the chat with **Taskiem**.

**In chat**

Write the same on WhatsApp or Telegram.

**What happens next:** the answer comes at once.

**To undo it:** there is nothing to undo.

### Remind families about fees

This sends a real message to parents.

**On the web**

1. Write whom to remind: "remind Tunde Ade", "remind the Bellos", "remind JSS 2 parents" or "remind all parents".
2. Read what Taskiem shows: how many families, and the message. Check the date in it. The words follow how late the fees are.
3. Press **Yes** to send, or **Cancel**. You can also type `yes` or `cancel`.

**On the phone**

Do the same in the chat with **Taskiem**.

**In chat**

Do the same on WhatsApp or Telegram.

**What happens next:** Taskiem says "Reminders sent. Families: 1. Students: 1." A family that keeps to its payment plan is left out, and Taskiem says so. At most 50 students are reminded at once, those who owe the longest first.

**To undo it:** before **Yes**, press **Cancel**. A message that has gone cannot be called back.

### Record a payment

**On the web**

1. Write who paid, how much and how: "Musa Bello paid 2,000 cash for school fees". One child at a time.
2. If you did not say how, Taskiem asks "Cash, transfer or POS?"
3. Read the question. Check the child, the class and the amount.
4. Press **Yes**, or **Cancel**. If you cancel, nothing is recorded and you can write it again as it was.

**On the phone**

Do the same in the chat with **Taskiem**.

**In chat**

Do the same on WhatsApp or Telegram.

**What happens next:** Taskiem says it is recorded, what the child owes now, and the receipt's number. If your school wants a second person for cash, Taskiem tells you who must approve, and it does not count before that.

**To undo it:** not in chat. If you write "undo that", Taskiem says where: undo it on the child's invoice. See Record a payment at the desk (`schools/payments`).

## Every setting

There are no settings for this. What you may ask and do follows your role. The buttons are in Menus.

## Messages it sends

**To families:** only the reminders, and only after you say yes. They go on WhatsApp or Telegram if the parent gets the school's updates there, and by SMS if not. Each one has the amount, the day, the account number and a link to the family's page.

**To the person who must approve:** when a payment needs a second person, they are asked. See When a second person must approve.

Asking a question sends nothing to anybody.

## If something goes wrong

| What you see | Why | What to do |
| --- | --- | --- |
| "I can't find a student called … in …." | The name is spelt another way. | Try the other name, or the student's number. |
| "That payment names more than one child, so nothing was recorded." | You wrote one sum for two children. | Write how much each one paid. |
| "… has no class called …." | The class has another name in Taskiem. | Look under **Classes and terms**. |
| "You can't see the school's fees in …. Ask the owner." | Your role may not. | Ask the owner. |
| "You can't record school fees or send reminders in …. Ask the owner." | You may look, but not change. | Ask the bursar or the owner. |
| You ask who owes and see a shop's debts | Your business sells too. | Add "school fees" or the class. |
| "Sorry, I did not understand that." | It does not know those words. | Type `school` and press a button. |
| "You clear a student on the Clearance page, with a reason and the date it ends." | A child is not cleared in chat. | Open **Clearance**. |
| "Publishing is done with its button on Results, naming the classes." | Results are not published in chat. | Open **Results**. |
| "I don't keep a daily register, so nothing was marked for …." | Taskiem has no daily register. | Days present for the term go in the class's results. |

## What it does not do

- It does not send any other message to all parents, such as "school resumes on Monday". It sends only fee reminders.
- It does not mark who is absent each day.
- It does not clear a child, publish results, or give a discount. A discount is given on the student's page (`schools/discounts-and-options`).
- It does not add a student or change a parent's phone number.
- It does not answer parents. They have their own page. See The family's page.

## Questions people ask

**Can I write in Pidgin?** Yes, such as "how much Obi dey owe". If it does not understand, type `school`.

**Can I say it instead of typing?** Yes. A clear cash payment you say is recorded at once, so say the name and the amount well. See What you can say.

**Does Taskiem send a reminder without asking me?** No, not from here. It shows the message and waits for your yes.

**I said yes by mistake to a payment. What now?** Undo it on the child's invoice.

**Can the bursar approve results by writing here?** No. Taskiem only says where they are.

## Related

- Menus (`chat/menus`): all the topics and buttons.
- What you can say (`voice/what-you-can-say`): the same by voice.
- Debtors and reminders (`schools/debtors-and-reminders`): all who owe, and the reminders.
- Record a payment at the desk (`schools/payments`): recording and undoing on the page.
- Clearance (`schools/clearance`): who may sit exams.
- When a second person must approve (`schools/second-person`): payments that wait.
