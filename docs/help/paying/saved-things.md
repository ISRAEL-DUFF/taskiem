---
id: paying/saved-things
title: Saved things
area: paying
also_called: [saved, saved accounts, payees, beneficiaries, "@mum", "@ name", saved people, saved places, saved addresses, saved texts, quick replies, price list text, meter number, smartcard number, saved documents, save as, save this, address book, contacts]
for: [owner, staff, customer, person]
who_can_see: [owner, admin, shift_manager, builder, operator, approver, auditor, viewer, cashier]
who_can_change: [owner, admin]
needs: []
on: [web, phone, chat]
sources: [api/chat_tools_private.go, api/saved.go, api/saved_check.go, api/saved_files.go, api/saved_file_links.go, api/saved_share.go, api/saved_chat.go, api/saved_words.go, api/saved_chat_share.go, api/saved_question.go, api/saved_offer.go, api/saved_uses.go, api/mentions.go, api/chat_account_card.go, api/chat_actions.go, api/customer_app.go, engine/saved/saved.go, engine/saved/kinds.go, engine/access/access.go, engine/media/chatfile.go, web/src/App.tsx, web/src/pages/Settings.tsx, web/src/pages/You.tsx, web/src/pages/Saved.tsx, web/src/pages/SavedKinds.tsx, web/src/pages/SavedCard.tsx, web/src/pages/SavedFill.tsx, web/src/pages/SavedRuns.tsx, web/src/pages/SaveAs.tsx, web/src/pages/SaveAfter.tsx, web/src/pages/ChatAccountCard.tsx, web/src/pages/CustomerChat.tsx, web/src/pages/Conversation.tsx, web/src/lib/saved.ts, mobile/lib/screens/signed_in.dart, mobile/lib/screens/you.dart, mobile/lib/chat/saved_accounts.dart, mobile/lib/chat/saved_one.dart, mobile/lib/chat/saved_files.dart, mobile/lib/chat/saved_fill.dart, mobile/lib/chat/saved_card.dart, mobile/lib/chat/saved_picks.dart, mobile/lib/chat/save_after.dart, mobile/lib/chat/account_card.dart, mobile/lib/chat/customer.dart, mobile/lib/chat/my_chat.dart]
verified: 2f3ed8539
---

# Saved things

## What it is

Saved things are details you keep once and call up later by a short name, such as `@mum` or `@bayo`. You can save a bank account, a person, a place, a text you send often, a number with a provider (a meter or a smartcard), and a photo or document.

There are two lists. **The business's** saved things are seen by everyone in the business, and owners and admins change them. **Your own** are seen only by you. No business you work in sees your own list.

## When to use it

- You pay the same supplier often and do not want to type the account number each time.
- Riders or suppliers keep asking for your warehouse address.
- You send the same price list or bank details to many customers.
- You want your meter number, your DSTV number or your CAC certificate where you can find it.
- Somebody sent you an account number or an address in a chat and you want to keep it.

## Words you will see

- **Name to call it up by**: the short name after @. It has 2 to 32 small letters or numbers, with "-" between words, like `@bola-stores`.
- **Title**: how it is shown in the list, up to 80 characters, such as Bola Stores (rice).
- **Note**: words for your own reference, up to 200 characters.
- **Checked**: the bank has told Taskiem the name on this account. The name shows as **Bank's name**.
- **Not checked**: Taskiem has not got the bank's name for this account yet.
- **••6789**: a number with only its last four digits showing.
- **Bills**: the list of your numbers with providers.
- **Sensitive details**: an account number, a person's phone or email, and a place's phone.
- **Runs that read it**: the times one of your automations used this saved thing.

## Where to find it

**The business's saved things**

- **Web:** in the menu, under **Settings**, choose **Secrets & settings**. Under **Saved**, press **Open saved accounts**. Your own list is lower on the same page, under **Your saved things**.
- **Phone:** tap the **Chats** tab, the three dots at the top, then **Settings**. Under **Saved**, tap **Saved things**.
- **Chat:** type `saved things` to Taskiem, then choose **Your saved things**.

