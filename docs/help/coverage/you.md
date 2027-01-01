# You: everything in it

A person's own side of Taskiem, called You: their chats with businesses, their wallet, their orders, finding businesses, and the settings of their own account. Chats between people are in the people list.

## Your side of Taskiem

What You is, what its tabs hold, and how it differs from a business.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| You: your own chats, wallet, orders and Discover | Screen | You, tabs Chats, Wallet, Orders, Discover, Settings | You, tabs Chats, Wallet, Orders, Discover | No | `you/your-side.md` | Written | `route:/you` `phone:screens/you#YouHome` |
| Go from You to a business, or back | Action | You, Your businesses; or the name on top | You, Your businesses; or the three dots, "Switch to a business" | No | `settings/switching.md` | Written | `route:/you` `phone:screens/you#YouHome` `web:pages/Switch#Switcher` `phone:screens/switcher#SwitcherSheet` |
| Open your Taskiem chat on You (send money, buy airtime and bills, ask about your wallet) | Action | You, Chats, Taskiem | You, Chats, Taskiem | You, the Taskiem chat; type "help" for its choices | `you/your-side.md` | Written | `route:/you/taskiem` `phone:chat/you_taskiem#YouTaskiemScreen` `api:POST /v1/me/taskiem-chat` |
| "That is for a business. Start something to have one": Taskiem's answer to business words typed on You | Message | You, the Taskiem chat | You, the Taskiem chat | Type "record a sale" in your Taskiem chat on You | `you/your-side.md` | Written | `route:/you/taskiem` `phone:chat/you_taskiem#YouTaskiemScreen` `api/you_chat.go` |
| Accept or decline an invitation to join a business | Action | You, Chats, Invitations, Accept or Decline | You, Chats, Invitations, Join or Decline | No | `you/your-side.md` | Written | `route:/you` `phone:screens/you#YouHome` `api:POST /v1/me/invitations/{tenant}/accept` `api:POST /v1/me/invitations/{tenant}/decline` |
| See only unread chats, chats with businesses, or archived chats | Action | No (Archived only) | Chats, the chips All, Unread, Businesses, Archived | No | `you/your-side.md` | Written | `phone:screens/you#YouHome` `route:/you` |
| See the chats you archived | Action | You, Chats, Archived | Chats, Archived | No | `you/your-side.md` | Written | `route:/you` `phone:chat/my_chat#ArchivedChatsScreen` |
| Find a chat by its name | Action | No (Search messages looks inside chats with people) | Chats, "Search chats" | No | `you/your-side.md` | Written | `phone:screens/you#YouHome` |
| Show more chats when the list is long | Action | Chats, Show more chats | Chats, scroll down | No | `you/your-side.md` | Written | `route:/you` `phone:screens/you#YouHome` `phone:chat/my_chat#ArchivedChatsScreen` |
| "Your businesses are locked", with Prove it's you, on a phone or browser you have not used before | Message | You, under Chats | You, Chats | No | `settings/proving-its-you.md` | Written | `route:/you` `phone:screens/you#YouHome` |
| A reminder to add another way to sign in, for someone in a business | Message | You, Chats, "Add a way" | You, Chats, and Settings | No | `you/your-side.md` | Written | `route:/you` `phone:screens/you#YouHome` |
| An opened link belongs to You while you are in a business: "Open it on You" | Message | The page the link opened | No (the app opens it on You by itself) | No | `you/your-side.md` | Written | `route:/you/*` `route:/you/chats/:id` `route:/you/wallet/*` `route:/you/pay` `route:/you/payments/:id` `route:/you/taskiem` |

## Start a business or workflows

How a person on You starts a business, or workflows with no business.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Start something: make a business or workflows from You | Screen | You, Start something | You, the three dots, Start something; or the row under your chats | The Start something button in your Taskiem chat on You | `you/starting-a-business.md` | Written | `route:/start-something` `route:/you/start` `web:pages/StartSomething#StartSomething` `phone:screens/start_something#StartSomethingScreen` `api:POST /v1/me/start` |
| Choose what to start: A business, or Workflows | Action | Start something | Start something, "What do you want to start?" | "new business", then A business or Workflows | `you/starting-a-business.md` | Written | `web:pages/StartSomething#StartSomething` `phone:screens/start_something#StartSomethingScreen` |
| Give the business its name (it cannot be changed after) | Action | Start something, Business name | Start something, Business name | "new business" asks it | `you/starting-a-business.md` | Written | `web:pages/StartSomething#StartSomething` `phone:screens/start_something#StartSomethingScreen` |
| Say what the business does: I sell things, I bill customers for a service, I deliver for businesses, or I run a school | Action | Start something | Start something, "What does your business do?" | "new business" asks what you sell or do | `you/starting-a-business.md` | Written | `web:pages/StartSomething#StartSomething` `phone:screens/start_something#StartSomethingScreen` |
| Name your workflows, or leave it empty | Action | Start something, Workflows | Start something, "Name (you can leave it empty)" | No | `you/starting-a-business.md` | Written | `web:pages/StartSomething#StartSomething` `phone:screens/start_something#StartSomethingScreen` |
| At most 5 businesses or workflows started in a day by one person (3 in a chat) | Limit | Start something | Start something | "new business" | `you/starting-a-business.md` | Written | `api:POST /v1/me/start` `api/chat_signup.go` |

## Your account on You

Your photo, number, email and appearance on You, and signing out.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Settings on You | Screen | You, Settings | You, the three dots, Settings | No | `you/your-account.md` | Written | `route:/you/settings` `phone:screens/you#YouSettingsScreen` |
| Add, change or remove your photo | Setting | Settings, Your account, Photo | Settings, your photo on top | No | `you/your-account.md` | Written | `web:pages/YouAccount#YouPhoto` `phone:screens/you_account#MyPhotoCard` `api:PUT /v1/me/photo` `api:DELETE /v1/me/photo` |
| Your photo is a JPEG, PNG or WebP of at most 10 MB | Limit | Settings, Photo | Settings, your photo | No | `you/your-account.md` | Written | `web:pages/YouAccount#YouPhoto` `phone:screens/you_account#MyPhotoCard` `api:PUT /v1/me/photo` `api/person_account.go` |
| Your name, as businesses see it (it is shown, not changed here) | Screen | Settings, Your account, Name | Settings, on top | No | `you/your-account.md` | Written | `route:/you/settings` `phone:screens/you#YouSettingsScreen` |
| Add a phone, or change your number | Action | Settings, Your account, Change number | Settings, Change number | No | `you/your-account.md` | Written | `web:pages/ChangeNumber#ChangeNumber` `phone:screens/you#ChangeNumberScreen` `api:POST /v1/me/phone/start` `api:POST /v1/me/phone/verify` |
| Prove a change of number: a code to the old number, or another way when you no longer have it | Action | Change number | Change number, "Do you still have" the old number | No | `you/your-account.md` | Written | `web:pages/ChangeNumber#ChangeNumber` `phone:screens/you#ChangeNumberScreen` `api:POST /v1/me/phone/start` `api:POST /v1/me/step-up/options` |
| Get the code by SMS when WhatsApp does not bring it | Action | Change number, "Send by SMS instead" | Change number, "Send by SMS instead" | No | `you/your-account.md` | Written | `web:pages/ChangeNumber#ChangeNumber` `phone:screens/you#ChangeNumberScreen` `api:POST /v1/me/phone/start` |
| Your email, and whether it is confirmed | Screen | Settings, Your account, Email | Settings, on top (not whether it is confirmed) | No | `you/your-account.md` | Written | `route:/you/settings` `phone:screens/you#YouSettingsScreen` |
| Appearance: light, dark or as your device | Setting | Settings, Appearance | Settings, Appearance | No | `you/your-account.md` | Written | `route:/you/settings` `phone:screens/signed_in#_AppearanceSheet` |
| The old number is told it is no longer on your account | Message | No | No | WhatsApp or SMS, to the old number | `you/your-account.md` | Written | `api:POST /v1/me/phone/verify` `api/account_told.go` |
| My pay, for staff paid by a business | Screen | No on You | Settings, Your account, My pay | No | `payroll/my-pay.md` | Written | `phone:screens/you#YouSettingsScreen` |
| Sign out | Action | Settings, Sign out | Settings, Sign out | No | `settings/signing-in.md` | Written | `route:/you/settings` `phone:screens/you#YouSettingsScreen` |

## Notifications on You

What businesses, people and your wallet may notify you about, and on which phone or browser.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Messages: someone at a business writes to you | Setting | Settings, Notifications, Messages | Settings, Notifications, Messages | No | `you/your-notifications.md` | Written | `web:pages/YouAccount#YouNotificationsCard` `phone:screens/you_account#YouNotificationsPage` `api:PUT /v1/me/notifications` |
| Order and booking news: a business's own updates on your orders and bookings | Setting | Settings, Notifications, Order and booking news | Settings, Notifications, Order and booking news | No | `you/your-notifications.md` | Written | `web:pages/YouAccount#YouNotificationsCard` `phone:screens/you_account#YouNotificationsPage` `api:PUT /v1/me/notifications` |
| Offers: offers from businesses you said yes to | Setting | Settings, Notifications, Offers | Settings, Notifications, Offers | No | `you/your-notifications.md` | Written | `web:pages/YouAccount#YouNotificationsCard` `phone:screens/you_account#YouNotificationsPage` `api:PUT /v1/me/notifications` |
| Messages from people | Setting | Settings, Notifications, Messages from people | Settings, Notifications, Messages from people | No | `you/your-notifications.md` | Written | `web:pages/YouAccount#YouNotificationsCard` `phone:screens/you_account#YouNotificationsPage` `api:PUT /v1/me/notifications` |
| Message requests: someone new writes to you, or invites you to a group | Setting | Settings, Notifications, Message requests | Settings, Notifications, Message requests | No | `you/your-notifications.md` | Written | `web:pages/YouAccount#YouNotificationsCard` `phone:screens/you_account#YouNotificationsPage` `api:PUT /v1/me/notifications` |
| Groups: someone writes in one of your groups | Setting | Settings, Notifications, Groups | Settings, Notifications, Groups | No | `you/your-notifications.md` | Written | `web:pages/YouAccount#YouNotificationsCard` `phone:screens/you_account#YouNotificationsPage` `api:PUT /v1/me/notifications` |
| Money coming in | Setting | Settings, Notifications, Money coming in | Settings, Notifications, Your wallet, Money coming in | No | `you/your-notifications.md` | Written | `web:pages/YouAccount#YouNotificationsCard` `phone:screens/you_account#YouNotificationsPage` `api:PUT /v1/me/notifications` |
| Notify me on this browser | Setting | Settings, Notifications, On this browser | No (the phone has its own). It can be turned on, not off | No | `you/your-notifications.md` | Written | `web:pages/YouAccount#YouBrowserPush` `api:PUT /v1/me/push` `api:DELETE /v1/me/push` |
| Show what the message says: off, a notification only says that someone wrote | Setting | Settings, Notifications, On this browser | Settings, Notifications, What this phone tells you | No | `you/your-notifications.md` | Written | `web:pages/YouAccount#YouBrowserPush` `phone:screens/signed_in#NotificationsPage` `api:PATCH /v1/me/push/{id}` |
| Notify me on this phone | Setting | No | Settings, Notifications, This phone | No | `you/your-notifications.md` | Written | `phone:screens/you_account#YouNotificationsPage` `api:PUT /v1/me/push` |
| Say yes to notifications the first time: "Get a notification when a business or a person messages you?" | Action | In a chat, "Tell me when they answer" | Chats, the question on top, Yes or Not now | No | `you/your-notifications.md` | Written | `phone:screens/you#YouHome` `route:/you/chats/:id` `api:PUT /v1/me/push` |
| A business wrote to you, or your order or booking moved | Message | Notification on your browser | Notification on your phone | No | `you/your-notifications.md` | Written | `push:you` `bell:api/customer_chat#tellCustomerMessageTx` |
| An SMS that a business answered you, when no notification can reach you | Message | SMS | SMS | No | `you/your-notifications.md` | Written | `route:/you/chats/:id` `api/customer_app.go` |
| What this phone tells you: chats with businesses, chats with people or message requests, on this phone only | Setting | No | Settings, Notifications, What this phone tells you | No | `you/your-notifications.md` | Written | `phone:screens/signed_in#NotificationsPage` `api:PATCH /v1/me/push/{id}` |
| Remove another phone or browser from your notifications | Action | No | Settings, Notifications, What this phone tells you, Your other devices, Remove | No | `you/your-notifications.md` | Written | `phone:screens/signed_in#NotificationsPage` `api:DELETE /v1/me/push/{id}` |
| How a withdrawal ended, and a change of your bank account, are always told | Limit | Settings, Notifications | Settings, Notifications | No | `you/your-notifications.md` | Written | `api/you_money_push.go` `api:PUT /v1/me/notifications` |

