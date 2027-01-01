---
id: paying/smartos
title: Smartos
area: paying
also_called: [smarto, smartos, smart object, group saved things, one name for everything, group accounts, contact card, "@name with two accounts", "which account", main account, ungroup, link accounts to one person]
for: [owner, staff, person]
who_can_see: [owner, admin, shift_manager, builder, operator, approver, auditor, viewer, cashier]
who_can_change: [owner, admin]
needs: []
on: [web, phone, chat]
sources: [api/saved_smart.go, api/saved_smart_chat.go, api/saved_smarto_chat.go, api/saved_suggest.go, api/saved_chat.go, api/saved.go, engine/saved/smart.go, engine/saved/suggest.go, engine/saved/saved.go, engine/access/access.go, engine/lang/messages/en.json, web/src/App.tsx, web/src/pages/Saved.tsx, web/src/pages/SavedSmart.tsx, web/src/pages/SavedSuggest.tsx, web/src/pages/SmartoCard.tsx, web/src/pages/SmartPay.tsx, web/src/pages/You.tsx, web/src/lib/saved.ts, web/src/lib/smarto.ts, mobile/lib/chat/saved_accounts.dart, mobile/lib/chat/saved_smart.dart, mobile/lib/chat/saved_suggest.dart, mobile/lib/chat/smarto_card.dart, mobile/lib/chat/smarto_sheets.dart]
verified: bdc756d52
---

# Smartos

## What it is

A Smarto is one name that holds everything you saved about one person or business: their bank accounts, phones, emails and addresses. Save Tunde once as `@tunde`, and use that one name everywhere.

You type `send 5k to @tunde` and Taskiem takes his account. You type `send 500 airtime to @tunde` and it takes his phone. When he has two accounts, Taskiem asks you which one before anything is paid.

A Smarto keeps no details of its own. It only holds other saved things, and each of those also keeps a name of its own, such as `@tunde-gtb`.

The business has its own Smartos, which everyone in it can see. You can also have your own, which only you see.

## When to use it

- You pay one supplier into two different accounts.
- You have somebody's account saved under one name and their phone under another.
- You want one short name for a person, for paying them, sending airtime and sending goods to them.
- You try to save something and the name is taken already.
- Taskiem asks "Which account for @tunde?" and you want to know why.

## Words you will see

- **Smarto**: one name for several saved things.
- **Part**: one thing inside a Smarto, such as an account or a phone.
- **Label**: what a part is called inside the Smarto, such as GTB, MTN or home.
- **Main**: the first choice of its kind. It is marked in the list when Taskiem asks which one. Automations use it.
- **Group**: put saved things together under one name.
- **Ungroup**: take the Smarto away and keep its parts.
- **Only me**: a Smarto that nobody else in the business sees.
- **••6789**: a number with only its last four digits showing.

## Where to find it

**The business's Smartos**

- **Web:** in the menu, under **Settings**, choose **Secrets & settings**. Press **Saved accounts**. When you have one, press **Smartos** above the list to see only those.
- **Phone:** tap the **Chats** tab, the three dots at the top, then **Settings**. Under **Saved**, tap **Saved things**.
- **Chat:** type `my smartos` to Taskiem.

**Your own Smartos**

- **Web:** at the top of the menu, open the list of your businesses and choose **You**. Then choose **Settings** and go down to **Your saved things**.
- **Phone:** go to your own side, **You**. Tap the three dots, then **Settings**, then **Saved things**.
- **Chat:** type `my smartos` to Taskiem. In a business chat the list shows yours and the business's together.

A cashier and a shift manager do not have **Secrets & settings** in the web menu. They use the chat.

## Who can use it

**To see the business's Smartos and use them:** everyone in the business. Numbers show only their last digits.

**To make, change or remove the business's Smartos:** an owner and an admin, and anyone in a role of your own that may manage saved things. Other staff can open one but see no buttons to change it. In chat they are told "Only someone who manages the business's saved things can change that."

**Your own Smartos:** anybody. Only you see, change and remove them. When a cashier or a shift manager makes a Smarto in chat, it goes in their own saved things.