**Your own saved things**

- **Web:** at the top of the menu, open the list of your businesses and choose **You**. Then choose **Settings** and go down to **Your saved things**.
- **Phone:** go to your own side, **You**. Tap the three dots, then **Settings**, then **Saved things**.
- **Chat:** type its name to Taskiem, like `@mum`.

On the web, a cashier and a shift manager do not have **Secrets & settings** in the menu. They reach the page by typing `saved things` to Taskiem and choosing **Your saved things**.

## Who can use it

**To see the business's saved things:** everyone in the business: owner, admin, shift manager, cashier, operator, builder, approver, auditor and viewer. Account numbers, phones and emails show only their last digits or are partly hidden in the list.

**To add, change, remove, or show a number in full:** owners and admins only. The business can also make a role of its own that may manage saved things. Others see "The business's owners and admins add and change them." and have no buttons to change them. On the phone, only a photo or document opens for them. To read a saved text or a full address, they type its name to Taskiem, like `@price-list`.

**Your own saved things:** anybody with a Taskiem account. You alone see, change and remove them. You do not need a business.

**To share the business's account numbers and other sensitive details:** owners and admins.

No part of Taskiem has to be turned on for saving. The bank's name for an account is checked only when the business has a Taskiem wallet or a connected payment company. The wallet may not be on yet for every business.

## How to

### Save a bank account

**On the web**

1. Open **Saved** and press **Save something**, under **Saved things** for the business or **Your saved things** for yourself.
2. Beside **A bank account**, press **Choose**.
3. Fill in **Name to call it up by**, like `@bayo`, and **Title**.
4. Choose the **Bank**. If the list is long, type part of the bank's name in **Find the bank** first.
5. Type the **Account number**, 10 digits. If the business can check names, you see "The bank's name for it" and the name. Make sure it is the right person.
6. Add a **Note** if you like, then press **Save account**.

**On the phone**

1. Open **Saved** and tap **Save something**, then **A bank account**.
2. Fill in **Name to call it up by** and **Title**.
3. Tap **Bank** and choose it. Type the **Account number**.
4. If the business can check names, read the bank's name under the number.
5. Tap **Save account**.

**In chat**

1. Type `save bayo: GTBank 0123456789`, with your own name, bank and number.
2. Taskiem shows what it read and which list it goes in. Tap **Save**. For an owner or admin that is the business's list, and **Keep it to myself** puts it in their own. For anybody else it goes in their own list.

**What happens next:** it is in the list, with **Checked** or **Not checked**. An account the bank does not have is not saved. Your own accounts are saved without a check. The owner of the account is not told, and no money moves.

**To undo it:** remove it from **Saved**.

### Save an account number you sent to Taskiem

Send only the account details to Taskiem in chat, such as `0123456789 GTBank`. If the business can check names, a card comes back with the bank's name for the account.

**On the web**

1. On the card, press **Save as** and the name it offers, such as **Save as @francis**.
2. Change the name if you like, and press **Save**.

**On the phone**

1. On the card, tap **Save as** and the name it offers.
2. Change the name if you like, and tap **Save**.

**In chat**

On WhatsApp or Telegram there is no card. Type `save francis: GTBank 0123456789` instead.

**What happens next:** it is saved for the business. The card says **Saved** and tells you how to pay it by name, for example "pay @francis 5k for stock". Only owners and admins see **Save as** on the card.

**To undo it:** remove it from **Saved**.

### Save a person

**On the web**

1. Open **Saved**, press **Save something**, and beside **A person** press **Choose**.
2. Fill in **Name to call it up by** and **Title**.
3. Fill in what you know: **Phone**, **Email**, **Address**, **Birthday**. None of them is a must.
4. Press **Save**.

**On the phone**

