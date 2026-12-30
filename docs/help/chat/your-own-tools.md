---
id: chat/your-own-tools
title: Your own tools
area: chat
also_called: [make a tool, add a tool, custom tool, my own command, slash word, use it from chat, your tools, yours, ready-made tools, tools for the chat, always ask before it runs, app icon shortcut, own form in chat, pin as a page]
for: [owner, staff]
who_can_see: [owner, admin, builder, operator]
who_can_change: [owner, admin, builder]
needs: []
on: [web, phone, chat]
sources: [web/src/pages/UseFromChat.tsx, web/src/pages/MadeToolSheet.tsx, web/src/pages/Editor.tsx, web/src/pages/Templates.tsx, web/src/pages/ChatComposer.tsx, web/src/pages/Settings.tsx, web/src/lib/toolbuild.ts, web/src/lib/toolanswer.ts, web/src/forms/DeviceField.tsx, mobile/lib/chat/made_tools.dart, mobile/lib/chat/recipes.dart, mobile/lib/chat/signature_pad.dart, mobile/lib/chat/tool_in_box.dart, mobile/lib/chat/taskiem.dart, mobile/lib/app/shortcuts.dart, mobile/lib/app/applinks.dart, api/tools.go, api/tools_chat.go, api/tools_buttons.go, api/tools_device_chat.go, api/whatsapp_approvals.go, engine/forms/toolinputs.go, engine/wdcheck/tool.go, engine/access/access.go]
verified: 32c4c5d3b
---

# Your own tools

## What it is

A tool of your own is a small form your business adds to the chat. It has a name and a word, such as `/fuel`. A person types the word, answers its questions, and gets an answer in the chat.

Each tool is made from a workflow: steps your business set up in Taskiem that run one after another. **Use it from chat** turns a workflow into a tool. Taskiem also has ready-made tools you can add.

## When to use it

- Staff keep writing the same thing on paper, such as fuel bought.
- Staff need to ask for something and get a yes or a no, such as a new printer.
- You want to look up a customer in a list by typing a name.
- You want a list of open jobs, with a button to mark each one done.

## Words you will see

- **Your tools** (web) or **Yours** (phone): where your business's tools show.
- **Use it from chat**: the switch that makes a workflow a tool.
- **The word to call it by**: what people type after `/`.
- **Tools for the chat** (web) or **Ready-made tools** (phone): tools Taskiem prepared for you to add.
- **Draft**: saved, but nobody can use it yet.
- **Publish**: make it work for everybody who may use it.
- **Answers at once**: it only reads, so it runs without asking you first.
- **Asks yes first**: it shows what will run and waits for your yes.
- **Asks for your passkey**: it moves money, so it needs your yes and your passkey, which is your fingerprint, face or screen lock.
- **Run**: one use of a tool.

## Where to find it

- **Web, to use a tool:** in the menu, choose **Chat**, then **Taskiem**. Press the four small squares. Your tools are under **Your tools**.
- **Web, to make one:** in the menu, open **Build**, choose **Workflows**, open the workflow, then press **Settings**. Look for **Use it from chat**.
- **Web, to add a ready-made one:** in the menu, open **Build**, choose **Templates**, then **Tools for the chat**.
- **Phone, to use a tool:** tap **Chats**, then **Taskiem**, then the four small squares, then **Yours**.
- **Phone, to add a ready-made one:** in the same place, tap **Add a tool**.
- **Chat:** on WhatsApp, Telegram or Slack, send `tools`. Your business's tools are listed with their words.

### Ready-made tools

You can change the word when you add one.

| Tool | Its word | What it does | Before it runs |
|---|---|---|---|
| **Add a record** | `/add-sale` | Adds a row to a table of yours | Asks yes |
| **Ask for approval** | `/ask-approval` | Sends what you need, and why, to the person who decides. You are told the answer | Asks yes |
| **Ask a system** | `/check-order` | Asks another system and shows two parts of its answer. Needs somebody technical | Answers at once |
| **Today's list** | `/sales-today` | Shows the rows added to a table today. Comes with a daily report | Answers at once |
| **List and act** | `/open-tickets` | Shows open rows, each with **Mark it done** | Asks yes |
| **Look up** | `/find-customer` | Finds a row in a table and shows it | Answers at once |
| **Tell the team** | `/tell-team` | Sends a message to everybody with a role | Asks yes |
| **Mark it handled** | `/handle` | Marks a row handled. Comes with a daily check of the table | Asks yes |

