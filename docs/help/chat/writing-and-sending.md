---
id: chat/writing-and-sending
title: Writing and sending in a chat
area: chat
also_called: [message box, composer, type a message, attach, paper clip, send a picture, send a file, camera, take a photo, caption, emoji, smiley, skin tone, tag, mention, "@", "#", "/", hashtag, link preview, file too large, not sent, draft, new line]
for: [owner, staff, person]
who_can_see: [owner, admin, shift_manager, cashier, builder, operator, approver, auditor, viewer]
who_can_change: [owner, admin, shift_manager, cashier, builder, operator, approver, auditor, viewer]
needs: []
on: [web, phone, chat]
sources: [web/src/pages/ChatComposer.tsx, web/src/pages/AttachMenu.tsx, web/src/pages/CameraSheet.tsx, web/src/pages/EmojiPanel.tsx, web/src/pages/ChatLinks.tsx, web/src/pages/ConfirmSheet.tsx, web/src/pages/Conversation.tsx, web/src/pages/TaskiemChat.tsx, web/src/pages/CustomerChat.tsx, web/src/pages/PeopleChat.tsx, web/src/pages/GroupChat.tsx, web/src/pages/PersonChats.tsx, web/src/lib/chatfiles.ts, web/src/lib/drafts.ts, mobile/lib/chat/composer.dart, mobile/lib/chat/attach_tray.dart, mobile/lib/chat/attachments.dart, mobile/lib/chat/emoji_panel.dart, mobile/lib/chat/link_preview.dart, mobile/lib/chat/tag_box.dart, mobile/lib/chat/tag_picker.dart, mobile/lib/chat/pick_problem.dart, mobile/lib/chat/file_card.dart, mobile/lib/chat/chats.dart, mobile/lib/chat/conversation.dart, mobile/lib/chat/taskiem.dart, api/chat_history.go, api/chat_refs.go, api/chat_direct.go, api/chat_tables_files.go, api/chat_tools.go, api/whatsapp_chat.go, api/whatsapp_storefront.go, api/link_chat.go, api/link_preview.go, engine/media/media.go, engine/media/chatfile.go, engine/links/messages.go, engine/lang/messages/en.json, engine/access/access.go]
verified: bdc756d52
---

# Writing and sending in a chat

## What it is

The box at the bottom of a chat is where you write. From it you also send photos, take a picture, send documents and add emoji. You can tag a product, an invoice, an order or a business by typing `@`, `#` or `/`.

It works nearly the same in your chat with Taskiem, with a linked business, with a person and in a group. A customer's chat has a simpler box of its own: see Chatting with customers (`orders/chatting-with-customers`).

## When to use it

- You want to send a supplier a picture of the goods, or a price list as a file.
- You want to add a product from its photo.
- You want to name the exact invoice you mean, so nobody mixes it up.
- You want to send a link without the picture that comes with it.
- A photo or a file will not go, and you want to know why.

## Words you will see

- **Attach**: the paper clip. It opens the ways to send a photo or a file.
- **Caption**: the words that go with a photo or a file.
- **Tag**: a name you pick from a list, such as `#INV-0001` or `@Bayo Rice Mills`, so that it is exactly the right one.
- **Draft**: words you wrote and did not send. The chat list shows "Draft:" and the words.
- **Preview**: the small card of a web page that a link brings with it.
- **Chat tools**: a switch for your whole business. It starts off for a new business. With it on, `@` finds more things, and the box in some chats has a button with four small squares.

## Where to find it

- **Web:** in the menu, choose **Chat**, then **Taskiem** or a business. The box is at the bottom.
- **Phone:** tap the **Chats** tab, then a chat. The box is at the bottom.
- **Chat:** on WhatsApp or Telegram, use their own box, clip and camera.

Before you write, the box says "Type a message", "Ask Taskiem, or @ to tag" or "Message, @ to tag" on the web, and "Message" or "Ask Taskiem" on the phone.

## Who can use it

Everyone on the team who has **Chat** can write to Taskiem. Gate staff and field sales staff do not have **Chat**.