## Your PIN, and paying by fingerprint or face

The four digits, and the fingerprint or face, that approve payments: how to set them and what they can pay.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Your PIN: whether it is set | Screen | Settings, Your PIN | Settings, PIN | No | `you/paying-with-pin-and-fingerprint.md` | Written | `web:pages/Account#YourPin` `phone:screens/you_pin#PinScreen` |
| Set a PIN | Action | Settings, Your PIN | Settings, PIN, Set PIN | No | `you/paying-with-pin-and-fingerprint.md` | Written | `web:pages/Account#YourPin` `phone:screens/you_pin#PinForm` `phone:screens/you_pin#PinScreen` `api:PUT /v1/me/pin` |
| Set a PIN as you sign up, or press Not now | Action | No | After you sign up, "Set your PIN", or "Not now" | No | `you/paying-with-pin-and-fingerprint.md` | Written | `phone:screens/you_pin#PinStepScreen` `api:PUT /v1/me/pin` |
| Change your PIN | Action | Settings, Your PIN | Settings, PIN, Change PIN | No | `you/paying-with-pin-and-fingerprint.md` | Written | `web:pages/Account#YourPin` `phone:screens/you_pin#PinForm` `api:PUT /v1/me/pin` |
| Remove your PIN | Action | Settings, Your PIN, Remove | Settings, PIN, Remove my PIN | No | `you/paying-with-pin-and-fingerprint.md` | Written | `web:pages/Account#YourPin` `phone:screens/you_pin#PinScreen` `api:DELETE /v1/me/pin` |
| Prove it is you before setting a PIN: a code to your phone, or a code from your authenticator app | Action | Settings, Your PIN, Send me a code (the authenticator only where one is set up) | PIN, the code; or "Use my code app" | No | `you/paying-with-pin-and-fingerprint.md` | Written | `web:pages/Account#YourPin` `phone:screens/you_pin#PinForm` `api:POST /v1/me/pin/code` |
| "Add your phone first", when your account has no number to send a code to | Message | Settings, Your PIN | PIN | No | `you/paying-with-pin-and-fingerprint.md` | Written | `web:pages/Account#YourPin` `phone:screens/you_pin#_NoWay` |
| A PIN is 4 digits, not one digit repeated and not a run like 1234 | Limit | Settings, Your PIN | Settings, PIN | No | `you/paying-with-pin-and-fingerprint.md` | Written | `web:pages/Account#YourPin` `phone:screens/you_pin#PinForm` `api:PUT /v1/me/pin` |
| A PIN pays at most ₦100,000 at a time and ₦200,000 a day | Limit | Settings, Your PIN | Settings, PIN | No | `you/paying-with-pin-and-fingerprint.md` | Written | `web:pages/Account#YourPin` `phone:screens/you_pin#PinScreen` `api/payments_pin.go` |
| Five wrong PINs lock your PIN for 15 minutes | Limit | Where you type it | Where you type it | No | `you/paying-with-pin-and-fingerprint.md` | Written | `web:pages/Account#YourPin` `web:pages/Wallet#ProofModal` `phone:chat/you_wallet#_YouWithdrawConfirmPage` `api/whatsapp_flows.go` |
| "PINs are now 4 digits": an old 6-digit PIN was taken off | Message | Settings, Your PIN | Settings, PIN | No | `you/paying-with-pin-and-fingerprint.md` | Written | `web:pages/Account#YourPin` `phone:screens/you_pin#PinScreen` |
| Fingerprint: this phone, your other phones, and what is left to pay today | Screen | Settings, Fingerprint on your phones | Settings, Fingerprint | No | `you/paying-with-pin-and-fingerprint.md` | Written | `route:/you/settings` `phone:screens/you_fingerprint#FingerprintScreen` |
| Pay by fingerprint or face, on this phone | Setting | No (only a phone can turn it on) | Settings, Fingerprint | No | `you/paying-with-pin-and-fingerprint.md` | Written | `phone:screens/you_fingerprint#FingerprintScreen` `api:POST /v1/me/fingerprint` |
| Prove it is you to turn it on: your PIN, a code to your phone, or your authenticator app | Action | No | Fingerprint, the sheet that opens | No | `you/paying-with-pin-and-fingerprint.md` | Written | `phone:screens/you_fingerprint#FingerprintOnSheet` `api:POST /v1/me/fingerprint` `api:POST /v1/me/fingerprint/code` |
| Pay with my fingerprint: turn it on from a payment you are confirming | Setting | No | Confirm, "Pay by fingerprint from now on" | No | `you/paying-with-pin-and-fingerprint.md` | Written | `phone:screens/you_fingerprint#FingerprintOnSheet` `phone:chat/pay_confirm#PayConfirm` |
| Remove a phone that pays by fingerprint | Action | Settings, Fingerprint on your phones, Remove | Settings, Fingerprint, Your phones, Remove | No | `you/paying-with-pin-and-fingerprint.md` | Written | `route:/you/settings` `phone:screens/you_fingerprint#FingerprintScreen` `api:DELETE /v1/me/fingerprint/{id}` |
| A fingerprint pays at most ₦500,000 at a time and ₦1,000,000 a day | Limit | No | Settings, Fingerprint | No | `you/paying-with-pin-and-fingerprint.md` | Written | `phone:screens/you_fingerprint#FingerprintScreen` `api/payments_fingerprint.go` |
| You are told that your PIN was set, or that paying by fingerprint was turned on | Message | Your confirmed email | Your confirmed email | In your business's Taskiem chat, if you are in a business | `you/paying-with-pin-and-fingerprint.md` | Written | `api/account_told.go` |
| Change a locked PIN with a code, which opens it at once | Action | Settings, Your PIN, Change PIN | Settings, PIN, Change PIN; or Forgot PIN? while paying | No | `you/paying-with-pin-and-fingerprint.md` | Written | `api:PUT /v1/me/pin` `phone:chat/pin_pad#PinPadSheet` |

## Your wallet

Opening your own wallet, its account number, its balance, and what came in and went out.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Wallet on You | Screen | You, Wallet | You, Wallet | No | `you/your-wallet.md` | Written | `route:/you/wallet` `route:/you/wallet/*` `phone:chat/you_wallet#YouWalletPage` `phone:chat/you_wallet#_YouWalletPageOpen` |
| Open your wallet, with your email and BVN | Action | Wallet, Open my wallet | Wallet, Open my wallet | No | `you/your-wallet.md` | Written | `web:pages/Wallet#OpenWallet` `phone:chat/you_wallet#YouWalletPage` `phone:chat/saved_accounts#OpenWalletSheet` `api:POST /v1/me/wallet` |
| Finish opening your wallet, when the bank has not given its account number yet | Action | Wallet, Finish | Wallet, Finish | No | `you/your-wallet.md` | Written | `web:pages/Wallet#OpenWallet` `phone:chat/you_wallet#YouWalletPage` `api:POST /v1/me/wallet` |
| You need a phone on your account, a name, an email and an 11-digit BVN to open a wallet | Limit | Wallet, Open my wallet | Wallet, Open my wallet | No | `you/your-wallet.md` | Written | `web:pages/Wallet#OpenWallet` `phone:chat/you_wallet#YouWalletPage` `api:POST /v1/me/wallet` `api/you_wallet.go` |
| At most 5 tries an hour, and 10 a day, to open a wallet | Limit | Wallet, Open my wallet | Wallet, Open my wallet | No | `you/your-wallet.md` | Written | `api:POST /v1/me/wallet` `api/you_wallet.go` |
| A new wallet moves at most ₦50,000 a payment and ₦50,000 a day | Limit | Wallet, Its limits | Wallet, Wallet limits | No | `you/your-wallet.md` | Written | `route:/you/wallet` `phone:chat/you_wallet#YouWalletPage` `api/you_wallet.go` |
| Your balance | Screen | Wallet | Wallet, on top | Type "balance" in your Taskiem chat on You | `you/your-wallet.md` | Written | `route:/you/wallet` `phone:chat/you_wallet#YouWalletPage` `api/you_chat.go` |
| Hide or show your balance | Action | No | Wallet, the eye by the balance | No | `you/your-wallet.md` | Written | `phone:chat/you_wallet#YouWalletPage` |
| Copy or share your account number | Action | Wallet, Add money, Copy the number or Share | Wallet, Copy or the share sign; or Add money | Type "my account number" in your Taskiem chat on You | `you/your-wallet.md` | Written | `route:/you/wallet` `phone:chat/you_wallet#YouWalletPage` `api/you_chat.go` |
| Add money: transfer to your wallet's account number | Action | Wallet, Add money | Wallet, Add money | Type "add money" or "my account number" in your Taskiem chat on You | `you/your-wallet.md` | Written | `route:/you/wallet` `phone:chat/you_wallet#YouWalletPage` `phone:chat/wallet_page#_AddMoney` |
| Money in and out of your wallet | Screen | Wallet, See all | Wallet, Recent transactions, See all | No | `you/your-wallet.md` | Written | `route:/you/wallet/transactions` `phone:chat/you_wallet#YouWalletPage` |
| One movement of money: when, how much, its fee, its reference and who paid | Screen | Wallet, press a movement; Show who paid | Wallet, tap a transaction; Show; Share receipt | No | `you/your-wallet.md` | Written | `route:/you/wallet/transactions/:id` `phone:chat/you_wallet#YouWalletPage` |
| Get a statement of any dates, at most 400 days at a time, as a PDF or a CSV spreadsheet | Action | Wallet, Statement | Wallet, Statement | No | `you/your-wallet.md` | Written | `web:pages/Wallet#StatementCard` `phone:chat/you_wallet#YouWalletPage` |
| Money came into your wallet (can be turned off: Money coming in) | Message | Notification | Notification | No | `you/your-wallet.md` | Written | `push:you` `api/you_money_push.go` |
| Your wallet is on hold, or closed | Message | Wallet | Wallet | Taskiem's answer to money words on You | `you/your-wallet.md` | Written | `route:/you/wallet` `phone:chat/you_wallet#YouWalletPage` `api/you_chat.go` |
| Search your wallet's transactions, or show only some of them by day, in or out, and status | Action | Wallet, See all | Wallet, See all, the search box and Filter | No | `you/your-wallet.md` | Written | `route:/you/wallet/transactions` `phone:chat/transactions_page#MoneyTransactionsPage` |
| "Taskiem wallets are not available here yet": before wallets are on | Message | Wallet | Wallet | No | `you/your-wallet.md` | Written | `web:pages/Wallet#OpenWallet` `phone:chat/you_wallet#YouWalletPage` `route:/you/wallet` |
| Payments out are paused, for everyone or for your wallet | Message | Wallet | Wallet | No | `you/your-wallet.md` | Written | `route:/you/wallet` `phone:chat/you_wallet#YouWalletPage` `route:/you/wallet` |