## Who can use it

- **Use a tool:** owners, admins, builders and operators. A tool can be kept to some of these roles. Owners can always use every tool.
- **Make or change a tool:** owners, admins and builders.
- **Publish a tool:** owners and admins. A builder saves a draft and asks one of them.
- **Turn on Always ask before it runs:** owners only.

Cashiers, shift managers, approvers, auditors and viewers cannot use these tools. They do not see them under **Your tools**. A tool's page tells them: "There is no tool called /fuel that you can use here."

WhatsApp, Telegram and Slack may not be on yet for every business.

## How to

### Add a ready-made tool

This is the easiest way to make your first tool.

**On the web**

1. In the menu, open **Build** and choose **Templates**.
2. Press **Tools for the chat** and choose a tool.
3. Under **Details**, type **Its word** and fill in the rest, such as the table it uses.
4. Press **Create draft**, then **Open the draft**.
5. Press **Publish**.

**On the phone**

1. In the chat with Taskiem, tap the four small squares, then **Add a tool**.
2. Choose a tool. Type **The word to type in the chat**, and fill in anything else it asks.
3. Tap **Add it as a draft**.
4. An owner or an admin publishes it: on the web, or by sending `publish` and its name to Taskiem.

On the phone you cannot choose the table. Do that on the web before you publish.

**In chat**

You cannot add a ready-made tool by typing. Once the draft is there, an owner or an admin can send `publish` and the draft's name, such as `publish ask for approval`.

**What happens next:** it is only a draft until it is published. If your word is taken, the tool gets the next free one, such as `/ask-approval-2`, and Taskiem tells you. After publishing, it shows under **Your tools**.

**To undo it:** turn off **Use it from chat** in the workflow's Settings, then press **Publish**.

### Make a tool from a workflow

The workflow must be one that somebody starts by hand.

**On the web**

1. In the menu, open **Build**, choose **Workflows** and open the workflow.
2. Press **Settings**.
3. Turn on **Use it from chat**.
4. Fill in **Its name**, **The word to call it by** and **What it is for**.
5. Under **What should it say back?**, choose the answer.
6. To keep it to some people, tick their roles under **Who can start it**.
7. Press **Publish**.

The questions a tool asks are part of its workflow. A ready-made tool comes with its questions. To write or change them by hand, an owner or an admin turns on **Advanced** in Settings, and a box named **Inputs schema** shows in the workflow's Settings. It is technical, so ask somebody who knows how.

**On the phone**

You cannot do this on the phone. Do it on the web.

**In chat**

You cannot do this in chat. Do it on the web.

**What happens next:** you see "is published; new runs use it". Under the form, **As published** says if the tool answers at once, asks yes first, or asks for your passkey. People find it by `/` and its word.

**To undo it:** turn off **Use it from chat** and press **Publish**. The word stops working. The workflow stays.

### Use a tool

**On the web**

1. In the chat with Taskiem, type `/` and the word, such as `/fuel`. Press the tool.
2. Answer the questions. Or type a sentence in **Fill from words**, press **Fill**, and check what it filled in.
3. Press **Go**. If the button says **Next**, press it, check what will run, then press **Yes**.
4. Read the answer. Press **Use it again** for another.

You can also type the word and your answer together, such as `/fuel diesel 4500`, and press Enter. The form opens filled in. Check it: words can land in the wrong box.

**On the phone**

1. In the chat with Taskiem, tap the four small squares, then **Yours**, then the tool. It sits in the message box.
2. Type your answer and send it, or tap **Open the form**.
3. Check the form, then tap **Run it**. If the button says **Next**, tap it, check, then tap **Yes, run it**.

**In chat**

1. On WhatsApp, Telegram or Slack, send the word, such as `/fuel`. On Slack, leave out the `/`.
2. Answer each question it asks. It asks only what the tool must have.
3. If it asks, reply `yes` to start it, or `cancel` to stop.

