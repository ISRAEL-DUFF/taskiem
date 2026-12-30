---
id: paying/your-own-kinds
title: Your own kinds
area: paying
also_called: [make a kind, custom kind, own kind, save a car, save a generator, save a tenant, save a pet, medical card, HMO card, vehicle papers, tenant list, kind of thing, custom fields, never share, sensitive field]
for: [owner, staff, person]
who_can_see: [owner, admin, shift_manager, builder, operator, approver, auditor, viewer, cashier]
who_can_change: [owner, admin]
needs: []
on: [web, phone]
sources: [api/saved_kinds.go, api/saved.go, api/saved_chat.go, api/saved_share.go, engine/saved/custom.go, engine/access/access.go, web/src/pages/Saved.tsx, web/src/pages/SavedKinds.tsx, web/src/pages/SavedCard.tsx, web/src/pages/SavedFill.tsx, web/src/lib/saved.ts, mobile/lib/chat/saved_kinds.dart, mobile/lib/chat/saved_one.dart, mobile/lib/chat/saved_accounts.dart, mobile/lib/chat/saved_files.dart]
verified: 7c1926a2e
---

# Your own kinds

## What it is

Taskiem can save bank accounts, people, places, texts, provider numbers and files. When none of these fits, you make a kind of your own, such as a car, a generator or a tenant. You choose the details it holds. Then you save as many of that kind as you need, each with its own name, like `@van`.

A kind is like an empty form. Each thing you save of it is one filled form.

## When to use it

- You want the plate number, insurance date and papers of each van in one place.
- You rent out flats and want each tenant's flat, rent and rent date.
- You want to know when your generator was last serviced and who services it.
- You keep health insurance cards for yourself or your family.

## Words you will see

- **The business's own kinds**: the kinds made for the business. **Your own kinds**: the ones only you see.
- **Start from**: a ready kind you can copy and change: **Car**, **Generator**, **Pet** or **Medical card**.
- **Field**: one detail of the kind, such as Plate number.
- **Required**: the thing cannot be saved until this field is filled.
- **Sensitive**: the field is kept hidden, and shown in full only with your passkey.
- **Never share**: the field is left out of anything you share.
- **Kept sealed**, or **sealed**: hidden, because the field is sensitive.
- **Kept as ••5678**: what a hidden field holds now, by its last four characters.

## Where to find it

**For the business**

- **Web:** in the menu, under **Settings**, choose **Secrets & settings**, then **Open saved accounts**. Go down to **The business's own kinds**.
- **Phone:** tap the **Chats** tab, the three dots at the top, then **Settings**, then **Saved things**. Go down to **The business's own kinds**.

**For yourself**

- **Web:** at the top of the menu, open the list of your businesses and choose **You**. Then choose **Settings** and go down to **Your own kinds**.
- **Phone:** go to your own side, **You**. Tap the three dots, then **Settings**, then **Saved things**. Go down to **Your own kinds**.

You cannot make or change a kind by typing to Taskiem.

## Who can use it

**The business's kinds:** owners and admins make, change and remove them, and save things of them. So can a role the business made that may manage saved things. Everybody else in the business sees the kinds and what is saved, with sensitive fields hidden, and has no buttons to change them.

**Your own kinds:** anybody with a Taskiem account. Only you see them.

No part of Taskiem has to be turned on for this.

## How to

### Make a kind

**On the web**

1. Open **Saved** and press **Make a kind**.
2. To begin with a ready one, press **Car**, **Generator**, **Pet** or **Medical card** under **Start from**. Its name and fields are filled in for you to change.
3. Type the **Name of the kind**, such as Tenant.
4. In **Field 1**, type the first detail, such as Flat. In **What it is**, choose what kind of detail it is.
5. Tick **Required**, **Sensitive** or **Never share** if you want them.
6. Press **Add a field** for each other detail.
7. Press **Make it**.

**On the phone**

1. Open **Saved things** and tap **Make a kind**.
2. Tap a ready one under **Start from**, or type the **Name of the kind**.
3. Under **Fields**, tap a field to change it. Type its **Label**, choose **What it is**, and set its switches. Tap **Done**.
4. Tap **Add a field** for each other detail.
5. Tap **Make it**.

**What happens next:** you see the name and "made", such as "Tenant made". The kind is in the list of own kinds, with how many fields it has and how many things are saved. It also comes first when you choose **Save something**. Nobody is sent a message.

**To undo it:** remove the kind. You can do that at once, because nothing is saved of it yet.

### Add, move or remove a field

If things are saved of this kind already, removing a field deletes what each of them holds in it. It cannot be brought back.

**On the web**

1. Beside the kind, press **Change**.
2. Press **Add a field** to add one, **Up** to move one up, or **Remove** to take one out.
3. Read the line that says what will be deleted, if there is one.
4. Press **Save**.