1. Open **Saved**, tap **Save something**, then **A person**.
2. Fill in the name, the title and what you know about them.
3. Tap **Save**.

**In chat**

1. Type `save bisi: 08031234567`. An email works too.
2. Check what Taskiem read and tap **Save** or **Keep it to myself**.

**What happens next:** you can choose them in forms, such as a new invoice. They are not told.

**To undo it:** remove them from **Saved**.

### Save a place

**On the web**

1. Open **Saved**, press **Save something**, and beside **A place** press **Choose**.
2. Fill in **Name to call it up by** and **Title**.
3. Type the **Street and number**. It is needed.
4. Add the **Area**, a **Landmark** and the **Phone for the rider** if you have them.
5. Press **Save**.

**On the phone**

1. Open **Saved**, tap **Save something**, then **A place**.
2. Fill in the name, the title and the **Street and number**.
3. Add the area, the rider's phone number to call and the landmark if you have them.
4. Tap **Save**.

**In chat**

1. Type `save @warehouse: 12 Herbert Macaulay Way, Yaba`.
2. Check the address and the area Taskiem read, and tap **Save**.

**What happens next:** you can use it for a delivery. A place you save for yourself is also one of your own saved addresses, and you can have up to 20 of those.

**To undo it:** remove it from **Saved**.

### Save a text you send often

**On the web**

1. Open **Saved**, press **Save something**, and beside **A text** press **Choose**.
2. Fill in **Name to call it up by**, like `@price-list`, and **Title**.
3. Type or paste **The text**, up to 4,000 characters.
4. Press **Save**.

**On the phone**

1. Open **Saved**, tap **Save something**, then **A text**.
2. Fill in the name, the title and the text.
3. Tap **Save**.

**In chat**

1. Type `save price-list:` and then your words.
2. Tap **Save**.

**What happens next:** when you choose it in a chat with somebody, its words go into your box. You can change them before you send. A text is never hidden, so do not put a PIN, a password or a code in one. Never give those to anybody, Taskiem included.

**To undo it:** remove it from **Saved**.

### Save a meter, smartcard or other number with a provider

**On the web**

1. Open **Saved**, press **Save something**, and beside **An account with a provider** press **Choose**.
2. Fill in **Name to call it up by** and **Title**.
3. In **What the provider is**, choose **Electricity**, **TV**, **Phone**, **Internet**, **Water**, **School** or **Another**.
4. Type the **Provider**, such as Ikeja Electric, and the **Number with them**.
5. Add the **Name on the account** if you like, and press **Save**.

**On the phone**

1. Open **Saved**, tap **Save something**, then **An account with a provider**.
2. Choose what the provider is, and fill in the same details.
3. Tap **Save**.

**In chat**

You cannot save one as a provider's number by typing. If you type `save shop: Ikeja Electric 45012345678`, Taskiem keeps it as a plain text. Use the web or the phone.

**What happens next:** it is under **Bills** on the Saved page. Everyone in the business sees a business's number in full.

**To undo it:** remove it from **Saved**.

### Save a photo or document

**On the web**

1. Open **Saved**, press **Save something**, and beside **A photo or document** press **Choose**.
2. Press **Choose a photo or document** and pick it: a photo up to 10 MB, or a PDF up to 25 MB.
3. Fill in **Name to call it up by**, like `@cac-certificate`, and **Title**.
4. Press **Save**.

**On the phone**

1. Open **Saved**, tap **Save something**, then **A photo or document**.
2. Tap **Choose a photo or PDF**, then **A photo** or **A PDF**.
3. Fill in the name and the title, and tap **Save**.

**In chat**

You cannot save one by typing. In the web or the phone app, use **Save as…** on a message that has the photo or document.

**What happens next:** the file is checked for safety, then kept. Everyone in the business can open a business's file.

**To undo it:** remove it from **Saved**. The file is deleted.

### Save something from a message

**On the web**

