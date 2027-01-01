---
id: payroll/payroll-setup
title: How your payroll is set up
area: payroll
also_called: [payroll setup, payroll settings, deductions, PAYE, pension rate, NHF, NHIS, tax state, pay day settings, how often staff are paid, "Someone else approves", "Not on file yet", "Payrolla has no deductions set up yet", "Change in Payrolla", salary deductions, tax number]
for: [owner, staff]
who_can_see: [owner, a role of your own with any payroll permission]
who_can_change: [nobody in Taskiem; it is changed in Payrolla]
needs: [Payrolla connected]
on: [web, phone, chat]
sources: [web/src/pages/PayrollSettings.tsx, web/src/pages/PayrollSchedules.tsx, web/src/lib/payroll.ts, mobile/lib/chat/payroll_schedules.dart, mobile/lib/chat/payroll_settings.dart, mobile/lib/chat/payments_page.dart, api/payroll_reports.go, api/payroll_reports_chat.go, api/payroll_connect.go, api/server.go, connectors/payrolla/reports.go, engine/access/access.go]
verified: bdc756d52
---

# How your payroll is set up

## What it is

This is the list of rules your payroll follows: how often people are paid, which state gets the tax, and what is taken from each salary.

The rules are kept in Payrolla, the separate company that works out and pays your payroll. Taskiem only shows them. It reads them from Payrolla each time you open the page, and nothing on it can be changed in Taskiem.

## When to use it

- You want to know if tax, pension or the housing fund is being taken.
- A payslip has a deduction you did not expect.
- You want to know if one person may prepare and approve a payroll alone.
- Payrolla cannot file your tax because a tax number is missing.

## Words you will see

- **Deductions in force**: what is taken from salaries now. **In force** means it is taken, and **Not in force** means it is not.
- **PAYE**: income tax that a business takes from salaries and pays to the state.
- **Pension**: money put aside for each person's retirement, part from them and part from the business.
- **NHF**: the National Housing Fund.
- **NHIS**: health insurance.
- **Basic pay**: the main part of a salary, before allowances.

## Where to find it

- **Web:** in the menu, under Money, choose **Payroll**, then **Payroll settings**, and look at **How your payroll is set up**.
- **Phone:** open the **Chats** tab, then **Taskiem**. Type `menu`, tap **Pay**, then **Payroll**. Go down to **Payroll settings** and tap **How payroll is set up**.
- **Chat:** type `payroll settings`.

## Who can use it

The owner, and people with a payroll permission in their role. Such a role is one your business makes for itself, which only some plans allow. See Members and roles (`team/members-and-roles`).

| Their role has | Web | Phone | Chat |
| --- | --- | --- | --- |
| "See the payroll" | Yes | Yes | Yes |
| only "Approve and pay the payroll" | Yes | Yes | Yes |
| only "Prepare payroll" | Yes | Yes | Yes |

Somebody with only "Prepare payroll" sees the setup, and not how Payrolla is connected or who can approve. Anybody with no payroll permission reads "You do not have access to this. An owner can give it to you, under Team." On the phone, somebody who may only prepare or approve opens **Payroll** from the app's **Settings**, under **Your account**. In chat, somebody with no payroll permission reads "You can't do that to the payroll here. Ask the owner."

It shows only when Payrolla is connected, and connecting may not be on yet for every business.

## How to

### See how your payroll is set up

**On the web**

1. In the menu, under Money, choose **Payroll**.
2. Choose **Payroll settings**.
3. Read **How your payroll is set up**, then **Deductions in force** under it. The web also says since when they are in force.

**On the phone**

1. Open **Payroll**, go down, and tap **Payroll settings**.
2. Tap **How payroll is set up**. Each deduction says **On** or **Off** beside it.

**In chat**

Type `payroll settings`. Taskiem answers with the whole list and a link to the page.

**What happens next:** nothing changes, and nobody is told that you looked.

**To undo it:** there is nothing to undo.

### Change something in the setup

It is changed in Payrolla, not in Taskiem.

**On the web**