## Withdraw to your bank

Taking money from your wallet to your own bank account.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Withdraw to your bank | Action | Wallet, Withdraw | Wallet, Withdraw | No | `you/withdraw.md` | Written | `route:/you/wallet/withdraw` `web:pages/Wallet#YouWithdrawPage` `phone:chat/you_wallet#YouWalletPage` `api:POST /v1/me/wallet/withdraw` |
| Check a withdrawal before you confirm: the bank, the amount, the bank's fee on top | Screen | Withdraw | Withdraw, Confirm | No | `you/withdraw.md` | Written | `web:pages/Wallet#YouWithdrawPage` `phone:chat/you_wallet#YouWithdrawConfirmPage` |
| Confirm a withdrawal with your PIN or a passkey | Action | The box that opens | Confirm, then the PIN sheet, or "Use passkey" | No | `you/withdraw.md` | Written | `web:pages/Wallet#ProofModal` `phone:chat/you_wallet#_YouWithdrawConfirmPage` `api:POST /v1/me/wallet/step-up/options` `api:POST /v1/me/wallet/withdraw` |
| Confirm a withdrawal with your fingerprint or face | Action | No | Withdraw, Confirm | No | `you/withdraw.md` | Written | `phone:chat/you_wallet#_YouWithdrawConfirmPage` `api:POST /v1/me/wallet/withdraw/fingerprint` |
| Follow a withdrawal: on its way, sent, not sent, being checked with the bank, or not known yet | Screen | Withdraw, after you confirm | Withdraw, after you confirm | No | `you/withdraw.md` | Written | `web:pages/Wallet#YouWithdrawPage` `phone:chat/you_wallet#YouWithdrawConfirmPage` |
| Try a withdrawal again safely when the answer did not come: it is made once | Action | Withdraw, Look at your wallet; or Try again on the same page | Confirm, Ask again; or Try again | No | `you/withdraw.md` | Written | `web:pages/Wallet#YouWithdrawPage` `phone:chat/you_wallet#_YouWithdrawConfirmPage` `api:POST /v1/me/wallet/withdraw` |
| Withdrawals go only to your own bank account, in your own name, named by the bank | Limit | Withdraw | Withdraw | No | `you/withdraw.md` | Written | `web:pages/Wallet#YouWithdrawPage` `phone:chat/you_wallet#YouWalletPage` `api:POST /v1/me/wallet/withdraw` `api/people_cards.go` |
| No withdrawal for 24 hours after you change your bank account | Limit | Withdraw | Withdraw | No | `you/withdraw.md` | Written | `web:pages/Wallet#YouWithdrawPage` `phone:chat/you_wallet#YouWalletPage` `api/you_wallet.go` |
| A withdrawal is at least ₦1 | Limit | Withdraw | Withdraw | No | `you/withdraw.md` | Written | `api:POST /v1/me/wallet/withdraw` `api/you_wallet.go` |
| How your withdrawal ended: sent, not sent and why, sent back, or still being checked (cannot be turned off) | Message | Notification | Notification | No | `you/withdraw.md` | Written | `push:you` `api/you_money_push.go` |
| Withdraw all of it, less room for the bank's fee | Action | No | Withdraw, All of it | No | `you/withdraw.md` | Written | `phone:chat/withdraw#WithdrawPage` `phone:chat/you_wallet#YouWalletPage` |

## Your bank account

The one bank account your withdrawals go to and friends pay you back to.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Your bank account: Bank and Account number, checked with the bank | Setting | Settings, Your bank account | Settings, Your bank account; or Wallet, Your bank account | No | `you/your-bank-account.md` | Written | `route:/you/settings/payout` `web:pages/People#PayoutPage` `phone:chat/people_cards#PayoutAccountPage` `api:PUT /v1/me/payout-account` |
| Type the name on the account yourself, where the bank cannot be asked | Action | Your bank account, Account name | Your bank account, Name on the account | No | `you/your-bank-account.md` | Written | `web:pages/People#PayoutPage` `phone:chat/people_cards#PayoutAccountPage` `api:PUT /v1/me/payout-account` |
| Fill it from a bank account you saved (the number needs a passkey) | Action | Your bank account, Saved | No (only where the bank cannot be asked: the saved button by Bank) | No | `you/your-bank-account.md` | Written | `web:pages/People#PayoutPage` `phone:chat/people_cards#PayoutAccountPage` |
| Remove your bank account | Action | Your bank account, Remove | Your bank account, Remove it (no question first) | No | `you/your-bank-account.md` | Written | `web:pages/People#PayoutPage` `phone:chat/people_cards#PayoutAccountPage` `api:DELETE /v1/me/payout-account` |
| Prove it is you to change or remove a checked account: your PIN or a passkey | Action | The box that opens | The sheet that opens | No | `you/your-bank-account.md` | Written | `web:pages/Wallet#ProofModal` `phone:chat/people_cards#PayoutAccountPage` `api:PUT /v1/me/payout-account` `api:POST /v1/me/wallet/step-up/options` |
| At most 30 accounts checked with the bank a day | Limit | Your bank account | Your bank account | No | `you/your-bank-account.md` | Written | `api:PUT /v1/me/payout-account` `api/people_cards.go` |
| Your bank account was changed or removed (cannot be turned off) | Message | Notification | Notification | No | `you/your-bank-account.md` | Written | `push:you` `api/people_cards.go` |
| Your bank account must be in your own name once you have a wallet | Limit | Your bank account | Your bank account | No | `you/your-bank-account.md` | Written | `api:PUT /v1/me/payout-account` `api/people_cards.go` |

## Your daily limit

A limit you set yourself on what may leave your wallet in a day.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Daily limit: the most that may leave your wallet in a day | Setting | Settings, Daily limit | Settings, Daily limit; or Wallet, Daily limit | No | `you/daily-limit.md` | Written | `route:/you/settings/limit` `web:pages/Wallet#YouPayLimitPage` `phone:chat/you_wallet#YouPayLimitPage` `phone:chat/you_wallet#_YouPayLimitPageOpen` `api:PUT /v1/me/pay-limit` |
| Take the limit away | Action | Daily limit, Take the limit away | Daily limit, Take the limit away | No | `you/daily-limit.md` | Written | `web:pages/Wallet#YouPayLimitPage` `phone:chat/you_wallet#_YouPayLimitPageOpen` `api:PUT /v1/me/pay-limit` |
| Raise or remove the limit with your PIN or a passkey (lowering it asks for nothing) | Action | Daily limit | Daily limit | No | `you/daily-limit.md` | Written | `web:pages/Wallet#ProofModal` `phone:chat/you_wallet#_YouPayLimitPageOpen` `api:PUT /v1/me/pay-limit` `api:POST /v1/me/wallet/step-up/options` |
| A daily limit is at least ₦1 | Limit | Daily limit | Daily limit | No | `you/daily-limit.md` | Written | `api:PUT /v1/me/pay-limit` `api/you_wallet.go` |

## Send money from your wallet

Paying a person, a bank account or a bill from your own wallet.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Send money to a saved person or an account number | Action | Wallet, Send | Wallet, Send | Type "send 5k to @tolu" or "transfer 5k to 0123456789 gtbank" in your Taskiem chat on You, then Check and pay | `you/send-money.md` | Written | `route:/you/pay` `phone:chat/you_wallet#YouWalletPage` `phone:chat/wallet_page#openWalletSend` `api:POST /v1/me/payments` |
| Check whose account it is before you pay | Action | Send | Send | The card that answers you | `you/send-money.md` | Written | `api:POST /v1/me/payments/name-check` `route:/you/pay` `phone:chat/pay_sheet#PaySheet` |
| Fill the payment from a photo, or from account details pasted in chat | Action | Send, From a photo | Send, Fill from a photo | Paste the account details in your Taskiem chat on You | `you/send-money.md` | Written | `api:POST /v1/me/payments/read` `route:/you/pay` `phone:chat/pay_sheet#PaySheet` |
| Buy airtime, data, light or TV from your wallet, with the customer's name checked | Action | Wallet, Airtime and bills | Wallet, Bills | Type "recharge 500 MTN airtime to @mum" in your Taskiem chat on You | `you/send-money.md` | Written | `route:/you/wallet` `phone:chat/you_wallet#YouWalletPage` `api:POST /v1/me/bills/validate` |
| Confirm a payment from your wallet with your PIN or a passkey | Action | Check and pay | Confirm | The card, Check and pay | `you/send-money.md` | Written | `web:pages/PaySheet#usePayConfirm` `phone:chat/pay_confirm#PayConfirm` `api:POST /v1/me/payments/{id}/confirm` `api:POST /v1/me/wallet/step-up/options` |
| Confirm a payment from your wallet with your fingerprint or face | Action | No | Confirm | No | `you/send-money.md` | Written | `phone:chat/pay_confirm#PayConfirm` `api:POST /v1/me/payments/{id}/fingerprint` `api:POST /v1/me/payments/{id}/fingerprint/confirm` |
| Pay a different account of the same person before you confirm | Action | Check and pay, Change (back to the form), then choose again | Confirm, Change | Type the account's own name, such as "@bola-access" | `you/send-money.md` | Written | `route:/you/pay` `phone:chat/pay_sheet#PaymentSheet` `api:POST /v1/me/payments/{id}/change` |
| Cancel a payment you have not confirmed | Action | The payment, Cancel; or close Check and pay | The payment, Cancel; or go back from Confirm | No | `you/send-money.md` | Written | `route:/you/payments/:id` `phone:chat/pay_sheet#PaymentSheet` `api:POST /v1/me/payments/{id}/cancel` |
| One payment from your wallet, and how it went | Screen | Wallet, Send, the payment | Its line in your Taskiem chat on You (there is no list) | The link on its card | `you/send-money.md` | Written | `route:/you/payments/:id` `phone:chat/pay_sheet#PaymentSheet` |
| Prepare a payment again when it failed or ran out of time | Action | The payment, "Try again" or "Prepare it again" | The payment, Try again | Try again on the payment's line | `you/send-money.md` | Written | `route:/you/payments/:id` `phone:chat/pay_sheet#PaymentSheet` `api:POST /v1/me/payments/{id}/again` |
| Get the receipt of a payment, and send it | Action | The payment, its receipt | The payment, its receipt | No | `you/send-money.md` | Written | `route:/you/payments/:id` `phone:chat/pay_sheet#PaymentSheet` `api:POST /v1/me/payments/{id}/share` |
| Keep the account you just paid with a person you saved | Action | The payment, "Add to" | The payment, "Add to" | Add it, on the payment's line | `you/send-money.md` | Written | `route:/you/payments/:id` `phone:chat/pay_sheet#PaymentSheet` `api:POST /v1/me/payments/{id}/add-to-saved` |
| How a payment or a purchase from your wallet ended | Message | Notification, and in your Taskiem chat on You | Notification, and in your Taskiem chat on You | Said in your Taskiem chat on You | `you/send-money.md` | Written | `push:you` `api/you_money_push.go` |
| The payments you made from your wallet: All, To confirm, Paid, Not paid | Screen | Wallet, Send | No | No | `you/send-money.md` | Written | `route:/you/pay` |
| Ask up to three banks whose account a number is | Action | Send, Pay an account number, Check the likely banks for me | Send, Bank account, Choose the bank | No | `you/send-money.md` | Written | `api:POST /v1/me/payments/name-check` `phone:chat/pay_sheet#PaySheet` |
| Save the account you are paying as a beneficiary | Action | Check and pay, Save as a beneficiary | Confirm, Save as a beneficiary | No | `you/send-money.md` | Written | `route:/you/pay` `phone:chat/pay_sheet#PaymentSheet` |

