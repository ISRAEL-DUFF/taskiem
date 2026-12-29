# A number that was unused for a long time

For Support. Phone networks give unused numbers to new people, so a code to a number does not show whose the account on it is. When a personal account (its person is in no business) has not been used for 180 days and someone signs in to it with a code on a phone or browser never used with it, Taskiem asks "Is this a new number for you?" ([spec](../spec/taskiem-for-everyone.md) §5.4).

| They answer | What happens |
|---|---|
| Yes, it's new to me | They make their own new account on the number. The old one is set aside: nobody opens it with a code to that number. Its owner has 90 days to take it back, then it is deleted |
| No, it's still mine | They prove it with a passkey, a link to the account's email, or its password. Then it opens |
| No, and the account has none of these | Nothing opens. They are told to sign in on their old phone and add an email or a passkey, or to write to us (`TASKIEM_SUPPORT_EMAIL`) |

## Someone writes that the number is still theirs

1. **Ask for what only its owner would know**, and never tell them what is right: roughly when they started, a business they chatted with or ordered from, and what they ordered. A bill or a SIM registration in their name for the number helps. Having the number now proves nothing: its new holder has it too.
2. **If you are not sure, refuse.** Letting a stranger in shows them someone's chats, orders and addresses. They can still answer "Yes, it's new to me" and start a new account.
3. **If you are sure**, find them in the operator console (**Find a person**), open the account, and under **Is the number still theirs?** write how you made sure: "Ticket 12: knew the shop and the order of 3 March". On the server, the same is:

   `taskiem people keep-number 08031234567 --note "Ticket 12: knew the shop and the order of 3 March"`

   They then sign in with a code, and are not asked again unless the account is unused for another 180 days. Ask them to add an email or a passkey in Settings at once. It is recorded on the platform's audit chain (`person.keep_number`), with your note and the number masked: write a note someone else could check later, with nothing private in it.

It works only while the number is still on the account. Once someone has answered "it's new to me", the number is theirs, and this would confirm their account, not the old one.

## Someone writes that their account was set aside

- **They had confirmed an email**: they were sent a link that gives the account back, good for the 90 days. Opened, it signs them in, and they add the number they use now.
- **They have a passkey**: they choose **Sign in with email**, then the passkey. That takes it back too.
- **Neither**: before the 90 days are over, find the account by its id or the business they dealt with, lock it, and [recover it](../operator-console.md#recover-an-account) with the number they have now.

## Someone new has the number and is signed in to the old account

Release the number in the operator console (**Release a phone number**, with an Owner's yes). Everyone signed in with only a code to the number is signed out, and the account is set aside for its owner; [what stays and what goes](../operator-console.md#recover-an-account).

## An account that is not deleted after 90 days

"an account set aside for 90 days was not deleted: its Taskiem wallet may hold money" in the server's log, once a day, means the wallet has a balance or iswallet could not say. The account is kept, and tried again the next day. Money is never deleted with an account: find out whose it is first.

One an authority's request is open about ([lawful requests](lawful-requests.md)) is kept too, and is deleted once the request is closed.

## What not to do

- Do not move a number between accounts, or undo a set-aside account, by editing the database: [release the number, or recover the account](../operator-console.md#recover-an-account).
- Do not tell the new holder of a number anything about the account that was on it.
