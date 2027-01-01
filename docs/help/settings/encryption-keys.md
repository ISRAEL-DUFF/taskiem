---
id: settings/encryption-keys
title: Encryption keys
area: settings
also_called: [encryption, bring your own key, BYOK, tenant key, rotate key, KMS, key service, HashiCorp Vault, OpenBao, AWS KMS, Google Cloud KMS, Azure Key Vault, Replace credentials, Check now, Return to Taskiem's key, data protection, "the tenant's encryption key is unavailable"]
for: [owner]
who_can_see: [owner]
who_can_change: [owner]
needs: []
on: [web]
sources: [web/src/pages/Keys.tsx, web/src/lib/keys.ts, web/src/App.tsx, api/keys.go, engine/access/access.go, engine/billing/plans.go, engine/billing/change.go, deploy/plans.yaml, docs/byok.md]
verified: bdc756d52
---

# Encryption keys

## What it is

Taskiem locks your secrets, your passwords for other services and people's private details, so nobody can read them without a key. This happens by itself, from the first day. You do not have to do anything.

If you do not know what this page is, you do not need it. It is for a big company, such as a bank, whose rules say it must hold a key of its own.

On this page an owner can see the key, change it for a new one, or add a key that your own company holds.

**Danger:** if you use your own key and then lose it, everything it locked is gone for ever. Nobody can bring it back, Taskiem included.

## When to use it

- Your company's rules say that the key must be changed from time to time.
- Your company's rules say that you must hold the key yourselves.
- Your own key stopped working and your automations are waiting.

If none of these is true, leave the page as it is.

## Words you will see

- **Main key**: your business's key. It locks all the smaller ones.
- **Change the main key**: put a new key in place of the old one. Some rules call this "rotate". Nothing you saved is lost.
- **Version**: which key it is, counted 1, 2, 3.
- **Locked by**: whose key protects your business's key: Taskiem's alone, or yours and Taskiem's.
- **Passwords and connections** and **Private details**: the small keys under your business's key. The page only counts them.
- **Being locked with the new key**: Taskiem moving everything to the new key, by itself.
- **Bring your own key**: use a key that your company holds.
- **Key service** or **KMS**: the service where your company keeps its keys, such as AWS KMS.
- **Credentials**: the sign-in details that let Taskiem use your key.

## Where to find it

- **Web:** in the menu, choose **Settings**, then **Encryption keys**. It is there only while the technical parts are shown: open **Settings**, **Secrets & settings**, and under **Advanced** tick **Show the technical parts**.
- **Phone:** it is not in the phone app.
- **Chat:** it is not in chat.

## Who can use it

Only an owner. Everybody else, an admin too, does not see it in the menu.

Every change asks for your passkey or a code from your authenticator app. A password is not enough. If you have neither, add one under **Account** first.

Any business can change its main key. Bringing your own key is part of the **Enterprise & Regulated** plan.

## How to

### Change your business's key for a new one

**On the web**

1. Choose **Settings**, then **Encryption keys**.
2. Press **Change the main key**, and say yes to the question. If you have no passkey and no authenticator app, it says first that you need one.
3. Press **Confirm with your passkey**, or type the code from your authenticator app.

**On the phone**

You cannot do this in the phone app.

**In chat**

You cannot do this in chat.

**What happens next:** the page says the new version is in use. Taskiem moves everything to it by itself, and you can go on working. Nobody is told.

**To undo it:** you cannot go back to the old key, and you do not need to. Everything stays readable.

### Use a key your company holds

Before you start, agree with the person who looks after your company's keys:

- Who keeps the key safe, and what happens if that person leaves. If the key is deleted, what it locked cannot be brought back.
- That the key service can be reached from the internet with an address that starts with https.
- That the credentials can do two things only: lock and unlock with this one key.

**On the web**

1. Choose **Settings**, then **Encryption keys**, and go down to **Bring your own key**.
2. Choose your **Key service**.
3. Fill in the boxes. The table under "Every setting" lists them.
4. Read the warning, and tick **I understand: a lost key means lost data, for good**.
5. Press **Verify and use this key**, and confirm with your passkey or authenticator code.

**On the phone**

You cannot do this in the phone app.

**In chat**

You cannot do this in chat.

**What happens next:** Taskiem first tries your key on a test value. If that fails, nothing changes. If it works, the page says "Your key is in use", and moves everything to it in the background.

**To undo it:** press **Return to Taskiem's key**, while your key still works.

### Check that your own key works

**On the web**

1. Choose **Settings**, then **Encryption keys**.
2. Under **Bring your own key**, press **Check now**.

**On the phone**

You cannot do this in the phone app.

**In chat**

You cannot do this in chat.

**What happens next:** you see "Your key works." or the reason it does not. If work was waiting for the key, it goes on.

**To undo it:** checking changes nothing.

### Give Taskiem new sign-in details for the same key

Do this when your company changes the token or password that Taskiem uses.

**On the web**

1. Choose **Settings**, then **Encryption keys**.
2. Press **Replace credentials** and type the new ones.
3. Press **Verify and save**, and confirm with your passkey or authenticator code.
4. When it has saved, stop the old ones in your key service.

**On the phone**

You cannot do this in the phone app.

**In chat**

You cannot do this in chat.

**What happens next:** you see "New credentials saved; your key works." If the new ones do not open the same key, the old ones stay.

**To undo it:** replace them again.

### Go back to Taskiem's key

**On the web**

1. Choose **Settings**, then **Encryption keys**.
2. Press **Return to Taskiem's key**, and say yes to the question.
3. Confirm with your passkey or authenticator code.
4. Leave your key working until the page no longer says "Being locked with the new key".

**On the phone**

You cannot do this in the phone app.

**In chat**

You cannot do this in chat.

**What happens next:** Taskiem moves everything to its own key. If you delete yours before that is finished, what was not moved yet is lost.

**To undo it:** bring your key again.

## Every setting

### Key service

- **What it does:** says where your company keeps its key.
- **Choices:** **OpenBao or Vault (transit)**, **AWS KMS**, **Google Cloud KMS** or **Azure Key Vault**.
- **Starts as:** OpenBao or Vault (transit). Nothing is used until you press **Verify and use this key**.
- **When you change it:** the boxes below change, and what you typed is cleared.
- **Who can change it:** an owner.
- **Where:** web, **Settings**, **Encryption keys**, **Bring your own key**.

What each service asks for. The person who looks after your keys has these:

| Key service | Boxes to fill |
| --- | --- |
| OpenBao or Vault (transit) | **Address**, **Key name**, and a **Token**, or the two AppRole ids. **Transit mount**, **Namespace** and **CA certificate (PEM)** only if yours has them |
| AWS KMS | **Region**, **Key**, **Access key id**, **Secret access key**. **Session token** only if yours has one |
| Google Cloud KMS | **Crypto key**, **Service account key (JSON)** |
| Azure Key Vault | **Vault URL**, **Key name**, **Key version**, **Directory (tenant) id**, **Application (client) id**, **Client secret** |

### Sign in with

- **What it does:** says how Taskiem signs in to OpenBao or Vault.
- **Choices:** **A token**, or **AppRole**, which is a pair of ids.
- **Starts as:** A token.
- **When you change it:** the boxes for the sign-in details change.
- **Who can change it:** an owner.
- **Where:** web, **Settings**, **Encryption keys**, **Bring your own key**. It shows only for OpenBao or Vault.

## Messages it sends

When Taskiem cannot use your own key, every owner is told in the bell, and on WhatsApp, Telegram or by email as they chose under **Notifications**. To tell other people, or to hear when it works again, make an alert for "Your own encryption key (BYOK) is unavailable, or works again" under **Alerts**. That alert then takes the place of the message to owners. The **Audit log** keeps every change.

## If something goes wrong

| What you see | Why | What to do |
| --- | --- | --- |
| "add a passkey or an authenticator app in Account first: changing encryption keys needs one" | You have only a password. | Press your name at the foot of the menu, and add a passkey. |
| "Taskiem could not reach your key service.", and why | The address is wrong, or the service does not accept connections from Taskiem. Nothing was changed. | Check the address, and ask whoever looks after the service to let Taskiem in. |
| "Your key service answered, but the key did not work:" and a reason | The key's name or the sign-in details are wrong. Nothing was changed. | Check them and try again. |
| "Unavailable since ..." | Your key was turned off, or your key service cannot be reached. | Turn it on again in your key service. Then press **Check now**. |
| "... automatic jobs are paused until the key works." | Automations need the key and are waiting. | Make the key work. They go on by themselves. |
| "Your plan does not include bringing your own key." | It is part of a bigger plan. | Look at **Billing**. |
| Taskiem will not move you to a smaller plan | You still use your own key. | Press **Return to Taskiem's key** first. |

While your own key does not work, Taskiem cannot read your secrets or people's private details. Some automations wait, and single sign-on and authenticator codes stop. You can still sign in with a password or a passkey.

## What it does not do

- It does not make your account harder to steal. For that, use a passkey.
- It cannot bring back what a lost key had locked.
- It does not show you the key, or the sign-in details you typed.

## Questions people ask

**Must I change the main key?**
No. Taskiem does not ask you to. Do it if your company's rules say so.

**Will my staff notice?**
No, as long as the key works.

**I run a small shop. Is my data safe if I never open this page?**
Your secrets and people's private details are locked with Taskiem's key without this page.

**Can my admin do it for me?**
No. Only an owner.

## Related

- Passkeys and codes (`settings/passkeys-and-codes`): what you confirm with.
- Your company's own sign-in (`settings/single-sign-on`): another page for big companies.
- Plans and limits (`settings/plans-and-limits`): what each plan has.
