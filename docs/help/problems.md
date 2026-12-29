# Problems found while listing the product

Faults and gaps in Taskiem found on 28 December 2026 while every feature was listed for the help manual. More are added as each page is written. Nothing here has been fixed. They were found by reading the code; one marked **tried** was also seen in the running app. **Checked** means a second reading confirmed it; the rest were found once.

When one is fixed, take it off this list and correct the help page it touches.

## People are told something that is not so

| Problem | Where | Checked |
| --- | --- | --- |
| "Only you see your photo", on the web and the phone. A person's contacts see it unless they change it | `web/src/pages/YouAccount.tsx:65`, `:283`; `mobile/lib/screens/you_account.dart:134`, `:407`; `engine/db/migrations/00475_people_finding.sql:82` | Yes |
| Opening a wallet on the phone does not ask whose money it will hold, a choice made once on the web; the server picks one | `mobile/lib/chat/saved_accounts.dart:934`; `web/src/pages/ReceiveMoney.tsx:154`; `api/receive_money.go:296` | Yes |
| The Payments page says every payment is confirmed with a passkey; a PIN or a fingerprint also works | `web/src/pages/Payments.tsx:96`; `mobile/lib/chat/payments_page.dart:296` | No |
| The phone says customers' voice notes on Telegram are taken; they are taken on the business's own WhatsApp number and in the app | `mobile/lib/voice/voice_customers.dart:708`; `api/customer_chat.go:213` | No |
| A new API key ends after 90 days, and the form that makes it does not say so | `api/auth.go:1111`; `web/src/pages/Members.tsx:369` | Partly |
| Wallet messages on You say to change things "under Account"; You has no such page | `api/you_wallet.go:534`; `mobile/lib/chat/you_wallet.dart:699` | No |
| Declining on the web asks "Why (if you want to say)" and says "Sent with each order declined." A customer never gets the reason; only a linked business does (tried on 29 December 2026) | `web/src/pages/OrderQueue.tsx:562`; `api/order_batch.go` | Yes |
| Orders' pages say to accept in Approvals; the Orders page does it | `web/src/pages/StorefrontOrders.tsx:146`; `mobile/lib/chat/storefront_orders_page.dart:101` | No |
| The phone says "Decide it in Approvals"; it has no Approvals screen | `mobile/lib/chat/approval_card.dart:105` | No |
| The builder points to "Web addresses"; the section is called "Where it starts" | `web/src/pages/Editor.tsx:943` | No |
| The gate page says "Members & keys"; the page is called Members | `web/src/pages/SchoolClearance.tsx:567` | No |

## A person gets stuck

| Problem | Where | Checked |
| --- | --- | --- |
| A brother or sister of a student cannot be added by hand: the page it points to cannot do it, and the same guardian's phone is refused. Only a file works | `web/src/pages/Schools.tsx:309`; `engine/schools/families.go:142` | Yes |
| "Add a phone" for a family that could not be reached opens a page with nowhere to add one | `web/src/pages/SchoolResultsFamilies.tsx:78`; `mobile/lib/school/results_check.dart:1431` | Yes |
| Issuing one student's account number through Flutterwave fails on the phone, which never asks for the parent's BVN or NIN | `engine/schools/accounts.go:944`; `mobile/lib/school/students_page.dart:893` | Yes |
| "Save theirs under Saved", on a staff member's page, opens an address that does not exist | `web/src/pages/StaffPerson.tsx:365` | Yes |
| An order whose request broke before it was answered stays in To accept for good. It cannot be accepted or declined ("It has no request to accept; open it.") or cancelled ("This order is still to accept: decline it instead."), and its page has no button for it (tried on 29 December 2026) | `api/order_batch.go`; `web/src/pages/StorefrontOrders.tsx:478` | Yes |
| A rider can say "Could not deliver" only with the chat's button | `api/link_deliveries.go` | No |
| The voice bell's link always opens Questions, and "Still in Payrolla?" does not open the person | `web/src/pages/Voice.tsx`; `web/src/pages/PayrollTeam.tsx:483` | No |
| People who may only prepare or approve payroll cannot open it on the phone | `mobile/lib/chat/payroll_page.dart:48`; `api/auth.go:77` | No |
| In the Bold and Editorial page designs, a school family's page has plain, unstyled boxes and links for the children, and in Bold the invoice's Part-paid label sits at the top corner of the page (seen on the page itself) | `engine/publicweb/static/theme-bold.css:77`; `engine/publicweb/static/theme-editorial.css`; `engine/publicweb/family.go:449` | Yes |

