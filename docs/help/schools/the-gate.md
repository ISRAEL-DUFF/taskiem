---
id: schools/the-gate
title: The gate
area: schools
also_called: [school gate, gate screen, gateman, security man at the gate, gate keeper, check a child at the gate, let a child in, see the bursar, cleared to come in, find the child, gate role, exam hall door]
for: [owner, staff]
who_can_see: [gate, owner, admin, operator, auditor, viewer, bursar, exam officer, head teacher]
who_can_change: [owner gives the Gate role]
needs: [schools]
on: [web, phone]
sources: [web/src/pages/SchoolClearance.tsx, web/src/lib/schoolClearance.ts, mobile/lib/school/school_clearance.dart, mobile/lib/school/school_tab.dart, api/schools_clearance.go, engine/schools/clearance.go, engine/access/access.go]
verified: 9e61d4cf4
---

# The gate

## What it is

The gate is one simple screen for the person who lets children in. They type a child's name and tap it. The screen says **Cleared** or **See the bursar**. It never shows how much a family owes.

This is there once **Schools** is turned on.

## When to use it

- Children come in, and you check who may go to class.
- You stand at the door of the exam hall.
- You want the person at the gate to have only this screen, and nothing else of the school.

## Words you will see

- **Cleared**: the child's fees for this term are settled, or an owner has let the child through. The screen says "Come in."
- **See the bursar**: the fees are not settled. The screen says "Please see the bursar before class."
- **Just checked**: the last children you looked up.
- **Gate**: the role of a person who has only this screen.

On the web the two answers are in big letters: **CLEARED** and **SEE THE BURSAR**.

## Where to find it

- **The person at the gate, web and phone:** sign in. This screen is all you see.
- **Other staff, web:** in the menu, choose **Schools**, then **Clearance**, then **Open the gate screen**.
- **Other staff, phone:** tap the **School** tab, then **The gate** at the top. It is also at the top of **Clearance**.
- **Chat:** not in chat.

**Do not give the person at the gate a phone you are signed in on.** It still opens the rest of the school, with the fees. Let them sign in as themselves, with the **Gate** role.

## Who can use it

**To check a child:** a person with the **Gate** role, an owner, an admin, an operator, the bursar, an auditor, a viewer, an exam officer and a head teacher.

**To give somebody the Gate role:** an owner only. An admin cannot.

The person at the gate sees children's full names and classes. They see no amounts, no parents, no phone numbers and no other page.

When other staff search here, it is written in the Audit log, because this screen shows full names.

**Others**, such as a cashier, see "You do not have access to this. An owner can give it to you, under Team."

## How to

### Check a child

You need the internet for this.

**On the web**

1. Under **Child's name**, type at least 3 letters of the name.
2. Tap the child. The class is beside the name. If two children have the same name, ask the child for the class.
3. Read the answer.
4. Tap **Check another child**.

**On the phone**

1. In the box **Child's name**, type at least 3 letters.
2. Tap the child.
3. Read the answer. It fills the screen.
4. Tap **Check another child**.

**What happens next:** nothing is sent to anybody. The school keeps a record that the child was checked, by whom and the answer. The answer is for now: if the parent pays and it is counted, check again and it changes.

**To undo it:** there is nothing to undo.

### Send a child to the bursar

**On the web**

1. When the screen says **SEE THE BURSAR**, send the child or the parent to the bursar. Do not say it is about money in front of others.
2. The bursar opens the student and sees why.
3. When it is settled, check the child again.

**On the phone**

Do the same when it says **See the bursar**.

**What happens next:** Taskiem does not stop the child and does not tell the bursar or the parent. What to do is the school's choice.

**To undo it:** there is nothing to undo.

### Give somebody only this screen

**On the web**

1. As an owner, add the person as staff. See Add staff.
2. Under **What they do**, choose **Gate**.

**On the phone**

Add the person in the same way, and choose **Gate**. See Add staff.

**What happens next:** when they sign in, they see the gate and nothing else, on the web and on the phone.

**To undo it:** take the role away. See Members and roles.

### Sign out at the end of the day

**On the web**

Press **Sign out** at the top. The list of children just checked is cleared from the screen.

**On the phone**

Tap **Sign out** at the top.

Only a person with the Gate role alone sees **Sign out** here. Other staff close the screen and sign out as usual.

**What happens next:** the next person must sign in.

**To undo it:** sign in again.

## Every setting

There are no settings on this screen. Who is cleared comes from the fees. See Clearance.

## Messages it sends

None. Nobody is told when a child is checked.

## If something goes wrong

| What you see | Why | What to do |
| --- | --- | --- |
| "Type at least 3 letters of the child's name." | Fewer than 3 letters. | Type more. |
| "Nobody by that name. Try another part of the name." (phone: "No child by that name.") | The name is spelt another way, or the child has left the school. | Try the other name. The student's number does not work here. |
| The child is not in the list, but others are | At most 10 children show. | Type more letters. |
| "too many searches at once; wait a moment" | Too many searches very fast. | Wait some seconds. |
| "You're offline" on the phone | No internet. | The answer waits for the network. Ask the bursar until then. |
| **See the bursar** for everybody | No term has been started. | Tell the owner or the bursar. They start the term under **Schools**, then **Classes and terms**. |
| **See the bursar**, but the parent says they paid | The payment is not counted yet, or it does not cover all. | Send them to the bursar. |

## What it does not do

- It does not show an amount, a photo or a parent.
- It does not work without the internet.
- It does not mark who came to school.
- It does not say who may pick a child up.
- It does not open a gate or stop a child.
- It does not search by the student's number.

## Questions people ask

**Can the gateman see how much a child owes?** No, never.

**A child paid a part. What does the gate say?** **See the bursar**, unless the family has a payment plan the school agreed to, or an owner has cleared the child.

**Can I use my own phone?** Yes. Sign in on the Taskiem app or in the browser.

**How many are kept under Just checked?** 8 on the web and 20 on the phone. On the phone they are gone when you leave the screen.

**Can the gate person use the Taskiem chat?** Not on this screen. See What each role may do.

## Related

- Clearance (`schools/clearance`): why a child is cleared, and letting one through.
- Add staff (`team/add-staff`): giving a person the Gate role.
- Members and roles (`team/members-and-roles`): changing or taking a role.
- What each role may do (`team/what-each-role-may-do`): what the Gate role has.