## Pay an order, an invoice or a share from your wallet

The "Pay from my wallet" button on what you owe.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Pay an order from your wallet | Action | Orders, or the order's card, "Pay from my wallet" | Orders, or the order's card, "Pay from my wallet" | Type "pay order 1234" in your Taskiem chat on You | `you/pay-from-my-wallet.md` | Written | `web:pages/WalletPay#WalletPayFlow` `phone:chat/pay_from_wallet#WalletPayPage` `api:POST /v1/me/payments` `api:POST /v1/me/payments/{id}/confirm` |
| Pay an invoice from your wallet | Action | The invoice's card in the chat | The invoice's card in the chat | No | `you/pay-from-my-wallet.md` | Written | `web:pages/WalletPay#WalletPayFlow` `phone:chat/pay_from_wallet#WalletPayPage` `api:POST /v1/me/payments` |
| Pay your share to a friend from your wallet | Action | The "Your share" card | The "Your share" card | Type "pay my share" or "pay my share to @tolu" in your Taskiem chat on You | `you/pay-from-my-wallet.md` | Written | `web:pages/WalletPay#WalletPayFlow` `phone:chat/pay_from_wallet#WalletPayPage` `api:POST /v1/me/payments` |
| The amount changed, or it was paid already: nothing is sent until you look again | Message | Pay from my wallet, "Look again" | Pay from my wallet, "Pay" the new amount or Back | Taskiem's answer | `you/pay-from-my-wallet.md` | Written | `web:pages/WalletPay#WalletPayFlow` `phone:chat/pay_from_wallet#WalletPayPage` `api/you_pays.go` |
| What a payment says: To confirm, Sending, Sent waiting for the bank, Paid, Not paid, Came back, and where the money is each time | Message | The payment's page | The payment's page | The card in your Taskiem chat on You | `you/pay-from-my-wallet.md` | Written | `web/src/pages/PaySheet.tsx` `phone:chat/pay_sheet#PaymentSheet` `web/src/lib/payments.ts` |
| Try again after a payment of an order, invoice or share failed | Action | The payment's page, Try again | The payment, Try again | No | `you/pay-from-my-wallet.md` | Written | `web/src/pages/PaySheet.tsx` `phone:chat/pay_sheet#PaymentSheet` `api/you_pays.go` |
| An order still asks for money after the wallet paid it | Message | Orders, To pay | Orders | No | `you/pay-from-my-wallet.md` | Written | `api/you_pays.go` |
| An order where each pays their share, and an order that was invoiced, are not paid with this button | Limit | Orders | Orders | Taskiem's answer | `you/pay-from-my-wallet.md` | Written | `api/you_pays.go` |

## Your orders

Every order and booking you made with any business, in one list.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Orders on You: your orders and bookings with every business | Screen | You, Orders | You, Orders, under Now and Before | No ("where is my order" is answered with where to look) | `you/your-orders.md` | Written | `route:/you/orders` `phone:chat/your_orders#YourOrdersTab` |
| One order: how far it has got, what you ordered, how you get it and what is still to pay | Screen | Orders, See the order | Orders, tap an order | No | `you/your-orders.md` | Written | `route:/you/orders/:business/:reference` `phone:chat/your_orders#YourOrderPage` `phone:chat/your_orders#_YourOrderPageOpen` |
| Claim orders made with your number before you had an account: "These are mine" | Action | Orders, on top | Orders, on top ("It's mine" for one) | No | `you/your-orders.md` | Written | `route:/you/orders` `phone:chat/your_orders#YourOrdersTab` `api:POST /v1/me/storefront-orders/confirm` |
| An order made before the number was yours: only its state and total show | Screen | Orders | Orders | No | `you/your-orders.md` | Written | `route:/you/orders` `phone:chat/your_orders#_YourOrderPageOpen` |
| Pay for an order on its pay page | Action | Orders, Pay, Open the pay page | The order, Pay | No | `you/your-orders.md` | Written | `route:/you/orders` `route:/you/orders/:business/:reference` `phone:chat/your_orders#YourOrderPage` |
| Chat about this: ask the business about the order | Action | Orders, Chat about this | The order, Chat about this | No | `you/your-orders.md` | Written | `route:/you/orders` `phone:chat/your_orders#YourOrderPage` `api:POST /v1/me/chats` |
| Follow a delivery: rider coming, picked up, at your door, delivered | Screen | The order, Delivery | The order | No | `you/your-orders.md` | Written | `route:/you/orders/:business/:reference` `phone:chat/your_orders#YourOrderPage` |
| Share an order, or its delivery, with someone | Action | The order, Share with someone | The order, "Share with someone" or "Share the delivery" | No | `you/your-orders.md` | Written | `route:/you/orders/:business/:reference` `phone:chat/your_orders#YourOrderPage` `web:pages/People#ShareToPerson` |
| Open the invoice an order became | Action | Orders, "Invoiced as" its number | Orders, "Invoiced as" its number | No | `you/your-orders.md` | Written | `route:/you/orders` `phone:chat/your_orders#YourOrdersTab` |
| Show older orders | Action | Orders, Show older orders | Orders, Show older orders | No | `you/your-orders.md` | Written | `route:/you/orders` `phone:chat/your_orders#YourOrdersTab` |
| Orders shows 30 at a time | Limit | Orders | Orders | No | `you/your-orders.md` | Written | `route:/you/orders` `phone:chat/your_orders#YourOrdersTab` |

## Your saved addresses

Addresses kept so that you do not type them for each order.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Your addresses (Saved addresses on the phone) | Screen | Settings, Your addresses | Settings, Ordering, Saved addresses | No | `you/saved-addresses.md` | Written | `route:/you/settings` `phone:chat/addresses#SavedAddressesPage` |
| Add an address | Action | Your addresses, Add an address | Saved addresses, Add an address | No | `you/saved-addresses.md` | Written | `web:pages/YouOrders#AddressSheet` `phone:chat/addresses#AddressSheet` `api:POST /v1/me/addresses` |
| Change an address: its name, street and number, area, landmark, and phone for the rider | Action | Your addresses, Change | Saved addresses, tap one | No | `you/saved-addresses.md` | Written | `web:pages/YouOrders#AddressSheet` `phone:chat/addresses#AddressSheet` `api:PUT /v1/me/addresses/{id}` |
| Make this my default address ("Make this my default" on the phone) | Setting | Your addresses, in the form, or Make default on its row | Saved addresses, in the form | No | `you/saved-addresses.md` | Written | `web:pages/YouOrders#AddressSheet` `phone:chat/addresses#AddressSheet` `api:PUT /v1/me/addresses/{id}` |
| Delete an address | Action | Your addresses, Delete | Saved addresses, tap one, Delete | No | `you/saved-addresses.md` | Written | `route:/you/settings` `phone:chat/addresses#AddressSheet` `api:DELETE /v1/me/addresses/{id}` |
| At most 20 saved addresses | Limit | Your addresses | Saved addresses | No | `you/saved-addresses.md` | Written | `api:POST /v1/me/addresses` `phone:chat/addresses#SavedAddressesPage` `api/person_addresses.go` |
| Choose a saved address when you order | Action | Their shop, Check out | Their shop, check out | No | `you/saved-addresses.md` | Written | `web:pages/PersonTools#ShopSheet` `mobile/lib/chat/my_chat_tools.dart` |

## Chat with a business

