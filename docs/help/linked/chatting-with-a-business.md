---
id: linked/chatting-with-a-business
title: Chatting with a linked business
area: linked
also_called: [message a business, write to my supplier, chat with supplier, B2B chat, reply, forward, star a message, edit message, delete for me, voice note, send a file, mute a chat, archive a chat, pin a chat, contact info, message info, blue ticks, "@taskiem", chat tools, messages about it, keyboard shortcuts]
for: [owner, staff]
who_can_see: [owner, admin, shift_manager, cashier, builder, operator, approver, auditor, viewer]
who_can_change: [owner, admin, shift_manager, operator]
needs: [links]
on: [web, phone, chat]
sources: [web/src/pages/ReportSheet.tsx, api/link_report.go, api/chat_tools_private.go, web/src/pages/Conversation.tsx, web/src/pages/ChatComposer.tsx, web/src/pages/ChatTools.tsx, web/src/pages/ChatBook.tsx, web/src/pages/ChatLinks.tsx, web/src/pages/ChatMoney.tsx, web/src/pages/AttachMenu.tsx, web/src/pages/ContactInfo.tsx, web/src/pages/Links.tsx, web/src/pages/Sales.tsx, web/src/pages/Settings.tsx, web/src/pages/VoiceNote.tsx, web/src/lib/chatfiles.ts, web/src/lib/saved.ts, web/src/lib/useChatTools.ts, mobile/lib/chat/conversation.dart, mobile/lib/chat/composer.dart, mobile/lib/chat/attach_tray.dart, mobile/lib/chat/contact.dart, mobile/lib/chat/chats.dart, mobile/lib/chat/book_sheet.dart, mobile/lib/chat/doc_thread.dart, mobile/lib/chat/link_preview.dart, mobile/lib/chat/unsent.dart, mobile/lib/chat/search.dart, mobile/lib/chat/sales.dart, mobile/lib/screens/settings_more.dart, api/link_chat.go, api/link_bookings.go, api/link_reactions.go, api/message_edits.go, api/chat_tools.go, api/chat_direct.go, api/push.go, api/sales.go, api/areas.go, engine/links/messages.go, engine/links/edits.go, engine/links/reactions.go, engine/media/chatfile.go, engine/media/media.go, engine/access/access.go, engine/lang/messages/en.json, engine/db/migrations/00402_chat_tools.sql]
verified: 5feccd753
---

# Chatting with a linked business

## What it is

When your business is linked with another business on Taskiem, the two of you share one conversation. You write there as you would on WhatsApp. Your orders, invoices and payments with them show in it too, as cards.

Everyone in your business who opens **Chat** sees the same conversation. Your names are shown to your own team and to them.

## When to use it

- You want to ask a supplier a price, or tell a business that buys from you that their goods are ready.
- You want to send them a photo, a document or a voice note.
- You want to ask about one order or one invoice, so that the words stay with it.
- You want to order, invoice them or book one of their services without leaving the chat.

## Words you will see

- **Your supplier**, **Buys from you**, **Supplies you and buys from you**: what the other business is to yours. It is under their name at the top.
- **Card**: a small box in the chat with an order, an invoice or a payment in it.
- Two ticks: the message was sent. Coloured ticks: they have opened the chat and read it.
- **Edited**: the words were changed after sending.
- **Tools**: the button with four small squares beside the message box. It opens their shop, orders, bills, statement and more.
- **Chat tools**: a switch for your whole business. It starts off. While it is off there is no tools button in a chat.
- **Contact info**: the page about the other business and this chat.

## Where to find it

- **Web:** in the menu, choose **Chat**, then the business.
- **Phone:** tap the **Chats** tab, then the business.
- **Chat:** their messages come to your WhatsApp, Telegram or Slack if you connected it, and to your chat with Taskiem. Write to them by typing `ask` and their name.

At the top of the list, **All**, **Unread**, **Starred** and **Archived** choose which chats you see.

WhatsApp, Telegram, voice notes and phone notifications may not be on yet for every business.

## Who can use it

An owner, an admin, a shift manager and an operator can write, react, forward, delete, pin, mute, archive and book. Everyone else on the team can read, search and star, except gate staff and field sales staff. They see "You can read this conversation. Someone who writes to linked businesses for your business can reply." where the box would be.

Some things need more:

- **Invoice them** is for an owner, an admin, a shift manager and an operator.
- **Make an offer** is for an owner and an admin.
- **Sales** and **Statement** are for people who may see invoices.
- **End link** is for an owner and an admin.

