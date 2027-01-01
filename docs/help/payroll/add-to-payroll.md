---
id: payroll/add-to-payroll
title: Add someone to payroll
area: payroll
also_called: [new employee, add worker, put on payroll, register staff salary, add staff to Payrolla, start paying somebody, employ, hire, salary account of a new worker, basic housing transport, pension]
for: [owner, staff]
who_can_see: [owner, a role you made that may prepare the payroll]
who_can_change: [owner, a role you made that may prepare the payroll]
needs: [Payrolla connected, the person's names and phone or email, their bank and 10-digit account number]
on: [web, phone, chat]
sources: [web/src/App.tsx, web/src/pages/PayrollTeam.tsx, web/src/pages/StaffPerson.tsx, web/src/lib/payrollteam.ts, mobile/lib/chat/payroll_team.dart, mobile/lib/chat/team_pages.dart, api/payroll_add.go, api/payroll_add_flow.go, api/payroll_team.go, api/payroll_chat_words.go, engine/whatsapp/flows_payroll.go, engine/access/access.go, engine/lang/messages/en.json]
verified: f03e7c9a9
---

# Add someone to payroll

## What it is

You add a person once, with their monthly pay and their bank account. From then on they are in each month's payroll.

The form is in Taskiem. The person is saved in Payrolla, the separate company that works out the pay and sends it. Payrolla checks the account with the bank.

## When to use it

- You employ somebody new.
- Somebody already works with you in Taskiem, and you want to start paying them through Payrolla.
- You have just connected Payrolla and nobody is in it yet.

If the person is already in Payrolla, do not add them again. Link them under **Staff in Payrolla**.

## Words you will see

- **Monthly pay**: the full pay for a month, before tax and pension are taken off.
- **Split into basic, housing and transport**: the parts the monthly pay is made of.
- **Pension is taken from this pay**: whether the person's part of the pension comes out of their pay.
- **Salary account**: the bank account their pay goes to.
- **Check the account**: shows the name the bank has for the account.
- **Staff not in Payrolla**: your Taskiem staff who are not linked to anybody on the payroll.

## Where to find it

- **Web:** in the menu, under Money, choose **Payroll**, then **Team**. Press **Add someone**. For somebody in your staff, press **Add to payroll** beside their name under **Staff not in Payrolla**. It is also on their own page: under Team in the menu, choose **Staff** and press their name.
- **Phone:** open the **Chats** tab, then **Taskiem**. Type `menu`, tap **Pay**, then **Your payments**, then **Payroll**, then **Team**. Tap **Add someone**, or tap **Add** beside a name under **Staff not in Payrolla**. **Add to payroll** is also on their own page, under **Where we pay them**: tap the **Today** tab, then **Your team**, then **Staff**, and the person.
- **Chat:** type `add Musa to payroll`.

## Who can use it

**An owner** can add anybody.

**Other staff** need a role you made that has **payroll.prepare**. A role that may only see or approve the payroll cannot add people. The ready-made roles, such as Admin and Shift manager, cannot either. Making your own roles may need a plan that has it.

## How to

### Add a person

Check the account number with care. A new person's first account is used at once, and nobody has to approve it.

**On the web**

1. On **Team**, press **Add someone**, or **Add to payroll** beside a staff member. For a staff member, some boxes are filled in already.
2. Type the **First name**, the **Last name**, and a **Phone** or an **Email**.
3. Choose the **Start date**. Type the **Department** if you use one.
4. Type the **Monthly pay** in full, such as 180,000.
5. To give the parts, press **Split into basic, housing and transport** and type them.
6. Untick **Pension is taken from this pay** if it is not.
7. Choose the **Bank** and type the **Account number**.
8. Press **Check the account** and read the name.
9. Press **Add to payroll**. Read the name of the account once more, and press **Done**.

**On the phone**

1. On **Team**, tap **Add someone**, or **Add** beside a staff member.
2. Under **Who**, fill in the names, a phone or an email, the start date and the department.
3. Under **Pay**, type the monthly pay. Type the parts if you use them, and set **Pension is taken from this pay**.
4. Under **Salary account**, choose the bank and type the account number. Tap **Check the account**.
5. Tap **Add to payroll**, read the name of the account, and tap **Done**.

**In chat**

Type `add Musa to payroll`. The pay and the account number go in a form, never in a message.

- **In the Taskiem chat, on the web or in the app:** a card comes. Press **Add to payroll** and fill in the form.
- **On WhatsApp:** a form opens inside WhatsApp. Fill in the person, tap **Continue**, fill in the bank, tap **Check the account**, read the name and tap **Save**. If your business has no form there, you get a link.
- **On Telegram:** a button opens the form inside Telegram. Finish it within one hour of opening it.
- **On Slack:** you get a link.

**What happens next:** the person is in Payrolla, and in the next payroll that is worked out. If you added them from your staff, they are linked at once: they see their payslips on **My pay**, unless their only role is the gate role at a school. In chat, the card says who was added, with the bank and the last 4 digits. Taskiem does not tell the person.

**To undo it:** on **Team**, press **End employment**. If only the account is wrong, ask for a new account there. An approver must approve that one, and it must be done before the pay goes out.

### Check the account

**On the web**

Choose the bank, type the 10 digits and press **Check the account**.

**On the phone**

Choose the bank, type the 10 digits and tap **Check the account**.

**In chat**

The WhatsApp form asks you to check the account before you can save. The Telegram form has **Check the account** too.

**What happens next:** you see "The bank's name for this account". If it is not the person, stop and ask them for the number again. You may see instead that Payrolla checks the account when you save. Then the name shows after you save, so read it there.

**To undo it:** checking changes nothing.

## Every setting

An owner, or a role you made that may prepare the payroll, fills in all of these. They are all on the **Add someone** form.

| Setting | What it does | What you can type | Starts as |
| --- | --- | --- | --- |
| **First name** and **Last name** | Their name on the payroll and the payslip | Up to 80 letters each. Both are needed | Empty, or from your staff |
| **Phone** | Payrolla texts codes to it, when they change their account | A phone number. A phone or an email is needed | Empty, or from your staff |
| **Email** | Another way to reach them | An email address | Empty, or from your staff |
| **Start date** | The day they started work | A day. On the phone, from 2 years back to the end of next year | Today |
| **Department** | Shows on the team list and the payslip | Up to 80 letters, or nothing | Empty |
| **Monthly pay** | The full pay for a month | Up to ₦100,000,000 | Empty |
| **Basic**, **Housing**, **Transport** | The parts of the pay | Amounts that together are not more than the monthly pay, or nothing | Empty |

After you save, change the name, email, department and pay on **Team**. Change the phone number in Payrolla.

### Pension is taken from this pay

- **What it does:** tells Payrolla to take the person's part of the pension from their pay.
- **Choices:** on or off.
- **Starts as:** on.
- **When you change it:** it counts when you save the person. After that, change it on the web: **Team**, the person, then **Change**.
- **Who can change it:** an owner, or a role you made that may prepare the payroll.
- **Where:** web and phone, on the **Add someone** form, under the pay. Also in the WhatsApp and Telegram forms.

### Bank and account number

- **What it does:** says where the person's pay goes.
- **Choices:** a bank from the list, and 10 digits. Both are needed.
- **Starts as:** empty. An account saved under **Where we pay them** is not copied.
- **When you change it:** the first account is used at once. Every later change waits for an approver.
- **Who can change it:** an owner, or a role you made that may prepare the payroll. The person can ask too, on **My pay**.
- **Where:** web and phone, at the end of the **Add someone** form.

## Messages it sends

- **To you, in chat:** when you add somebody from a chat, "Added Musa Bello — Access Bank ••2222" comes in the same chat.
- **To the person:** nothing from Taskiem. Tell them yourself.
- **To the owner or approvers:** nothing. New people are shown when a payroll is prepared, under what is new since the last month.

Taskiem never asks for an account number, a PIN or a code in a message. If somebody sends you theirs, put it in the form and not in the chat.

WhatsApp, Telegram and Slack may not be on yet for every business.

## If something goes wrong

| What it says | What to do |
| --- | --- |
| "Give their first and last names." | Fill in both |
| "Give a phone number or an email, for their payslip." | Type one of them |
| "Give their monthly pay." | Type the amount, such as 80,000 |
| "The monthly pay can be ₦100,000,000 at most." | Type a smaller amount |
| "Basic, housing and transport can't add up to more than the monthly pay." | Make the parts smaller, or the monthly pay bigger |
| "Choose their bank and type the 10-digit account number." | Fill in both |
| "The bank has no such account. Check the number and the bank." | Ask the person for the number and the bank again |
| "Someone in Payrolla already has that phone number." | Look for them on **Team**. If it is the same person, link them under **Staff in Payrolla** |
| "Looks like" a name, "already on payroll" | Taskiem found somebody there with the same email, phone or name. If it is the same person, close the form, and an owner links them under **Staff in Payrolla** |
| "This person is already in Payrolla." or "Musa Ali is already on payroll." | Nothing to add. Open **Team** |
| "That phone number doesn't look right." or "That email doesn't look right." | Check it and type it again |
| "emeka isn't on your staff in Taskiem." and a link | Use the link. It opens an empty form |
| "Which one: …?" | Two people have that name. Say it again with the full name |
| "You can't add people to payroll here." or "You can't do that to the payroll here. Ask the owner." | Your role may not prepare the payroll |
| "This form is no longer valid." or "Start again: the person's details were lost." (WhatsApp) | Type `add Musa to payroll` again |
| "This form can't open" (Telegram) | Open it from the button in your own chat with Taskiem, and not from a message sent on to you |

### It says "Something went wrong on our side"

Wait a minute and press **Add to payroll** again. If you close the form first, look at **Team**, to be sure the person is not there already. When Payrolla refuses something in the form, such as a phone number, correct it and press **Add to payroll** again. You do not start over.

### I saved the wrong bank account

Do it before pay day. On **Team**, press **New account** (web), or tap the person and then **New salary account** (phone). It waits until an approver approves it.

## What it does not do

- It does not add somebody without a bank account. Do that in Payrolla.
- It does not add many people from a file.
- It does not give the person a login to Taskiem. Add them to your staff for that.
- It does not pay them. That happens with the month's payroll.
- It does not add tax or pension numbers. Do that in Payrolla.
- It does not take an account number in a chat message.

## Questions people ask

**Must the person be in my Taskiem staff first?** No. But only linked staff see their payslips in Taskiem.

**She started in the middle of the month. What do I do?** Choose the day she started as the **Start date**. Payrolla works out the pay. Check it on the payroll before you approve it.

**What if I leave basic, housing and transport empty?** That is allowed. Payrolla gets the monthly pay alone.

**Why did nobody have to approve the new account?** Only a change to an account waits for an approver. A new person's first account does not. The month's payroll is still approved before anybody is paid.

**I pay a rider for each trip. Do I add him here?** No. This is for a monthly pay. Pay him under Pay people, or as a rider.

**Can I add myself?** Yes, if you may prepare the payroll.

**Can I add someone without a phone?** Yes, with an email. But they need a phone number in Payrolla to change their own salary account.

## Related

- Payroll team (`payroll/payroll-team`): changing pay, and ending employment.
- Account changes (`payroll/account-changes`): a new account for somebody already on the payroll.
- Staff in Payrolla (`payroll/staff-in-payrolla`): linking somebody who is already there.
- Prepare a payroll (`payroll/prepare-payroll`): the first month with the new person.
- Tax and pension (`payroll/tax-and-pension`): what is taken off, and what you must pay.
- Add staff (`team/add-staff`): giving a person a login to Taskiem.
- Pay someone (`paying/pay-someone`): one payment outside payroll.