**On the phone**

1. Tap the kind, then **Change the kind**.
2. Tap **Add a field**, or tap a field and choose **Move it up** or **Remove this field**.
3. Read the warning about what will be deleted, if there is one.
4. Tap **Save**.

**What happens next:** a new field is empty on things you saved before. The list shows the first two filled fields of each thing, so put the most useful ones on top.

**To undo it:** close the form without saving. After you save, you can add the field again, but not what it held.

### Change a kind

**On the web**

1. Beside the kind, press **Change**.
2. Change its name, its fields or their ticks.
3. Press **Save**. If a hidden field will now show, confirm with your passkey.

**On the phone**

1. Tap the kind, then **Change the kind**.
2. Make your changes and tap **Save**. If a hidden field will now show, confirm with your passkey.

**What happens next:** everything saved of this kind changes at once. If you change what a field is, such as from words to a date, anything in it that does not fit is deleted.

**To undo it:** change it back. What was deleted does not come back.

### Save a thing of your own kind

**On the web**

1. Open **Saved** and press **Save something**. Use the button under **Saved things** for the business, or under **Your saved things** for yourself.
2. Beside your kind, such as **A tenant**, press **Choose**.
3. Fill in **Name to call it up by**, such as `@flat2`, and **Title**.
4. Fill in the fields. Those marked **Optional.** can be left empty. For a bank account, choose the bank and type the 10 digits.
5. Press **Save**.

**On the phone**

1. Open **Saved things**, tap **Save something**, then your kind.
2. Fill in the name, the title and the fields. A field that must be filled says **Needed**.
3. Tap **Save**.

**What happens next:** you see "Saved as @flat2". To read it in chat, type `@flat2` to Taskiem, or ask for one detail, like `what's @flat2's rent?`. Sensitive fields show only their last characters there.

**To undo it:** remove the thing from **Saved**.

### Read or change a thing you saved

**On the web**

1. Open **Saved** and find it. Its fields are in the line under its name.
2. To see hidden fields, press **Show hidden** and confirm with your passkey.
3. To change it, press **Change**. A hidden field is empty: type in it only to change it. Press **Save**.

**On the phone**

1. Open **Saved things** and tap it. Tap **Copy** beside a detail to copy it, or **Open** beside a photo or document.
2. To see a hidden field, tap **Show** and confirm with your passkey.
3. To change it, tap **Change**, then **Save**.

**What happens next:** if you change or replace a bank account in it, Taskiem asks for your passkey before saving.

**To undo it:** change it back.

### Share a thing of your own kind

**On the web**

1. Open the chat with the customer, person or linked business.
2. Type `@` and its name, choose it, and send if it has not gone.
3. If it has sensitive fields, Taskiem asks first, such as "Share Flat 2, Mr Okoro's details with Rivers Foods Ltd?" Press **Share** or **Cancel**.

**On the phone**

1. Open the chat. Tap **Attach**, then **Saved**, and choose it.
2. If it asks, tap **Share**.

**What happens next:** they get every filled field in full, except those marked **Never share**. A photo or document in it goes only as its file name. If they press **Save this**, they keep it as a plain text.

**To undo it:** you cannot take it back. Press **Cancel** at the question to stop.

### Remove a kind

You can remove a kind only when nothing is saved of it.

**On the web**

1. Remove each thing saved of that kind first.
2. Beside the kind, press **Remove**, then **Remove** again.

**On the phone**

1. Remove each thing saved of that kind first.
2. Tap the kind, then **Remove the kind**, then **Remove kind**. Tap **Keep it** if you changed your mind.

**What happens next:** the kind leaves the list, and its name can be used again.

**To undo it:** it cannot be undone. Make the kind again.

## Every setting

### Name of the kind

- **What it does:** names the kind in the list and under **Save something**.
- **Choices:** any words up to 40 letters. Two of your kinds cannot have the same name, and you cannot use a name Taskiem has already, such as Place.
- **Starts as:** empty, or the name of the ready kind you started from.
- **When you change it:** the new name shows everywhere at once. What is saved stays.
- **Who can change it:** owners and admins for the business; you for your own.
- **Where:** web and phone, in **Make a kind** or when you change it.

### What it is

- **What it does:** says what a field can hold, so mistakes are caught when you save.
- **Choices:** **Words** (up to 200 characters), **A number**, **Money (₦)**, **A date**, **A phone**, **An email**, **A choice from a list**, **A place (an address)**, **A bank account**, **A photo or document**.
- **Starts as:** **Words**.
- **When you change it:** things already saved keep what fits the new choice. The rest is deleted.
- **Who can change it:** owners and admins for the business; you for your own.
- **Where:** web and phone, on each field.

A bank account here is not checked with the bank, and you cannot pay it by its @name. To pay an account by name, save it as a bank account.