1. On **Payroll settings**, press **Change in Payrolla**. Payrolla opens in a new tab.
2. Sign in there and make the change.
3. Come back and open **Payroll settings** again to see it.

If there is no button, the page says "Change any of it in Payrolla." Open Payrolla yourself.

**On the phone**

On **How payroll is set up**, tap **Change in Payrolla** at the foot of the page. Your browser opens Payrolla.

**In chat**

It cannot be changed by typing. The answer to `payroll settings` tells you to change it in Payrolla.

**What happens next:** Taskiem shows what Payrolla has the next time you open the page. Taskiem tells nobody about the change.

**To undo it:** change it back in Payrolla.

## Every setting

None of these can be changed in Taskiem. They are here so you know what each line means.

### How often people are paid

- **What it does:** says how often Payrolla pays your staff.
- **Choices:** **Every month**, **Every week**, **Every two weeks**, or **Not set in Payrolla**.
- **Starts as:** whatever Payrolla has for your business.
- **When you change it:** you change it in Payrolla. The new answer shows the next time you open this page.
- **Who can change it:** nobody in Taskiem. In Payrolla, whoever may change your company's settings there.
- **Where:** read it under **How your payroll is set up** (web) or **Your payroll** (phone).

### State you pay tax to

- **What it does:** says which state's tax office gets the tax you take from salaries.
- **Choices:** a state, such as **Lagos State**, or **Abuja (FCT)**, or **Not set in Payrolla**.
- **Starts as:** whatever Payrolla has for your business.
- **When you change it:** you change it in Payrolla. The new answer shows the next time you open this page.
- **Who can change it:** nobody in Taskiem. In Payrolla, whoever may change your company's settings there.
- **Where:** read it under **How your payroll is set up** (web) or **Your payroll** (phone).

### Someone else approves

- **What it does:** says if one person may do a whole payroll alone.
- **Choices:** **Off: one person may prepare and approve a payroll**, or **On: whoever prepares a payroll can't approve it**.
- **Starts as:** whatever Payrolla has for your business.
- **When you change it:** you change it in Payrolla. The new answer shows the next time you open this page. When it is on, two people are needed for each payroll.
- **Who can change it:** nobody in Taskiem. In Payrolla, whoever may change your company's settings there.
- **Where:** read it under **How your payroll is set up** (web) or **Your payroll** (phone).

### How payroll is paid for

- **What it does:** says where the money for salaries comes from.
- **Choices:** **You add money to your Payrolla wallet before pay day**, another way that Payrolla names, or **Not set in Payrolla**. Your Payrolla wallet is not your Taskiem wallet.
- **Starts as:** whatever Payrolla has for your business.
- **When you change it:** you change it in Payrolla. The new answer shows the next time you open this page.
- **Who can change it:** nobody in Taskiem. In Payrolla, whoever may change your company's settings there.
- **Where:** read it under **How your payroll is set up** (web) or **Your payroll** (phone).

### PAYE tax number

- **What it does:** says if Payrolla has the tax number it needs to file your staff's tax.
- **Choices:** **On file**, or **Not on file yet. Payrolla needs it to file your tax: add it in Payrolla**. The number itself is not shown.
- **Starts as:** whatever Payrolla has for your business.
- **When you change it:** you change it in Payrolla. The new answer shows the next time you open this page.
- **Who can change it:** nobody in Taskiem. In Payrolla, whoever may change your company's settings there.
- **Where:** read it under **How your payroll is set up** (web) or **Your payroll** (phone).

### Tax (PAYE)

- **What it does:** says if tax is taken from salaries.
- **Choices:** **In force, by the tax tables**, or **Not in force**.
- **Starts as:** whatever Payrolla has for your business.
- **When you change it:** you change it in Payrolla. The new answer shows the next time you open this page.
- **Who can change it:** nobody in Taskiem. In Payrolla, whoever may change your company's settings there.
- **Where:** read it under **Deductions in force**, on the web and the phone.

### Pension