1. Open the chat. Press the arrow on the message, then **Save as…**.
2. For a photo with words, choose whether to save the words or the file.
3. Taskiem fills a form with what it read. Check it, give it a name and press **Save**.

You can also type `@` and a new name in the box, choose **Save "@chidi"…** in the list, and then choose what kind of thing it is.

**On the phone**

1. Open the chat, press and hold the message, then tap **Save as…**. For a photo with words, choose **Save the words as…** or **Save the file as…**.
2. Check the form, give it a name and tap **Save**.

**In chat**

If you talk to Taskiem on WhatsApp or Telegram, reply to a message that came from a linked business with `save this as @dangote`. It works only as a reply to such a message.

**What happens next:** from a business's chat it is saved for the business if you are an owner or admin, and for yourself if you are not. The person who sent it is not told.

**To undo it:** remove it from **Saved**. The message stays in the chat.

### Find a saved thing and see what it holds

**On the web**

1. Open **Saved**. When you have more than one kind, press **Accounts**, **People**, **Places**, **Texts**, **Bills** or **Files** to see one kind only.
2. For a photo or document, press **Open**.
3. To see everything about the rest, an owner or admin presses **Change**, and then **Cancel** after reading.

The page has no box to search. To look by name, type `@` and the first letters in a chat.

**On the phone**

1. Open **Saved**. Type in **Find by name**, or tap a kind on top.
2. Tap it. You see each detail, with **Copy** beside the ones you may need to paste.

Staff who cannot change saved things see the list but can only open photos and documents.

**In chat**

Type its name to Taskiem, like `@mum`. You see its details. Account numbers, phones and emails are partly hidden here, even your own. If you and the business both have that name, you see both.

If a linked business's name starts like your saved thing's name, Taskiem does not send your words to that business. With an account saved as `@bayo` and a linked business called Bayo Rice Mills, `pay @bayo 5k for rice` pays your saved account, and `show @bayo` shows it. For any other words, Taskiem sends nothing and says "@bayo is something you saved, and also the start of Bayo Rice Mills." To write to the business, use its full name.

**What happens next:** nothing changes, and nobody is told.

**To undo it:** there is nothing to undo.

### Ask for one detail

**On the web**

1. Open your chat with Taskiem.
2. Type your question, like `what's @warehouse's landmark?`

**On the phone**

1. Open your chat with Taskiem.
2. Type the same kind of question. Or open **Saved** and tap the thing to see it all.

**In chat**

Type `what's @mum's phone?`, with your own name and detail.

**What happens next:** Taskiem answers with that detail. A phone, an email or an account number shows only its end, with "In full on the Saved page." If it is empty, Taskiem says "@mum has no Birthday saved."

**To undo it:** there is nothing to undo.

### Show an account number in full

You need a passkey: your fingerprint, face or screen lock on this device. Your PIN is not used here.

**On the web**

1. Open **Saved** and find the account.
2. Press **Show number** and confirm with your passkey.

**On the phone**

1. Open **Saved** and tap the account.
2. Tap **Show** beside **Account number** and confirm with your passkey.
3. Tap **Copy** to copy it.

**In chat**

You cannot see it in full by typing. Use the web or the phone.

**What happens next:** the number shows until you leave the page. For a business's account, Taskiem keeps a record that you looked at it.

**To undo it:** close the page and the number is hidden again.

### Change a saved thing

**On the web**

1. Open **Saved**, find it and press **Change**.
2. Change what you want. For an account, leave the number empty to keep the one it has.
3. Press **Save changes** for an account, or **Save** for the rest. If you changed the bank or the number, confirm with your passkey.

**On the phone**

1. Open **Saved**, tap it, then **Change**.
2. Change what you want and save. If you changed the bank or the number, confirm with your passkey.

**In chat**

You cannot change one by typing. Use the web or the phone.

**What happens next:** the new details are used from now on. A changed account is checked with the bank again. Payments already sent, and copies you shared before, stay as they were. Its kind cannot change: a place cannot become a person.