Starting a chat with a business, what you can send, and how to quiet or stop it.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Start a chat with a business from its chat link or QR code | Action | The link, Chat here in your browser | The link, Chat with | No | `you/chat-with-a-business.md` | Written | `route:/m/:code` `phone:screens/chat_link#ChatLinkScreen` `api:POST /v1/me/chats` |
| Start a chat with a business you found | Action | Discover, Chat beside the business or on its page | Discover, Chat beside the business or on its page | No | `you/chat-with-a-business.md` | Written | `route:/you/chats/new` `route:/you/discover/:business` `phone:chat/discover#DiscoverProfileScreen` `api:POST /v1/me/chats` |
| Your chat with a business | Screen | You, Chats, the business | Chats, the business | No | `you/chat-with-a-business.md` | Written | `route:/you/chats/:id` `phone:chat/my_chat#MyChatScreen` `api:POST /v1/me/chats/{id}/messages` `api:POST /v1/me/chats/{id}/read` `api:POST /v1/me/chats/{id}/typing` `api:POST /v1/me/presence` |
| Send a photo, a file or a voice note | Action | The chat's box: Attach, Take a photo, Record a voice note | The chat's box: the paper clip, the camera, the microphone | No | `you/chat-with-a-business.md` | Written | `route:/you/chats/:id` `phone:chat/my_chat#MyChatScreen` `api:POST /v1/me/chats/{id}/files` |
| Edit a message you sent | Action | The message's arrow, Edit | Hold the message, Edit | No | `you/chat-with-a-business.md` | Written | `route:/you/chats/:id` `phone:chat/my_chat#MyChatScreen` `api:PATCH /v1/me/chats/{id}/messages/{message}` |
| A message can be edited for 30 minutes after it is sent | Limit | The message | The message | No | `you/chat-with-a-business.md` | Written | `api:PATCH /v1/me/chats/{id}/messages/{message}` `engine/links/edits.go` |
| Delete the recording of a voice note you sent: the words stay | Action | The message's arrow, Delete the recording | Hold the message, Delete the recording | No | `you/chat-with-a-business.md` | Written | `route:/you/chats/:id` `phone:chat/my_chat#MyChatScreen` `api:DELETE /v1/me/chats/{id}/messages/{message}/voice` |
| Save a phone, an account or other details from a message | Action | The message's arrow, Save as… | Hold the message, Save as… | No | `you/chat-with-a-business.md` | Written | `route:/you/chats/:id` `phone:chat/my_chat#MyChatScreen` |
| Mute or unmute notifications from a business | Action | The chat's menu | The chat's menu | No | `you/chat-with-a-business.md` | Written | `route:/you/chats/:id` `phone:chat/my_chat#MyChatScreen` `api:PUT /v1/me/chats/{id}` |
| Archive or bring back a chat with a business | Action | The chat's menu | The chat's menu | No | `you/chat-with-a-business.md` | Written | `route:/you/chats/:id` `phone:chat/my_chat#MyChatScreen` `api:PUT /v1/me/chats/{id}` |
| Get offers from a business, or stop them | Setting | The question in the chat, or its menu | The question in the chat, or its menu | No | `you/chat-with-a-business.md` | Written | `route:/you/chats/:id` `phone:chat/my_chat#MyChatScreen` `api:PUT /v1/me/chats/{id}` |
| At most 2 offers a week from one business | Limit | The question in the chat | The question in the chat | No | `you/chat-with-a-business.md` | Written | `api:PUT /v1/me/chats/{id}` `api/customer_app.go` |
| Share a business with someone | Action | The chat's menu | The chat's menu | No | `you/chat-with-a-business.md` | Written | `route:/you/chats/:id` `phone:chat/my_chat#MyChatScreen` `web:pages/People#ShareToPerson` |
| Block or unblock a business | Action | The chat's menu | The chat's menu | No | `you/chat-with-a-business.md` | Written | `route:/you/chats/:id` `phone:chat/my_chat#MyChatScreen` `api:POST /v1/me/chats/{id}/block` `phone:chat/my_chat_their_tools#unblockFirst` `api:DELETE /v1/me/chats/{id}/block` |
| Report a business to Taskiem's moderators, with the last 20 messages | Action | The chat's menu, Report | The chat's menu, Report | No | `you/chat-with-a-business.md` | Written | `web:pages/ReportSheet#ReportSheet` `phone:chat/my_chat#_ReportSheet` `api:POST /v1/me/chats/{id}/report` |
| Sales with a business: your orders, invoices, receipts and credit notes in one place | Screen | No (tools, Your orders) | The chat's menu, Sales | No | `you/chat-with-a-business.md` | Written | `phone:chat/my_chat#MyChatScreen` |
| A warning about paying by transfer to an account sent in a chat | Message | In the chat | In the chat | No | `you/chat-with-a-business.md` | Written | `route:/you/chats/:id` `phone:chat/my_chat#MyChatScreen` |
| Tell me when they answer | Setting | The chat, on top of the box | No (the phone asks on Chats) | No | `you/chat-with-a-business.md` | Written | `route:/you/chats/:id` |
| Stop offers from a business, under an offer it sent | Action | The offer, Stop offers from | The offer, Stop offers from | No | `you/chat-with-a-business.md` | Written | `route:/you/chats/:id` `phone:chat/my_chat#MyChatScreen` `api:PUT /v1/me/chats/{id}` |
| Sign out from the chat's own menu, on a phone or computer that is not yours | Action | The chat's menu, Sign out | No | No | `you/chat-with-a-business.md` | Written | `route:/you/chats/:id` |
| 10 new chats with businesses in an hour and 30 in a day, fewer in the account's first week | Limit | Starting a chat | Starting a chat | No | `you/chat-with-a-business.md` | Written | `api:POST /v1/me/chats` `api/customer_door.go` |
| 20 messages a minute in one chat with a business, and 4,000 characters in one message | Limit | The chat | The chat | No | `you/chat-with-a-business.md` | Written | `api:POST /v1/me/chats/{id}/messages` `api/customer_door.go` |
| A photo up to 10 MB, a document up to 25 MB and a voice note up to 5 minutes, to a business | Limit | The chat's box | The chat's box | No | `you/chat-with-a-business.md` | Written | `api:POST /v1/me/chats/{id}/files` |
| The line that says the business is closed and when it opens, once a day | Message | In the chat | In the chat | No | `you/chat-with-a-business.md` | Written | `route:/you/chats/:id` `phone:chat/my_chat#MyChatScreen` |
| Sent to the business: they answer this one themselves, under a voice note | Message | In the chat | In the chat | No | `you/chat-with-a-business.md` | Written | `route:/you/chats/:id` `phone:chat/my_chat#MyChatScreen` `web/src/lib/customervoice.ts` |

## Order, pay and get receipts in a chat

Buying from a business's shop inside your chat with it, and paying for it.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| The button by the box: Their shop, Book, Your orders, Pay and Their tools | Screen | The chat, the four squares by the box | The chat, the four squares by the box | No | `you/order-in-a-chat.md` | Written | `web:pages/PersonTools#ToolsMenu` `phone:chat/my_chat_tools#_ToolsSheet` |
| Their shop, in the chat | Screen | The chat, Their shop | The chat, Their shop | No | `you/order-in-a-chat.md` | Written | `web/src/pages/Shop.tsx` `phone:chat/shop#ShopScreen` |
| Search the shop, or show one kind of item | Action | Their shop, the search box and the chips | Their shop, "Search their shop" and the chips | No | `you/order-in-a-chat.md` | Written | `web/src/pages/Shop.tsx` `phone:chat/shop#ShopScreen` |
| Save what you like with the heart, and see only what you saved | Action | Their shop, the heart; the chip Saved | Their shop, the heart; the chip Saved | No | `you/order-in-a-chat.md` | Written | `web/src/pages/Shop.tsx` `phone:chat/shop#ShopScreen` `phone:chat/shop#ShopItemScreen` |
| One item: its photos, sizes, choices and price | Screen | Their shop, press the item | Their shop, tap the item | No | `you/order-in-a-chat.md` | Written | `web/src/pages/Shop.tsx` `phone:chat/shop#ShopItemScreen` |
| Ask about an item in the chat | Action | The item, Ask about this | The item, Ask about this | No | `you/order-in-a-chat.md` | Written | `web/src/pages/Shop.tsx` `phone:chat/shop#ShopItemScreen` |
| Share an item with a friend | Action | The item, Share with a friend | The item, Share with a friend | No | `you/order-in-a-chat.md` | Written | `web/src/pages/Shop.tsx` `phone:chat/shop#ShopItemScreen` `web:pages/People#ShareToPerson` |
| Put items in your bag and change how many | Action | Their shop, then Your bag | Their shop, then Your bag | No | `you/order-in-a-chat.md` | Written | `web/src/pages/Shop.tsx` `web:pages/PersonTools#ShopRow` `phone:chat/shop#ShopBagScreen` |
| Check your order and place it | Action | Your bag, Check out, then Check your order, Place order | Your bag, Check out, then "Check your order" | No | `you/order-in-a-chat.md` | Written | `web:pages/PersonTools#ShopSheet` `phone:chat/my_chat_tools#ShopSheet` `api:POST /v1/me/chats/{id}/orders` |
| Choose pickup or delivery, and where to pick up from | Action | Check your order | Check your order | No | `you/order-in-a-chat.md` | Written | `web:pages/PersonTools#ShopSheet` `phone:chat/my_chat_tools#ShopSheet` |
| Choose the delivery area, whose fee is added | Action | Check your order, Delivery area | Check your order | No | `you/order-in-a-chat.md` | Written | `web:pages/PersonTools#ShopSheet` `phone:chat/my_chat_tools#ShopSheet` |
| Deliver to a saved address, or another one | Action | Check your order, Deliver to | Check your order, Deliver to | No | `you/order-in-a-chat.md` | Written | `web:pages/PersonTools#ShopSheet` `phone:chat/my_chat_tools#ShopSheet` |
| Save this address, with a name, as you order | Setting | Check your order | Check your order | No | `you/order-in-a-chat.md` | Written | `web:pages/PersonTools#ShopSheet` `phone:chat/my_chat_tools#ShopSheet` `api:POST /v1/me/addresses` |
| A note for the business with your order is at most 500 letters | Limit | Check your order, A note for them | Check your order, Note for them | No | `you/order-in-a-chat.md` | Written | `web:pages/PersonTools#ShopSheet` `phone:chat/my_chat_tools#ShopSheet` |
| Say yes to an order the business wrote for you: Confirm, or Confirm and pay, or choose where you pick up | Action | The order's card | The order's card | No | `you/order-in-a-chat.md` | Written | `route:/you/chats/:id` `phone:chat/my_chat#MyChatScreen` `api:POST /v1/me/chats/{id}/orders/confirm` |
| Your orders with one business | Screen | The chat, Your orders | The chat, Your orders with them | No | `you/order-in-a-chat.md` | Written | `web:pages/PersonTools#OrdersSheet` `phone:chat/my_chat_tools#MyOrdersSheet` |
| Pay what is due on an order | Action | The order's card, Pay, then Open the pay page; or the tools, Pay | The order's card, Pay by transfer; or the tools, Pay | No | `you/order-in-a-chat.md` | Written | `web:pages/PersonTools#OrdersSheet` `phone:chat/my_chat_tools#MyOrdersSheet` |
| Pay an order by bank transfer to an account number made for it | Action | No (its pay page gives one) | The order, pay by transfer | No | `you/order-in-a-chat.md` | Written | `phone:chat/pay_transfer#TransferCard` `api:POST /v1/me/chats/{id}/orders/{ref}/transfer` |
| Pay an invoice by bank transfer to an account number made for it | Action | The invoice's card, Pay by transfer | The invoice's card, pay by transfer | No | `you/order-in-a-chat.md` | Written | `route:/you/chats/:id` `phone:chat/pay_transfer#TransferCard` `api:POST /v1/me/chats/{id}/invoices/{invoice}/transfer` |
| I paid another way: tell the business you paid an invoice, how much and how | Action | The invoice's card, I paid another way | The invoice's card, I paid another way | No | `you/order-in-a-chat.md` | Written | `web:pages/ConfirmClaim#PaidAnotherWaySheet` `mobile/lib/chat/claims.dart` `phone:chat/my_chat#MyChatScreen` `api:POST /v1/me/chats/{id}/invoices/{invoice}/declare` |
| View a receipt or a credit note, and download its PDF | Action | Its card in the chat | Its card in the chat | No | `you/order-in-a-chat.md` | Written | `route:/you/chats/:id` `phone:chat/my_chat#MyChatScreen` |
| Rate an order or a booking with stars, and up to 500 letters | Action | The order's card, Rate your order (orders only) | The order's card, Rate your order; or the stars on the card How was your order? | No | `you/order-in-a-chat.md` | Written | `web:pages/OrderCard#RateSheet` `phone:chat/my_chat#MyChatScreen` `api:POST /v1/me/chats/{id}/ratings/{reference}` |
| You can rate an order for 30 days after it arrives, and change the rating for 30 days | Limit | The rating card | The rating card | No | `you/order-in-a-chat.md` | Written | `api:POST /v1/me/chats/{id}/ratings/{reference}` `api/ratings.go` |
| The order's card in the chat: how far it has got, where to pick it up, the rider and their number | Screen | The chat, the order's card | The chat, the order's card | No | `you/order-in-a-chat.md` | Written | `web/src/pages/OrderCard.tsx` `phone:chat/my_chat#MyChatScreen` |
| Directions to the place you pick up from | Action | The order's card, Directions | No | No | `you/order-in-a-chat.md` | Written | `web/src/pages/OrderCard.tsx` |
| From 1 to 99 of an item, and at most 50 different items in an order | Limit | Check your order | Check your order | No | `you/order-in-a-chat.md` | Written | `api:POST /v1/me/chats/{id}/orders` `api/customer_door_tools.go` |
| A price that changed since you opened the shop is said before and after you order | Message | Check your order; Order sent | Your bag; the words after Place order | No | `you/order-in-a-chat.md` | Written | `web:pages/PersonTools#ShopSheet` `phone:chat/shop#ShopBagScreen` `api:POST /v1/me/chats/{id}/orders` |
| Pay an invoice into the business's own bank account | Action | The invoice's card, Pay by transfer | The invoice's card, Pay by transfer | No | `you/order-in-a-chat.md` | Written | `web:pages/PayByTransfer#CustomerInvoiceCard` `phone:chat/my_chat#MyChatScreen` |
| Get a new number, Pay the rest or I need longer, on an account number | Action | The number's card | The number's card | No | `you/order-in-a-chat.md` | Written | `web:pages/PayByTransfer#CustomerInvoiceCard` `phone:chat/pay_transfer#TransferCard` |