### Its choices

- **What it does:** gives the list to pick from, such as Petrol, Diesel and Gas.
- **Choices:** 2 to 30, one on each line.
- **Starts as:** empty. It shows only when the field is **A choice from a list**.
- **When you change it:** a saved thing that holds a choice you took out loses it.
- **Who can change it:** owners and admins for the business; you for your own.
- **Where:** web and phone, on the field.

### Required

- **What it does:** stops a thing being saved while this field is empty.
- **Choices:** on or off.
- **Starts as:** off. In the ready kinds it is on for the main field, such as Plate number.
- **When you change it:** things saved before stay. The next time you change one, you must fill it.
- **Who can change it:** owners and admins for the business; you for your own.
- **Where:** web and phone, on each field.

### Sensitive

- **What it does:** hides the field in lists and in chat, except its last characters. It is shown in full only with a passkey. Taskiem asks before it is shared.
- **Choices:** on or off. It is always on for a bank account and for a field marked **Never share**. A photo or document cannot be sensitive.
- **Starts as:** off. In the ready kinds it is on for Chassis number and Member number.
- **When you change it:** it holds for everything saved of the kind at once. Turning it off asks for your passkey if things are saved with that field filled.
- **Who can change it:** owners and admins for the business; you for your own.
- **Where:** web and phone, on each field.

### Never share

- **What it does:** keeps the field out of anything you share with a customer, a person or a business.
- **Choices:** on or off.
- **Starts as:** off.
- **When you change it:** it holds for what you share from now on. Copies already shared do not change. Turning it off asks for your passkey if things are saved with that field filled.
- **Who can change it:** owners and admins for the business; you for your own.
- **Where:** web and phone, on each field.

## Messages it sends

Making, changing or removing a kind sends nothing. A thing you save of it goes to somebody only when you share it.

## If something goes wrong

| What you see | Why, and what to do |
| --- | --- |
| "Give the kind a name, such as Car or Generator." | Type the name of the kind. |
| "Give each field a label." | A field has no name. Fill it or remove it. |
| "Two fields are called Phone: give each its own label." | Change one of them, such as Agent's phone. |
| "Give House type at least 2 choices." | Type the choices, one on each line. |
| "Taskiem has that kind already: choose it when you save one." | Use Taskiem's own kind, or choose another name. |
| "You have a kind by that name: choose another." | Choose another name. |
| "Flat is needed." | Fill in that field. |
| "Rent should be an amount in naira, such as 25,000." | Type only the amount. |
| "Refund account: choose the bank and type its 10-digit account number." | One half is missing. Fill in both, or clear both. |
| "1 saved thing is of this kind: remove or change them first." | Remove the things saved of the kind, then remove the kind. A saved thing cannot be moved to another kind, so if you still need it, leave the kind or save it again as another kind first. |
| "You have 40 kinds of your own, the most you can make." | Remove a kind you do not use. |
| "That kind is gone. Choose another." | Somebody removed the kind while you were filling in the form. |
| "Add a passkey first: changing a saved account, or seeing its number in full, needs one." | On the web, add a passkey on your **Account** page, then try again. |
| A long code shows where the photo or document should be | On the web and in chat, the file shows as a code, not its name. Open it on the phone. |
| You cannot see **Make a kind** for the business | You are not an owner or admin, or the business has 40 kinds already. |

## What it does not do

- A business can have up to 40 kinds, and you can have up to 40 of your own.
- A kind has up to 30 fields. A field's label has up to 60 letters.
- You cannot make or change a kind, or save a thing of it, by typing to Taskiem.
- The web cannot open a photo or document kept in a field. The phone can.
- You cannot bring in things of your own kind from a spreadsheet.
- You cannot move a kind from your own list to the business's. Make it again there.

## Questions people ask

**What is the difference between Sensitive and Never share?** A sensitive field is hidden until you use your passkey, but it is shared in full if you say yes. A field marked Never share is hidden too, and is never shared.

**Can my staff see the tenant's phone number?** Not if you mark that field **Sensitive**. Then only owners and admins can show it in full.

**Can Taskiem remind me when the insurance is due?** Yes, if the field is **A date**. See Reminders (`paying/reminders`).

**I removed a field by mistake. Can I get back what was in it?** No. Add the field again and type it in again.

**Can I keep my ATM card PIN in a sensitive field?** No, do not. Never write down or give a PIN, a password or a code to anybody, Taskiem included.

## Related

- Saved things (`paying/saved-things`): the kinds Taskiem has already, and sharing and using what you saved.
- Reminders (`paying/reminders`): be told when a date you saved comes.
- Import saved things from a file (`paying/import-saved-things`): bring in accounts, people and places from a spreadsheet.
- Smartos (`paying/smartos`): put several things of one person under one name.