**To pay with one:** you still need to be allowed to pay people. **Pay** and **Airtime** show on the card only then. **Deliver** and **Invoice** show only when your role and your business have those parts.

Nothing has to be turned on for Smartos.

## How to

### Make a new Smarto

You need a name and one thing you know about the person. The rest can come later.

**On the web**

1. Open your chat with Taskiem and type `new smarto`. The form opens. From the card in the chat you can also press **New Smarto**.
2. Type their **Name**. Under it you see what you will call them, such as "You will call them up as @tunde".
3. Under **What do you know about them?**, press **Account**, **Phone**, **Email** or **Address**. Fill it in and press **Done**. Do the same for the others you know.
4. Under **Who can see it?**, choose your business or **Only me**. You see this only when you may manage the business's saved things.
5. Press **Save Smarto**.

**On the phone**

1. Open your chat with Taskiem and type `new smarto`, or tap **New Smarto** on the card.
2. Type their **Name**.
3. Tap **Account**, **Phone**, **Email** or **Address**, fill it in and tap **Done**.
4. Choose who can see it, if you are asked.
5. Tap **Save Smarto**.

**In chat**

1. Type the name and one thing you know: `/smarto new tunde: 08031234567`. An account works too: `/smarto new tunde: Opay 9128940507`.
2. Taskiem shows what it read and asks to save it. It says where it will go.
3. Press **Save**. An owner or an admin can press **Keep it to myself** in its place.

In Slack, leave out the "/": type `smarto new tunde: 08031234567`.

**What happens next:** you see "Made the Smarto @tunde" and its card. You can use `@tunde` at once.

**To undo it:** remove the Smarto. What it holds stays saved until you remove that too.

### Group things you saved already

**On the web**

1. Open the saved things page: **Settings**, **Secrets & settings**, then **Saved accounts**.
2. Press **Save something**. Beside **A Smarto**, press **Choose**.
3. Type the **Name to call it up by** and the **Title**.
4. Under **What it holds**, tick two or more saved things.
5. Press **Save**.

**On the phone**

There is no form for this on the phone. Type it to Taskiem in chat. Or make a new Smarto, open it, and use **Add a part** to put your saved things in.

**In chat**

1. Type the names and the new name: `group @tunde-gtb and @tunde-mtn as @tunde`.
2. On a computer, press the send button with the mouse. If you press Enter while a list of names is open, the last name you typed is changed to one from the list.

**What happens next:** Taskiem answers "Grouped under @tunde" and lists the parts. Each part keeps its own name too. The same saved thing can be in more than one Smarto.

**To undo it:** ungroup it. The parts stay saved.

### Save something under a name that is taken

When you save a new account or phone as `@tunde` and you have a `@tunde` already, Taskiem offers to put the two together.

**On the web**

1. Save the new thing in the usual way.
2. You are asked if you want to group them. When `@tunde` is a Smarto already, it says "Add it to @tunde?". Look at the names each one will have.
3. Press **Group**. To keep them apart, press **Choose another name**.

**On the phone**

1. Save the new thing in the usual way.
2. When you see "Group under @tunde?", tap **Group them**, or tap **Choose another name**.

**In chat**

1. Save it, such as `save tunde: Opay 9128940507`.
2. Taskiem says "You already have @tunde. Save this too and group them under @tunde?" Press **Save** or **Cancel**.

**What happens next:** `@tunde` now holds both. If `@tunde` was a single saved thing before, it gets a longer name of its own, such as `@tunde-gtb`.

**To undo it:** ungroup the Smarto, or take one part out.

### Answer a grouping Taskiem suggests

When two saved things look like the same person, Taskiem offers to group them. It never groups them by itself.

**On the web**

1. Open the saved things page: **Settings**, **Secrets & settings**, then **Saved accounts**.
2. Read the suggestion, such as "Adeyemi mail and Adeyemi look like the same person. Group them under @adeyemi?"
3. Press **Group** or **Add**, or press **Not now**.

**On the phone**

1. Tap **Chats**, the three dots, **Settings**, then **Saved things**.
2. Tap **Group** or **Add**, or tap **Not now**.

**In chat**

