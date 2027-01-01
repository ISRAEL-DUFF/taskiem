---
id: settings/single-sign-on
title: Your company's own sign-in
area: settings
also_called: [single sign-on, SSO, company sign-in, sign in with company account, identity provider, Okta, Microsoft Entra, Google Workspace sign-in, OpenID Connect, OIDC, SAML, SCIM, provisioning, add staff automatically, remove staff automatically, Enforce, verify a domain, TXT record, SCIM token, "Your organisation signs in with its own company account"]
for: [owner, staff]
who_can_see: [owner, admin]
who_can_change: [owner, admin]
needs: []
on: [web, chat]
sources: [web/src/pages/Members.tsx, web/src/pages/Login.tsx, web/src/pages/Switch.tsx, web/src/App.tsx, mobile/lib/screens/switcher.dart, api/sso.go, api/scim.go, api/chat_signin.go, api/roles.go, api/billing.go, engine/billing/plans.go, engine/billing/service.go, engine/access/access.go, engine/lang/messages/en.json, deploy/plans.yaml]
verified: bdc756d52
---

# Your company's own sign-in

## What it is

Some big companies give each worker one company account, and use it to sign in to everything. This page joins that account to Taskiem. Your staff sign in the company's way, with no separate Taskiem password.

If you do not know what this is, you do not need it. Your staff sign in with a phone number, an email or a passkey.

There are two parts, and you can use one without the other:

- **Single sign-on**: people sign in with the company account.
- **Provisioning (SCIM)**: when your company adds or removes a worker in its own list, Taskiem adds or removes them too.

The person who looks after your company's computers should do this with you. It changes this business only.

## When to use it

- Your company has a rule that everybody signs in with the company account.
- You want a worker who leaves to lose Taskiem the same day, without a separate step.
- You add many staff and do not want to invite each one.

## Words you will see

- **Identity provider**: the service that holds your company's accounts.
- **OpenID Connect** and **SAML 2.0**: the two ways such a service can talk to Taskiem. Your identity provider tells you which one it uses.
- **Domain**: the part of your emails after the @, such as `zumabank.example`.
- **TXT record**: a line of text you add where your domain is managed. It proves the domain is yours.
- **Verified**: Taskiem found that line, so it accepts sign-in for that domain.
- **Enforce**: people with those emails must use the company sign-in.
- **Group**: a list of people at your identity provider, such as "Till staff".
- **SCIM**: the way your identity provider tells Taskiem who joined and who left.
- **SCIM token**: a long password for your identity provider to use. It is not for a person.

## Where to find it

- **Web:** in the menu, choose **Team**, then **Members & keys**. Go down to **Single sign-on** and **Provisioning (SCIM)**.
- **Phone:** it is not in the phone app.
- **Chat:** it is not set up in chat. `sign in` in chat gives the link to the company sign-in when it is enforced.

## Who can use it

| Who | What they can do |
| --- | --- |
| Owner | Everything |
| Admin | See it, create a SCIM token, and set the roles for **Provisioning (SCIM)** |
| Other staff | They do not see the page. They only sign in |

**Single sign-on** is part of the **Business** and **Enterprise & Regulated** plans. **Provisioning (SCIM)** is part of **Enterprise & Regulated** only.

## How to

### Add your identity provider

Check every box before you press **Add**. The page has no way to change or delete a provider after you add it. You can only turn it off.

**On the web**

1. Choose **Team**, **Members & keys**, and go down to **Single sign-on**. Press **Add identity provider**.
2. In **Protocol**, choose **OpenID Connect** or **SAML 2.0**.
3. Type a **Name** that you will know, such as "Office sign-in".
4. For OpenID Connect, fill in **Issuer URL**, **Client ID** and **Client secret**. For SAML, paste the text your provider gives you into **Identity provider metadata (XML)**.
5. In **Default roles**, type the role everybody gets, such as `viewer`. Copy the role's name exactly from the list of roles on the same page. If your business has no such role, Taskiem says so and asks before it saves.
6. If you use groups, fill in **Group mapping**, one group on a line: `Till staff = cashier`.
7. Press **Add**.
8. Copy the addresses the page now shows into your identity provider. For OpenID Connect it is the **Redirect URI**. For SAML they are the **Entity ID** and the **ACS URL**.

**On the phone**

You cannot do this in the phone app.

**In chat**

You cannot do this in chat.

**What happens next:** nothing changes for your staff yet. It works only after you verify a domain.

**To undo it:** press **Disable**. It stays on the page, turned off.