## Book with a business

Choosing a service and a free time in a chat with a business.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Book a service: the service, the day and the time | Action | The chat, Book | The chat, Book | No | `you/book-with-a-business.md` | Written | `web:pages/PersonTools#BookSheet` `phone:chat/book_sheet#BookSheet` `api:POST /v1/me/chats/{id}/bookings` |
| Book again from the card of a past booking | Action | No | The booking's card, Book again | No | `you/book-with-a-business.md` | Written | `phone:chat/my_chat#MyChatScreen` `api:POST /v1/me/chats/{id}/bookings` |
| A note with a booking is at most 500 letters | Limit | Book | Book | No | `you/book-with-a-business.md` | Written | `web:pages/PersonTools#BookSheet` `phone:chat/book_sheet#BookSheet` |
| Book from the card of a service the business sent | Action | The card, Book | The card, Book | No | `you/book-with-a-business.md` | Written | `route:/you/chats/:id` `phone:chat/my_chat#MyChatScreen` |
| Their free days and times, in Lagos time | Screen | Book, the service | Book, the service | No | `you/book-with-a-business.md` | Written | `web:pages/PersonTools#BookSheet` `phone:chat/book_sheet#BookSheet` |
| That time was just taken: choose another | Message | Book | Book | No | `you/book-with-a-business.md` | Written | `web:pages/PersonTools#BookSheet` `phone:chat/book_sheet#BookSheet` |
| Move or cancel your booking, from the link in the message "Booked:" | Action | The link in the chat | The link in the chat | No | `you/book-with-a-business.md` | Written | `engine/publicweb/changes.go` |

## Use a business's own tools

The extra things a business lets you ask for in its chat.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Their tools: what this business lets you ask for | Screen | The chat, Open tools, Their tools | The chat, the four squares, Their tools | No | `you/their-tools.md` | Written | `web:pages/PersonTools#ToolsMenu` `phone:chat/my_chat_tools#_ToolsSheet` |
| Fill in a tool, check what will happen, and say yes | Action | Their tools, Next, "Yes, go ahead" | Their tools, Next, "Yes, ask them" | No | `you/their-tools.md` | Written | `web:pages/PersonTools#TheirToolSheet` `phone:chat/my_chat_their_tools#TheirToolSheet` `api:POST /v1/me/chats/{id}/tools/{command}/start` `api:POST /v1/me/chats/{id}/tools/{command}/confirm` |
| Press a button on a tool's answer: it opens another tool, filled in | Action | The answer in the chat | The answer in the chat | No | `you/their-tools.md` | Written | `route:/you/chats/:id` `phone:chat/my_chat#MyChatScreen` `api:POST /v1/me/chats/{id}/tools/buttons/{token}` |
| The answer, with your reference: working on it, done, or it did not go through | Message | In the chat | In the chat | No | `you/their-tools.md` | Written | `web:pages/PersonTools#TheirToolSheet` `phone:chat/my_chat_their_tools#TheirToolSheet` |
| A business's tools can be used 3 times one after another, then one more every 20 minutes | Limit | Their tools | Their tools | No | `you/their-tools.md` | Written | `api:POST /v1/me/chats/{id}/tools/{command}/confirm` |
| Answers from their tools are kept only on the browser or phone where you asked | Limit | In the chat | In the chat | No | `you/their-tools.md` | Written | `web/src/lib/theirRuns.ts` `mobile/lib/chat/my_chat_their_tools.dart` |
| Sign with your finger when a business you work in asks for a signature in a form or a tool | Action | The form or tool, draw the signature | The form or tool, "Use this signature" | No | `chat/your-own-tools.md` | Written | `phone:chat/signature_pad#SignatureScreen` `web/src/pages/MadeToolSheet.tsx` |

## Order together

One basket from one business that friends fill together, and how each pays.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Start a basket in a chat with a person or in a group | Action | The chat's share menu, Order together | The chat's share menu, Together, Order together | No | `you/order-together.md` | Written | `route:/you/people/*` `web:pages/PeopleChat#ShareSheet` `phone:chat/basket#BasketScreen` `api:POST /v1/me/baskets` |
| The basket: who wants what, and what it comes to | Screen | The card, Open basket | The card, Open basket | No | `you/order-together.md` | Written | `web:pages/Basket#BasketSheet` `web:pages/Basket#BasketView` `phone:chat/basket#BasketScreen` |
| Add, change or take out your items | Action | Add my items, or Change my items | Add my items, or Change my items | No | `you/order-together.md` | Written | `web:pages/Basket#BasketView` `phone:chat/basket#_MinePage` `phone:chat/basket#_TwoActs` `api:PUT /v1/me/baskets/{id}/mine` |
| Take someone's item out (only who holds the basket) | Action | The basket, by the item | No | No | `you/order-together.md` | Written | `web:pages/Basket#BasketView` `api:DELETE /v1/me/baskets/{id}/lines/{line}` |
| Close the basket so that no one changes it, or reopen it | Action | The basket | The basket | No | `you/order-together.md` | Written | `web:pages/Basket#BasketView` `phone:chat/basket#_TwoActs` `api:POST /v1/me/baskets/{id}/close` `api:POST /v1/me/baskets/{id}/reopen` |
| Choose pickup or delivery, the shop to pick up from, and the delivery area | Action | The basket | The basket, "Pick-up or delivery" | No | `you/order-together.md` | Written | `web:pages/Basket#BasketView` `phone:chat/basket#_HolderControls` `api:PUT /v1/me/baskets/{id}` |
| Hand the basket to someone else, or take it over when its holder is gone | Action | The basket, Hand on, or Take it over | The basket, "Hand the basket to", or Take it over | No | `you/order-together.md` | Written | `web:pages/Basket#BasketView` `phone:chat/basket#_HolderControls` `api:PUT /v1/me/baskets/{id}/holder` |
| Cancel the basket | Action | The basket, Cancel the basket | The basket, Cancel the basket | No | `you/order-together.md` | Written | `web:pages/Basket#BasketView` `phone:chat/basket#_HolderControls` `api:POST /v1/me/baskets/{id}/cancel` |
| Place the order, with the address and a note for the business | Action | Place the order | Place the order | No | `you/order-together.md` | Written | `web:pages/Basket#PlaceStep` `phone:chat/basket#_PlacePage` `api:POST /v1/me/baskets/{id}/place` |
| Choose who pays: "I'll pay all", or "Each pays their share" | Action | Place the order, Who pays | Place the order, Who pays | No | `you/order-together.md` | Written | `web:pages/Basket#PlaceStep` `phone:chat/basket#_PlacePage` `api:POST /v1/me/baskets/{id}/place` |
| Pay my share, pay for the order, or pay someone else's share | Action | The basket | The basket | No | `you/order-together.md` | Written | `web:pages/Basket#BasketView` `phone:chat/basket#_TwoActs` `phone:chat/basket#BasketScreen` |
| Send each their share, after you paid for all, and say where they pay you back | Action | The basket, Send each their share | The basket, Send each their share | No | `you/order-together.md` | Written | `web:pages/Basket#AccountStep` `phone:chat/basket#_PayBackSheet` `api:POST /v1/me/baskets/{id}/share-cards` |
| At most 20 different items a person, and 50 in one basket | Limit | The basket | The basket | No | `you/order-together.md` | Written | `api:PUT /v1/me/baskets/{id}/mine` `api/people_baskets.go` |
| You can order together only once you are chatting, not while a message request waits | Limit | The chat | The chat | No | `you/order-together.md` | Written | `api:POST /v1/me/baskets` `api/people_baskets.go` |
| A share paid after the order closed: the business sends it back | Message | The basket | The basket | No | `you/order-together.md` | Written | `web:pages/Basket#BasketView` `phone:chat/basket#BasketScreen` |
| Each pays: the shares must be paid within 24 hours after you can pay, or the order lapses | Limit | Place the order, and the basket | Place the order, and the basket | No | `you/order-together.md` | Written | `engine/storefront/orders.go` `api:POST /v1/me/baskets/{id}/place` |
| The delivery fee is shared equally between those with items; the last kobo is the placer's | Limit | The basket | The basket | No | `you/order-together.md` | Written | `api/people_baskets_place.go` |
| What the business sees: one order in the placer's name, with each person's name and items | Message | The basket, at the foot; the business's order | The basket, at the foot | No | `you/order-together.md` | Written | `api/people_baskets_place.go` `web:pages/Basket#BasketView` |
| The basket's card in the chat, and how it follows the order | Screen | The chat, the card | The chat, the card | No | `you/order-together.md` | Written | `web:pages/Basket#BasketSheet` `phone:chat/basket#BasketScreen` |
| Items with choices cannot go in a basket | Limit | No | Add my items, "Choices: in their shop" | No | `you/order-together.md` | Written | `phone:chat/basket#_MinePage` |

## Discover