In a linked business's chat, only an owner, an admin, a shift manager and an operator can write. Everyone else sees "You can read this conversation. Someone who writes to linked businesses for your business can reply." in place of the box.

What you can tag depends on your role:

| What | Who can tag it |
| --- | --- |
| Invoices and bills | People who may see invoices |
| Orders, and customers | People who work on orders |
| Your orders to suppliers | People who may see stock |

Adding a product by sending its photo to Taskiem is for people who may change your shop. Others are told "Your role in" your business "does not include this. Ask an owner or an admin."

WhatsApp and Telegram may not be on yet for every business.

## How to

### Write and send a message

**On the web**

1. Open the chat and write in the box.
2. Press **Enter**, or the arrow, **Send**. For a new line, press **Shift** and **Enter** together.

**On the phone**

1. Open the chat and write in the box.
2. Tap the arrow. The enter key on the keyboard only starts a new line.

**In chat**

Write and send as you do to anyone on WhatsApp or Telegram.

**What happens next:** the message goes at once. While the box is empty, the arrow is a microphone, for a voice note. If you leave a chat without sending, your words stay in the box. On the web they stay until you close that browser tab. On the phone they stay until the app is closed.

**To undo it:** before you send, clear the box. After, see the page of that chat: some messages can be edited or deleted for a time. A message to Taskiem cannot be taken back.

### Send a photo

**On the web**

1. Open the chat and press the paper clip, **Attach**.
2. Choose **Photo** and pick it. You can also drop a photo on the chat, or copy a picture and paste it in the box.
3. The photo waits over the box. Add words if you like.
4. Press **Send**.

**On the phone**

1. Open the chat and tap **Attach**.
2. Tap **Photo** and pick it.
3. The photo waits over the box. Add words if you like.
4. Tap the arrow.

**In chat**

Send the photo to Taskiem on WhatsApp or Telegram.

**What happens next:** in a chat with a business, a person or a group, the photo shows for everyone in it. In your chat with Taskiem, a photo is for adding a product. Without words, Taskiem says "To add a product with this photo, send it again with the name and price as its caption, like Jollof rice 2000." Taskiem's chat shows the word "Photo" and your caption, not the picture.

**To undo it:** before you send, press **Remove** on the photo. After you send it, you cannot take it back from a linked business.

### Take a photo and send it

**On the web**

1. Open the chat. Press **Take a photo**, the camera beside the box, or press **Attach**, then **Camera**.
2. If the browser asks to use your camera, allow it.
3. Press **Take photo**. On a phone's browser, the phone's own camera opens instead.
4. The photo waits over the box. Press **Send**.

**On the phone**

1. Open the chat. Tap **Take a photo**, the camera beside the box, or tap **Attach**, then **Camera**. The camera beside the box goes away while there are words in the box.
2. Take the picture and accept it.
3. The photo waits over the box. Tap the arrow.

**In chat**

Use the camera in WhatsApp or Telegram.

**What happens next:** nothing is sent until you press the arrow.

**To undo it:** press **Remove** on the photo, or **Cancel** in the camera.

### Send a document

You can send a PDF, Word, Excel, PowerPoint, OpenDocument, CSV or text file to a linked business, a person or a group. Taskiem's own chat does not take documents, so **Document** is not in its clip.

**On the web**

1. Open the chat and press the paper clip, **Attach**.
2. Choose **Document** and pick the file. You can also drop it on the chat.
3. Add words if you like, then press **Send**.

**On the phone**

1. Open the chat and tap **Attach**.
2. Tap **Document** and pick the file.
3. Add words if you like, then tap the arrow.

**In chat**

On WhatsApp or Telegram, send the file with the business's name first in its caption, for example `... @Rivers`. It goes to that business. A file with no business's name is read as a list for one of your tables, and it must be Excel or CSV.

**What happens next:** the file shows in the chat with its name, its kind and its size.

**To undo it:** before you send, press **Remove** on the file. After, you cannot take it back from a linked business.

### Add words to a photo or a file

**On the web**

1. Attach the photo or file. The box now says "Add a caption".
2. Write the words and press **Send**.