The **Linked businesses** part must be on. An owner turns it on in **Settings**, under **What your business uses**.

## How to

### Send a message

**On the web**

1. In the menu, choose **Chat**, then the business.
2. Write in the box at the bottom.
3. Press **Enter**, or the arrow. For a new line, press **Shift** and **Enter** together.

**On the phone**

1. Tap **Chats**, then the business.
2. Write in the box and tap the arrow.

**In chat**

1. Type `ask`, their name and your message, for example `ask Rivers what time should we come?`
2. Taskiem answers "Sent to Rivers Foods Ltd. Their replies come here, and to Chat on the web."

You can also write `... @Rivers` and your message. With Chat tools on, `@Rivers` and your message is enough. Put the name first. If it comes later, or the words are about them, such as `what is @Rivers owed`, Taskiem asks who it is for before it sends anything. The first part of the name will do. If two linked businesses fit it, Taskiem asks you which. If you saved something under that name too, such as `@rivers`, Taskiem sends nothing and says so: use the business's full name. Words that ask Taskiem to pay, remind or save, such as `pay @rivers 5k`, are never sent to a business this way.

**What happens next:** the message goes at once. The other business is told.

If you write a web link, a small picture of the page may show over the box before you send. Press **✕** on it (**Send without the preview**) to send the link alone.

If Chat tools is on and you type `@` and choose another linked business in the message, that business gets the same message too.

**To undo it:** you cannot take a message back from them. You can change its words for 30 minutes.

### Send a photo, a document or a voice note

**On the web**

1. Open the chat with the business.
2. Press the paper clip, **Attach**. Choose **Photo**, **Document** or **Camera**. You can also drop a file on the chat.
3. Add words if you like, then press the arrow.
4. For a voice note, hold the microphone while you speak and let go to send. Or press it once, speak, and send when you are done.

**On the phone**

1. Open the chat with the business.
2. Tap **Attach** beside the box, then **Photo**, **Camera** or **Document**.
3. Add words if you like, then tap the arrow. **Remove** takes the file off first.
4. For a voice note, tap the microphone, speak, tap **Done**, then the arrow.

**In chat**

Send the photo or file with `@` and their name as its caption, for example `@Rivers`. Put their name first: a caption such as `receipt from @Rivers` is sent to nobody, and Taskiem says so. This needs Chat tools on. If it is off, write `... @Rivers` as the caption.

**What happens next:** the file shows in the chat for both of you. One file goes at a time. A photo can be up to 10 MB, a document up to 25 MB and a voice note up to 5 minutes.

**To undo it:** you cannot take a file back from them. **Delete for me** removes it from your side only.

### Reply to one message

**On the web**

1. Move the mouse over the message and press the small arrow on it.
2. Choose **Reply**, write, and send.

**On the phone**

1. Hold the message and tap **Reply** at the top. You can also swipe the message to the right.
2. Write and send.

**In chat**

Reply to their message in WhatsApp, Telegram or Slack, as you reply to anyone. Your answer goes to them.

**What happens next:** your message shows with theirs above it.

**To undo it:** before sending, press **Esc** on the web, or the ✕ over the box.

### React to a message

**On the web**

1. Move the mouse over the message and press the small arrow.
2. Choose one of the six faces, or **+** for more.

**On the phone**

1. Hold the message.
2. Tap one of the faces, or **+** for more.

**In chat**

You cannot react from your chat with Taskiem.

**What happens next:** both businesses see it on the message. If the message was theirs, they are told.

**To undo it:** choose the same face again.

### Edit a message you sent

Only the person who sent it can edit it, and only for 30 minutes. Cards, voice notes, forwarded messages, and messages where you tagged an item, an order, an invoice or a bill cannot be edited. A price you only typed as words can be.

**On the web**

1. Move the mouse over your message, press the small arrow and choose **Edit**. In an empty box, the up arrow key does the same for your last message.
2. Change the words and send. **Esc** leaves it as it was.

**On the phone**

1. Hold your message, tap the three dots, then **Edit**.
2. Change the words and send.

**In chat**

You cannot edit from chat.

**What happens next:** both businesses see the new words and "Edited". Those of them who got it on Telegram or Slack see it change. On WhatsApp they get the new words again, starting "Edited:". The bell in Taskiem shows the new words too. A notification already on a phone keeps the old ones.

**To undo it:** edit it again inside the 30 minutes.

### Delete a message from your side

This cannot be undone. The other business keeps the message.

**On the web**

