# When a person asks about their data

For Support. The [privacy notice](../../web/src/pages/Legal.tsx) (`/privacy`) promises an answer within **30 days** to anyone who writes to us (`TASKIEM_SUPPORT_EMAIL`) to see, copy, correct or delete their data, or object to a use. `/delete-account` promises to delete an account for a person who cannot sign in. A request from the police or a court is something else: [lawful requests](lawful-requests.md).

Everything is on **Data requests** in the [operator console](../operator-console.md#data-requests). The same can be done on the server with `taskiem people` (run it alone for its usage), for when the console cannot be reached.

## 1. Write it down, the day it comes

**Write one down**: what they ask for, where they wrote from, what they wrote in short, and the day it came. Write nothing private in the note: it is kept. Where they wrote from is kept until the request is closed, then masked.

The page lists what is open, the first due first. From a week before the day, and while one is late, Home says so, and the single server's check (`taskiem-vps check`) emails a line about it, as for the [money alarms](money-alarms.md).

## 2. Make sure who they are

Anyone can write "delete my account", and an email's sender is easily faked.

- **They can still sign in**: they do it themselves, so nothing needs proving. Their name, photo, phone, email and saved addresses are theirs to see and correct on You, which businesses have their number is on the privacy page in Settings, and deleting is at the bottom of Settings. Answer with where to look, and close the request.
- **They cannot**: they write from the email or phone on the account. **Find the account**, on the request, shows it masked, whether its email was ever confirmed, when it was last used, and what stops it from being deleted. It never shows what is in it, and each look is recorded. Reply to that address and have them answer. Then ask what only its owner would know, as for [a number that was unused](reissued-numbers.md#someone-writes-that-the-number-is-still-theirs): a business they chatted with, what they ordered. Never tell them what is right.
- **They want a copy, or a correction**: on the request, **Send it**. Taskiem writes to them how to do it and closes the request. That message says nothing of any account, so it needs no proof of who they are. A copy is made as they download it, in Settings, **Get a copy of your data**, after they prove it is them; it is one ZIP file with everything they can see in Taskiem. Nobody here can make one for them or see it.
- **They want a copy or a correction, and cannot sign in**: [get their account back](../operator-console.md#recover-an-account) first. Then they do it themselves.
- **They want what the app does not show**, such as the notes Support keeps: bring it to the founders, well before the day it is due.
- **Not sure**: refuse, say why, and that they may complain to the Nigeria Data Protection Commission.

What a business keeps about a customer (orders, invoices, its side of a chat) is that business's to answer for. Tell the person to ask it.

## 3. Delete an account

1. **Find the account**. If something stops it, tell the person what to do first:

   | It says | What to do |
   |---|---|
   | They own a business | They close it, or make someone else its owner |
   | They are part of a business | Its owner removes them |
   | Their wallet holds money, or a withdrawal has not ended | They withdraw it; [stuck payments](stuck-withdrawals.md) |
   | iswallet could not say | Try again later. Money is never deleted with an account |
   | An authority's request is open | Ask the founders and counsel. Do not tell the person why |

2. **Write to its owner**. This sends an SMS to the account's phone and an email to its address, and a notification to its devices, saying that it will be deleted and when. The three days begin now. If neither an SMS nor an email could be sent, they do not begin.
3. **Three days later**, find it again and **ask to delete it**, with how you made sure of them: "Wrote from the account's email, knew the shop and the order of 3 March". Someone else in Support, or an Owner, approves it in Requests; an Owner who is alone waits a day more instead. It is deleted as if they had done it in the app, for good, and the request is closed.
4. **They are told** that it is done, where they wrote from. When Taskiem cannot write to them, whoever approved it is shown where, to tell them.

If the account was used after the warning, it is not deleted: its owner is there. Write to them again. They can delete it themselves, or it was never them who asked. Only if the person proved it is theirs, and says someone else is using it, tick that someone else is using it.

## 4. Close every other request

Tell the person first: where they wrote from is hidden once it is closed. Then **Close it**, as done or refused, with how it was answered.

## What is kept

The request, when it came, when it was due, who closed it and how; and in the platform's audit chain each step (`data_request.add`, `data_request.warn`, `data_request.close`, `account.look`, `account.delete` with `how: asked`), with the staff member who did it (`cli:` and the machine's user name for one done on the server).

## What not to do

- Do not delete or change an account by editing the database: its wallet, the businesses it chatted with and other people's chats would be left wrong.
- Do not begin with step 3 to save time: the three days are what protects a person from someone who faked their email.