There are no suggestions like this in chat. Type the grouping yourself, such as `group @tunde-gtb and @tunde-mtn as @tunde`.

**What happens next:** with **Group**, one Smarto holds them. With **Not now**, the same two are not offered again.

**To undo it:** ungroup the Smarto.

### Add an account, phone, email or address

**On the web**

1. Open the saved things page and press **Open** beside the Smarto. Or type `smarto tunde` in your chat with Taskiem and press **Edit** on the card.
2. Press **Add something new**. Choose **Account**, **Phone**, **Email** or **Address**.
3. Fill it in and press **Add to @tunde**.
4. To use something you saved before, press **Add a part** and then **Add** beside it.

**On the phone**

1. Open the Smarto from **Saved things**, or tap **Edit** on its card in the chat.
2. Tap **Add something new**, or **Add a part** for something you saved already.
3. Fill it in and tap **Add to @tunde**.

**In chat**

- Something new: `/smarto add tunde: Opay 9128940507`. Then press **Save**.
- Something saved already: `add @tunde-opay to @tunde`.

**What happens next:** the new part shows on the Smarto. From now on, when there are two accounts, Taskiem asks which one each time.

**To undo it:** take the part out of the Smarto.

### Use a Smarto to pay, deliver or invoice

**On the web**

1. In your chat with Taskiem, type `smarto tunde`. The card opens.
2. Press **Pay**, **Airtime**, **Deliver** or **Invoice**. This only starts the sentence in the message box. Nothing is sent yet.
3. Finish the sentence, such as the amount, and send it. **Deliver** is for goods from a linked supplier to his address, such as `deliver 20 bags of rice from @bayo to @tunde`.
4. If Taskiem asks "Which account for @tunde?", answer with the number in the list, the bank, or the last digits.
5. Check the name and the account, then go on with the payment as usual.

**On the phone**

1. In your chat with Taskiem, type `smarto tunde`.
2. Tap **Pay**, **Airtime**, **Deliver** or **Invoice**, finish the sentence and send it.
3. Answer which one, if you are asked, and check before you confirm.

**In chat**

- Pay: `send 5k to @tunde for a delivery`.
- Pay one account and not be asked: say the label too, `send 5k to @tunde opay for a delivery`, or use the part's own name, `send 5k to @tunde-opay for a delivery`.
- Airtime: `send 500 airtime to @tunde`.
- Ask for a detail: `what is @tunde phone`. The answer shows only the last digits.

**What happens next:** Taskiem always shows who and how much before it pays. The payment shows the Smarto and the part it took, with **Change** to take another account.

**To undo it:** before you confirm, do not go on. After it is paid, a payment cannot be called back.

### Make one part the main one

**On the web**

1. Open the Smarto: press **Open** beside it on the saved things page.
2. Beside the part, press **Make main**.

**On the phone**

1. Open the Smarto and tap the part.
2. Tap **Make main**.

**In chat**

Type `make @tunde-opay main`. When you have chosen the same part twice, Taskiem may offer "Make it @tunde's main account?" Press **Yes** or **No**.

**What happens next:** the part is marked **Main**. There is one main part of each kind. Taskiem still asks which one when you pay a person with two accounts. The main one is used by automations, and it is the phone given to a rider when an address has no phone of its own.

**To undo it:** make the other part the main one.

### Change a label or a part's details

**On the web**

1. Open the Smarto: press **Open** beside it on the saved things page.
2. Beside the part, press **Rename label**, type it in up to 20 letters and press **Save label**.
3. To correct the number or the bank, press **Change** beside the part. Changing an account number asks for your passkey.

**On the phone**

1. Open the Smarto and tap the part.
2. Tap **Rename label**, or **Change the details**.

**In chat**

Type `label @tunde-opay as kitchen`. To change a number, use the web or the phone: type `/smarto edit tunde` and press **Edit** on the card.

**What happens next:** the new label shows when Taskiem asks which one. The part's own name after @ does not change.

**To undo it:** change the label or the detail back.

### Take a part out

**On the web**

1. Open the Smarto: press **Open** beside it on the saved things page.
2. Beside the part, press **Remove from @tunde**. It goes at once: you are not asked again.