1. Move the mouse over the message, press the small arrow and choose **Delete for me**.
2. Press **Delete for me** again when it asks.

**On the phone**

1. Hold the message. You can tap more messages to choose them too.
2. Tap the bin at the top, then **Delete for me**.

**In chat**

You cannot delete from chat.

**What happens next:** the message goes for everyone in your business. The other business still has it and is not told. The card of an order or an invoice cannot be deleted.

**To undo it:** it cannot be undone.

### Forward a message to other linked businesses

**On the web**

1. Move the mouse over the message, press the small arrow and choose **Forward**.
2. Choose up to 5 businesses and send.

**On the phone**

1. Hold the message and tap **Forward** at the top.
2. Choose up to 5 businesses and tap the arrow.

**In chat**

You cannot forward from chat.

**What happens next:** each business gets the message in its own chat with you. The card of an order or an invoice cannot be forwarded.

**To undo it:** you cannot take it back from them.

### Star a message, and find it again

Stars are your own. Your team and the other business do not see them. Everyone who can read the chat can star.

**On the web**

1. Move the mouse over the message, press the small arrow and choose **Star**.
2. To see them all, press **Starred** at the top of the chat list.

**On the phone**

1. Hold the message and tap the star at the top.
2. To see them all, tap **Starred** at the top of **Chats**.

**In chat**

You cannot star from chat.

**What happens next:** the message shows under **Starred**, and in the business's **Contact info**.

**To undo it:** do the same and choose **Unstar**.

### See when a message was read

**On the web**

Move the mouse over the message, press the small arrow and choose **Message info**.

**On the phone**

Hold the message, tap the three dots, then **Message info**.

**In chat**

You cannot see this in chat.

**What happens next:** you see when it was sent or received, when it was read, and who reacted.

**To undo it:** there is nothing to undo.

### Send again a message that was not sent

**On the web**

Under the message, press the round arrow, **Retry**. Press the bin, **Delete**, to throw it away.

**On the phone**

Under the message, tap **Retry** or **Delete**. A message written with no network goes by itself when the network is back. An edit that was refused shows **Send as a new message** and **Delete** instead.

**In chat**

Taskiem says "Not sent" and why. Send it again.

**What happens next:** a message that was not sent has not reached the other business. Retry sends it now.

**To undo it:** once it is sent it cannot be taken back.

### Share a saved thing, such as an address or your bank details

**On the web**

1. In the chat, type `@` and the start of its name, for example `@warehouse`, and choose it.
2. Send. For an account number, a phone number or an email, Taskiem asks first, for example "Share Warehouse's phone number and details with Rivers Foods Ltd?" Press **Share**.

**On the phone**

1. In the chat, tap **Attach**, then **Saved**, and choose it.
2. Send, and tap **Share** if it asks.

**In chat**

See Saved things (`paying/saved-things`).

**What happens next:** they get a card with its details, which they can copy or save. A saved text goes into your box as plain words, for you to send.

**To undo it:** press **Cancel** at the question. After it is sent you cannot take it back.

### Ask Taskiem in the chat, without the other business seeing

This works with Chat tools on or off.

**On the web**

1. In the chat, type `@taskiem` and your question, for example `@taskiem who owes me`.
2. Send it.

**On the phone**

Do the same in the box on the phone.

**In chat**

In your own chat with Taskiem, just ask.

**What happens next:** the answer shows in the chat with "Taskiem · only you see this". "Only you" means your business: your team can see the question and the answer too. The other business cannot.

**To undo it:** there is nothing to undo.

### Order, make an offer, send an invoice or book, from the chat

**On the web**

1. Open the chat and press the tools button beside the box. Chat tools must be on.
2. Choose one:
   - **Their shop**: see their prices and order. It shows when they sell to you, and is also a button at the top of the chat.
   - **Make an offer**: order at a price you name.
   - **Invoice them**: write **What it is for** and **Amount (₦)**, then **Send it** or **Keep as draft**.
   - **Book**: choose the service, the day and the time. Check your phone number, add a note if you like, and press **Book**. It shows when they offer services.

**On the phone**

1. Open the chat and tap **Attach**, then **Order**, **Make an offer** or **Invoice them**. These work with Chat tools off too.
2. For **Book**, tap the tools button beside the box. It needs Chat tools on.

**In chat**

You cannot use these buttons in chat. See Orders to a linked supplier (`stock/orders-to-a-linked-supplier`) for ordering by typing.