**On the phone**

1. Attach the photo or file. The box now says "Add a caption".
2. Write the words and tap the arrow.

**In chat**

Write the caption in WhatsApp or Telegram, where you add the photo.

**What happens next:** the words and the file go as one message. To Taskiem, a caption with a name and a price starts a product. For example, the caption `Zobo drink 800` brings "Add this product? Zobo drink ₦800 (with the photo)". Press **Yes, add it** or **Cancel**.

**To undo it:** change the words before you send. If Taskiem is asking about a product, press **Cancel**.

### Add an emoji

**On the web**

1. Open the chat and press the face beside the box, **Emoji**.
2. Search in **Search emoji**, or choose a group, then press the emoji.

The face shows only while **Chat tools** is off. With it on, use your computer's or phone's own emoji.

**On the phone**

Use the emoji on your phone's keyboard.

**In chat**

Use the emoji on your phone's keyboard.

**What happens next:** the emoji goes into the box where your cursor was. The ones you used last show first, under **Recently used**.

**To undo it:** delete it from the box as you delete a letter.

### Tag a business or a saved thing with @

**On the web**

1. In the box, type `@` and the first letters, for example `@bay`.
2. Press the name in the list, or press **Enter**. Use the up and down keys to move, and **Esc** to close the list.

With **Chat tools** on, the list has tabs: **All**, **Products**, **Services**, **Invoices**, **Orders**, **Customers**, **Businesses** and **Saved**. You see only the tabs you may use. **Show more** shows the rest.

**On the phone**

1. In the box, type `@` and the first letters.
2. Tap the name in the list. **Show more** shows the rest.

**In chat**

Type the name yourself, such as `@Rivers`. There is no list.

**What happens next:** the exact name goes into your message. In a group, `@` also lists the group's members. In a chat with a person, it lists only what you saved.

Take care in your chat with Taskiem. With **Chat tools** on, a message that starts with a linked business's name is sent to that business. For example, `@Rivers Foods Ltd the rice is ready` goes to them, and Taskiem says "✓ Sent to Rivers Foods Ltd." If the name is further in, or the words are about them, such as `what is @Rivers Foods Ltd owed`, Taskiem sends nothing yet. It asks "Is this message for Rivers Foods Ltd, or for me?" Press **Send it to them** or **No, it's for you**. To be sure a question stays with Taskiem, add `@Taskiem`. In a linked business's chat, with **Chat tools** on, tagging another business sends that business the message too.

**To undo it:** delete the tag before you send. A message that went to a business cannot be taken back.

### Tag a product with #

**On the web**

1. In the box, type `#` and the first letters, for example `#jol`.
2. Press the product in the list.

**On the phone**

1. In the box, type `#` and the first letters.
2. Tap the product in the list.

**In chat**

Type the product's name in your words.

**What happens next:** the product's name goes into your message. In your chat with Taskiem the list holds your own products. In a linked business's chat it holds the items on the prices you share with each other. If you share none, no list opens.

**To undo it:** delete it from the box before you send.

### Tag an invoice, an order or a customer with /

**On the web**

1. In the box, type one of the words in the table below and a space.
2. Add part of the number, or a name, to make the list shorter.
3. Press the one you want.

| Type | You choose from |
| --- | --- |
| `/invoice ` | Invoices, and bills sent to you |
| `/bill ` | Bills |
| `/order ` | Orders, and your orders to suppliers |
| `/purchase ` | Your orders to suppliers |
| `/product ` | Products |
| `/customer ` | Customers who have a chat with you. Only in your chat with Taskiem |

Capital letters do not matter, and `/invoices ` works as well as `/invoice `.

**On the phone**

Type the same words in the box, then tap the one you want.

**In chat**

Type the number itself, such as `INV-0001`.

**What happens next:** `/invoice 0001` becomes `#INV-0001` in your message. When you send it, a card of that invoice shows under your words, with what it says now. In a linked business's chat you can choose only what is between the two of you. A customer's name is partly hidden in these lists, and it is never offered in a chat with another business.

**To undo it:** delete it from the box before you send.