If the tool has one question, you can send the answer with the word: `/fuel diesel`. A tool that moves money cannot finish here. Taskiem sends a link, and you start it on the web or in the app with your passkey.

**What happens next:** the answer comes when the tool finishes. If somebody must approve first, it says who it is waiting for. A tool that asks yes waits 10 minutes for it.

**To undo it:** before you say yes, press **Change** or close the form. After it runs, there is no undo in the tool. Correct what it did in the place it did it, such as the table.

### Send a photo, a signature, a place or a code

Some tools ask for these.

**On the web**

1. **Photo:** press **Choose File** and pick a picture.
2. **Signature:** draw in the box with a mouse or a finger. Type **Name of who signed** if it is there. **Clear** starts again.
3. **Place:** press **Use my location**, or **Type the address instead**.
4. **Code:** type the code under the barcode. Some browsers also show **Scan with the camera**.

**On the phone**

1. **Photo:** tap **Take a photo**. **Take it again** replaces it.
2. **Signature:** tap **Sign on the screen**, sign above the line with a finger, then tap **Use this signature**.
3. **Place:** tap **Use my location**.
4. **Code:** tap **Scan**.

**In chat**

1. **Photo:** send the photo when it asks. This works on WhatsApp and Telegram.
2. **Place:** attach your location when it asks. This works on WhatsApp and Telegram.
3. **Code:** type it. A chat cannot scan.
4. **Signature:** you cannot sign in a chat. Use the app or the web.

**What happens next:** the photo or signature goes with your answers when the tool starts.

**To undo it:** before it starts, choose another photo or press **Clear**. If you cannot give one, press **I can't answer this** on the web or **Can't** on the phone.

### Press a button on an answer

Some answers have buttons, such as **Mark it done** beside each row.

**On the web**

1. If the answer is a list, press **See all**. The buttons show there.
2. Press the button. The form of the tool it opens is filled in for you.
3. Press **Go**, or **Next** and then **Yes**.

**On the phone**

1. Tap **See all** under a list.
2. Tap the button beside the row.
3. Check the form and tap **Run it** or **Next**.

**In chat**

1. Tap the button under the answer. On WhatsApp, a list opens first: choose the row, then its button.
2. Answer anything it still needs, and reply `yes` if it asks.

**What happens next:** the button only opens the tool, filled in. Nothing runs until you go on. Some buttons work once: the next person sees "Already done", who did it, and the time.

**To undo it:** close the form before you go on.

### Open a tool's own page

**On the web**

1. Open your Taskiem address with `/tools/` and the word at the end, such as `/tools/fuel`.
2. The form opens at once. Close it to see the page: the tool's name, what it is for, and **Use** with its name.

You can send this link to somebody in your business. It opens only for people who may use the tool.

**On the phone**

There is no such page in the app. The link opens in the phone's browser. In the app, open the tool from **Yours**.

**In chat**

For a tool that moves money, Taskiem sends you this link by itself.

**What happens next:** opening the page starts nothing.

**To undo it:** close the page.

### Open a tool from the app's icon

**On the web**

You cannot. This is for the phone.

**On the phone**

1. On your phone's home screen, hold your finger on Taskiem's icon.
2. Tap the tool. You see **Scan a code** and up to three of your tools.

**In chat**

You cannot. This is for the phone.

**What happens next:** Taskiem opens with the tool's form. The tools you opened last on this phone come first.

**To undo it:** close the form. The tools leave the icon when you sign out or move to another business.

### Pin an answer as a page

**On the web**

1. Use a tool that answers at once with a card or a list.
2. Under the answer, press **Pin as a page**. Only owners and admins see it.
3. Choose what the page shows and who may open it, then press **Publish**.

**On the phone**

You cannot do this on the phone. Do it on the web.

**In chat**

You cannot do this in chat. Do it on the web.

**What happens next:** Taskiem makes a draft page fed by the tool. Only people who change pages see it until you publish it.

**To undo it:** leave the page as a draft.

## Every setting

### Use it from chat

- **What it does:** makes the workflow a tool people can call from the chat.
- **Choices:** on or off. Only for a workflow you start by hand.
- **Starts as:** off. On for a ready-made tool.
- **When you change it:** it counts after you press **Publish**.
- **Who can change it:** owners, admins and builders. Owners and admins publish.
- **Where:** web, the workflow's **Settings**.

