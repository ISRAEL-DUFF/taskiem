---
id: payroll/staff-in-payrolla
title: Staff in Payrolla
area: payroll
also_called: [link staff to Payrolla, match staff, who is who in Payrolla, "Looks like", "Not linked to anyone in Payrolla", "Not linked", staff cannot see payslip, confirm staff in Payrolla, unlink staff from Payrolla, wrong person linked, employees in Payrolla]
for: [owner, staff]
who_can_see: [owner, a role of your own with "See the payroll"]
who_can_change: [owner]
needs: [Payrolla connected]
on: [web, phone]
sources: [web/src/pages/Payroll.tsx, web/src/pages/StaffPerson.tsx, web/src/lib/payroll.ts, mobile/lib/chat/payroll_page.dart, mobile/lib/chat/team_pages.dart, api/payroll.go, api/payroll_team.go, api/payroll_team_heard.go, api/payroll_payment_chat.go, api/staff.go, api/server.go, engine/access/access.go]
verified: f03e7c9a9
---

# Staff in Payrolla

## What it is

Your staff are on two lists. One is your team in Taskiem. The other is your employees in Payrolla, the separate company that works out and pays your payroll.

On **Staff in Payrolla** the owner says who each staff member is on the other list. This is called linking. After it, payroll in Taskiem shows the staff member's name, and that person can see their own payslips and salary account in Taskiem.

Linking changes nothing in Payrolla. It does not decide who is paid or how much.

## When to use it

- You have just connected Payrolla, and your staff were already in it.
- A staff member says My pay tells them they are not linked.
- A name in payroll says it is not linked to your staff.
- You linked the wrong person.

## Words you will see

- **Looks like**: Taskiem found one employee in Payrolla with the same email or phone number. It waits for you to confirm.
- **Confirm**: yes, they are the same person.
- **Not linked to anyone in Payrolla**: nobody has said who this staff member is there.
- **Linked**: joined to one employee in Payrolla.
- **Has left** (on the phone, **Left**): the person's employment has ended in Payrolla.

## Where to find it

- **Web:** in the menu, under Money, choose **Payroll**, then **Staff in Payrolla**.
- **Phone:** open the **Chats** tab, then **Taskiem**. Type `menu`, tap **Pay**, then **Payroll**. Go down to **People** and tap **Staff in Payrolla**.
- **Chat:** staff cannot be linked by typing.

A staff member's own page also shows who they are in Payrolla. On the web, choose **Staff** under Team, and press their name.

## Who can use it

Only an owner can link, change or unlink.

People whose role has "See the payroll" can read the list. They see no buttons, and read "Only an owner says who someone is in Payrolla." (on the phone, "An owner links staff to Payrolla"). Such a role is one your business makes for itself, which only some plans allow. See Members and roles (`team/members-and-roles`). Anybody else, also somebody who may only prepare or approve payroll, reads "You do not have access to this. An owner can give it to you, under Team."

Payrolla must be connected first, and connecting may not be on yet for every business.

At the top, the web says how many of your staff are linked, and how many people in Payrolla are linked to nobody here. The phone says so too, at the top and at the bottom.

## How to

### Confirm a match that Taskiem found

**On the web**

1. Open **Staff in Payrolla**.
2. Find the staff member with "Looks like", a name, and "(same email)" or "(same phone number)".
3. Check that it is really the same person. They will be able to see that employee's payslips.
4. Press **Confirm**.

**On the phone**

1. Open **Staff in Payrolla**. Matches are under **To confirm**.
2. Check the name, then tap **Confirm**.

**What happens next:** the web says "In Payrolla:" with their name, when you linked them and who did it. The person is not told. From then on, Taskiem tells them when a payslip is ready.

**To undo it:** press **Unlink** beside them.

### Choose who a staff member is

Use this when Taskiem found no match, or to correct a wrong one.

**On the web**

1. Open **Staff in Payrolla**.
2. Press **Choose** beside the staff member, or **Change** if they are linked already.
3. Pick the person under **Payrolla employees**. Employees linked to another staff member are not in the list.
4. Press **Link** with the staff member's name.

**On the phone**

1. Open **Staff in Payrolla**.
2. Tap **Choose** beside the staff member. To change one who is linked, tap their name.
3. Tap the person. With a long list, type in **Find a name**.