### Send a link, with or without its preview

**On the web**

1. Write or paste the web address in the box.
2. Wait a moment. If the page has a title, a card of it shows over the box.
3. To send the link alone, press **✕** on the card, **Send without the preview**.
4. Press **Send**.

**On the phone**

1. Write or paste the web address in the box.
2. To send the link alone, tap **✕** on the card, **Send without the preview**.
3. Tap the arrow.

**In chat**

Send the link as it is. There is nothing to choose.

**What happens next:** they see the link with its card. Only the first link in a message gets a card. A page that does not answer gets none, and the link still goes. Taskiem's own chat shows no cards for links you write.

**To undo it:** you can edit your message for a time in some chats: see that chat's page.

### Open, copy or share a link in a message

**On the web**

Press the link. It opens in a new tab. To copy it, use your browser's own menu, with the right button of the mouse.

**On the phone**

1. Tap the link to open it.
2. Or hold it and tap **Open**, **Copy link** or **Share**.

**In chat**

Use WhatsApp's or Telegram's own way.

**What happens next:** a copied link says "Link copied." on the phone.

**To undo it:** there is nothing to undo.

### Answer when Taskiem asks if you are sure

Before some things, such as sharing an account number or deleting a message, Taskiem asks if you are sure. It does not ask before every message or reminder, so check before you press a button that sends.

**On the web**

1. A box opens with a question and two buttons.
2. Read it. Press the button that says what will happen, such as **Share**, or press **Cancel**. When it cannot be undone, that button is red.

**On the phone**

Read the question, then tap the button that says what will happen, or tap **Cancel**.

**In chat**

Taskiem writes the question. Press its button, or reply `yes` or `cancel`.

**What happens next:** nothing is done until you agree. If you close the question, nothing is done.

**To undo it:** press **Cancel** at the question. After you agree, it depends on what you agreed to.

## Every setting

### Skin tone

- **What it does:** sets the colour of hands and people in the emoji you choose from Taskiem's own emoji list.
- **Choices:** Default, Light, Medium-light, Medium, Medium-dark, Dark.
- **Starts as:** Default.
- **When you change it:** the emoji you choose next have that colour. Those you already sent stay as they are. The web keeps your choice in that browser. The phone keeps it until the app is closed.
- **Who can change it:** everyone, each for themselves.
- **Where:** on the web, in the **Emoji** list beside the box while Chat tools is off, or in the list that opens with **+** when you react to a message. On the phone, only when you react: hold a message, then tap **+** beside the emoji. It shows when the list has hands or people in it.

## Messages it sends

What you send goes to the people in that chat, and they are told as that chat's own page says. Attaching, tagging a product or an invoice, and a draft send nothing to anyone. Tagging a linked business can send it the message: see "Tag a business or a saved thing with @" on this page.

## If something goes wrong

