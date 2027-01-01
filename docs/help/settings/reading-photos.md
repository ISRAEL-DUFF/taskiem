---
id: settings/reading-photos
title: Reading photos
area: settings
also_called: [read handwriting with AI, AI photo reading, photo of account number, snap account details, From a photo, Fill from a photo, scan account number, handwritten list, OCR, is my photo kept, turn off AI photos]
for: [owner, staff]
who_can_see: [owner, admin, builder, operator, approver, auditor, viewer, shift_manager, cashier]
who_can_change: [owner]
needs: []
on: [web, phone]
sources: [web/src/pages/AIPhotoReading.tsx, web/src/pages/PhotoRead.tsx, web/src/lib/photoAI.ts, web/src/lib/photoText.ts, web/src/pages/PaySheet.tsx, web/src/pages/PayBatch.tsx, web/src/pages/PayChip.tsx, web/src/pages/SaveAs.tsx, web/src/App.tsx, mobile/lib/chat/photo_text.dart, mobile/lib/chat/pay_sheet.dart, mobile/lib/chat/pay_many.dart, mobile/lib/chat/pay_chip.dart, mobile/lib/chat/save_as.dart, mobile/lib/screens/settings_more.dart, mobile/lib/screens/signed_in.dart, api/photo_ai.go, api/server.go]
verified: 5f690ee3e
---

# Reading photos

## What it is

You can give Taskiem a photo of account details, or of a list of people to pay, and it types the words for you. You then check them and pay.

Your own phone or computer reads the photo first. If it cannot, for example because the words are handwritten, the photo can go to Taskiem's **AI**, a computer program that reads harder photos. An owner can turn the AI part off for the whole business.

Reading a photo never pays anybody. It only fills the form.

Reading by AI may not be on yet for every business. Clear, printed words can still be read without it.

## When to use it

- Somebody sent a picture of their account number.
- You have a written list of names, account numbers and amounts.
- You are an owner and do not want photos to go to the AI.

## Words you will see

- **From a photo**: the button on the web's pay form.
- **Fill from a photo**: the camera at the top of the phone's pay form.
- **From a photo of a list**: for paying several people.
- **Read handwriting with AI**: the switch for the AI part.
- **AI allowance**: how much work the AI may do for your business in a month. It is part of your plan.

## Where to find it

- **Web:** the button is on the form where you pay somebody, and on **Pay several people**. The switch is in **Settings**, **Secrets & settings**, under **Reading photos**.
- **Phone:** the camera is at the top of the pay form. For the switch, tap the **Chats** tab, the three dots, then **Settings**, and go down to **For everyone here**.
- **Chat:** not in WhatsApp or Telegram. A photo you send to Taskiem there is not read for account details.

## Who can use it

- **People who may pay or save an account** can use a photo where they do that.
- **Only an owner** can turn **Read handwriting with AI** on or off.
- **Everybody else** who can open the settings page sees whether it is on, with "Only an owner can change this."

If reading by AI is not on yet for your business, nobody sees the switch.

## How to

### Fill a payment from a photo

**On the web**

1. Open the form to pay somebody (in the menu, under Money, **Pay people**, then **Pay someone**) and press **From a photo**. A photo a customer sent must be on this computer first: open it in the chat and save it.
2. Choose the photo. On a phone's browser you can also take one.
3. Wait while it says "Reading the photo…". The first time takes longer.
4. Check every digit against the photo, then go on as usual.

**On the phone**

1. On the pay form, tap the camera at the top.
2. Choose **Take a photo** or **Choose from your photos**.
3. Check every digit against the photo, then go on as usual.

**What happens next:** the form is filled with what was read. Nothing is paid until you confirm.

**To undo it:** type over what was filled, or close the form.

### Read a photo of a list

Best is one person on each line, with the account number, the bank and the amount on that same line. If the photo holds one person only, their name, number and bank may be on lines of their own.

**On the web**

1. Open **Pay several people** and press **From a photo of a list**.
2. Choose the photo. The words go into the **Paste a list** box and are read line by line.
3. Correct each line that has a problem written under it.
4. Check every name, number and amount before you pay.

**On the phone**

1. Under **Several people**, choose **From a photo of a list**.
2. Take the photo, or choose one.
3. Correct the lines that could not be read, and check the rest.

**What happens next:** the good lines join the list. Nothing is paid until you confirm the whole list.