### Its name

- **What it does:** what the tool is called under **Your tools**.
- **Choices:** up to 40 letters.
- **Starts as:** the workflow's name.
- **When you change it:** it counts after you press **Publish**.
- **Who can change it:** owners, admins and builders. Owners and admins publish.
- **Where:** web, the workflow's **Settings**, **Use it from chat**.

### The word to call it by

- **What it does:** what people type after `/`.
- **Choices:** 2 to 24 small letters, numbers and dashes, starting with a letter. Not a word Taskiem uses, such as `stock`, and not one another tool or page has.
- **Starts as:** the tool's name with dashes, such as `fuel-note`.
- **When you change it:** after you press **Publish**, the new word works and the old one stops. Tell your staff.
- **Who can change it:** owners, admins and builders. Owners and admins publish.
- **Where:** web, the workflow's **Settings**, **Use it from chat**.

### What it is for

- **What it does:** the line under the tool's name.
- **Choices:** up to 120 letters. It cannot be empty.
- **Starts as:** empty. You must fill it in.
- **When you change it:** it counts after you press **Publish**.
- **Who can change it:** owners, admins and builders. Owners and admins publish.
- **Where:** web, the workflow's **Settings**, **Use it from chat**.

### What it gives back

- **What it does:** names a result of the workflow, such as "Total spent", so the answer can show it.
- **Choices:** **What it is called**, and **Where it comes from**, a step of the workflow. Press **Add it**. **Give back another value** adds more.
- **Starts as:** nothing. The tool then only says how it ended.
- **When you change it:** it counts after you press **Publish**.
- **Who can change it:** owners, admins and builders. Owners and admins publish.
- **Where:** web, the workflow's **Settings**, **Use it from chat**.

### What should it say back?

- **What it does:** chooses how the answer looks.
- **Choices:** **A sentence**, **A card**, **A list**, or **Just that it is done**. **A list** can be chosen only if the workflow gives back a list.
- **Starts as:** a sentence, once the workflow gives something back.
- **When you change it:** it counts after you press **Publish**.
- **Who can change it:** owners, admins and builders. Owners and admins publish.
- **Where:** web, the workflow's **Settings**, **Use it from chat**.

### What a sentence says

- **What it does:** the words of the answer, such as "Noted: Diesel".
- **Choices:** **Add words** and **Add a value**, in the order you want. **It says** shows how it will read.
- **Starts as:** the name of the first value, then the value.
- **When you change it:** it counts after you press **Publish**.
- **Who can change it:** owners, admins and builders. Owners and admins publish.
- **Where:** web, under **A sentence**.

### What a card shows

- **What it does:** fills the parts of the answer card.
- **Choices:** **Its title**, **Its reference**, **Its status**, **An amount** in naira, and **Its lines**, up to 6.
- **Starts as:** the tool's name as the title, and a line for each value, up to 6.
- **When you change it:** it counts after you press **Publish**.
- **Who can change it:** owners, admins and builders. Owners and admins publish.
- **Where:** web, under **A card**.

### What a list shows

- **What it does:** fills the answer list.
- **Choices:** **The list**, **Its heading**, **Each row shows**, **Under it**, and **When there are none**.
- **Starts as:** "Nothing to show." when there are no rows.
- **When you change it:** it counts after you press **Publish**.
- **Who can change it:** owners, admins and builders. Owners and admins publish.
- **Where:** web, under **A list**.

### Who can start it

- **What it does:** keeps the tool to some roles.
- **Choices:** the roles that may start workflows, such as admin, builder and operator. Owners always can.
- **Starts as:** none ticked, so everybody who can start workflows can use it.
- **When you change it:** it counts after you press **Publish**.
- **Who can change it:** owners, admins and builders. Owners and admins publish.
- **Where:** web, the workflow's **Settings**. For a ready-made tool, also **Who can use it** when you add it.

### Always ask before it runs

- **What it does:** makes a tool that answers at once show what will run and ask yes first.
- **Choices:** on or off. A tool that changes things or moves money always asks, so its switch cannot be moved.
- **Starts as:** off for a tool that only reads.
- **When you change it:** it counts at once, for everybody.
- **Who can change it:** owners only.
- **Where:** web, the tool's own page (your Taskiem address with `/tools/` and its word at the end), under **Before it runs**. Phone, at the bottom of the tool's form.