**What happens next:** a sent invoice reaches them at once and is with their bills. An order or offer goes to them to answer. A booking puts a line in the chat, such as "Booked: Party tray for 50, Wed 30 Dec at 12:00 (AD-B2LH8M)." You pay them at the appointment, or as you agree.

**To undo it:** a sent invoice can only be changed or cancelled from the invoice's own page. To change a booking, write to them.

### Write about one order or one invoice

**On the web**

1. Open the order, invoice, bill or purchase.
2. Find **Messages about it**.
3. Write in the box, which says "Reply about" and its number, and press **Send**.

**On the phone**

Open the order, invoice, bill or purchase, scroll to **Messages about it**, write and send.

**In chat**

Type `ask Rivers about INV-0042` and your message, with their name and the number.

**What happens next:** the message goes into your chat with them, with the order or invoice shown on it. It also stays on the document's own page. **Messages about it** shows only when the document is already in a chat with a linked business.

**To undo it:** you cannot take it back from them.

### See what you sold to them, or bought from them

**On the web**

1. Open the chat, press the three dots at the top and choose **Sales**.
2. Press a sale to see its order, invoice, payments and receipts.

**On the phone**

Open the chat, tap the three dots at the top, then **Sales**. Tap a sale to open it.

**In chat**

This page is not in chat.

**What happens next:** you see totals, such as sold, paid and still owed, and each sale by month. For a supplier the page is **Purchases from** them. If you both sell to each other, **Sales** and **Purchases** at the top choose which.

**To undo it:** there is nothing to undo.

### Pin, mute or archive the chat

These are for your whole business, not only for you.

**On the web**

1. Open the chat and press the three dots at the top.
2. Choose **Pin**, **Mute** or **Archive**.

**On the phone**

1. Open the chat and tap the three dots at the top.
2. Choose **Pin**, **Mute** or **Archive**.

**In chat**

You cannot do this from chat.

**What happens next:** a pinned chat stays at the top of the list. You can pin 3. A muted chat sends no notifications about messages. An archived chat moves to **Archived** and stays there even when they write again. The other business is not told.

**To undo it:** open the same menu and choose **Unpin**, **Unmute** or **Unarchive**.

### Open Contact info, and find an old message

**On the web**

1. Open the chat and press the business's picture.
2. You see about them, starred messages, photos and files, and the switches for this chat.
3. To find a message, press **Search this conversation** at the top of the chat.

**On the phone**

1. Open the chat and tap the business's picture. **Media and files** has the photos and files.
2. To find a message, tap **Search this conversation** at the top. **Go to a day** opens the chat at a date.

**In chat**

You cannot do this from chat.

**What happens next:** photos and files show only from the part of the chat that has been loaded. Scroll up in the chat to load older ones.

**To undo it:** there is nothing to undo.

### Report a business to Taskiem

Do this when a linked business is trying to cheat you, sends messages you do not want, or is rude or threatening. An owner, an admin, a shift manager and an operator can do it.

**On the web**

1. Open the chat and press the business's picture, to open **Contact info**.
2. Press **Report** and the business's name.
3. Under **What is wrong?**, choose one. Write more under **Tell us more** if you like.
4. Tick **Send the last 20 messages of this chat to Taskiem's moderators, so they can see what happened.** You cannot report without it.
5. Press **Send report**.

**On the phone**

Open the chat, tap the business's picture, then **Report** and the business's name. Choose what is wrong, and send it.

**In chat**

You cannot report a business from chat.

**What happens next:** you read "Thank you. Taskiem's moderators will look at this conversation. If you want no more messages from this business, end the link." The other business is not told by Taskiem that you reported it.

**To undo it:** a report cannot be taken back. It does not end the link: do that yourself if you want to.

## Every setting

### Mute notifications

- **What it does:** stops notifications about messages and reactions from this business.
- **Choices:** on or off.
- **Starts as:** off, so you are told.
- **When you change it:** it changes at once for everyone in your business. News of orders and bills is still told.
- **Who can change it:** an owner, an admin, a shift manager and an operator.
- **Where:** the chat, **Contact info**, or the three dots at the top.

### Chat tools: Name a business to message it

- **What it does:** turns on the tools button in chats with businesses, with **Their shop**, **Book** and **Make an offer**, and writing `@` and a name to message a business from your chat with Taskiem.
- **Choices:** on or off.
- **Starts as:** off for a new business. A delivery business starts with it on.
- **When you change it:** it changes at once, for everyone in your business.
- **Who can change it:** an owner and an admin.
- **Where:** on the web, **Settings**, **Secrets & settings**, under **Chat tools**. On the phone, Settings, **For everyone here**, **Chat tools**.