**On the phone**

1. Open the Smarto and tap the part.
2. Tap **Remove from @tunde**.

**In chat**

Type `remove @tunde-opay from @tunde`.

**What happens next:** the part stays saved under its own name. When only one part is left, Taskiem asks if that part should take the name `@tunde` back. **Yes** ends the Smarto. **No** keeps it. When nothing is left in it, the Smarto goes away.

**To undo it:** add the part again.

### Change the Smarto's name

**On the web**

1. Open the Smarto: press **Open** beside it on the saved things page.
2. Press **Change the name**.
3. Change the **Title** or the **Name to call it up by**, and press **Save**.

**On the phone**

1. Open the Smarto and tap **Change the name**.
2. Change it and tap **Save**.

**In chat**

Type `/smarto edit tunde` and press **Edit** on the card. You cannot type the new name to Taskiem.

**What happens next:** use the new name from now on. The old one no longer works. The parts keep their own names, so `@tunde-gtb` stays `@tunde-gtb`.

**To undo it:** change it back, if nothing else has taken the old name.

### Remove or ungroup a Smarto

The two do the same: the one name goes and the parts stay saved.

**On the web**

1. Open the saved things page.
2. Press **Remove** beside the Smarto. Or open it and press **Ungroup**.
3. Press **Remove** or **Ungroup** again to agree.

**On the phone**

1. Open the Smarto and tap **Ungroup**.
2. Tap **Ungroup** again. **Keep it** leaves it as it is.

**In chat**

Type `ungroup @tunde`: it is done at once. Or type `/smarto delete tunde`: Taskiem asks first, and you press **Yes** or **No**.

**What happens next:** the name `@tunde` is free. The parts are still there under names such as `@tunde-gtb`.

**To undo it:** group them again under the same name.

## Every setting

### Who can see it?

- **What it does:** says if the new Smarto belongs to the business or to you alone.
- **Choices:** your business's name, or **Only me**.
- **Starts as:** your business, for those who may manage its saved things. For everybody else it is always their own.
- **When you change it:** with **Only me**, no one else in the business sees it, and it goes in **Your saved things**.
- **Who can change it:** an owner, an admin, and a role that may manage saved things. Only while making it. There is no button to move a Smarto later.
- **Where:** on **New Smarto**, on the web and the phone. In chat it is **Keep it to myself**.

### Main

- **What it does:** marks one part as the first of its kind.
- **Choices:** any part. One of each kind: one account, one person's details, one address.
- **Starts as:** the first of its kind you put in.
- **When you change it:** the mark moves. Taskiem still asks which one when more than one fits.
- **Who can change it:** for the business's Smartos an owner and an admin. For your own, you.
- **Where:** open the Smarto, then **Make main** beside the part.

### Label

- **What it does:** says what a part is called inside the Smarto.
- **Choices:** 1 to 20 letters, such as GTB, kitchen or home.
- **Starts as:** a word Taskiem takes from the part: the bank, the network, "Email" or the area. Two of the same get a number, such as "GTB 2".
- **When you change it:** you can answer with the new label when Taskiem asks which one.
- **Who can change it:** for the business's Smartos an owner and an admin. For your own, you.
- **Where:** open the Smarto, then **Rename label** beside the part.

### How much a Smarto holds

- **What it does:** limits its size.
- **Choices:** up to 20 parts, and up to 5 of one kind.
- **Starts as:** these limits.
- **When you change it:** you cannot. Make a second Smarto for the rest.
- **Who can change it:** nobody.
- **Where:** Taskiem says so when you add too many.

## Messages it sends

None. A Smarto tells nobody. The person you saved is not told, and staff get no message when one is made or changed. The answers you see in chat are only to you.

Taskiem's questions in chat about a Smarto are:

| Message | When |
| --- | --- |
| "Which account for @tunde?" | You pay him and he has more than one account. |
| "Which phone for @tunde?" or "Which address for @tunde?" | More than one fits what you asked. |
| "Only @tunde-gtb is left in @tunde. Give it the name @tunde back?" | You took out all the other parts. |
| "You chose Opay for @tunde twice. Make it @tunde's main account?" | You picked one that is not the main one two times. |

