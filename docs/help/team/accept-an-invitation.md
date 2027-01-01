---
id: team/accept-an-invitation
title: Accept an invitation
area: team
also_called: [accept invitation, join a business, invitation email, invitation link, "You are invited to", create a passkey and join, decline an invitation, invited by email, my boss added me, link expired, invitation not showing, "this invitation link is not valid", "This page needs the link from your invitation email.", "This browser cannot create passkeys."]
for: [staff, person, owner]
who_can_see: [anybody who was invited]
who_can_change: [anybody who was invited]
needs: [an invitation]
on: [web, phone]
sources: [web/src/pages/AcceptInvitation.tsx, web/src/pages/Account.tsx, web/src/pages/You.tsx, web/src/passkeys.ts, mobile/lib/screens/you.dart, mobile/lib/screens/second_proof.dart, api/auth.go, api/invitations.go, api/invitationlinks.go, api/partnerpeople.go, api/partner.go, api/chat_invites.go, engine/db/migrations/00171_partner_invitations.sql]
verified: bdc756d52
---

# Accept an invitation

## What it is

A business wants you to work with it on Taskiem. You say yes, and you are in, with the role they chose for you. Or you say no. An invitation can reach you in three ways:

- **On WhatsApp**, from a business that typed your mobile number. You tap **Join** there. That is on the page Add staff (`team/add-staff`).
- **In your Taskiem account**, when a business typed the email of an account you already have. No message comes. You find it yourself, on **You** or on your **Account** page.
- **By email, with a link**, when another company set the business up on Taskiem and invited you for it.

This page is about the last two.

## When to use it

- Your boss says "I have added you on Taskiem", and you already use Taskiem for your own business.
- You got an email that says "You are invited to" a business "on Taskiem".
- The link in the email does not work.
- You were invited by mistake, and want to say no.
- You invited somebody, and they ask you what to do.

## Words you will see

- **Invitation**: a business's offer to let you in, with a role.
- **Role**: what you may do there, such as **cashier**.
- **Accept** (web) or **Join** (phone): say yes.
- **Decline**: say no.
- **Passkey**: a way to sign in with your fingerprint, your face or your phone's screen lock, with no password.
- **You**: your own side of Taskiem, away from any business.

## Where to find it

- **Web, when you are in no business:** sign in. **You** opens, with **Invitations** near the top.
- **Web, when you are already in a business:** **Invitations** is at the top of **Home**. It is also on **Account**: press your name at the bottom of the menu.
- **Phone:** go to **You**, then the **Chats** tab. **Invitations** is above your chats. If you are in a business, first tap the **Chats** tab, the three dots, **Switch to You or a business**, then **You**.
- **Email:** open the link in the email. It opens in a browser, also on a phone.
- **Chat:** these two kinds of invitation do not show in chat.

**Invitations** shows only when one is waiting.

## Who can use it

Only the person who was invited. The invitation goes to the Taskiem account with the email the business typed. If you have more than one account, sign in to that one.

Your role in other businesses does not matter. Joining one more does not change them.

The email comes when an owner or an admin adds you by your email address, or when a company that manages the business on Taskiem invites you. Emails may not be on yet for every business.

## How to

### Accept when you already have a Taskiem account

**On the web**

1. Sign in as you usually do.
2. Stay on the first page, which is **Home** or **You**.
3. Under **Invitations**, read the name of the business and the role.
4. Press **Accept**.

**On the phone**

1. Open the app. If you are in a business, tap the **Chats** tab, the three dots, **Switch to You or a business**, then **You**.
2. On the **Chats** tab, look for **Invitations**. It says "Invited you as" and the role.
3. Tap **Join**.

**What happens next:** you are in the business. If you accepted on **You**, it opens. If you accepted on **Home** or **Account** on the web, the page says "Joined" and you stay where you are. Press the business's name at the top of the menu to go to the new one. Some businesses ask for one more step first, such as your passkey, a code, or their own company sign-in. Nobody in the business gets a message that you joined, so tell them.

**To undo it:** you cannot take yourself out. Ask an owner or an admin of that business to remove you.

### Accept with the link in an email, when you are new to Taskiem

Do it on the phone or computer you will use for work, because it makes a passkey there. The link works once, for 7 days.

**On the web**

1. Open the email "You are invited to" the business "on Taskiem". It names the business and your role. If a company that manages the business invited you, it names that company too.
2. Open the link. The page says **Accept your invitation**. Check the business and the role.
3. **Email** is filled in, and you cannot change it.
4. Type **Your name**.
5. Press **Create a passkey and join**.
6. Your device asks for your fingerprint, your face or your screen lock. Do it. Never tell anybody your screen lock or a code, Taskiem included.

**On the phone**

The link opens in your phone's browser, not in the Taskiem app. The steps are the same as on a computer: open the link, type **Your name**, press **Create a passkey and join**, and use your fingerprint, face or screen lock.

**What happens next:** your Taskiem account is made, and the business opens. Taskiem asks you to read its terms and privacy notice: press **I agree**. From now on you sign in with the passkey. There is no password. The link cannot be used again.

**To undo it:** ask an owner or an admin of the business to remove you. Your account stays.

### Accept from an email when you already have an account