## Messages it sends

These go to the other business's owners, admins, shift managers and operators, unless they muted you. The same come to you from them.

| When | What they get |
| --- | --- |
| You send a message | A notification in Taskiem and on their phone, and the words on the WhatsApp, Telegram or Slack they connected |
| You react to their message | A notification in Taskiem and on WhatsApp, Telegram or Slack, such as "Ada reacted 👍 to" and the message |
| You edit a message | No new notification. Telegram and Slack show the new words, and WhatsApp gets them again |

Starring, pinning, muting, archiving and deleting on your side send nothing.

On the web, press **?** when you are not typing in a box to see the keyboard's shortcuts, such as **/** to search and **j** for the next chat. **Keyboard** in the three dots shows them too.

## If something goes wrong

| What you see | What to do |
| --- | --- |
| There is no chat with any business | You are not linked with one yet: see Linking with a business. Or the **Linked businesses** part is off: an owner turns it on in **Settings**, under **What your business uses**. |
| There is no tools button | Chat tools is off. An owner or an admin turns it on in **Settings**. |
| "You can read this conversation. Someone who writes to linked businesses for your business can reply." | Your role cannot write here. Ask an owner to change your role, or ask a colleague to write. |
| "This link has ended. The conversation stays." | One of you ended the link. You can read but not write. Link again to write. |
| "Not sent. There is no connection. Tap Retry when you are back online." | Press **Retry** when your network is back. |
| "slow down: a moment between messages" or "You are sending too fast. Wait a moment and tap Retry." | Wait a few seconds, then try again. |
| "this plan allows at most" a number "messages to linked businesses a day" | Your plan has a daily limit and you reached it. Write again tomorrow. |
| "A message is up to 4000 characters." | Make it shorter, or send it in two. |
| "up to 3 chats can be pinned; unpin one first" | Unpin one, then pin this one. |
| "At most 5 chats at once." | Forward to 5, then forward again to the rest. |
| "Only one file can be sent at a time: the first was taken. Send the others after it." | Send the others one by one. |
| "Taskiem can send photos, voice notes, PDFs and Word, Excel, PowerPoint and text documents." | This kind of file cannot be sent. |
| "a password-protected document cannot be checked; send it without its password" | Take the password off and send it again. |
| "a document with macros is not accepted" | Save it as an ordinary document and send that. |
| "the file did not pass the malware check" | Do not send that file. |
| "This message can no longer be edited: messages can be edited for 30 minutes after they are sent." | Send a new message. |
| "Only the person who sent a message can edit it." | A colleague wrote it. Ask them, or send a new one. |
| "A message about money cannot be edited." (it has an item, an order or a bill tagged in it) or "Cards cannot be edited." | Send a new message. |
| "Taskiem acted on this message, so its words are kept as they were." | Send a new message. |
| "That time was just taken. Please choose another." | Choose another time for the booking. |
| "does not take bookings online right now. Ask them here in the chat." | Write to them. |
| "You have sent many reports. Try again later." | Wait a few hours, then send it again. |
| In chat: "You are not linked with" and a name | Check the name, or link with them first. |
| In chat: "Only someone who writes to linked businesses for" your business "can send that." | Ask an owner, an admin, a shift manager or an operator. |

## What it does not do

- It cannot delete a message from the other business's side.
- It has no calls.
- It does not keep a private chat for one member of staff. The whole team reads it.
- Unread is not counted for each person. When anyone in your business opens the chat, it is read for everyone.

## Questions people ask

**Can the other business see my chat with Taskiem?** No.

**If I delete a message, do they still have it?** Yes. **Delete for me** removes it only from your business's side.

**Do they know I muted or archived them?** No.

**Why did an archived chat not come back when they wrote?** It stays under **Archived** until you unarchive it.

**Can they see the name of the person who wrote?** Yes.

**What happens to our chat when the link ends?** Both sides can still read it.

## Related

- Linking with a business (`linked/linking-with-a-business`): how to link, and how to end a link.
- Orders from linked businesses (`linked/orders-from-linked-businesses`): answer an order they send you.
- Orders to a linked supplier (`stock/orders-to-a-linked-supplier`): order from them.
- Agreeing a price (`linked/agreeing-a-price`): offers and counter prices.
- Statements (`linked/statements`): what each side owes.
- Chatting with customers (`orders/chatting-with-customers`): people, not businesses.