Finding businesses, products and services near you.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Discover | Screen | You, Discover | You, Discover | No | `you/discover.md` | Written | `route:/you/discover` `web:pages/Discover#Discover` `phone:chat/discover#DiscoverTab` `phone:chat/discover#_DiscoverTabOpen` `phone:chat/find_look#FindPage` `api:POST /v1/discover/search` |
| Before a first chat from Discover: "Start the chat" or "Not now" | Message | Discover, Chat, Their shop or Book | Discover, a business, Chat or Book | No | `you/discover.md` | Written | `route:/you/discover/:business` `phone:chat/my_chat#askFirstChat` |
| Search for a business by its name or what it sells | Action | Discover, the search box | Discover, "Search food, clothes, phones" | No | `you/discover.md` | Written | `web:pages/Discover#Discover` `phone:chat/discover#_DiscoverTabOpen` `api:POST /v1/discover/search` |
| Look in one area | Action | Discover, Area | Discover, the area in the search box | No | `you/discover.md` | Written | `web:pages/Discover#Discover` `phone:chat/discover#_DiscoverTabOpen` `phone:chat/discover#discoverAreaPicker` `api:POST /v1/discover/search` |
| Show only some kinds of business, or clear the filters | Action | Discover, the filters | Discover, the kinds and Filters | No | `you/discover.md` | Written | `web:pages/Discover#Discover` `phone:chat/discover#_DiscoverTabOpen` |
| Discover's front: tiles of kinds, products, services to book, and businesses open near you | Screen | No | Discover | No | `you/discover.md` | Written | `phone:chat/discover#_DiscoverTabOpen` `phone:chat/market#marketTiles` `api:POST /v1/discover/home` |
| Products, services and businesses of one kind, or of a search | Screen | No | Discover, a tile or See all; tabs Products, Services, Businesses | No | `you/discover.md` | Written | `phone:chat/market#MarketCategoryScreen` `phone:chat/market#_MarketCategoryScreenOpen` `api:POST /v1/discover/items` |
| Sort products: Nearest (Best matches when no distance is known), Price low to high, Price high to low | Action | No | Discover, a list, the sort words | No | `you/discover.md` | Written | `phone:chat/market#_MarketCategoryScreenOpen` `api:POST /v1/discover/items` |
| Open now: only businesses open now | Action | No | Discover, a list, Open now | No | `you/discover.md` | Written | `phone:chat/market#_MarketCategoryScreenOpen` `phone:chat/market#MarketFiltersSheet` |
| Filter by what delivers to your area, and by lowest and highest price | Action | No | Discover, a list, Filters | No | `you/discover.md` | Written | `phone:chat/market#MarketFiltersSheet` |
| One product or service: photos, price, sizes, ratings, delivery and who sells it | Screen | No | Discover, tap an item | No | `you/discover.md` | Written | `phone:chat/market#MarketItemScreen` `phone:chat/market#_MarketItemScreenOpen` |
| Order a product, or book a service's free time, straight from its page | Action | No | The item, "Order from" the business, or Pick a time | No | `you/discover.md` | Written | `phone:chat/market#_MarketItemScreenOpen` `phone:chat/my_chat_tools#ShopSheet` `api:POST /v1/me/chats` `api:POST /v1/me/chats/{id}/bookings` |
| Share a product with someone | Action | No | The item, the share button | No | `you/discover.md` | Written | `phone:chat/market#_MarketItemScreenOpen` |
| A business's page: photos, hours, where it is, and whether it is checked | Screen | Discover, See more | Discover, tap the business | No | `you/discover.md` | Written | `route:/you/discover/:business` `phone:chat/discover#DiscoverProfileScreen` `phone:chat/discover#_DiscoverProfileScreenOpen` |
| Open their shop, or book, from their page | Action | The business, Their shop or Book | The business, Their shop or Book | No | `you/discover.md` | Written | `route:/you/discover/:business` `phone:chat/discover#_DiscoverProfileScreenOpen` `api:POST /v1/me/chats` |
| See where they are on a map, or visit their page | Action | The business, Where they are, Open in your map or Visit their page | The business, Where they are, Open in your map or Visit their page | No | `you/discover.md` | Written | `route:/you/discover/:business` `phone:chat/discover#_DiscoverProfileScreenOpen` |
| Share a business with someone | Action | The business, Share | The business, Share | No | `you/discover.md` | Written | `route:/you/discover/:business` `phone:chat/discover#_DiscoverProfileScreenOpen` `web:pages/People#ShareToPerson` |
| Report a business you found | Action | The business, Report | The business, Report | No | `you/discover.md` | Written | `web:pages/Discover#ReportListing` `phone:chat/discover#DiscoverReportSheet` `api:POST /v1/discover/{business}/report` |
| A search is at most 100 letters, and an area 80 | Limit | Discover | Discover | No | `you/discover.md` | Written | `api:POST /v1/discover/search` `api/discover.go` |
| A note with a report is at most 500 letters, and one business can be reported three times a day | Limit | The report | The report | No | `you/discover.md` | Written | `api:POST /v1/discover/{business}/report` `web:pages/Discover#ReportListing` |
| See the nearest first: the web uses the place for one search; the phone remembers it until the app is closed | Action | Discover, Near me | Discover with no area chosen, or a list's Nearest: the phone asks where you are | No | `you/discover.md` | Written | `web:pages/Discover#Discover` `phone:chat/discover#_DiscoverTabOpen` |
| The first Chat, Their shop, Book or Order from asks before it starts a chat: the business then sees your name and phone number | Message | Discover, Chat | Discover, Chat or Order from | No | `you/discover.md` | Written | `api:POST /v1/me/chats` `api/customer_door.go` |
| Chat with a business from Discover | Action | Discover, Chat | Discover, Chat; a product, Chat | No | `you/discover.md` | Written | `web:pages/Discover#Discover` `phone:chat/discover#_DiscoverProfileScreenOpen` `phone:chat/market#_MarketItemScreenOpen` `api:POST /v1/me/chats` |
| Discover shows 20 at a time, and a search ends after about 200 | Limit | Discover, Show more businesses | Discover, Show more | No | `you/discover.md` | Written | `api:POST /v1/discover/search` `api:POST /v1/discover/items` |
| To chat, order or book from Discover, the account needs a phone number | Limit | Discover, Chat | Discover, Chat | No | `you/discover.md` | Written | `api:POST /v1/me/chats` |
| After you report a business, its products and services no longer show to you | Message | No | Discover | No | `you/discover.md` | Written | `api:POST /v1/discover/items` `api:POST /v1/discover/{business}/report` |

## Your privacy with businesses

What a business sees of you, which businesses have your number, and asking them to erase it.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Privacy: what a business sees of you | Screen | Settings, Privacy, See privacy | Settings, Privacy | No | `you/privacy.md` | Written | `route:/you/settings/privacy` `phone:screens/you_account#YouPrivacyPage` |
| Businesses that have your number | Screen | Privacy | Privacy | No | `you/privacy.md` | Written | `route:/you/settings/privacy` `phone:screens/you_account#YouPrivacyPage` |
| Ask a business to erase your details | Action | Privacy, Ask in the chat, or Start a chat | Privacy, Ask to erase (it writes the message for you) | No | `you/privacy.md` | Written | `route:/you/settings/privacy` `phone:screens/you_account#YouPrivacyPage` `api:POST /v1/me/chats` |
| After a business erases your details: its chat is closed for you, its orders leave Orders, and nobody tells you | Message | The chat, when you open it | The chat, when you open it | No | `you/privacy.md` | Written | `api/customer_app.go` `route:/you/chats/:id` `phone:chat/my_chat#MyChatScreen` |
| Privacy says how Taskiem keeps your chats with people, and who may read them | Message | Privacy, Chats with people | Privacy with people | No | `you/privacy.md` | Written | `web/src/lib/people.ts` `route:/you/settings/privacy` |
| How many requests from the authorities Taskiem received | Action | Your standing, requests from the authorities | Your standing, How many Taskiem received | No | `people/your-standing.md` | Written | `web/src/pages/YouStanding.tsx` `phone:chat/people_standing#YourStandingScreen` |

## Delete your account

Closing your own Taskiem account for good, and what must be done first.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Delete account: what goes and what businesses keep | Screen | Settings, Privacy and your account, Delete account | Settings, Delete your account | No | `you/delete-your-account.md` | Written | `route:/you/settings/delete` `web:pages/YouAccount#DeleteAccountPage` `phone:screens/you_account#DeleteAccountScreen` |
| Prove it is you with a code to your phone | Action | Delete account | Delete your account, "Send a code to" your number | No | `you/delete-your-account.md` | Written | `web:pages/YouAccount#DeleteAccountPage` `phone:screens/you_account#DeleteAccountScreen` `api:POST /v1/me/delete/start` |
| Prove it is you with a passkey or your password | Action | Delete account, "Your passkey" or "Your password" | Delete your account, "Use my passkey" or "Use my password" | No | `you/delete-your-account.md` | Written | `web:pages/YouAccount#DeleteAccountPage` `phone:screens/you_account#DeleteAccountScreen` `api:POST /v1/me/delete/passkey/options` |
| Delete the account for good | Action | Delete account, after the tick | Delete your account, after two confirmations | No | `you/delete-your-account.md` | Written | `web:pages/YouAccount#DeleteAccountPage` `phone:screens/you_account#DeleteAccountScreen` `api:POST /v1/me/delete` |
| You cannot delete your account while you own or work in a business | Limit | Delete account, after you ask for a code | Delete your account | No | `you/delete-your-account.md` | Written | `api:POST /v1/me/delete` `web:pages/YouAccount#DeleteAccountPage` `phone:screens/you_account#DeleteAccountScreen` |
| You cannot delete your account while your wallet holds money, or a withdrawal has not ended | Limit | Delete account | Delete your account | No | `you/delete-your-account.md` | Written | `api:POST /v1/me/delete` `api/person_account.go` |
| "This customer left Taskiem": all a business is told | Message | The business's chat with you | The business's chat with you | No | `you/delete-your-account.md` | Written | `api:POST /v1/me/delete` `api/person_account.go` |
| Have your account deleted when you cannot sign in, by writing to Taskiem | Action | The page "Delete your Taskiem account" | No (the same page in the browser) | No | `you/delete-your-account.md` | Written | `web/src/pages/Legal.tsx` `api/data_requests.go` |
| Your account will be deleted, for a request made in writing | Message | No | No | SMS and email, three days before | `you/delete-your-account.md` | Written | `api/data_requests.go` |

## Your standing

What Taskiem's moderators decided about your account, and how to appeal.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Your standing: good, a warning, limited, suspended or closing | Screen | Settings, Your standing | Settings, Your standing | No | `people/your-standing.md` | Written | `route:/you/settings/standing` `phone:chat/people_standing#YourStandingScreen` `api:POST /v1/me/standing/seen` |
| "Read what Taskiem's moderators decided" | Message | You, Chats | You, Chats; and a notification | No | `people/your-standing.md` | Written | `route:/you` `phone:screens/you#YouHome` `push:you` |
| A decision, its reason, and whether it is in force | Screen | Your standing, Decisions | Your standing, Decisions | No | `people/your-standing.md` | Written | `web:pages/YouStanding#StandingCard` `phone:chat/people_standing#YourStandingScreen` |
| Appeal a decision, once | Action | Your standing, Appeal | Your standing, Appeal | No | `people/your-standing.md` | Written | `web:pages/YouStanding#StandingCard` `phone:chat/people_standing#_AppealSheet` `api:POST /v1/me/standing/appeals` |
| An appeal is at most 2,000 letters | Limit | Appeal | Appeal | No | `people/your-standing.md` | Written | `web:pages/YouStanding#StandingCard` `phone:chat/people_standing#_AppealSheet` `api:POST /v1/me/standing/appeals` |
| Told when the moderators decide, lift a decision or answer an appeal | Message | A notification, and the notice on You | A notification, and the notice on You | No | `people/your-standing.md` | Written | `api/people_safety.go` `api/ops_people.go` `push:you` |
| The answer to an appeal: kept or lifted, with what they said | Message | Your standing, Decisions | Your standing, Decisions | No | `people/your-standing.md` | Written | `web:pages/YouStanding#StandingCard` `phone:chat/people_standing#YourStandingScreen` |
| "This account can't get messages right now." | Message | A chat with somebody who is suspended | A chat with somebody who is suspended | No | `people/your-standing.md` | Written | `route:/you/people/:id` `phone:chat/people_chat#PeopleChatScreen` |