### Prove your domain is yours

**On the web**

1. On the provider's card, type your domain in **Add a domain**, such as `zumabank.example`, and press **Add**.
2. The page shows a TXT record: a name and a value. Add it where your domain is managed.
3. Come back and press **Verify**.

**On the phone**

You cannot do this in the phone app.

**In chat**

You cannot do this in chat.

**What happens next:** the domain says "verified". From then on, anybody who types an email on that domain sees **Continue with single sign-on**. A new record can take some hours to be seen. If it is not seen yet, try again later.

**To undo it:** the page has no way to remove a domain. Press **Disable** to stop the whole provider.

### Make everybody use it

Before you do this, sign in with it yourself and ask one worker to try. Know two things first:

- The phone app cannot do the company sign-in. Your staff must use this business on the web.
- Owners can still use a password or passkey, so you are not locked out if the provider breaks.

**On the web**

1. On the provider's card, tick **Enforce**.
2. Taskiem says who it is for and what stops. Press OK.

**On the phone**

You cannot do this in the phone app.

**In chat**

You cannot do this in chat.

**What happens next:** Staff with emails on your verified domains cannot use a password or a passkey any more, and cannot open this business in the phone app. They are not told, so tell them.

**To undo it:** take the tick off.

### Sign in with the company account

This is for staff, once an owner has set it up.

**On the web**

1. On the sign-in page, press **Sign in with email**, and type your work email.
2. Press **Continue with single sign-on**.
3. Sign in on your company's page. You come back to Taskiem.

If you are already in Taskiem and the business is locked, choose it and press **Continue with your company's sign-in**.

**On the phone**

The phone app cannot do it. It says the business "Opens on the web, with your company's sign-in". Open Taskiem in your browser.

**In chat**

If your WhatsApp or Telegram is linked, send `sign in`. When the sign-in is enforced, Taskiem answers "Your organisation signs in with its own company account" with the link.

**What happens next:** you are in, with the roles your company gave you. If they moved you to another group, your roles change when you sign in.

**To undo it:** sign out.

### Let your company's list add and remove staff

**On the web**

1. Choose **Team**, **Members & keys**, and go down to **Provisioning (SCIM)**.
2. Press **Edit roles**. In **Default roles**, type the role everybody gets.
3. In **Group mapping**, type one group on a line: `Till staff = cashier`. Copy role names exactly. Press **Save**.
4. Press **Create SCIM token**, and press OK. Copy the token at once. It is shown one time only, and works for one year.
5. In your identity provider, paste the **SCIM base URL** from the page, and the token.

Give the token only to your identity provider. Whoever has it can add and remove staff.

**On the phone**

You cannot do this in the phone app.

**In chat**

You cannot do this in chat.

**What happens next:** people your company adds appear under Members, with their roles. Taskiem emails each new person that they were added, and how to sign in. Somebody who already has a Taskiem account may get an invitation to accept instead. When your company turns somebody off, all their roles here are taken away and they are signed out of this business. An owner is never removed this way.

**To undo it:** under **API keys** on the same page, find "SCIM provisioning" and press **Revoke**. People already added stay.

## Every setting

### Enforce

- **What it does:** people on your verified domains must use the company sign-in.
- **Choices:** ticked or not.
- **Starts as:** not ticked.
- **When you change it:** at once, a password or passkey stops working for them, except for owners.
- **Who can change it:** an owner.
- **Where:** web, **Members & keys**, **Single sign-on**, the provider's card.

### Create members on first sign-in

- **What it does:** a person with a work email who is not in the business yet is added when they first sign in.
- **Choices:** ticked or not.
- **Starts as:** ticked.
- **When you change it:** without the tick, only people already in the business can come in. Others read "You are not a member of this organisation in Taskiem."
- **Who can change it:** an owner.
- **Where:** web, **Members & keys**, **Single sign-on**, the provider's card.

### Disable and Enable

- **What it does:** turns the whole provider off or on.
- **Choices:** on or off.
- **Starts as:** on.
- **When you change it:** off, everybody signs in the ordinary way again. Somebody who was added by the company sign-in may need to choose a password first.
- **Who can change it:** an owner.
- **Where:** web, **Members & keys**, **Single sign-on**, the provider's card.

### Default roles and Group mapping, for sign-in