**To undo it:** change it back.

### Remove a saved thing

Its details are deleted for good. Any reminders set on it are deleted too.

**On the web**

1. Open **Saved**, find it and press **Remove**.
2. Press **Remove** again to confirm.

**On the phone**

1. Open **Saved**, tap it, then **Remove**.
2. Tap **Remove** again, or **Keep it** if you changed your mind.

**In chat**

You cannot remove one by typing. Use the web or the phone.

**What happens next:** the name is free to use again. Payments you made to it stay in your records. Copies you shared with others stay with them.

**To undo it:** it cannot be undone. Save it again.

### Fill a form from something saved

**On the web**

1. In the form, press **Saved** beside the box. It is on forms that ask for a person, an address, a phone, an email, an account or a date, such as a new invoice, a delivery address or a new team member.
2. Find it under **Yours** or **The business's** and press **Use**.
3. For an account, confirm with your passkey so that the number can be filled in.

**On the phone**

1. In the form, tap **Saved** beside the box.
2. Choose the one you want. For an account, confirm with your passkey.

**In chat**

Use its name in what you type, like `deliver P-7QX4KD to @warehouse` for an order to a linked supplier, or `pay @bayo 5k for rice`.

**What happens next:** the box is filled. Nothing is sent or paid until you finish the form. If you do not use your passkey, the account number stays empty for you to type. Only owners and admins can fill in the number of a business's account.

**To undo it:** clear the box and type something else.

### Share a saved thing with a customer or another business

Sharing sends a copy of the details as they are now. You cannot take it back.

**On the web**

1. Open the chat with them. Type `@` and the start of its name, and choose it.
2. In a chat with a linked business, press send. In a chat with a customer or a person, it goes when you choose it.
3. If it has sensitive details, Taskiem asks first, for example "Share Our warehouse's phone number and details with Rivers Foods Ltd?" Press **Share**, or **Cancel** to stop.

**On the phone**

1. Open the chat. Tap **Attach**, then **Saved**, or type `@`. Choose the thing.
2. In a chat with a linked business, send the message.
3. If it asks, tap **Share**.

**In chat**

1. Type `share @our-account with Rivers`, with your own names, to Taskiem.
2. Tap **Share**, or **Cancel**.

**What happens next:** they get a card with the details in full, which they can copy or save. A customer on WhatsApp gets the details as plain lines. A saved text does not go as a card: its words go into your box for you to send. A photo or document goes as the file itself. A customer gets it only if they chat with you in the Taskiem app.

In a business's chats you can share the business's things and your own. In your own chats with people and businesses, you can share only your own.

**To undo it:** you cannot. Changing or removing the saved thing does not change the copy they have.

### Keep something that was shared with you

This is for anybody who gets the card: a customer, a friend or a linked business.

**On the web**

1. Open the chat and press the card to open it.
2. Press **Copy** beside one detail, or **Save this** to keep it all.
3. Check the name and the title, and save it.

**On the phone**

1. Open the chat and tap the card.
2. Tap the copy sign beside a detail, or **Save this**.
3. Check the name and the title, and save it.

**In chat**

On WhatsApp or Telegram, reply to a linked business's message with `save this as @dangote`.

**What happens next:** a copy goes into your own saved things. In a business's chat with a linked business, an owner or admin saves it for the business. If they change theirs later, yours does not change. Before you pay an account somebody shared, make sure it is really theirs.

**To undo it:** remove it from **Saved**.

### Save a customer or an address when Taskiem offers

Taskiem offers this after you do something new. You can leave the offer and nothing is saved.

**On the web**

1. On a new customer's first order, find the line that offers to save them, such as "Save Bola Ade for next time". After you type a new delivery address on an order you are buying, find "Save this place for next time?"
2. Press **Save**. If the name is used already, type another and press **Save**, or press **Not now**.