## Find a business for your own business

The business side of finding: suppliers, traders and riders to link with.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Find a business: near you, featured, trusted, popular, delivery and new | Screen | A business's Chats, Find a business | A business's Chats, Find a business | No | `linked/finding-businesses.md` | Written | `phone:chat/explore#ExploreScreen` `phone:chat/explore#_Explore` `web/src/pages/Explore.tsx` `api:POST /v1/explore/home` |
| Choose where to look: near my business, an area, or anywhere in Nigeria | Action | No (near you comes by itself) | Find a business, the area in the search box | No | `linked/finding-businesses.md` | Written | `phone:chat/find_look#FindAreaSheet` `phone:chat/explore#_Explore` |
| Products and services other businesses sell | Screen | No | Find a business, a tile or See all | No | `linked/finding-businesses.md` | Written | `phone:chat/explore#_Explore` `phone:chat/market#MarketCategoryScreen` `api:POST /v1/explore/items` |
| A business's page seen by another business, with Connect, Message or Accept | Screen | Find a business, the card (there is no separate page) | Find a business, the business | No | `linked/finding-businesses.md` | Written | `phone:chat/explore#ExploreBizScreen` |
| What you sell: one or two kinds other businesses find you by | Setting | Your business in Explore | Your business in Explore, What you sell; or the question "What do you sell?" | No | `linked/finding-businesses.md` | Written | `phone:chat/explore#CategoryPicker` `phone:chat/explore#_AskCategories` |
| Let other businesses find me | Setting | Find a business, Let other businesses find me | Find a business, Let other businesses find me | No | `linked/finding-businesses.md` | Written | `phone:chat/explore#_Explore` `web/src/pages/Explore.tsx` |
| Filters: see only businesses of the kinds you choose | Action | Find a business, "Filters", "Show businesses" | Find a business, the kinds under the search box, or "Filters" | No | `linked/finding-businesses.md` | Written | `web/src/pages/Explore.tsx` `phone:chat/explore#_Explore` |
| Recently viewed businesses, kept on this phone or browser only | Screen | Find a business, "Recently viewed" | Find a business, "Recently viewed" | No | `linked/finding-businesses.md` | Written | `web/src/pages/Explore.tsx` `phone:chat/explore#ExploreScreen` |

## Your saved things on You

Grouping your own saved accounts, phones and people under one name, on You.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Group things you saved into one Smarto, on You | Action | Settings, Your saved things, Save something, A Smarto | No form for things saved already; "Group under" the name when saving | Type "group @adeyemi-gtb and @adeyemi-mtn as @adeyemi" in your Taskiem chat on You | `paying/smartos.md` | Written | `web:pages/Saved#SavedCard` `phone:chat/saved_smart#GroupOfferSheet` `api:POST /v1/saved/group` `api:POST /v1/me/saved/group` |
| Take up a grouping Taskiem suggests on You, or say Not now | Action | Settings, Saved things, Group or Not now | Settings, Saved things, Group or Not now | No | `paying/smartos.md` | Written | `web/src/pages/SavedSuggest.tsx` `mobile/lib/chat/saved_suggest.dart` `api:POST /v1/saved/suggestions/group` `api:POST /v1/me/saved/suggestions/group` |

## People you message

A business's link that lets people outside Taskiem take its updates on WhatsApp or Telegram.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| People you message: the people outside your business who take its updates on WhatsApp or Telegram | Screen | Settings, Secrets & settings, People you message | No | No | `chat/people-you-message.md` | Written | `web/src/pages/PeopleYouMessage.tsx` |
| Copy your link, or share it on WhatsApp | Action | Settings, Secrets & settings, People you message, Your link | Riders, "The link for riders" (the same link) | No | `chat/people-you-message.md` | Written | `web/src/pages/PeopleYouMessage.tsx` |
| Make a new link: the old one stops working | Action | Settings, Secrets & settings, People you message, New link (owner or admin) | No | No | `chat/people-you-message.md` | Written | `api:POST /v1/reach/page` `web/src/pages/PeopleYouMessage.tsx` |
| Remove someone who takes your updates | Action | Settings, Secrets & settings, People you message, Remove (owner or admin) | No | No | `chat/people-you-message.md` | Written | `api:DELETE /v1/reach/contacts/{id}` `web/src/pages/PeopleYouMessage.tsx` |
| "Get updates from" a business: the page its link opens, to pick WhatsApp or Telegram | Screen | The link | The link, in the browser | Send the message it fills in, or press Start | `chat/people-you-message.md` | Written | `public:reach` |
| Stop a business's updates, or start them again | Action | No | No | Send "STOP" or "START" on WhatsApp or Telegram | `chat/people-you-message.md` | Written | `api/reach.go` |
| A message from the "Get updates" page works once, and for 7 days | Limit | No | No | WhatsApp or Telegram | `chat/people-you-message.md` | Written | `api/reach.go` `engine/reach/reach.go` |
| "my orders" from someone who takes updates: a link to their orders with each business | Action | No | No | Send "my orders" on WhatsApp or Telegram | `chat/people-you-message.md` | Written | `api/orders_link.go` |

## Help from a person at Taskiem

Writing to Taskiem's own staff, and what they ask of a person or a business.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Ask a person at Taskiem for help | Action | You, Settings, Help, Get help; or Help in the menu of a business | Settings, Help, Ask a person | Type "talk to a person" | `you/talk-to-a-person.md` | Written | `route:/you/help` `web:pages/Help#HelpPage` `phone:chat/help#HelpScreen` `phone:chat/help#_AskSheet` `api:POST /v1/me/support` `chat:account.person` |
| Read the answer, and write again on the same question | Action | Help, the question | Help, the question | Type "talk to a person", Add to it | `you/talk-to-a-person.md` | Written | `route:/you/help/:id` `web:pages/Help#OneHelp` `phone:chat/help#HelpCaseScreen` `api:POST /v1/me/support/{id}` |
| When Taskiem answers: Monday to Saturday, 8am to 6pm; at most 5 questions waiting for an answer | Limit | Help | Help | The answer after sending | `you/talk-to-a-person.md` | Written | `route:/you/help` `phone:chat/help#HelpScreen` |
| Taskiem's staff ask to look at one part of a business, for 24 hours | Message | The business's Settings, Taskiem support; and the bell | The business's Settings, Taskiem support; and the bell | A message with Allow for 24 hours and No, to owners | `you/support-access.md` | Written | `route:/support-access` `phone:chat/support_access#SupportAccessScreen` `phone:chat/support_access#_RequestScreen` `bell:api/ops_inside#askOwners` |
| Let Taskiem's staff look, refuse, or stop it | Action | Settings, Taskiem support (owners only) | Settings, Taskiem support (owners only) | Press Allow for 24 hours or No; stopping it is not in chat | `you/support-access.md` | Written | `route:/support-access` `phone:chat/support_access#_RequestScreen` `api:POST /v1/support-access/{id}/allow` `api:POST /v1/support-access/{id}/refuse` `api:POST /v1/support-access/{id}/end` |
| See what Taskiem's staff opened, and older requests | Screen | Settings, Taskiem support | Settings, Taskiem support, the request | No | `you/support-access.md` | Written | `route:/support-access` `phone:chat/support_access#_RequestScreen` |
| A request waits three days, and a yes lasts 24 hours | Limit | Settings, Taskiem support | Settings, Taskiem support | The message | `you/support-access.md` | Written | `api/support_access.go` `api/ops_inside.go` |
| News from Taskiem over the page, closed for good | Message | The line on top | The line over the bottom bar | No | `you/your-side.md` | Written | `phone:screens/announcement#AnnouncementLine` `api:POST /v1/me/announcement/{id}` |
| Read and agree to Taskiem's new terms | Action | The line on top | The line over the bottom bar | No | `you/your-side.md` | Written | `phone:screens/terms#TermsSheet` |
| "Update Taskiem": the app is too old to work | Message | No | The whole screen | No | `you/your-side.md` | Written | `phone:screens/outdated#OutdatedScreen` |
| "That link is for a business. Switch to yours, then open it again." | Message | No | You, when a business's link is opened | No | `you/your-side.md` | Written | `phone:screens/you#YouHome` |
| Get a copy of everything Taskiem holds about you | Action | You, Settings, A copy of your data | You, Settings, A copy of your data | No | `you/copy-of-your-data.md` | Written | `route:/you/settings/copy` `web:pages/YouAccount#useProof` `phone:screens/data_copy#DataCopyScreen` `api:POST /v1/me/data-copy/start` `api:POST /v1/me/data-copy/passkey/options` `api:POST /v1/me/data-copy` |
| What is in the copy of your data, and what is not | Screen | The file, index.html | The file, index.html | No | `you/copy-of-your-data.md` | Written | `api/data_copy.go` |
| "A copy of your Taskiem data was asked for" | Message | Notification and email | Notification and email | No | `you/copy-of-your-data.md` | Written | `api/data_copy.go` |
| At most 3 copies in 24 hours; each can be downloaded for 30 minutes | Limit | A copy of your data | A copy of your data | No | `you/copy-of-your-data.md` | Written | `api/data_copy.go` |
| Say a phone number you have not used for long is still yours, or is new to you | Action | Sign in, after the code | Sign in, after the code | No | `settings/signing-in.md` | Written | `api:POST /v1/auth/phone/mine` `web/src/pages/Reissued.tsx` |
| Take back an account whose number went to someone else, by the link in the email | Action | The link in the email | The link, in the phone's browser | No | `settings/signing-in.md` | Written | `api:POST /v1/auth/set-aside/claim` |
| Agree to, or stop, getting an account back through Taskiem's staff | Action | The link sent | The link, in the phone's browser | The link comes in a linked chat | `settings/signing-in.md` | Written | `api:POST /v1/auth/recovery/look` `api:POST /v1/auth/recovery/confirm` `api:POST /v1/auth/recovery/stop` |
| A test notification from Taskiem's staff | Message | The browser's notifications | The phone's notifications | No | `you/talk-to-a-person.md` | Written | `push:test` |
| An electricity token Taskiem's staff sent again | Message | The bell | The bell | A message | `you/talk-to-a-person.md` | Written | `bell:api/ops_bills#tokenAgainTx` |
| "Taskiem support answered you" | Message | Notification, and Help | Notification, and Help | WhatsApp or Telegram, with Answer; also email | `you/talk-to-a-person.md` | Written | `api/ops_cases.go` |
| A message to Taskiem is words only, at most 3,000 letters, and 20 an hour on one question | Limit | Help | Help | "talk to a person" | `you/talk-to-a-person.md` | Written | `api/support.go` `engine/db/migrations/02030_support_cases.sql` |
| Taskiem tells owners and admins what changed on their business (stopped, checked, back) | Message | The bell | The bell | A message on linked WhatsApp or Telegram | `shop/checks-by-taskiem.md` | Written | `bell:api/trust#tellOwnersLevel` |
