# When a person asks about their data

For support, and an engineer for the commands. The [privacy notice](../../web/src/pages/Legal.tsx) (`/privacy`) promises an answer within **30 days** to anyone who writes to us (`TASKIEM_SUPPORT_EMAIL`) to see, copy, correct or delete their data, or object to a use. `/delete-account` promises to delete an account for a person who cannot sign in. A request from the police or a court is something else: [lawful requests](lawful-requests.md).

The commands run where the server runs, with its environment. Until the operator console has a page for this, support passes them to an engineer.

## 1. Write it down, the day it comes

`taskiem people requests add copy --from tolu@example.com --note "Wants a copy of their chats" --received 2027-01-04`

The kind is `delete`, `copy`, `correct`, `object` or `other`. It answers with the request's number and the day it is due. Write nothing private in the note: it is kept. Where they wrote from is kept until the request is closed, then masked.

`taskiem people requests` lists what is open, the first due first (`--all` adds the closed ones). From a week before the day, and while one is late, the single server's check (`taskiem-vps check`) emails a line about it, as for the [money alarms](money-alarms.md); elsewhere, look at the list every week.

## 2. Make sure who they are

Anyone can write "delete my account", and an email's sender is easily faked.

- **They can still sign in**: they do it themselves, so nothing needs proving. Their name, photo, phone, email and saved addresses are theirs to see and correct on You, which businesses have their number is on the privacy page in Settings, and deleting is at the bottom of Settings. Answer with where to look, and close the request.
- **They cannot**: they write from the email or phone on the account. `taskiem people find PHONE|EMAIL` shows the account, whether its email was ever confirmed, when it was last used, and what stops it from being deleted. It never shows what is in it, and each look is recorded. Reply to that address and have them answer. Then ask what only its owner would know, as for [a number that was unused](reissued-numbers.md#someone-writes-that-the-number-is-still-theirs): a business they chatted with, what they ordered. Never tell them what is right.
- **They want a copy as a file, or something the app does not show**: there is no command for it yet. Make sure who they are first, then bring it to an engineer and the founders, well before the day it is due.
- **Not sure**: refuse, say why, and that they may complain to the Nigeria Data Protection Commission.

What a business keeps about a customer (orders, invoices, its side of a chat) is that business's to answer for. Tell the person to ask it.

## 3. Delete an account

1. **Look**: `taskiem people find 08031234567`. If something stops it, tell the person what to do first:

   | It says | What to do |
   |---|---|
   | They own a business | They close it, or make someone else its owner |
   | They are part of a business | Its owner removes them |
   | Their wallet holds money, or a withdrawal has not ended | They withdraw it; [stuck withdrawals](stuck-withdrawals.md) |
   | iswallet could not say | Try again later. Money is never deleted with an account |
   | An authority's request is open | Ask the founders and counsel. Do not tell the person why |

2. **Write to its owner**: `taskiem people warn 08031234567 --request 12`. This sends an SMS to the account's phone and an email to its address, and a notification to its devices, saying that it will be deleted and when. The three days begin now. If neither an SMS nor an email could be sent, they do not begin.
3. **Three days later**: `taskiem people delete 08031234567 --request 12 --note "Wrote from the account's email, knew the shop and the order of 3 March"`. It is deleted as if they had done it in the app, for good, and the request is closed.
4. **Answer them** that it is done.

If the account was used after the warning, it is not deleted: its owner is there. Write to them again. They can delete it themselves, or it was never them who asked. Only if the person proved it is theirs, and says someone else is using it, add `--though-used`.

## 4. Close every other request

`taskiem people requests close 12 --done --note "Sent where to find them in Settings"`, or `--refused` with why. Tell the person in both cases.

## What is kept

The request, when it came, when it was due, who closed it and how; and in the platform's audit chain each step (`data_request.add`, `data_request.warn`, `data_request.close`, `account.look`, `account.delete` with `how: asked`), with who ran it (`cli:` and the machine's user name).

## What not to do

- Do not delete or change an account by editing the database: its wallet, the businesses it chatted with and other people's chats would be left wrong.
- Do not begin with step 3 to save time: the three days are what protects a person from someone who faked their email.