## The box takes more than the server does

What is typed is refused when it is sent.

| Box | Box allows | Server allows | Where | Checked |
| --- | --- | --- | --- | --- |
| A school's reminder wording, on the phone | 1,000 | 600 | `mobile/lib/school/school_setup.dart:1794`; `engine/schools/chasing.go:121` | Yes |
| The note when a shift is handed over | 500 | 300 | `web/src/pages/ChatStaff.tsx:461`; `mobile/lib/chat/sell_sheet.dart:671`; `api/chat_briefing.go:562` | Yes |
| The reply customers get when you are closed, on the web | 500 | 300 | `web/src/pages/CustomerChatSettings.tsx:234`; `api/customer_app.go:1325` | Yes |
| Why an invoice is void | 500 | 300 | `mobile/lib/chat/invoices_page.dart:129`; `web/src/lib/invoices.ts:187`; `engine/invoicing/invoicing.go:824` | Yes |
| A subject's name, on the phone | 80 | 60 | `mobile/lib/school/results_setup.dart:787`; `engine/schools/results.go:334` | No |

## Nowhere to do it

The server can do these, and no screen or chat offers them.

- Correct a student's name, admission number or date of birth, or move them to another family.
- Add, change or remove a guardian. Rename or remove a class.
- Remove a member's passkeys when they have lost them.
- Rename a price list. Change a supplier's phone number (the server cannot either).
- Change how you trade with a linked business when it was found with "Find a business" (always both ways).
- Give an order to another member of staff. Send a failed WhatsApp message again.
- Approve a colleague's change that came through Git. Turn AI repair on or off.

Only by typing in chat: price a quote, turn a workflow off, change a table's title, sign out everywhere.

## Technical words an owner sees

| Problem | Where | Checked |
| --- | --- | --- |
| The plan cards show `storefront_pay_on_order` and `receive_money` | `web/src/lib/billing.ts:166`; `web/src/pages/Billing.tsx:213` | Yes |
| The plan's limits show their code names | `web/src/pages/Settings.tsx:278` | No |

## On the web only, or the phone only

| Web only | Phone only |
| --- | --- |
| The bell's list of notifications (checked) | New order from the Orders page, and undoing an order's step |
| Most of the order desk: held, all, discount codes, agents, profit | See and report ratings |
| Editing the shop's page: look, forms, its own address | "I paid another way" on an invoice; pay an order by transfer in the chat |
| Changing a password, the authenticator app, removing a passkey, billing | The list of phones a person is signed in on |
| Say why an order is declined | Change a term's name and dates |
| Days of stock left; count the shelf with a file | Count with the barcode; correct "Made today" |
| Send a term's draft invoices | Products and services in Discover |
| Take someone's item out of a shared basket | Pay an account number written in a person's chat |

Accepting orders asks "are you sure?" on the phone and in chat. The web accepts at once, though it cannot be undone.

Invoicing a school term starts on "drafts" on the web and "Send now" on the phone, which is easy to send by mistake.

## One thing, two names

| Web | Phone |
| --- | --- |
| Staff | Team |
| Pay people | Payments |
| What staff may pay | What others may pay |
| Paid to your bank | Payouts |
| Fronts | Other pages |
| Reorder at | Low at |
| Orders to suppliers | Supplies |
| Can't deliver | Can't take it |
| Your addresses | Saved addresses |
| Who can find me by my number | By my number |
| Customers can start a chat with you | Take chats in the Taskiem app |
| Post a payment | Record a payment |
| Debtors | Debtors and reminders |
| Your PIN | PIN |
| Accept and Decline on Orders, but Approve and Reject on Approvals, for the same order | Accept and Decline |

## In the code, never shown

`AppSignUpScreen` (`mobile/lib/screens/app_sign_up.dart:19`), `ComingTab` (`mobile/lib/screens/home_tabs.dart:297`), and setting a PIN with a passkey on the phone (`mobile/lib/screens/you_pin.dart:378`).