**What happens next:** the staff member moves to the linked ones. A new choice takes the place of the old one: they stop seeing the first employee's payslips and see the new one's. Nobody is told.

**To undo it:** choose the right person, or press **Unlink**.

### Unlink a staff member

**On the web**

1. Open **Staff in Payrolla** and press **Unlink** beside the person.
2. Your browser asks if you are sure. Press **OK**.

**On the phone**

Tap **Unlink** beside the person, then **Unlink** again. **Keep it** leaves them linked.

**What happens next:** payroll stops showing their Taskiem name, they can no longer see their payslips in Taskiem, and messages about their pay stop reaching them. They are still paid: nothing changes in Payrolla. They are not told.

**To undo it:** press **Confirm** or **Choose** and link them again.

### See who a staff member is in Payrolla

**On the web**

1. In the menu, under Team, choose **Staff**, and press the person's name.
2. Look for **In Payrolla**. If they are not linked it says "Not linked to anyone in Payrolla yet", with **Link them in Staff in Payrolla**.

**On the phone**

Tap the **Today** tab, then **Your team**, then **Staff**, and tap the person. Under **Where we pay them**, look for the line about Payrolla.

**What happens next:** nothing changes.

**To undo it:** there is nothing to undo.

## Every setting

There are no settings here. Each staff member is linked to one employee in Payrolla, or to nobody. They start linked to nobody, unless you added them to payroll from Taskiem, which links them for you.

## Messages it sends

Linking, changing and unlinking send no message to anybody.

Being linked is what lets these reach a staff member from Taskiem: that a payslip is ready, and that a new salary account was approved or not. My pay (`payroll/my-pay`) has their words.

## If something goes wrong

| You see | Why | What to do |
| --- | --- | --- |
| "Only an owner says who a staff member is in Payrolla." | You are not an owner | Ask an owner to link them |
| "Another staff member is already that employee in Payrolla." | That employee was given to somebody else | Unlink the other staff member first, if it was a mistake |
| "Everyone in Payrolla is linked to someone already." | No employee is left to choose | Add the person to payroll, or unlink the one who is wrong |
| "There is no such employee in the business's Payrolla." | The employee is no longer in Payrolla | Open the page again and choose from the new list |
| "Connect Payrolla first." | Payrolla is not connected | An owner connects it in **Payroll settings** |
| "Payrolla did not answer just now; try again in a minute." | Payrolla is not answering | Wait a minute and open the page again |
| "No staff yet." | There is nobody on your team in Taskiem | Add them under **Staff** first |
| A staff member has no "Looks like" | Their email and phone in Taskiem are not the same as in Payrolla, or two employees match | Press **Choose** and pick them yourself |
| Somebody in Payrolla is not on the page | The page lists your team in Taskiem, and they are not on it | Add them to your team, then link them |
| A staff member cannot see their payslip | They are not linked, or are linked to the wrong person | Look at them on **Staff in Payrolla** |

If none of these help, press **Help** in Settings or on You, or type `talk to a person` in the Taskiem chat.

## What it does not do

- It does not add anybody to Payrolla or take anybody out of it.
- It does not change a salary or a bank account.
- It does not link anybody by itself. Taskiem suggests, and an owner confirms.
- It does not let one employee be linked to two staff members.
- It does not read more than 2,000 employees from Payrolla.

## Questions people ask

**Will somebody not be paid if I do not link them?** They are still paid. Payrolla pays its own list. They only cannot see their pay in Taskiem.

**Does the person need a Taskiem account?** Yes, to be linked. They must be on your team in Taskiem.

**What happens when a staff member leaves?** When you take them off your team in Taskiem, they are unlinked. Payrolla still has them, so Taskiem asks the owners if they want to end that employment too.

**Can I link myself?** Yes, if you are an owner and Payrolla pays you.

**Why does Taskiem not match everybody for me?** It suggests only when one employee has the same email or phone. A wrong match would show somebody another person's pay, so an owner checks each one.

## Related

- Add someone to payroll (`payroll/add-to-payroll`): put a new person in Payrolla from Taskiem.
- Payroll team (`payroll/payroll-team`): everybody in Payrolla, and what they are paid.
- My pay (`payroll/my-pay`): what the person sees once they are linked.
- Payslips (`payroll/payslips`): how each person gets theirs.
- A staff member's page (`team/a-staff-members-page`): the page that shows one person.
- Connect Payrolla (`payroll/connect-payrolla`): needed before this.