The email then has no invitation link. It says "To accept, sign in to Taskiem as you usually do. The invitation is waiting on the first page".

**On the web**

1. Open the link in the email and sign in.
2. On the first page, under **Invitations**, press **Accept**.

**On the phone**

1. Open the Taskiem app and go to **You**, **Chats** tab.
2. Under **Invitations**, tap **Join**.

**What happens next:** you are in the business with the role in the email.

**To undo it:** ask an owner or an admin of the business to remove you.

### Say no to an invitation

**On the web**

1. Find **Invitations** on **You**, **Home** or **Account**.
2. Press **Decline**. The page asks, such as "Decline the invitation from Ada's Kitchen?" Agree.

**On the phone**

1. On **You**, on the **Chats** tab, find **Invitations**.
2. Tap **Decline**. It does not ask again.

**What happens next:** the web says "Invitation declined". The invitation goes away. Those who can add members in the business are told that you said no. If you are new and only have an email link, you can leave it: nothing happens unless you accept.

**To undo it:** ask the business to invite you again.

## Every setting

### Your name

- **What it does:** the name the business sees for you.
- **Choices:** any name.
- **Starts as:** empty.
- **When you change it:** it is saved when you join. You can change it later in your account.
- **Who can change it:** only you.
- **Where:** web: **Accept your invitation**, from the link in the email.

## Messages it sends

| Who | What | When |
| --- | --- | --- |
| The person invited | An email, "You are invited to" the business "on Taskiem" | An owner or an admin adds them by email, or a company that manages the business invites them |
| A new person who was given a first password | An email, "You were added to" the business "on Taskiem". It says where to sign in, not the password | They are added. They are in at once, with nothing to accept |
| The business, when you accept or decline | Nothing | |

You cannot turn the invitation email off. If you did not expect it, ignore it.

## If something goes wrong

| What you see | Why | What to do |
| --- | --- | --- |
| "This invitation link no longer works: it is over seven days old, was used already, was taken back, or a newer one was sent to you. If you have set up your account, sign in. If not, ask the person who invited you to invite you again." | 7 days passed, you already used the link, a newer invitation took its place, or the invitation was called back | If you already joined, press **Sign in**. Else open the newest email, or ask who invited you to invite you again |
| "This page needs the link from your invitation email." | The address is not complete | Open the link from the email itself, or copy the whole of it |
| "This browser cannot create passkeys. Open the link in an up-to-date browser." | The browser is too old | Open the link in another browser, or update yours |
| "this passkey is already registered" | This passkey is already used on Taskiem | Sign in with it. If you cannot, open the link on another device |
| "too many attempts" | The page was tried too many times | Wait a while, then try again |
| No email came | It is in spam, the business typed another address, or email is not on for the business | If you have a Taskiem account, look under **Invitations** there. If not, ask the business which address it typed |
| I have an account but see no **Invitations** | It was sent to another email, it was called back, or you are already in | Ask which email they typed. Look at your list of businesses too |
| "This invitation is no longer there: it was taken back or answered already. Ask the person who invited you for a new one." | The business called the invitation back, or you answered it before | Ask them to invite you again |
| The business asks for another step after you accept | It has its own rule for signing in | Do the step it shows. In the app, a company sign-in opens only in a browser |
| I joined, but see very little | Your role allows only that | Ask an owner or an admin |

## What it does not do

- It does not work in WhatsApp or Telegram. Only an invitation sent with **Add staff** is answered there.
- You cannot choose or change the role you are offered. Ask the business.
- Joining a business does not change your roles in your other businesses.
- An invitation in your account does not run out after some days. The email link does, after 7 days.
- There is no button to leave a business by yourself. Ask an owner or an admin of it to remove you.

## Questions people ask

**My boss says he invited me, but I see nothing. Where is it?** If they typed your email, look for an email from Taskiem, also in spam. If you have a Taskiem account, sign in and look at the top of the first page. If your boss typed your mobile number, look in WhatsApp.

**I already have my own shop on Taskiem. Must I make another account?** No. One account can be in many businesses. Accept, then switch between them.

**The link don expire. Wetin I go do?** Ask the person who invited you to send another. The new link works for 7 days.

**Do I need a password?** Not when you join from the link. You use a passkey.

**Can I open the link on my computer and work on my phone?** The passkey is made on the device where you open the link. Open it on the one you will use.

**If I say no, will they know?** Taskiem does not send them a message.

**Is the email real?** It names the business that wants you, and your role there. If you do not know them, ignore it. Nothing happens unless you accept.

**I am the owner. How do I know they accepted?** You are told in the bell, and on your linked chats: "Kemi joined Ada's Kitchen". You can also look on the web: open **Members & keys**. When they accept, they move from **Pending invitations** to the list.

## Related

- Add staff (`team/add-staff`): join when the invitation came on WhatsApp.
- Members and roles (`team/members-and-roles`): how an owner invites by email and calls it back.
- What each role may do (`team/what-each-role-may-do`): what you can do once you are in.
- Switching between businesses (`settings/switching`): open the business you joined.
- Passkeys and codes (`settings/passkeys-and-codes`): use your passkey, and add one on another device.
- Signing in and out (`settings/signing-in`): the ways to sign in.