- **What it does:** says if pension is taken, and how much each side pays.
- **Choices:** the two shares, such as **8% from each person, 10% from you**, or **Not in force**. The second share is the business's own money, on top of the salary.
- **Starts as:** whatever Payrolla has for your business.
- **When you change it:** you change it in Payrolla. The new answer shows the next time you open this page.
- **Who can change it:** nobody in Taskiem. In Payrolla, whoever may change your company's settings there.
- **Where:** read it under **Deductions in force**, on the web and the phone.

### Housing fund (NHF)

- **What it does:** says if the National Housing Fund is taken, and at what rate.
- **Choices:** the rate, such as **2.5% of basic pay**, or **Not in force**.
- **Starts as:** whatever Payrolla has for your business.
- **When you change it:** you change it in Payrolla. The new answer shows the next time you open this page.
- **Who can change it:** nobody in Taskiem. In Payrolla, whoever may change your company's settings there.
- **Where:** read it under **Deductions in force**, on the web and the phone.

### Health insurance (NHIS)

- **What it does:** says if health insurance is taken from salaries.
- **Choices:** **In force**, or **Not in force**.
- **Starts as:** whatever Payrolla has for your business.
- **When you change it:** you change it in Payrolla. The new answer shows the next time you open this page.
- **Who can change it:** nobody in Taskiem. In Payrolla, whoever may change your company's settings there.
- **Where:** read it under **Deductions in force**, on the web and the phone.

## Messages it sends

None. Nobody is told when the setup changes in Payrolla.

## If something goes wrong

| You see | Why | What to do |
| --- | --- | --- |
| "Payrolla has no deductions set up yet. Set them up in Payrolla." (on the phone, "No deductions yet") | Tax, pension and the rest were never set up there | Set them up in Payrolla |
| "Not on file yet. Payrolla needs it to file your tax: add it in Payrolla" | Payrolla does not have your PAYE tax number | Add it in Payrolla |
| "Not set in Payrolla" | Payrolla has no answer for that line | Set it in Payrolla |
| "Payrolla couldn't show this just now. Try again in a minute." | Payrolla could not give the setup just then | Wait a minute and open the page again |
| "Payrolla did not answer just now; try again in a minute." | Payrolla is not answering | Wait a minute and open the page again |
| "You do not have access to this. An owner can give it to you, under Team." | Your role has no payroll permission | Ask an owner |
| "Payrolla is no longer connected." | The connection to Payrolla ended | An owner presses **Reconnect Payrolla** |
| "Payroll isn't connected right now. The owner has been told." | The connection ended, and you are not the owner | Tell the owner yourself too |
| You changed something in Payrolla and the old answer shows | The page was open already | Open the page again |

If none of these help, press **Help** in Settings or on You, or type `talk to a person` in the Taskiem chat.

## What it does not do

- It does not let you change a rate, a state or a pay day in Taskiem.
- It does not say what one person pays. That is on their payslip.
- It does not tell you what the law asks of your business. Ask an accountant or Payrolla.
- It does not show your tax number, only if Payrolla has it.

## Questions people ask

**Can I turn pension off here?** No. It is set in Payrolla.

**Why must another person approve what I prepared?** **Someone else approves** is on in Payrolla. It is changed there.

**Is the 10% pension taken from my staff?** No. With "8% from each person, 10% from you", the 10% is the business's own money.

**Do I add money to my Taskiem wallet for salaries?** No. Salaries are paid from your Payrolla wallet.

**Are these the right rates for my business?** This page only shows what Payrolla has. Ask Payrolla or your accountant.

## Related

- Tax and pension (`payroll/tax-and-pension`): how much to pay for each month, and to whom.
- Connect Payrolla (`payroll/connect-payrolla`): join, reconnect or disconnect Payrolla.
- Link your Payrolla account (`payroll/link-payrolla-account`): before you can approve payroll in Taskiem.
- Approve a payroll (`payroll/approve-payroll`): what happens when two people are needed.
- Payslips (`payroll/payslips`): what was taken from one person's pay.
- Members and roles (`team/members-and-roles`): let somebody else see payroll.
