---
id: team/members-and-roles
title: Members and roles
area: team
also_called: [members, members & keys, add member, add a user, add someone by email, give a role, change a role, change somebody's role, make someone admin, make a second owner, take a role away, remove a member, revoke access, pending invitations, withdraw an invitation, initial password, business roles, "Member added", "a password needs at least 12 characters", "a business keeps at least one owner"]
for: [owner, staff]
who_can_see: [owner, admin]
who_can_change: [owner, admin]
needs: [a confirmed email address of your own]
on: [web]
sources: [web/src/pages/Members.tsx, web/src/App.tsx, web/src/lib/navGroups.ts, api/auth.go, api/roles.go, api/server.go, api/staff.go, api/onboarding.go, engine/access/access.go]
verified: 96f1c2666
---

# Members and roles

## What it is

**Members & keys** is the page with everybody in your business and the roles they have. Here you add a person by email, give somebody another role, or take a role away. It is on the web only.

To add a person who has only a phone number, use **Add staff** instead. It sends them an invitation on WhatsApp. **Invite someone** is for a person with an email, and sends them an email.

## When to use it

- You want to add an accountant or an office worker who signs in with an email.
- Your cashier is now a manager, and needs another role.
- You want a second owner.
- You want to take away something a person may do.
- You invited somebody who already uses Taskiem, and want to see if they accepted, or call it back.

## Words you will see

- **Member**: a person who is in your business.
- **Role**: what a person may do, such as **cashier**. A role you made shows by its name, such as **Order packer** for `order_packer`.
- **Password, if you want to choose it**: a first password you may choose for a new person. You can leave it empty.
- **Business role**: a name you make up, such as "Payroll approver". It decides approvals that name it, and nothing else.
- **Pending invitations**: people you added by email who have not accepted yet.
- **built-in**: a role that comes with Taskiem.

## Where to find it

- **Web:** in the menu, under Team, choose **Members & keys**. The page is titled **Members**.
- **Phone:** the app has no such page. **Today**, **Your team**, **Staff** shows your people and their roles, adds somebody by mobile number, and removes somebody. It cannot change a role.
- **Chat:** you cannot give another role or take one away in chat.

The same page also holds API keys and your company's own sign-in. They have their own help pages.

## Who can use it

An **owner** and an **admin** can use it. So can somebody with a role of your own that may manage members.

- You can give or take only a role that does no more than you can. An admin cannot give or take **owner**, **approver** or **gate**, or a business role.
- Only an owner makes another owner.
- Anybody else has no **Members & keys** in the menu. If they open its address, they read "You do not have access to this. An owner can give it to you, under Team."
- You must confirm your own email before you can add people.

## How to

### Add a person by email

The person gets an email that says what to do next. If email is not on for your Taskiem yet, the page tells you so when you invite them. Then tell them yourself, and give a new person a password.

**On the web**

1. In the menu, under Team, choose **Members & keys**. Press **Invite someone**.
2. Type their **Email**. Check it well.
3. Type their **Name**.
4. Leave **Password, if you want to choose it** empty. A new person then joins with the link in the email. If you would rather choose their first password, type one of 12 characters or more.
5. Under **Roles**, tick what they need. **Viewer** is ticked for you: untick it if they do not need it.
6. Press **Send the invitation**. If you typed a password, the button says **Add them**.

**What happens next:** the page says "Email sent to" and their address. If it says that the email did not go, they are saved: check the address, then press **Send the email again** under **Pending invitations**.

- **If the person is new to Taskiem**, the email has a link that works once, for 7 days. They show under **Pending invitations** until they open it and join.
- **If you typed a password for a new person**, they are in at once and show in the list. The email says where to sign in, but not the password: give it to them yourself, in private.
- **If the person already has a Taskiem account**, the email asks them to sign in and accept. They show under **Pending invitations** until they do.
- **If their email is on a web address your company has verified for its own sign-in**, they are in at once, even with an account.

**To undo it:** take all their roles away, or withdraw the invitation while it waits.

### Give somebody one more role

There is no edit button beside a person. You add them again with the same email, and Taskiem keeps the roles they have.

**On the web**

1. In the menu, under Team, choose **Members & keys**.
2. Find the person and copy the email under their name. If it says "Joined by phone or chat, no email yet", press **Give a role** beside them instead, tick the role and press **Give the role**: that is all.
3. Press **Invite someone**. Type that same **Email**. Leave the name and the password empty.
4. Under **Roles**, tick the new role. Untick **Viewer** if they do not need it.
5. Press **Send the invitation**. The button has this name for everybody, but no email goes to a person who is in already.

**What happens next:** the page says "Role given". The new role shows beside their name, and works at once. They get no email, so tell them. If they have the page open, they refresh it.

**To undo it:** press the × on that role.

### Change somebody from one role to another

**On the web**

1. Give them the new role first: press **Invite someone**, type their email, tick the new role, untick **Viewer**, and press **Send the invitation**.
2. Then press the × on the old role beside their name, and agree.

Do it in this order. If you take their only role first, they leave the business.

**What happens next:** they have only the new role, from now.

**To undo it:** do the same the other way round.

### Take a role away

If it is the person's only role, this removes them from your business, the same as **Remove** on the **Staff** page. The page tells you so before it does it.

**On the web**

1. In the menu, under Team, choose **Members & keys**.
2. Beside the person, press the × on the role.
3. The page asks, such as "Take Cashier from Kemi Balogun?" Agree. If it is their only role, it asks if you want to remove them from the business.

**What happens next:** the page says "Role removed". They lose what that role allowed at once. What they did stays. If they had handed approvals of that role to a colleague, that ends too. With no role left, they are out of the business and are not told. Their open tasks go back to whoever gave each one. Their own Taskiem account stays.

**To undo it:** give the role again. A person who left the business must accept an invitation to come back.

### Give a business role

A business role is a name that approvals can use. For example, an approval can wait for the "Payroll approver".

**On the web**

1. In the menu, under Team, choose **Members & keys**. Press **Invite someone**.
2. Type the person's **Email**. If they are already in the business, use the email under their name.
3. Under **A new business role**, type the name in words, such as "Payroll approver". For more than one, put a comma between them. If the name was used before, tick it under **Business roles**.
4. Untick **Viewer** if they do not need it. Press **Send the invitation**.

**What happens next:** the role shows beside their name as **payroll_approver**. Approvals that wait for that name now come to them.

**To undo it:** press the × on the role beside their name.

### Remove the passkeys of somebody who lost them

Only an owner or an admin can, and only for a person whose role they may give. If the person is in another business too, Taskiem refuses: they ask Taskiem for help. Check with the person first, by voice or face to face, that they asked for it.

**On the web**

1. Choose **Team**, then **Members & keys**, and find the person under **Members**.
2. Press **Remove passkeys** beside them, and press OK.

**On the phone**

You cannot do this in the phone app.

**In chat**

You cannot do this in chat.

**What happens next:** you see "Passkeys removed". They are told that it was removed, and are signed out everywhere. They sign in again with their password or a code. Then they can add a new passkey.

**To undo it:** you cannot put a passkey back. The person adds a new one.

### See who has not accepted, and send the email again or withdraw

**On the web**

1. In the menu, under Team, choose **Members & keys**.
2. Look for **Pending invitations**, under the list of members. It shows only when somebody is waiting. Each line says the role you offered and when you invited them.
3. To send the email again, press **Send the email again**. A person who is new to Taskiem gets a new link, and the old link stops working.
4. To call one back, press **Withdraw** and agree.

**What happens next:** after sending again, the page says "Email sent to" and the address. After **Withdraw**, it says "Invitation cancelled". The person is not told. The invitation goes from their account, and the link in the email stops working.

**To undo it:** a sent email cannot be taken back. After **Withdraw**, invite the person again.

People you invited with **Add staff** do not show here. They are on the Staff page, under **Waiting to join**, with **Cancel** beside them.

## Every setting

These are the fields of **Invite someone**.

### Email

- **What it does:** says who to add. The person signs in with it.
- **Choices:** one email address.
- **Starts as:** empty. You must fill it in.
- **When you change it:** you cannot change it after you send it. If it was wrong, take the person's roles away and add the right one.
- **Who can change it:** an owner or an admin.
- **Where:** web: Members & keys, **Invite someone**.

### Name

- **What it does:** the name your business sees for a new person.
- **Choices:** any name, or nothing. With no name, the email shows.
- **Starts as:** empty.
- **When you change it:** it counts only for a person who is new to Taskiem. A person who has an account keeps their own name.
- **Who can change it:** an owner or an admin.
- **Where:** web: Members & keys, **Invite someone**.

### Password, if you want to choose it

- **What it does:** lets a new person sign in at once with a password you chose, with no link to open.
- **Choices:** 12 characters or more, or nothing. With nothing, they join with the link in the email.
- **Starts as:** empty.
- **When you change it:** it counts only the first time you add a new person. If you add them again with another password, their password does not change.
- **Who can change it:** you choose it once. After that, only the person changes their own password.
- **Where:** web: Members & keys, **Invite someone**.

It does nothing for a person who already has a Taskiem account.

### Roles

- **What it does:** says what the person may do.
- **Choices:** the roles you may give. You can tick more than one, and must choose at least one, or a business role.
- **Starts as:** **Viewer** is ticked.
- **When you change it:** it adds to the roles the person has. It never takes one away.
- **Who can change it:** an owner or an admin. An admin sees fewer roles than an owner.
- **Where:** web: Members & keys, **Invite someone**.

### Business roles

- **What it does:** gives the person a business role that is already in use here. The number beside it is how many people have it.
- **Choices:** the business roles in use. With none in use, this part does not show.
- **Starts as:** nothing ticked.
- **When you change it:** the person can decide approvals that name it, at once.
- **Who can change it:** an owner. An admin sees them but is refused.
- **Where:** web: Members & keys, **Invite someone**.

### A new business role

- **What it does:** makes a new business role and gives it to this person.
- **Choices:** a name in words. Put a comma between two names.
- **Starts as:** empty.
- **When you change it:** the name is kept in small letters with a line, such as **payroll_approver**. When nobody has it any more, it is gone from the list.
- **Who can change it:** an owner.
- **Where:** web: Members & keys, **Invite someone**.

## Messages it sends

| Message | Who gets it | When |
| --- | --- | --- |
| "You are invited to" your business "on Taskiem", with the role and how to accept | The person, by email | You add somebody who is new with no password, or who has an account |
| "You were added to" your business "on Taskiem", with the role and where to sign in | The person, by email | They are in at once: you gave a new person a password, or their email is on a web address your company verified |

These emails cannot be turned off. Email may not be on yet for every business. Nobody is told when you give one more role, take a role away or withdraw an invitation. When the person accepts or says no to an invitation, everybody who can add members is told, in the bell and on their linked chats: "Kemi joined Ada's Kitchen", or the email address and "said no to joining Ada's Kitchen". Every change is kept in the audit log.

## If something goes wrong

| What you see | Why | What to do |
| --- | --- | --- |
| "a password needs at least 12 characters" | The password you chose for them is too short | Type a longer one |
| "email and at least one role are required" | No role is ticked, or the email is not complete | Tick a role and check the email |
| "confirm your email address first: open the link we sent you, or ask for a new one from Get started" | Your own email is not confirmed | Open the link in your email, or ask for a new one from **Get started** |
| "only an owner can grant owner" | You are not an owner | Ask an owner |
| "you cannot give or take away the role approver: it can do what you may not:" and what it can do | The role does more than you may do | Ask an owner |
| "only somebody who decides approvals can give or take away the role payroll_approver. Ask an owner" | You do not decide approvals, and it is a business role | Ask an owner |
| There is no × on a role | You may not take that role away | Ask an owner |
| "a business keeps at least one owner" | You tried to take **owner** from the only owner | Make another owner first |
| The person says they got no email | It is in spam, the email address has a mistake, or email is not on | Look at the address under **Pending invitations**, and press **Send the email again** there. If they have a Taskiem account, the invitation also waits there when they sign in |
| "Saved, but the email to" an address "did not go" | The address has a mistake, or the email could not be sent just then | Check the address, then press **Send the email again** under **Pending invitations** |
| "Saved, but this Taskiem cannot send email yet" | Email is not on | Tell the person yourself |
| "too many invitations lately; try again in a few minutes" | You sent several in a short time | Wait, then try again |
| I added them, but they are not in the list | They have not accepted yet | Look under **Pending invitations** |
| The new person cannot sign in | They have not opened the link in the email yet, or the email has a mistake | They open the link first: it makes their way to sign in. If the link is over 7 days old, press **Send the email again** under **Pending invitations**. With a mistake in the email, withdraw the invitation and add the right one |
| A person lost everything after I changed their role | You took their only role before giving the new one | Add them again. They must accept an invitation |
| I cannot see **Members & keys** | You are not an owner or an admin, or you are on the phone | Use the web, or ask an owner |

## What it does not do

- It is not on the phone or in chat.
- It does not change a person's name, email or password. An owner cannot do that for somebody else.
- It does not change the role in an invitation that waits. You can add a role by inviting again, but not take one out. Withdraw it and invite again.

## Questions people ask

**How do I make my brother an owner too?** On the web, open **Members & keys**, press **Invite someone**, type his email, tick **owner** and press **Send the invitation**. An owner can do everything, and can remove you too. If he is not in your business yet, he gets an email and must accept first.

**What is the difference between Add staff and Invite someone?** **Add staff** uses a mobile number and sends an invitation on WhatsApp. **Invite someone** uses an email address and sends an email.

**How do I promote my cashier to manager?** Press **Invite someone**, add them again with the same email, tick **Shift manager**, and then press the × on **cashier**.

**I be admin. Why I no see owner for the list of roles?** An admin cannot give a role that does more than an admin does. Only an owner makes an owner.

**Can I do it on my phone?** Not in the app. On the phone you can add staff with a mobile number and remove staff. To change a role, use the web.

**Can one person have two roles?** Yes. They may do what any of them allows.

**Does the person know when I take their role away?** No message goes. Tell them.

**Can I see the password I gave somebody?** No. If they forgot it, they press **Forgot password?** when they sign in.

## Related

- What each role may do (`team/what-each-role-may-do`): choose the right role.
- Add staff (`team/add-staff`): add a person with a mobile number.
- Accept an invitation (`team/accept-an-invitation`): what the person you invited does.
- Your staff (`team/your-staff`): see who is at work, and remove somebody.
- Make your own role (`team/make-your-own-role`): the **Roles** part lower on the same page.
- API keys (`settings/api-keys`): also on the same page.
- Your company's own sign-in (`settings/single-sign-on`): staff sign in with your company's own sign-in.
- Taskiem field agents (`settings/taskiem-agents`): when somebody from Taskiem asks to help in your business.
- Audit log (`team/audit-log`): see who gave or took a role, and when.