**To undo it:** take a line off the list, or leave the page without paying.

### Turn the AI part on or off

Only an owner can. It is for everybody in the business.

**On the web**

1. In the menu, open **Settings**, then **Secrets & settings**.
2. Under **Reading photos**, tick **Read handwriting with AI**, or take the tick off.

**On the phone**

1. Tap the **Chats** tab, the three dots, then **Settings**.
2. Under **For everyone here**, turn **Read handwriting with AI** on or off.

**What happens next:** you see "Saved". When it is off, no photo goes to the AI. Your phone or computer still reads the ones it can. Nobody is told.

**To undo it:** turn it back the same way.

## Every setting

### Read handwriting with AI

- **What it does:** lets a photo of account details that your phone or browser cannot read go to Taskiem's AI. The photo is not kept. Its words go back only to the person who asked.
- **Choices:** on or off.
- **Starts as:** on.
- **When you change it:** it works at once. A page that was already open on another computer may use the old choice until it is opened again.
- **Who can change it:** only an owner.
- **Where:** on the web, **Settings**, **Secrets & settings**, **Reading photos**. On the phone, **Settings**, **For everyone here**.

## Messages it sends

None. What was read shows only to the person who chose the photo.

## If something goes wrong

| What you see | What it means, and what to do |
| --- | --- |
| "No words in that photo. Type it in." | Nothing could be read. Take a clearer photo, straight and in good light, or type the details. |
| "This browser could not read that photo. Type it in." | The browser could not open or read it. Try another photo, or type the details. |
| "No words could be read in that photo. Type it in.", or on the phone "Taskiem's AI found no words in that photo. Type it in." | The AI could not read it too. Type the details. |
| "No account number in that photo. Type it in." | There are words, but no account number of 10 digits. |
| "The account number was hard to read. Check every digit against the photo." | Look at each digit before you pay. |
| "The list was long: check the last lines." | The end of the list may be missing. Add what is not there, or use two photos. |
| "Too many photos read just now: wait a little." | One person can have at most 30 photos an hour read by AI. Wait some minutes, or type. |
| "That photo is too large to read: try a smaller one.", or "Send the photo, up to 5 MB." | The photo is over 5 MB. Take a picture of only the part you need. |
| "That is not a photo Taskiem can read (a JPEG, PNG, WebP or GIF)." | It is another kind of file. Take a screenshot of it and use that. |
| "This month's AI budget is used up: type the details in." | Your business has used its AI allowance for the month. Clear printed photos can still be read without AI. |
| "Reading photos with AI is not on this business's plan: type the details in, or change the plan on the Billing page." | An owner can change the plan. Until then, type the details. |
| "Reading photos with AI is off: an owner can turn it on in Settings." | An owner turned it off. Type the details, or ask the owner. |
| "The photo could not be read just now: try again, or type the details in." | The AI is not answering now. Try again later. |
| "Only an owner says whether photos may be read with AI." | You are not an owner. Ask one. |

## What it does not do

- It does not pay, and it does not save an account until you say so.
- It does not know if the photo is honest or the number is right. Compare the name the bank gives with the person you mean to pay.
- It does not keep the photo that the AI read. A photo in a chat stays in that chat.
- It does not read a receipt, a product or a PDF for you.

## Questions people ask

**Is my photo kept?** No. The photo that goes to the AI is not kept. If the photo is in a chat, it stays in the chat as before.

**Can I stop my staff's photos from going to AI?** Yes, if you are an owner. Turn off **Read handwriting with AI**. It is for the whole business.

**How do I know if a photo goes to the AI?** Read the line under the button. When it is off, it says "Read on this device only. The photo is not sent or kept."

**The AI read one digit wrong. Who checks?** You do, before you pay. Taskiem also shows the name the bank has for the number, where the bank gives it.

**Does reading a photo cost money?** Each photo the AI reads uses some of your month's AI allowance. A photo your own phone or computer can read uses none.

## Related

- Pay someone (`paying/pay-someone`): the pay form.
- Pay several people (`paying/pay-several-people`): paying from a list.
- Pay from messages (`paying/pay-from-messages`): account details in a chat, and photos there.
- Settings for the whole business (`settings/business-settings`): the other switches for everybody.
- Plans and limits (`settings/plans-and-limits`): how much AI your plan has.