**On the phone**

1. Find the same offer on the order.
2. Tap **Save**. If the name is used already, choose another name, or tap **Not now**.

**In chat**

1. After you send a new customer an invoice by typing, Taskiem asks, for example, "Save Chidi Okafor as @chidi-okafor for next time?" It asks after the first invoice, and once more after the third.
2. Tap **Save**, **Keep it to myself** or **Cancel**.

**What happens next:** you see "Saved as" and the name. The offer to save an address shows to owners and admins. The offer to save a customer from an order shows to an owner. The customer is not told.

**To undo it:** remove it from **Saved**.

### Check the names of your accounts with the bank

This is for the business's accounts. It needs a Taskiem wallet or a connected payment company.

**On the web**

1. Open **Saved**. If the business has neither, an owner sees **Check names with the bank**.
2. Press **Open a Taskiem wallet**, or **I already have an account** to connect Paystack, Flutterwave, Moniepoint or Anchor.
3. When that is done, open **Saved** again. The names are checked by themselves.
4. If an account still says **Not checked**, read the line under it. If it says to choose the bank again, press **Change**, choose the bank from the list and save with your passkey. You can leave the number empty to keep it.

**On the phone**

1. Open **Saved**. Under **Check names with the bank**, tap **Open a Taskiem wallet** or **I already have an account**. The second one opens in your browser.
2. When that is done, open **Saved** again.
3. If an account still says **Not checked**, tap it and read why.

**In chat**

You cannot do this by typing. Use the web or the phone.

**What happens next:** each account shows **Checked** and the bank's name for it. Up to 25 accounts are checked each time an owner or admin opens the page. There is no button to press for it.

**To undo it:** there is nothing to undo.

### See which automations used a saved thing

This is for the business's things only. Owners and admins see it.

**On the web**

1. Open **Saved**, find the thing and press **Change**.
2. Look under **Runs that read it**. Press one to open it. It does not show on a bank account.

**On the phone**

1. Open **Saved** and tap the thing.
2. Look under **Runs that read it**.

**In chat**

You cannot see this by typing.

**What happens next:** you see up to 50, newest first. If you change the thing, the next automation to start uses the new details. Account numbers and other sensitive details are never given to an automation this way.

**To undo it:** there is nothing to undo.

## Every setting

There is nothing to set up. What a saved thing holds is told under each task.

## Messages it sends

Saving, changing or removing sends nothing to anybody. Only sharing does: the person or business gets a card or plain lines in your chat with them.

An automation of yours can send a link to a saved file in a message. The link works for one week, and only while the file is still saved.

## If something goes wrong