| What you see | What to do |
| --- | --- |
| "Only one file can be sent at a time: the first was taken. Send the others after it." or "Only one photo can be sent at a time: the first was taken. Send the others after it." | Send the first, then the next one. |
| "This file is larger than 25 MB." | A document can be at most 25 MB. Send a smaller one, or send it in parts. |
| "That photo is larger than 10 MB" | A photo can be at most 10 MB in every chat. On the web a larger one is made smaller first; this shows when that was not enough. Choose a smaller one. |
| "Taskiem can send photos, voice notes, PDFs and Word, Excel, PowerPoint and text documents." | This kind of file cannot be sent. Photos must be JPEG, PNG or WebP. |
| "Send a photo (JPEG, PNG or WebP) or a voice note." | You gave Taskiem's chat a document or another kind of file. It does not take them. |
| "a password-protected document cannot be checked; send it without its password" | Take the password off the document, save it and send it again. |
| "a document with macros is not accepted" | Save it as an ordinary Word or Excel file, then send that. |
| "a text or CSV file must be UTF-8 text" | Save the file again as CSV UTF-8, then send it. |
| "a damaged document" | Open the file on your own device. If it opens, save a new copy and send that. |
| "the file did not pass the malware check" | Do not send that file. |
| "The browser did not let Taskiem use the camera. Allow it for this site in the browser's settings, or choose a photo instead." | Allow the camera in the browser's settings, or use **Photo**. |
| "No camera was found. Choose a photo instead." or "The camera could not be started. Choose a photo instead." | Close it and use **Photo**. |
| On the phone: "Taskiem isn't allowed to use your camera." or "Taskiem isn't allowed to see your photos." | Tap **Open settings** and allow **Camera** or **Photos** for Taskiem. |
| On the phone: "That could not be opened. Try again." | Choose the document again. If it fails again, move it to the phone's own storage first. |
| "Not sent" and a reason, with **Retry** and **Delete** | Read the reason. Press **Retry** to send it again or **Delete** to throw it away. |
| "Your last message may not have been sent. It is back in the box: look above, then send it again if it is not there." | Look for it in the chat first, so you do not send it twice. |
| On the phone: "You're offline. Send it again when you're back online." | A photo to Taskiem did not go. Send it again when your network is back. |
| Taskiem says "I cannot take a photo now. Finish what we were doing, or reply cancel." | Answer the question it asked before, or type `cancel`. Then send the photo again. |
| "slow down: a moment between messages" | Wait a few seconds, then send again. |
| "Nothing here yet" or "Nothing found for" and your words, in a list of tags | There is none, or the name is spelled another way. Try fewer letters. |
| "Taskiem does not read photos here. Type what you want instead." or "Photos are not read here. Write it instead." | You are in Taskiem's chat on your You side. Write what you want. |
| On WhatsApp or Telegram: "I can read CSV and Excel (.xlsx) files. Save the list as one of those and send it again." | You sent a document with no business's name. Send it as CSV or .xlsx, or write `... @` and the business's name as its caption. |
| There is no box, only "You can read this conversation." | Your role cannot write to linked businesses. Ask an owner. |
| There is no **Emoji** button on the web | Chat tools is on. Use your device's own emoji. |

## What it does not do

- It does not send more than one photo or file in a message.
- It does not send videos, GIFs, programs or ZIP files.
- It does not let you draw on a photo, cut it or write on it.
- Taskiem's own chat does not take documents on the web or on the phone.
- It does not make words bold for you, and it has no stickers.
- It does not take a message longer than 4,000 characters.
- In your own chats with people and groups, `#` and the words with `/`, such as `/invoice`, list nothing from your business.

## Questions people ask

**How do I send a PDF to my supplier?** Open their chat, press **Attach**, then **Document**, pick the file and send.

**Can I send three pictures at once?** No. Send them one after another.

**Why can't I send a Word file to Taskiem?** Its chat takes only photos and voice notes. You can send the file to a linked business, a person or a group.

**What does "@" do?** It opens a list of businesses and saved things, and with Chat tools on, products, invoices and orders too. Choose one and its exact name goes into your message.

**I tagged a supplier in Taskiem's chat. Did they see it?** If your message started with their name and Chat tools is on, yes. If not, Taskiem asks you first. Look for "✓ Sent to" and their name. If it is not there, nothing went.

**Can they open the invoice I tagged?** In a linked business's chat you can tag only what is between the two of you, so it is already theirs to see.

**Do I lose what I wrote if I open another chat?** No. It stays in the box as a draft.

**How do I start a new line?** On the web, press **Shift** and **Enter**. On the phone, use the enter key.

## Related

- Files in a chat (`chat/files`): open, save and share what is sent to you.
- Chatting with a linked business (`linked/chatting-with-a-business`): reply, edit, forward and more.
- Chatting with customers (`orders/chatting-with-customers`): the box in a customer's chat.
- Chat with a person (`people/chat-with-a-person`) and Chat in a group (`people/chat-in-a-group`): your own chats.
- Voice notes (`voice/voice-notes`): record instead of writing.
- Saved things (`paying/saved-things`): attach an address or an account you saved.
- Talking to Taskiem (`chat/talking-to-taskiem`): what to write to it.
- Tools (`chat/tools`): the button with four small squares.
- Products (`shop/products`): add a product with its photo.
