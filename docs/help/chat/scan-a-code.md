---
id: chat/scan-a-code
title: Scan a code
area: chat
also_called: [barcode, scan barcode, QR code, scanner, camera, scan an item, type the code, scan from the home screen, hold the icon, camera not allowed, what this code starts]
for: [owner, staff]
who_can_see: [owner, admin, builder, operator]
who_can_change: [owner, admin, builder, operator]
needs: []
on: [phone]
sources: [mobile/lib/chat/code_scanner.dart, mobile/lib/chat/scan_start.dart, mobile/lib/app/shortcuts.dart, mobile/lib/main.dart, mobile/lib/chat/form_request.dart, mobile/lib/chat/made_tools.dart, mobile/lib/chat/stock_page.dart, mobile/lib/api/transport.dart, web/src/forms/DeviceField.tsx, api/scan_offers.go, api/start_roles.go, engine/wd/devicefields.go, engine/access/access.go]
verified: 32c4c5d3b
---

# Scan a code

## What it is

Your phone's camera reads a barcode or a QR code, so you do not type it. You can scan a code to answer a question in a form, to count the shelf, or straight from Taskiem's icon to start one of your business's own tools or workflows.

A workflow is work your business set up in Taskiem to run by itself, step by step. A tool is a small form your business made.

## When to use it

- A form or a tool asks for a code, such as the label on a parcel.
- Goods came in, and your business has a tool or a workflow that starts with their barcode.
- You are counting the shelf.
- The barcode is torn, and you want to type the number under it.

## Words you will see

- **Barcode**: the lines on a pack, with numbers under them.
- **QR code**: a square code of small dots.
- **Scan a code**: the line on Taskiem's icon that opens the camera.
- **What this code starts**: the page after you scan from the icon. It lists what takes that code.
- **Your tools**: the tools of your business that take it.
- **Workflows**: the workflows of your business that take it.
- "Not taken": the code is of a kind this question does not ask for.

## Where to find it

- **Phone, from the home screen:** hold your finger on Taskiem's icon and choose **Scan a code**.
- **Phone, in a form that was sent to you:** tap **Scan the code** at the question.
- **Phone, in one of your business's tools:** tap **Scan** beside the box.
- **Phone, on the Stock page:** **Count the shelf**, then **Scan to count**.
- **Web:** there is no **Scan a code** screen. In a form that asks for a code, you type it. Some browsers also show **Scan with the camera** there.
- **Chat:** not in chat.

## Who can use it

- **From Taskiem's icon:** an owner, an admin, a builder or an operator can start what a code starts. A workflow can be kept to some roles only. Then only they, and the owner, see it in the list.
- **Everyone else** in the business has **Scan a code** on the icon too, but after the scan they see "You do not have access to this. An owner can give it to you, under Team."
- **In a form or a tool:** whoever can fill in the form can scan.
- **Counting the shelf:** whoever may count your stock. The Counting the shelf page says who.

The icon shows **Scan a code** only while you are signed in and working in a business. On your You side it is not there.

## How to

### Scan a code from Taskiem's icon

**On the phone**

1. On your phone's home screen, hold your finger on Taskiem's icon.
2. Choose **Scan a code**. If the phone asks to use the camera, allow it.
3. Point the camera at the code. It is read by itself.
4. On **What this code starts**, look at **Your tools** and **Workflows**, and tap one.
5. If you chose a tool, its form opens with the code filled in. Fill in the rest and send it.
6. If you chose a workflow, a question asks "Start …?". Press **Start**.

**What happens next:** for a workflow, you see its name and "started." It runs in your name. What it does next is what your business set up, and that can include messages or orders, so be sure before you press **Start**. A workflow that says "Asks more than the code: start it on the web" cannot be started here.

**To undo it:** go back before you press **Start**, or close the tool's form before you send it. After a workflow starts, an owner, an admin or an operator can cancel it while it is still running. What it already did stays.

### Scan another code

**On the phone**

1. On **What this code starts**, tap **Scan another**.
2. Point the camera at the next code.

**What happens next:** the page shows what the new code starts.

**To undo it:** go back.

### Scan a code into a form or a tool

**On the phone**

1. Open the form that was sent to you, or the tool.
2. At the question, tap **Scan the code** in a form, or **Scan** in a tool.
3. Point the camera at the code.