| What you see | Why, and what to do |
| --- | --- |
| "That name is taken: choose another." | Another thing in the same list has it. Choose another name. If Taskiem offers to group them, see Smartos (`paying/smartos`). |
| "A name uses only letters, numbers and "-" between them, like @bola-stores." | Take out other signs. |
| "A name is 2 to 32 letters or numbers, like @mum or @bola-stores." | Make it shorter or longer. |
| "An account number is 10 digits." or "Choose the bank." | Put the right number, or choose the bank. |
| "Access Bank has no account ••0000. Check the number and the bank." | The bank does not know this account, so it was not saved. Ask the person again. |
| "does not list … by that name: choose the bank again from its list to check the name." | It is saved but not checked. Press **Change** and choose the bank again. |
| "did not check the name just now; it is checked again later." | It is saved. Open **Saved** later. |
| "Add a passkey first: changing a saved account, or seeing its number in full, needs one." | On the web, add a passkey on your **Account** page, then try again. |
| "That passkey did not confirm this. Try again." | Try again with the same fingerprint, face or lock you added. |
| "Someone changed this account just now. Open it again to see it, then make your change." | Close it, open it again and make your change. |
| "Give the place its street and number.", "Write the text.", "Give the provider's name, like Ikeja Electric or DSTV." | Fill in what is missing. |
| "A birthday is a day, like 1970-03-21." | Choose a real day that is not in the future. |
| "This file is larger than 25 MB." | Use a smaller file. A photo can be up to 10 MB. |
| "This file did not pass the safety check, so it was not sent." | It is not saved. Use another copy of the file. |
| "You have … saved things, the most you can keep." or, on the phone, "You have … saved, the most there can be." | Remove one you no longer use. |
| "You can keep up to 20 places. Remove one you no longer use first." | This is for your own places. |
| "Not shared: Only those who manage the business's saved things share its account numbers and other sensitive details." | Ask an owner or admin to share it. |
| "Not shared: A text goes into your message as words: pick it with @ to put them in the box." | Open the chat with them, type `@` and choose the text there. |
| "Not shared: A file is sent as itself: attach it to the message." | Open the chat with them and choose the file there. |
| "No linked business or customer is called …" | Check the name of the business or customer. |
| "was not sent: photos and documents go in the app, and this customer isn't chatting in it." | The customer is on WhatsApp or another app. Share words instead. |
| "You are not linked with mama." after you typed `@mama` | Nothing is saved as that name. Check the spelling on the Saved page. |
| "@bayo is something you saved, and also the start of Bayo Rice Mills. I sent nothing." | To write to the business, use its full name, like `@Bayo Rice Mills`. |
| Chat shows "[nin]" where a number should be | Taskiem hid an 11-digit number in the chat. See it in full on the Saved page. |
| You cannot see **Save something** for the business | You are not an owner or admin. You can still save for yourself. |

## What it does not do

- It does not pay anybody by itself. See Paying someone (`paying/pay-someone`).
- It does not check your own accounts with the bank, only the business's.
- It does not move a thing from your own list to the business's. Save it again there.
- It does not update a copy you already shared.
- It does not show a full account number in chat.
- On a business's own WhatsApp number, only the business's saved things are kept and found, not your own.
- It does not give you your saved things back as a file or a spreadsheet.
- You keep up to 500 things of your own. A business keeps up to 2,000, or more on some plans.
- Your saved files take up to 100 MB in all, and a business's up to 500 MB.
- The web has no search box and no **Copy** on the Saved page. The phone has both.

## Questions people ask

**Can my boss see what I saved for myself?** No. Your own list is seen only by you.

**Can my cashier see our supplier's account number?** The cashier sees the bank and the last four digits, not the full number.

**Why does it say Not checked?** Taskiem has not got the bank's name for that account. The business may have no wallet or payment company, or the bank must be chosen again. Your own accounts always say this.

**I shared my account and later changed it. Do they see the new one?** No. They have the old copy. Share it again.

**Can I use capital letters in the name?** You can type them. They become small letters.

**Can two things have the same name?** Not in one list. You and the business may each have an `@bayo`, and Taskiem asks which one you mean.

**Can I save my card details or PIN?** No. There is no place for them. Never give a PIN, a password or a code to anybody, Taskiem included.

**Can I bring a list from Excel?** Yes, for a business. See Import saved things from a file (`paying/import-saved-things`).

## Related

- Your own kinds (`paying/your-own-kinds`): save a car, a generator or a tenant with your own fields.
- Import saved things from a file (`paying/import-saved-things`): bring in many at once.
- Paying someone (`paying/pay-someone`): pay an account you saved.
- Smartos (`paying/smartos`): put one person's accounts and numbers under one name.
- Reminders (`paying/reminders`): be told when a saved date comes.
- Airtime, data, electricity and TV (`paying/airtime-data-electricity-tv`): buy for a number you saved.
- Your saved addresses (`you/saved-addresses`): your own places for deliveries.
- One order (`orders/one-order`): where a new customer is offered to be saved.
- Orders to suppliers (`stock/orders-to-suppliers`): send a delivery to a saved place.
- Chatting with a linked business (`linked/chatting-with-a-business`): more about the chat you share in.