## If something goes wrong

| What you see | What to do |
| --- | --- |
| "There is no Smarto called zainab." | Check the name with `my smartos`. To make it, press **Make it**. |
| "@tunde has no account saved. Send the account details, or pay an account number instead." | Add an account to the Smarto. |
| "@tunde has no phone number saved." or "@tunde has no address saved. Where should it go?" | Add it, or type it in your answer. |
| "@tunde is one saved thing. Add something to it and it becomes a Smarto." | Add a phone or an account to it. |
| "Only someone who manages the business's saved things can change that." | Ask an owner or an admin. Or make one of your own. |
| "I could not find all of those among your saved things. Type @ to see them." | Check the spelling. You also see this when one is yours and the other is the business's. |
| "Those are Ada's Kitchen's saved things. Only its owners and admins change them." | Ask an owner or an admin to change it. |
| "Choose two or more saved things." | Tick at least two. |
| "Fill in one thing you know about them. The rest can come later." | Add a phone, an account, an email or an address. |
| "You already have something called @tunde. Choose another name, or type /smarto add tunde to add to it." | Do one of the two. |
| "A Smarto holds up to 20 things. Make a second one for the rest." | Make a second one. |
| "A Smarto holds up to 5 of one kind. Make a second one for the rest." | Make a second one. |
| "A Smarto cannot hold another Smarto." | Add the parts themselves. |
| "A label is 20 letters at most." | Use a shorter label. |
| "The Smarto @tunde has been removed." | Somebody removed it. Its parts may still be saved. |

**Taskiem did not ask which account.** Only one account fits, or you said which one, as in `send 5k to @tunde opay for a delivery`. Read the account before you confirm.

**The number in the card is not complete.** That is on purpose. Someone who manages it can press **Show number** on the saved things page.

**The new thing has "Not checked" on it.** Taskiem has not got the bank's name for the account. Check the number with the person before you pay.

## What it does not do

- It does not keep money. It is not a wallet and not an account.
- It does not pick between two accounts for you.
- It cannot hold another Smarto, or things of a kind you made yourself, such as a car.
- It cannot hold your things and the business's things together.
- It does not join two Smartos into one.
- It does not learn a person's new number by itself. Change it when they tell you.

## Questions people ask

**What is a Smarto in simple words?** One name for a person's accounts, phones, emails and addresses.

**Why does Taskiem ask which account every time?** Because the person has two or more. To skip the question, use the part's own name, such as `@tunde-opay`.

**I made one the main account. Why does it still ask?** Taskiem asks each time there is more than one, so that money does not go to the wrong account.

**He closed one of his accounts. What do I do?** Take it out of the Smarto. Then find the account in **Saved** and remove it there too, so nobody pays into it.

**If I delete the Smarto, do I lose his account number?** No. The parts stay saved under their own names.

**My staff can see my Smarto?** They see the business's. They do not see one you made with **Only me**, or one on your **You** side. A business's Smarto cannot be made private later. Remove it and what it holds from the business's list, and make it again with **Only me**.

**Can my cashier make one?** Yes, for themselves. Only an owner or an admin makes one for the business.

**Why did @tunde change to @tunde-gtb?** You grouped it with something else. The Smarto took the short name, and the account got a longer one.

**Does Tunde know that I saved him?** No.

**Can I use it on WhatsApp?** Yes, when your WhatsApp is linked. It answers in words and not in a card. WhatsApp may not be on yet for every business.

**Do I need a business to have one?** No. You can make your own on your **You** side.

## Related

- Saved things (`paying/saved-things`): saving accounts, people, places and texts one by one.
- Your own kinds (`paying/your-own-kinds`): saving things like a car or a generator.
- Reminders (`paying/reminders`): being told when a saved date comes.
- Pay someone (`paying/pay-someone`): the whole of paying a person.
- What staff may pay (`paying/what-staff-may-pay`): who may pay with a Smarto.
- Airtime, data, electricity and TV (`paying/airtime-data-electricity-tv`): sending airtime to a saved phone.