**What happens next:** the camera closes and the code is in the form. In a form that was sent to you, it says what kind of code it was and "Scanned". Nothing is sent until you send the form.

**To undo it:** in a form, tap **Scan it again**. In a tool, tap **Scan** again.

### Type the code instead

**On the phone**

1. On the scan screen, tap **Type the code instead** under the camera.
2. In **The code**, type the numbers under the barcode, or the words of the code.
3. Tap **Use it**.

**What happens next:** the code is used as if it was scanned, but it is marked "Typed". If you do not see **Type the code instead**, the person who made the form wants the code scanned.

**To undo it:** scan or type again before you send the form.

### Allow the camera

**On the phone**

1. The first time you scan, the phone asks if Taskiem may use the camera. Allow it.
2. If you said no before, open your phone's own settings, find Taskiem in the list of apps, and allow **Camera**.
3. Open the scan screen again.

**What happens next:** the scan screen shows what the camera sees. Taskiem uses the camera only while the scan screen is open. The picture is not sent or kept. Only the code is.

**To undo it:** turn the camera off for Taskiem in your phone's settings.

## Every setting

There is nothing to set for you. Which codes a form or a workflow takes, and whether typing is allowed, is set by the person who made it.

## Messages it sends

Scanning sends nothing. Only what you start or send after it can tell someone.

## If something goes wrong

| What you see | Why, and what to do |
| --- | --- |
| "Taskiem isn’t allowed to use the camera. Allow it in your phone’s settings." | You said no to the camera. Allow it in your phone's settings, or tap **Type the code instead**. |
| "This phone’s camera can’t scan here." or "The camera couldn’t start." | Close other apps that use the camera and try again, or type the code. |
| "Not taken", "That code is a QR code. This takes an EAN-13 barcode." | The form wants another kind of code. Look for the other code on the pack. The words change with the code. |
| "Nothing takes this code yet" | None of your business's tools or workflows that you may start takes this kind of code. Ask the person who sets up your workflows. |
| "This could not be read" | The words under it say why. If you are offline, get a network and tap **Try again**. If it says you have no access, ask an owner. |
| "That shortcut was for another business. Use the shortcuts on the icon again: they are this one’s now." | You changed to another business. Hold the icon again and choose **Scan a code**. |
| **Scan a code** is not on the icon | Open Taskiem, sign in and open your business. Some phones do not show lines on an icon. |
| Nothing happens when you point the camera | Hold the phone still, bring it closer or move it back, and find more light. Or type the code. |

## What it does not do

- It does not read every kind of code. It reads QR codes, and the barcodes EAN-13, EAN-8, UPC-A, UPC-E and Code 128. Most packs in shops have one of these.
- It does not look up a product on the internet from its barcode.
- **Scan a code** does not sell an item, or change your stock, unless your business made a tool or a workflow that does.
- It does not open a chat with a person from their QR code. That is **Scan their QR code**, in a new chat on your You side.
- It lists 20 tools and workflows at most.
- It never needs your PIN, your password or a code sent to your phone. Do not type those here, and do not give them to anybody.

## Questions people ask

**The barcode don tear. Wetin I go do?** Tap **Type the code instead** and type the numbers under the lines, then tap **Use it**.

**Can I scan on my computer?** There is no scan screen on the web. In a form that asks for a code you can type it, and some browsers show **Scan with the camera**.

**I scanned a bottle and it says nothing takes this code. Is my scanner bad?** No. The code was read. Your business has no tool or workflow that starts with that kind of code.

**What are the other lines on Taskiem's icon?** Up to three of your business's tools, the ones you used last first.

**How do I count many bottles?** Use **Scan to count** on the Stock page. Each scan adds one.

## Related

- Counting the shelf (`stock/counting-the-shelf`): scanning one item after another, and an item's barcode.
- Your own tools (`chat/your-own-tools`): making a tool that takes a code.
- Start a run (`building/start-a-run`): starting a workflow, and cancelling one.
- To fill in (`building/to-fill-in`): forms sent to you that ask for a code.
- Start a chat (`people/start-a-chat`): scanning a person's QR code.
- Your chats (`chat/your-chats`): the first tab of the app.