- **What it does:** decides what people may do when they come in this way. Groups give roles on top of the default ones.
- **Choices:** any role in your business. Leave **Groups claim** or **Groups attribute** as `groups`, unless your provider says another word.
- **Starts as:** `viewer`, with no groups.
- **When you change it:** each person's roles follow when they next sign in this way. A role given in another way stays.
- **Who can change it:** an owner.
- **Where:** web, **Members & keys**, **Single sign-on**, the provider's card, **Edit roles**.

### Default roles and Group mapping, for Provisioning

- **What it does:** decides the roles of people your company's list adds.
- **Choices:** any role except owner.
- **Starts as:** `viewer`, with no groups.
- **When you change it:** everybody added this way changes at once. They are not told.
- **Who can change it:** an owner or an admin. An admin cannot give a role that can do more than they can.
- **Where:** web, **Members & keys**, **Provisioning (SCIM)**, **Edit roles**.

### Approve for owners

- **What it does:** lets owners use a provider that no owner set up.
- **Choices:** press it once.
- **Starts as:** approved, when an owner added the provider. You see the button only on an old one that an admin added.
- **When you change it:** owners can use the company sign-in too.
- **Who can change it:** an owner.
- **Where:** web, **Members & keys**, **Single sign-on**, the provider's card.

## Messages it sends

| Message | Who gets it | When | Can it be turned off |
| --- | --- | --- | --- |
| "Your organisation signs in with its own company account", with a link | The person who asked, on WhatsApp or Telegram | They send `sign in` while **Enforce** is on | No |
| "You were added to" your business "on Taskiem", or an invitation, by email | The person your company's list added | They are added by **Provisioning** | No |

Nothing else is sent. A person who is removed gets no message from Taskiem. The **Audit log** keeps every change.

## If something goes wrong

| What you see | Why | What to do |
| --- | --- | --- |
| "the ... plan does not include single sign-on; upgrade on the Billing page" | Your plan does not have it. | Ask an owner to look at **Billing**. |
| "Taskiem could not read the sign-in settings of", an address, and why | The **Issuer URL** is wrong, or your provider did not answer. | Copy it again. It starts with https. |
| "saml: metadata: ..." | The text you pasted is not complete. | Copy the whole file from your provider. |
| "no TXT record ... yet (DNS can take a while)" | Taskiem does not see your record yet. | Check the name and value, wait some hours, and press **Verify** again. |
| "... is already claimed here" | You added this domain before. | Look on the other provider's card. |
| "another business has verified ..." | Another business on Taskiem proved this domain. | Find who in your company did it. |
| "this organisation signs in with single sign-on" | You used a password, and **Enforce** is on. | Press **Continue with single sign-on**. |
| "You are not a member of this organisation in Taskiem. Ask your administrator." | You are not in the business, or your company turned you off. | Ask your owner or admin. |
| "This sign-in is not for your email domain." | Your email is not on the verified domain. | Use your work email. |
| "Owners cannot use this single sign-on until an owner approves it." | No owner approved this provider. | Sign in with your password or passkey, and press **Approve for owners**. |
| "Single sign-on did not complete. Try again, or ask your administrator." | It took too long, or your provider refused. | Start again from the sign-in page. |
| "owner is granted by hand, not provisioned" | You typed `owner` in the roles for Provisioning. | Take it out. Make owners under Members. |
| Somebody came in but can do nothing | A role name was typed wrong. | Press **Edit roles** on the provider's card, or under Provisioning, and type the name as it is in the list of roles. |
| Your company's changes stopped coming | The SCIM token is a year old, or was revoked. | Press **Create SCIM token** and give your provider the new one. |

## What it does not do

- It does not work in the phone app.
- You can change a provider's roles, but not its address or secret, and you cannot delete a provider or a domain on the page. You can add a second provider, but one domain can be on only one of them.
- It does not remove an owner.
- It does not tell a person that they were removed.
- It does not sign customers in. It is for your staff only.

## Questions people ask

**Will I be locked out if our provider breaks?**
No. An owner can press **Owner? Use your password** on the sign-in page.

**What happens to a worker who leaves?**
With Provisioning, they lose this business when your company turns them off. With sign-in alone, remove them under Members too.

**Does it change the worker's other businesses?**
No. Roles are taken away in this business only.

**How long does the SCIM token last?**
A year. Make a new one before then.

## Related

- Signing in and out (`settings/signing-in`): the ordinary ways to sign in.
- Plans and limits (`settings/plans-and-limits`): what each plan has.
- Keys for other systems (`settings/api-keys`): where the SCIM token is listed and stopped.
- Passkeys and codes (`settings/passkeys-and-codes`): what owners use when the provider is down.