## Messages it sends

- The answer goes to the person who used the tool, in the chat where they used it.
- Other people get a message only if the tool's own steps send one. **Ask for approval** asks the person who decides. **Tell the team** sends to everybody with the role you chose.

## If something goes wrong

| What you see | Why | What to do |
|---|---|---|
| "Only a workflow you start by hand can be used from chat." | The workflow starts another way, such as on a schedule | Use a workflow started by hand |
| "Say in a line what it is for (at most 120 letters)." | **What it is for** is empty or too long | Fill it in and publish again |
| "/stock is one of Taskiem's own words. Choose another word." | Taskiem uses that word | Type another word |
| "/fuel is already used by “Fuel note”. Choose another word." | Another tool has that word | Type another word |
| "There is no tool called /fuel that you can use here." | It was turned off, or your role may not use it | Ask an owner |
| "Only … can start …. Ask an owner if you need it." | The tool is kept to other roles | Ask an owner |
| "Some answers do not fit: …" | A needed answer is missing or wrong | Fill in the boxes marked * and try again |
| "Nothing in those words fits its fields. Fill them in below." | Taskiem could not match your sentence | Fill in the form yourself |
| "that confirmation has expired; start the tool again" | More than 10 minutes passed before your yes | Start again |
| "the tool changed since you started it; start it again" | Somebody published a new version | Start again |
| "This tool needs a passkey: add one under Account first." | It moves money and you have no passkey | Set up a passkey, then try again |
| "This button is not available any more." | The button is over 7 days old, or its tool is gone | Use the tool again for a new answer |
| "Already done: …" | Somebody pressed that button first | Nothing. It is done |
| "you have sent 10 files for this tool that no start has used yet: use them, or send more in a day" | You sent 10 photos or signatures and did not start the tool | Start the tool with them, or wait a day |
| "It did not finish: …" | A step of the tool failed | Read the reason. Ask who made the tool |
| "The business has used its runs for now." | Your plan's runs are used up | Ask an owner |

## What it does not do

- It is not for customers. This page is about tools for your own people.
- It cannot use your screen lock, PIN or passkey for you. Never type a PIN, a password or a code into a tool or the chat, not even to Taskiem.
- You cannot make a tool from an empty form on the phone. You can only add a ready-made one.
- You cannot take back what a tool did from the tool.
- A list shows its first 10 rows. **See all** shows the rest in the app and on the web.

## Questions people ask

**Do I need to know computers to make one?** Not for a ready-made tool. Making one from the start is harder, because its questions are technical to write.

**Must staff learn the word?** No. They can press the tool under **Your tools** or **Yours**.

**My tool does not show. Why?** Check that it is published, that **Use it from chat** is on, and that your role may use it.

**Can a cashier use our tool?** No, not with the cashier role alone. An owner or an admin can give the person the operator role too. That role allows other things, so check it first.

**Will it run by mistake if I type the word?** A tool that changes things or moves money asks yes first. One that only reads can answer at once.

**Can I change the word later?** Yes. The old word stops when you publish.

**Do our tools work if Chat tools is off in Settings?** Yes. The tools button then shows your own tools alone.

## Related

- Tools (`chat/tools`): Taskiem's own tools, such as Sell and Stock.
- Menus (`chat/menus`): the topics in the chat with Taskiem.
- Scan a code (`chat/scan-a-code`): start a tool by scanning.
- Words that work (`chat/words-that-work`): Taskiem's own short words.
- Ready-made templates (`building/templates`): all ready-made workflows.
- Build a workflow (`building/build-a-workflow`): make the steps behind a tool.
- Publish a workflow (`building/publish-a-workflow`): drafts, versions and publishing.
- Make a page (`building/make-a-page`): what to do with a pinned page.
- Approvals (`building/approvals`): saying yes or no to a request.
- Tools for your customers (`you/their-tools`): tools customers use.
- What each role may do (`team/what-each-role-may-do`): roles in full.
- Passkeys and codes (`settings/passkeys-and-codes`): set up a passkey.
