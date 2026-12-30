# Paying: everything in it

Sending money out: to one person, to several at once, for airtime and power, and for suppliers' bills. Also the saved things and Smartos that remember who you pay.

## Pay someone

How to send money to one person or account, confirm it, and see what became of it.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Pay people: every payment sent, newest first | Screen | Money, Pay people | Payments, opened from the chat's Pay choices | Choose Pay, then "Your payments" | `paying/pay-someone.md` | To do | `route:/payments` `web:pages/Payments#PaymentsPage` `phone:chat/payments_page#SentPaymentsPage` `chat:pay.list` |
| Show only payments with one status (not sent yet, waiting for an OK, paid, not paid) | Action | Pay people, Filter payments | Payments, the chips on top | No | `paying/pay-someone.md` | To do | `route:/payments` `phone:chat/payments_page#SentPaymentsPage` |
| One payment's page: who, how much, the fee and how it went | Screen | Pay people, tap a payment | Payments, tap a payment | The link in Taskiem's answer | `paying/pay-someone.md` | To do | `route:/payments/:id` `phone:chat/pay_sheet#PaymentSheet` `phone:chat/pay_sheet#_PaymentSheet` |
| Pay someone you saved | Action | Pay people, Pay someone | Money, Wallet, Send, Saved person; or Attach, Send money in the Taskiem chat | Type "send 45k to @chidi for a delivery" or "pay @chidi 45k" | `paying/pay-someone.md` | To do | `web:pages/PaySheet#PaySheet` `web:pages/PaySheet#PayFieldInput` `phone:chat/pay_sheet#PaySheet` `phone:chat/pay_sheet#_PaySheet` `api:POST /v1/payments` `chat:pay.person` |
| Pay an account number (owners only) | Action | Pay people, Pay an account number | Wallet, Send, Bank account | Type "send 45k to 0123456789 gtbank for stock bought" | `paying/pay-someone.md` | To do | `web:pages/PaySheet#PaySheet` `phone:chat/pay_sheet#PaySheet` `api:POST /v1/payments` `chat:pay.account` |
| Pay a name you have not saved: Taskiem asks who they are | Action | No | No | Type "pay Tunde 5k", then pick the person or send their account number and bank | `paying/pay-someone.md` | To do | `api/payments_who.go` |
| Choose the bank, with the banks the number could belong to first | Action | Pay an account number, Bank | Bank account, Choose a bank, with Search banks | Named in the message, or picked when asked | `paying/pay-someone.md` | To do | `web:pages/PaySheet#BankPicker` `phone:chat/pay_sheet#PayBankPage` `phone:chat/pay_sheet#_PayBankPage` |
| Check the likely banks for me: ask the banks whose account it is before paying (owners only) | Action | Bank, "Check the likely banks for me" | Choose a bank checks the names as it opens | No | `paying/pay-someone.md` | To do | `web:pages/PaySheet#BankPicker` `phone:chat/pay_sheet#PayBankPage` `api:POST /v1/payments/name-check` |
| Say what the payment is for (a bill, wages, a delivery, a refund, stock bought, other) | Action | Pay someone, What for | Pay sheet, Label (optional) | Add "for a delivery" to the message | `paying/pay-someone.md` | To do | `web:pages/PaySheet#PayFieldInput` `phone:chat/pay_sheet#PaySheet` `api:POST /v1/payments` |
| Write a note for their bank statement | Action | Pay someone, the note | Pay sheet, Narration (optional) | Asked after What for | `paying/pay-someone.md` | To do | `web:pages/PaySheet#PayFieldInput` `phone:chat/pay_sheet#PaySheet` |
| Fill the form from a photo of the account details | Action | Pay an account number, From a photo | Bank account, Fill from a photo (Take a photo, or Choose from your photos) | No | `paying/pay-someone.md` | To do | `web:pages/PhotoRead#PhotoReadButton` `phone:chat/photo_text#readPhotoFromPhone` `api:POST /v1/payments/read` `api:POST /v1/photo-text` |
| See your balance on the pay form | Action | Pay someone, "Paid from" | Pay sheet, Balance | No | `paying/pay-someone.md` | To do | `web:pages/PaySheet#PaySheet` `phone:chat/pay_sheet#PaySheet` |
| Add money: see your wallet's account number to top it up | Action | Pay someone, Add money | Wallet, Add money | No | `paying/pay-someone.md` | To do | `web:pages/PaySheet#PaySheet` `phone:chat/pay_sheet#PaySheet` |
| Check before you pay: the bank's name for the account, the fee, the balance after, and warnings (account changed, first payment, paid already today, name differs) | Screen | Check and pay | Confirm | The card, or Taskiem's answer with a link | `paying/pay-someone.md` | To do | `web:pages/PaySheet#PaySheet` `phone:chat/pay_sheet#PaymentSheet` |
| Confirm a payment with a passkey | Action | Check and pay, Pay | Confirm, Pay; or "Use passkey instead" | Open the link in Taskiem's answer | `paying/pay-someone.md` | To do | `web:pages/PaySheet#usePayConfirm` `phone:chat/pay_confirm#PayConfirm` `api:POST /v1/payments/{id}/confirm` |
| Confirm a payment with your PIN | Action | Your PIN, "Pay with my PIN" | Enter your PIN; or "Use PIN instead" | WhatsApp, in the secure form it opens, never in a message | `paying/pay-someone.md` | To do | `web:pages/PaySheet#usePayConfirm` `phone:chat/pay_confirm#PayConfirm` `phone:chat/pin_pad#PinPadSheet` `api:POST /v1/payments/{id}/confirm` |
| Confirm a payment with your fingerprint or face | Action | No | Confirm, Pay with fingerprint; or "Use fingerprint instead" | No | `paying/pay-someone.md` | To do | `phone:chat/pay_confirm#PayConfirm` `api:POST /v1/payments/{id}/fingerprint` `api:POST /v1/payments/{id}/fingerprint/confirm` |
| Pay by fingerprint from now on | Setting | No | Confirm, under the ways to pay | No | `paying/pay-someone.md` | To do | `phone:chat/pay_confirm#PayConfirm` |
| Confirm a payment with a code from your authenticator app | Action | Check and pay, "Confirm with the code" | Confirm, "A code from your authenticator app" | No | `paying/pay-someone.md` | To do | `web:pages/PaySheet#usePayConfirm` `phone:chat/pay_confirm#PayConfirm` |
| Forgot PIN? on the PIN pad | Action | No | Enter your PIN, Forgot PIN? | No | `paying/pay-someone.md` | To do | `phone:chat/pin_pad#PinPadSheet` |
| Say yes to paying the same person the same amount again | Action | Check and pay, Pay again | Confirm, Pay again | No | `paying/pay-someone.md` | To do | `web:pages/PaySheet#usePayConfirm` `phone:chat/pay_confirm#PayConfirm` |
| Confirm again when your OK did not reach the payment | Action | The payment's page, "Confirm again with your passkey" | The payment, "Confirm it again" | No | `paying/pay-someone.md` | To do | `route:/payments/:id` `phone:chat/pay_confirm#ConfirmPaymentSheet` |
| Confirm it is you: asked before a sensitive change | Screen | "Confirm:" with a passkey or an authenticator code | Confirm it is you, with a passkey or a code | No | `paying/pay-someone.md` | To do | `web:stepup#Confirm` `phone:chat/step_up#_StepUp` |
| Tell them in the chat | Setting | Check and pay, After paying | Confirm, After paying | No | `paying/pay-someone.md` | To do | `web:pages/PaySheet#PaySheet` `phone:chat/pay_sheet#PaymentSheet` |
| Send them a receipt | Setting | Check and pay, After paying | Confirm, After paying | No | `paying/pay-someone.md` | To do | `web:pages/PaySheet#PaySheet` `phone:chat/pay_sheet#PaymentSheet` |
| Save as a beneficiary, and the name to call them | Setting | Check and pay, Save as a beneficiary, Call them | Confirm, Save as a beneficiary, Call them | No | `paying/pay-someone.md` | To do | `web:pages/PaySheet#PaySheet` `phone:chat/pay_sheet#PaymentSheet` `api:POST /v1/saved` |
| Cancel a payment not sent yet | Action | The payment's page, Cancel the payment | The payment, Cancel this payment | No | `paying/pay-someone.md` | To do | `route:/payments/:id` `phone:chat/pay_sheet#PaymentSheet` `api:POST /v1/payments/{id}/cancel` |
| Try again when a payment failed or came back | Action | The payment's page, Try again | The payment, Try again | No | `paying/pay-someone.md` | To do | `route:/payments/:id` `phone:chat/pay_sheet#PaymentSheet` `api:POST /v1/payments/{id}/again` |
| Prepare again a payment said by voice that ran out | Action | The payment's page, Prepare it again | The payment, Prepare it again | No | `paying/pay-someone.md` | To do | `route:/payments/:id` `phone:chat/pay_sheet#PaymentSheet` `api:POST /v1/payments/{id}/again` |
| Get the receipt of a payment and send it to the person paid | Action | The payment's page, the receipt PDF or Send them the receipt | The payment, Share receipt | No | `paying/pay-someone.md` | To do | `web:pages/PaySheet#PaySheet` `phone:chat/pay_sheet#PaymentSheet` |
| Put the receipt in the chat | Action | The payment's page, Put it in the chat | The payment, Put it in the chat | No | `paying/pay-someone.md` | To do | `web:pages/PaySheet#PaySheet` `phone:chat/pay_sheet#PaymentSheet` `api:POST /v1/payments/{id}/share` |
| Add the account you just paid to a saved person ("Add this account to @adeyemi?") | Action | The payment, Add it or No | The payment, Add it or No | No | `paying/pay-someone.md` | To do | `route:/payments/:id` `phone:chat/pay_sheet#PaymentSheet` `api:POST /v1/payments/{id}/add-to-saved` |
| Choose which of a person's accounts to pay, or change it before sending | Action | "Which account for @name?", or Change on Check and pay | "Which account for @name?", or Change on Confirm | Name the account, like "@ade gtb" | `paying/pay-someone.md` | To do | `web:pages/SmartPay#WhichAccountSheet` `phone:chat/saved_smart#pickSmartAccount` `api:POST /v1/payments/{id}/change` |
| Your payees: the accounts you pay, by name | Screen | Settings, Saved | Settings, Saved things | Choose Pay, then "Your payees" | `paying/pay-someone.md` | To do | `route:/settings/saved` `phone:chat/saved_accounts#SavedAccountsPage` `chat:pay.payees` |
| Pay from my wallet: a person pays an order, an invoice or a share of a cost | Action | You: beside Pay on an order, invoice or share | You: "Pay from my wallet" | No | `you/pay-from-my-wallet.md` | To do | `phone:chat/pay_from_wallet#WalletPayPage` `web:pages/PaySheet#usePayConfirm` |
| Most a PIN can pay: ₦100,000 a payment and ₦200,000 a day | Limit | Check and pay | Confirm | WhatsApp's PIN form | `paying/pay-someone.md` | To do | `api:POST /v1/payments/{id}/confirm` `api/payments_pin.go` |
| Most a fingerprint can pay: ₦500,000 a payment and ₦1,000,000 a day | Limit | No | Confirm | No | `paying/pay-someone.md` | To do | `api:POST /v1/payments/{id}/fingerprint` `api/payments_fingerprint.go` |
| A PIN or fingerprint cannot pay an account that changed since it was last paid: it needs a passkey | Limit | Check and pay | Confirm | WhatsApp gives the link instead | `paying/pay-someone.md` | To do | `api/payments_pin.go` `api/payments_fingerprint.go` |
| Five wrong PINs in 15 minutes lock the PIN for 15 minutes | Limit | Your PIN | Enter your PIN | WhatsApp's PIN form | `paying/pay-someone.md` | To do | `phone:chat/pin_pad#PinPadSheet` `api/payments_pin.go` |
| A payment said by voice waits 1 hour to be confirmed | Limit | The payment's page | The payment | No | `paying/pay-someone.md` | To do | `route:/payments/:id` `api/voice_pay.go` |
| A note for their statement is at most 100 letters | Limit | Pay someone | Pay sheet, Narration (optional) | Asked again | `paying/pay-someone.md` | To do | `web:pages/PaySheet#PayFieldInput` `phone:chat/pay_sheet#PaySheet` |
| The result of a payment started from a chat, told to who started it on WhatsApp, Telegram or Slack | Message | No | No | The chat app they linked first | `paying/pay-someone.md` | To do | `api/payments_chat_result.go` |
| The person paid is told when it reaches them, and if it comes back (a rider or a staff member) | Message | In a staff member's Taskiem chat | In a staff member's Taskiem chat | On their chat app | `paying/pay-someone.md` | To do | `api/payments_after.go` |

## Pay from a message

Paying an account number somebody sent you in a chat, without typing it again.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Pay the account in a message | Action | Under the message, Pay this account | Under the message, "Pay …" on the slip | Forward it to Taskiem, or reply "pay" to it | `paying/pay-from-messages.md` | To do | `web:pages/PaySheet#PaySheet` `phone:chat/pay_sheet#PaySheet` `api:POST /v1/payments/read` `api/payments_forward.go` |
| Pay the account on a photo in a chat | Action | The photo's menu, Pay this account | The photo's menu, Pay this account | No | `paying/pay-from-messages.md` | To do | `web:pages/PhotoRead#PhotoReadButton` `phone:chat/photo_text#readPhotoFromPhone` `api:POST /v1/photo-text` |
| Send only account details to Taskiem and get a card to pay or save them | Action | Taskiem chat, the account card | Taskiem chat, the account card | Send the number and bank alone, then say how much and what for | `paying/pay-from-messages.md` | To do | `web:pages/ChatAccountCard#SaveAsSheet` `phone:chat/account_card#AccountSaveSheet` `api/chat_account_card.go` |
| Save the account in a message or card under a name | Action | Save as… under the message; Save as on the card; Save the account on a photo | Save as… under the message; Save as @… on the card | Type "save chidi: GTBank 0123456789" | `paying/pay-from-messages.md` | To do | `web:pages/SaveAsSheet#SaveAsSheet` `web:pages/ChatAccountCard#SaveAsSheet` `phone:chat/pay_save#PaySaveSheet` `phone:chat/account_card#AccountSaveSheet` `api:POST /v1/saved` |
| Staff who cannot pay a new number: "Ask an owner to save this account" | Action | Under the message | Under the message | No | `paying/pay-from-messages.md` | To do | `web:pages/PaySheet#PaySheet` `phone:chat/pay_sheet#PaySheet` |
| Add to the list: collect people to pay from several messages | Action | Under the message, Add to the list | Under the message, Add to the list | No | `paying/pay-from-messages.md` | To do | `api:POST /v1/pay-collection` `phone:chat/pay_collect#PayListBar` |
| Say which bank a number in a message is with | Action | Add to the list, "Which bank is it with?" | Choose a bank | Asked in the chat | `paying/pay-from-messages.md` | To do | `web:pages/PayChip#ChooseBank` `phone:chat/pay_sheet#PayBankPage` |
| Pay these: pay the people on your list | Action | The bar at the foot of the chat, Pay these | The bar at the foot of the chat | Type "pay my list" | `paying/pay-from-messages.md` | To do | `phone:chat/pay_collect#PayListBar` `api:POST /v1/pay-collection/batch` `api/payments_chat_list.go` |
| Clear the list | Action | The bar's menu, or Your list to pay, Clear the list | The bar's menu, Clear the list | No | `paying/pay-from-messages.md` | To do | `phone:chat/pay_collect#_clear` `web:pages/PayCollect#CollectedListPage` `api:DELETE /v1/pay-collection` |
| Your list to pay | Screen | Pay several people, Your list to pay | Pay several people, From messages | No | `paying/pay-from-messages.md` | To do | `route:/payments/several/list` `web:pages/PayCollect#CollectedListPage` `phone:chat/pay_many#PayManySheet` |
| Change how much, or what for, on a person in your list | Action | Your list to pay, How much and What for | From messages, tap the amount or what for | No | `paying/pay-from-messages.md` | To do | `web:pages/PayCollect#CollectedListPage` `phone:chat/pay_many#PayManySheet` `api:PATCH /v1/pay-collection/{id}` |
| Take a person off your list | Action | Your list to pay, Remove | From messages, Remove | No | `paying/pay-from-messages.md` | To do | `web:pages/PayCollect#CollectedListPage` `phone:chat/pay_many#PayManySheet` `api:DELETE /v1/pay-collection/{id}` |
| At most 100 people on your list | Limit | Your list to pay | From messages | No | `paying/pay-from-messages.md` | To do | `api:POST /v1/pay-collection` |
| A reply of "pay" works on a message for one week | Limit | No | No | WhatsApp and Slack | `paying/pay-from-messages.md` | To do | `api/payments_forward.go` |

## Pay several people

Paying a whole list, riders or staff with one passkey.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Pay several people | Screen | Pay people, Pay several people | Payments, Pay several people; or Wallet, Send, Several people | Type "pay these" with the list under it | `paying/pay-several-people.md` | To do | `route:/payments/several` `web:pages/PayBatch#PayListPage` `phone:chat/pay_many#PayManySheet` `api/payments_chat_list.go` |
| Add saved accounts to the list | Action | Add saved accounts | Saved accounts | Write a line "@chidi 45k" | `paying/pay-several-people.md` | To do | `web:pages/PayBatch#Picker` `phone:chat/pay_many#pickSeveral` `phone:chat/pay_many#_PickSeveral` |
| Add riders, with what is due to each | Action | Add riders | Riders | No | `paying/pay-several-people.md` | To do | `web:pages/PayBatch#Picker` `phone:chat/pay_many#pickSeveral` |
| Add staff, to the account linked to each | Action | Add staff | Staff | No | `paying/pay-several-people.md` | To do | `web:pages/PayBatch#Picker` `phone:chat/pay_many#pickSeveral` |
| Paste a list: name, account number, bank and amount on each line | Action | Paste a list | Paste a list | Type "pay these", then the lines | `paying/pay-several-people.md` | To do | `web:pages/PayBatch#PasteList` `phone:chat/pay_many#PayManySheet` `api:POST /v1/payment-batches/read` |
| Read the list from a photo | Action | From a photo of a list | A photo of a list | No | `paying/pay-several-people.md` | To do | `web:pages/PayBatch#PasteList` `web:pages/PhotoRead#PhotoReadButton` `phone:chat/photo_text#readPhotoFromPhone` `api:POST /v1/payment-batches/read` |
| Add the people collected from your messages | Action | From your list | From your list | Type "pay my list" | `paying/pay-several-people.md` | To do | `web:pages/PayBatch#PayListPage` `phone:chat/pay_many#PayManySheet` |
| Pay all your riders what is due | Action | Add riders | Riders, pay them all (Riders' pay) | No | `paying/pay-several-people.md` | To do | `web:pages/PayBatch#Picker` `phone:chat/pay_many#PayManySheet` |
| Set the account, bank, amount and what for on each person | Action | Who to pay, each row | Tap the amount or what for on each person | On each line, "… for wages" | `paying/pay-several-people.md` | To do | `web:pages/PayBatch#DraftLine` `phone:chat/pay_many#PayManySheet` |
| What it is for, for all | Action | No | Pay several people, What it is for, for all | Type "pay these for wages" | `paying/pay-several-people.md` | To do | `phone:chat/pay_many#PayManySheet` |
| Name this list (optional) | Setting | Pay several people, Name this list (optional) | No | No | `paying/pay-several-people.md` | To do | `web:pages/PayBatch#PayListPage` `web:pages/PayCollect#CollectedListPage` |
| Check the list with the banks before paying | Action | Check the list | Check | Taskiem answers with who is held out and a link | `paying/pay-several-people.md` | To do | `web:pages/PayBatch#PayListPage` `phone:chat/pay_many#PayManySheet` `api:POST /v1/payment-batches` |
| One list's page: each person, how it went, and who was held out and why | Screen | Lists paid before, tap a list | Payments, Paid together, tap a list | The link in Taskiem's answer | `paying/pay-several-people.md` | To do | `route:/payments/batches/:id` `web:pages/PayBatch#BatchRow` `phone:chat/pay_many#BatchSheet` |
| Pay the whole list with one passkey | Action | The list, Pay | Check before you pay, Pay | Open the link | `paying/pay-several-people.md` | To do | `route:/payments/batches/:id` `phone:chat/pay_many#BatchSheet` `api:POST /v1/payment-batches/{id}/confirm` |
| Tick "Pay again" on a person already paid the same amount | Action | The list, Pay again on the row | The list, Pay again on the row | No | `paying/pay-several-people.md` | To do | `web:pages/PayBatch#BatchRow` `phone:chat/pay_many#BatchSheet` |
| Give the OK for everyone waiting on the list (owners) | Action | The list, the OK for all with your passkey | The list, Give the OK for all | No | `paying/pay-several-people.md` | To do | `route:/payments/batches/:id` `phone:chat/pay_many#BatchSheet` `api:POST /v1/payment-batches/{id}/approve` |
| Change a list before it is paid | Action | The list, Change the list | The list, Back | No | `paying/pay-several-people.md` | To do | `route:/payments/batches/:id` `phone:chat/pay_many#BatchSheet` |
| Cancel the list, or let go of the people not paid yet | Action | The list, Cancel the list | The list, Cancel it or Let the rest go | No | `paying/pay-several-people.md` | To do | `route:/payments/batches/:id` `phone:chat/pay_many#BatchSheet` `api:POST /v1/payment-batches/{id}/cancel` |
| Pay the failed ones again | Action | The list, Pay the failed ones again | The list, Pay the failed ones again | No | `paying/pay-several-people.md` | To do | `route:/payments/batches/:id` `phone:chat/pay_many#BatchSheet` `api:POST /v1/payment-batches/{id}/again` |
| Pay the same people the same as last time | Action | The list, Same as last time | The list, Same as last time | No | `paying/pay-several-people.md` | To do | `route:/payments/batches/:id` `phone:chat/pay_many#BatchSheet` `api:POST /v1/payment-batches` |
| Lists paid before | Screen | Pay people, Lists paid before | Payments, Paid together | No | `paying/pay-several-people.md` | To do | `route:/payments` `phone:chat/payments_page#SentPaymentsPage` |
| At most 100 people in one list | Limit | Pay several people | Pay several people | On a pasted list | `paying/pay-several-people.md` | To do | `web:pages/PayBatch#PayListPage` `phone:chat/pay_many#PayManySheet` `api:POST /v1/payment-batches` |
| A list is only confirmed with a passkey, never a PIN, fingerprint or code | Limit | The list | "Needs your passkey" | Open the link | `paying/pay-several-people.md` | To do | `phone:chat/pay_many#BatchSheet` `api:POST /v1/payment-batches/{id}/confirm` |
| A list's name is at most 80 letters | Limit | Name this list (optional) | No | No | `paying/pay-several-people.md` | To do | `web:pages/PayBatch#PayListPage` |
| The result of a list started from a chat, told once when the last person is done | Message | No | No | The chat app they linked first | `paying/pay-several-people.md` | To do | `api/payments_chat_result.go` |

## What staff may pay

How much each role may pay before the owner's OK is needed.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| What staff may pay: each role's limit (owners only) | Screen | Pay people, What staff may pay | Payments, What others may pay | No | `paying/what-staff-may-pay.md` | To do | `web:pages/Payments#PaymentsPage` `phone:chat/payments_page#SentPaymentsPage` |
| One payment, at most | Setting | What staff may pay, Change | What they may pay | No | `paying/what-staff-may-pay.md` | To do | `web:pages/Payments#LimitForm` `phone:chat/payments_page#PayLimitSheet` `api:PUT /v1/pay-limits/{role}` |
| A day's total, at most | Setting | What staff may pay, Change | What they may pay | No | `paying/what-staff-may-pay.md` | To do | `web:pages/Payments#LimitForm` `phone:chat/payments_page#PayLimitSheet` `api:PUT /v1/pay-limits/{role}` |
| A role with no limit, or ₦0, waits for the owner's OK on every payment | Limit | What staff may pay | What others may pay | No | `paying/what-staff-may-pay.md` | To do | `web:pages/Payments#LimitForm` `api:PUT /v1/pay-limits/{role}` |
| Staff pay the business's saved accounts only; a new account number is for owners | Limit | Pay someone | Wallet, Send, Saved person | Taskiem says so | `paying/what-staff-may-pay.md` | To do | `api:POST /v1/payments` |
| A payment over the limit, to a changed account, or a first payment by staff waits in Approvals | Limit | The payment, Open Approvals | The payment, Waiting for an OK | Type "approvals" | `paying/what-staff-may-pay.md` | To do | `route:/payments/:id` `phone:chat/pay_sheet#PaymentSheet` `api:POST /v1/payments/{id}/confirm` |
| Where we pay them: link one of your saved accounts to a staff member (owners, with a passkey) | Setting | Team, the person, Where we pay them, Link an account | Team, the person, Where we pay them | No | `paying/what-staff-may-pay.md` | To do | `api:PUT /v1/staff/{user}/pay-account` |
| Change or unlink the account of a staff member | Action | Where we pay them, Change or Unlink | Where we pay them, Change or Unlink | No | `paying/what-staff-may-pay.md` | To do | `api:PUT /v1/staff/{user}/pay-account` |

## Airtime, data, electricity and TV

Buying airtime, data, power and TV from your Taskiem wallet, for yourself or somebody else.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Airtime, data and bills: choose what to buy | Screen | Pay people, Airtime, data and bills | Wallet, Airtime, data and bills; or Attach, Pay a bill in the Taskiem chat | Say what you want to buy | `paying/airtime-data-electricity-tv.md` | To do | `web:pages/BillBuy#BillSheet` `phone:chat/bills#buyBills` `phone:chat/bills#BuyBillPage` `phone:chat/bills#_BuyBillPage` |
| Buy airtime | Action | Airtime, data and bills, Airtime | Airtime, data and bills, Airtime | Type "buy 500 airtime for @ade" or "recharge 08031234567 1k" | `paying/airtime-data-electricity-tv.md` | To do | `web:pages/BillBuy#BillForm` `web:pages/BillBuy#AmountPicker` `phone:chat/bills#BuyBillPage` `api/airtime_chat.go` |
| Buy data: pick a plan by how long it lasts | Action | Airtime, data and bills, Data, Which plan? | Airtime, data and bills, Data, How long the plan lasts | Type "buy 2GB data for @ade" | `paying/airtime-data-electricity-tv.md` | To do | `web:pages/BillBuy#BillForm` `phone:chat/bills#BuyBillPage` `api/airtime_chat.go` |
| Pay for electricity | Action | Airtime, data and bills, Electricity | Airtime, data and bills, Electricity | Type "buy 5k electricity for meter 45012345678" | `paying/airtime-data-electricity-tv.md` | To do | `web:pages/BillBuy#BillForm` `phone:chat/bills#BuyBillPage` `api/bills_chat.go` |
| Pay for TV: renew, or change the bouquet | Action | Airtime, data and bills, TV, Which bouquet? | Airtime, data and bills, TV, Renew or Other bouquets | Type "renew DStv compact for @home" | `paying/airtime-data-electricity-tv.md` | To do | `web:pages/BillBuy#BillForm` `phone:chat/bills#BuyBillPage` `api/bills_chat.go` |
| Buy for your own number, or for somebody you saved | Action | My number, or a saved name | My number, or a saved name | Name them, like @ade | `paying/airtime-data-electricity-tv.md` | To do | `web:pages/BillBuy#BillForm` `phone:chat/bills#BuyBillPage` |
| Choose the network when the number's own is not right | Action | Which network? | The network marks | Say the network, like "MTN" | `paying/airtime-data-electricity-tv.md` | To do | `web:pages/BillBuy#BillForm` `phone:chat/bills#BuyBillPage` |
| Say prepaid or postpaid meter | Action | Prepaid or postpaid? | Prepaid or postpaid | Asked in the chat | `paying/airtime-data-electricity-tv.md` | To do | `web:pages/BillBuy#BillForm` `phone:chat/bills#BuyBillPage` |
| Check the name on a meter or smartcard before paying | Action | Shown once the number is typed | Shown once the number is typed | In Taskiem's answer | `paying/airtime-data-electricity-tv.md` | To do | `web:pages/BillBuy#BillForm` `phone:chat/bills#BuyBillPage` `api:POST /v1/bills/validate` |
| Check and buy: confirm the purchase, or cancel it | Action | Check and buy, Pay; or Cancel the purchase on its page | Confirm, Pay; or Cancel this purchase | The card, or the link in the answer | `paying/airtime-data-electricity-tv.md` | To do | `web:pages/BillBuy#BillForm` `phone:chat/pay_sheet#PaymentSheet` `api:POST /v1/payments/{id}/confirm` |
| Copy the token of a prepaid meter | Action | The purchase, the token, Copy | The purchase, the token, Copy | The token comes in Taskiem's message | `paying/airtime-data-electricity-tv.md` | To do | `route:/payments/:id` `phone:chat/bills#BuyBillPage` |
| The least and the most you can buy, set by each company | Limit | Under How much? | Under Amount | Taskiem says so | `paying/airtime-data-electricity-tv.md` | To do | `web:pages/BillBuy#AmountPicker` `phone:chat/bills#BuyBillPage` |

## Bills from suppliers

The invoices your linked suppliers send you on Taskiem, and the ways to pay or question them.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Bills: what you owe suppliers, and what is paid | Screen | Money, Bills | Money, Bills | Type "/bills" or "my bills" | `paying/supplier-bills.md` | To do | `route:/bills` `chat:buying.bills` `mobile/lib/chat/bills_page.dart` |
| One bill: what is left to pay, when it is due, and what it is for | Screen | Bills, tap a bill | Bills, tap a bill | Type "bill INV-0042" | `paying/supplier-bills.md` | To do | `route:/bills/:id` `mobile/lib/chat/bills_page.dart` `api/bills.go` |
| What is due this week, day by day | Screen | No | Bills, at the top | No | `paying/supplier-bills.md` | To do | `mobile/lib/chat/bills_page.dart` |
| Pay by transfer: get an account number for the bill | Action | The bill, Pay by transfer | The bill or its card, Pay by transfer | Type "pay INV-0042" | `paying/supplier-bills.md` | To do | `web:pages/Bills#BillPay` `phone:chat/pay_transfer#TransferCard` `api:POST /v1/bills/{id}/transfer` |
| I need longer: ask for an account number that lasts longer | Action | Pay by transfer, I need longer | Pay by transfer, I need longer | No | `paying/supplier-bills.md` | To do | `web:pages/Bills#BillPay` `phone:chat/pay_transfer#TransferCard` `api:POST /v1/bills/{id}/transfer` |
| Get a new number once the old one has expired | Action | Pay by transfer, Get a new number | Pay by transfer, Get a new number | Type "pay INV-0042" again | `paying/supplier-bills.md` | To do | `web:pages/Bills#BillPay` `phone:chat/pay_transfer#TransferCard` `api:POST /v1/bills/{id}/transfer` |
| Pay the rest after paying part | Action | Pay by transfer, Pay the rest | Pay by transfer, Pay the rest | Type "pay INV-0042" again | `paying/supplier-bills.md` | To do | `web:pages/Bills#BillPay` `phone:chat/pay_transfer#TransferCard` |
| Pay the next one: go on to your next bill | Action | Pay by transfer, Pay the next one | Pay by transfer, Pay the next one | No | `paying/supplier-bills.md` | To do | `web:pages/Bills#BillPay` `phone:chat/pay_transfer#TransferCard` |
| Pay from wallet: at once, with your PIN, passkey or fingerprint (fingerprint on the phone only) | Action | The bill or its card, Pay from wallet | The bill or its card, Pay from wallet | No | `paying/supplier-bills.md` | To do | `web:pages/BillPayNow#useBillWallet` `web:pages/BillPayNow#BillCardPayOf` `phone:chat/bill_pay_now#BillProofSheet` `api:POST /v1/bills/{id}/pay-now` `api:POST /v1/bills/{id}/pay-now/fingerprint` |
| Ask to pay from wallet: for staff whose payment waits for an approval | Action | The bill or its card, Ask to pay from wallet | The bill or its card, Ask to pay from wallet | No | `paying/supplier-bills.md` | To do | `web:pages/Bills#BillPay` `web:pages/BillPayNow#useBillWallet` `phone:chat/bill_pay_now#BillProofSheet` `api:POST /v1/bills/{id}/pay` |
| Pay on the supplier's own pay page | Action | The bill, among the ways to pay | The bill, Pay on the pay page | No | `paying/supplier-bills.md` | To do | `web:pages/Bills#BillPay` `mobile/lib/chat/bills_page.dart` |
| Pay the supplier's own account number yourself | Action | The bill, How to pay | The bill, Or pay them yourself | No | `paying/supplier-bills.md` | To do | `route:/bills/:id` `mobile/lib/chat/bills_page.dart` |
| Paid outside Taskiem: say you paid by transfer, in cash or another way | Action | The bill, Paid outside Taskiem | The bill, Paid outside Taskiem | No | `paying/supplier-bills.md` | To do | `web:pages/Bills#BillActions` `api:POST /v1/bills/{id}/declare` `mobile/lib/chat/bills_page.dart` |
| Query this bill: tell the supplier what is wrong | Action | The bill, Query this bill | The bill, Query this bill | No | `paying/supplier-bills.md` | To do | `web:pages/Bills#BillActions` `api:POST /v1/bills/{id}/query` `mobile/lib/chat/bills_page.dart` |
| Confirm that a payment the bank sent paid this bill | Action | No | No | The Confirm button on Taskiem's message, after three days unmatched | `paying/supplier-bills.md` | To do | `api:POST /v1/bills/{id}/payments/{payment}/confirm-pair` |
| Pay bills from Taskiem | Setting | Bills, Paying bills | Bills, Paying bills | No | `paying/supplier-bills.md` | To do | `web:pages/Bills#PayingBills` `api:PUT /v1/bills/pay/settings` `api:PUT /v1/bills/pay/setup` `mobile/lib/chat/bills_page.dart` |
| Pay from | Setting | Bills, Paying bills | Bills, Paying bills | No | `paying/supplier-bills.md` | To do | `web:pages/Bills#PayingBills` `api:PUT /v1/bills/pay/settings` `mobile/lib/chat/bills_page.dart` |
| Who approves | Setting | Bills, Paying bills | Bills, Paying bills | No | `paying/supplier-bills.md` | To do | `web:pages/Bills#PayingBills` `api:PUT /v1/bills/pay/settings` `mobile/lib/chat/bills_page.dart` |
| What is wrong with a bill is at most 500 letters | Limit | Query this bill | Query this bill | No | `paying/supplier-bills.md` | To do | `web:pages/Bills#BillActions` `api:POST /v1/bills/{id}/query` |
| A bill you queried is not paid from Taskiem until the supplier settles it | Limit | The bill | The bill | Taskiem says so | `paying/supplier-bills.md` | To do | `route:/bills/:id` `api:POST /v1/bills/{id}/query` |
| A new bill has come, told to those who manage invoices and linked businesses | Message | The bell | The bell | WhatsApp, Telegram or Slack | `paying/supplier-bills.md` | To do | `bell:api/bills#tellPeopleSent` |
| A bill payment whose result is not known, or which the supplier has not counted after three days | Message | The bell | The bell | WhatsApp, Telegram or Slack | `paying/supplier-bills.md` | To do | `bell:api/bills#tellPeopleSent` |
| The supplier is told you paid outside Taskiem or queried a bill, and you are told when they settle it | Message | The bell, and a card in the chat between you | The bell, and a card in the chat between you | WhatsApp, Telegram or Slack | `paying/supplier-bills.md` | To do | `bell:api/bills#tellPeopleSent` |

## Saved things

Keeping accounts, people, places, texts and papers under a name, like @mum, and calling them up by it.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Saved: the business's saved things and your own | Screen | Settings, Saved | Settings, Saved things (the business's); You, Saved things (your own) | Choose Saved things, then "Your saved things" | `paying/saved-things.md` | To do | `route:/settings/saved` `web:pages/Saved#SavedCard` `phone:chat/saved_accounts#SavedAccountsPage` `chat:saved.all` |
| Show one kind of saved thing only | Action | Saved, the kinds on top | Saved, the kinds on top | No | `paying/saved-things.md` | To do | `web:pages/Saved#SavedCard` `phone:chat/saved_accounts#SavedAccountsPage` |
| Find a saved thing by its name | Action | No | Saved, Find by name | Type its name, like "@mum" | `paying/saved-things.md` | To do | `phone:chat/saved_accounts#SavedAccountsPage` `api/saved_chat.go` |
| One saved thing: everything it holds, with Copy | Screen | Saved, its row | Saved, tap it | Type "@mum" | `paying/saved-things.md` | To do | `web:pages/Saved#SavedCard` `phone:chat/saved_one#SavedOneSheet` |
| Save a bank account, its name checked with the bank | Action | Saved, Save something, a bank account | Saved, Save something, a bank account | Type "save mum: GTBank 0123456789" | `paying/saved-things.md` | To do | `web:pages/Saved#AccountSheet` `phone:chat/saved_accounts#SavedAccountSheet` `phone:chat/saved_one#savedNameField` `phone:chat/saved_one#savedTitleField` `phone:chat/saved_one#savedNoteField` `api:POST /v1/saved` `api:POST /v1/me/saved` `api:POST /v1/name-check` `chat:saved.add` |
| Save a person: phone, email, address and birthday | Action | Saved, Save something, a person | Saved, Save something, a person | Type "save ada: 08031234567" | `paying/saved-things.md` | To do | `web:pages/Saved#ThingSheet` `phone:chat/saved_accounts#SavedThingSheet` `api:POST /v1/saved` `api:POST /v1/me/saved` `chat:saved.add` |
| Save a place: street, area, landmark and the phone for the rider | Action | Saved, Save something, a place | Saved, Save something, a place | Type "save @warehouse: 12 Herbert Macaulay Way, Yaba" | `paying/saved-things.md` | To do | `web:pages/Saved#ThingSheet` `phone:chat/saved_accounts#SavedThingSheet` `api:POST /v1/saved` `api:POST /v1/me/saved` `chat:saved.add` |
| Save a text you send often | Action | Saved, Save something, a text | Saved, Save something, a text | Type "save price-list:" and the words | `paying/saved-things.md` | To do | `web:pages/Saved#ThingSheet` `phone:chat/saved_accounts#SavedThingSheet` `api:POST /v1/saved` `api:POST /v1/me/saved` `chat:saved.add` |
| Save your number with a provider (electricity, TV, phone, internet, water, school or another) | Action | Saved, Save something, an account with a provider | Saved, Save something, an account with a provider | Type "save shop: Ikeja Electric 45012345678" | `paying/saved-things.md` | To do | `web:pages/Saved#ThingSheet` `phone:chat/saved_accounts#SavedThingSheet` `api:POST /v1/saved` `api:POST /v1/me/saved` |
| Save a photo or document | Action | Saved, Save something, a photo or document | Saved, Save something, a photo or document | No | `paying/saved-things.md` | To do | `web:pages/SavedKinds#FileSheet` `web:pages/SavedKinds#FilePick` `phone:chat/saved_files#SavedFileSheet` `api:POST /v1/saved/uploads` `api:POST /v1/me/saved/uploads` |
| Change a saved thing | Action | Saved, Change | Saved, tap it, Change | No | `paying/saved-things.md` | To do | `web:pages/Saved#AccountSheet` `web:pages/Saved#ThingSheet` `phone:chat/saved_one#SavedOneSheet` `phone:chat/saved_one#_PickSheet` `api:PUT /v1/saved/{id}` `api:PUT /v1/me/saved/{id}` `api:POST /v1/saved/step-up/options` `api:POST /v1/me/saved/step-up/options` |
| Show a number in full, with your passkey | Action | Saved, Show | Saved, tap it, Show | No | `paying/saved-things.md` | To do | `web:pages/Saved#SavedCard` `phone:chat/saved_one#SavedOneSheet` `api:POST /v1/saved/{id}/reveal` `api:POST /v1/me/saved/{id}/reveal` |
| Remove a saved thing | Action | Saved, Remove | Saved, tap it, Remove | No | `paying/saved-things.md` | To do | `web:pages/Saved#SavedCard` `phone:chat/saved_accounts#SavedAccountsPage` `api:DELETE /v1/saved/{id}` `api:DELETE /v1/me/saved/{id}` |
| Check again the names not checked with the bank yet | Action | Saved, on an account marked Not checked | Saved, on an account not checked yet | No | `paying/saved-things.md` | To do | `web:pages/Saved#SavedCard` `phone:chat/saved_accounts#SavedAccountsPage` `api:POST /v1/saved/check` |
| Check names with the bank: open a Taskiem wallet, or connect the account you have | Action | Saved, Check names with the bank | Saved, Check names with the bank | No | `paying/saved-things.md` | To do | `web:pages/Saved#SavedCard` `phone:chat/saved_accounts#OpenWalletSheet` |
| Runs that read it: which automations used a saved thing | Screen | Saved, Runs that read it | Saved, tap it, Runs that read it | No | `paying/saved-things.md` | To do | `web:pages/Saved#SavedCard` `phone:chat/saved_one#SavedOneSheet` |
| Ask about one detail of a saved thing | Action | No | No | Type "what's @mum's phone?" | `paying/saved-things.md` | To do | `chat:saved.ask` `api/saved_question.go` |
| Share a saved thing with a linked business or a customer | Action | In a chat, type @ and its name | In a chat, type @ and its name | Type "share @our-account with Ada's Kitchen" | `paying/saved-things.md` | To do | `chat:saved.share` `phone:chat/saved_card#Function` `api/saved_share.go` |
| Say yes before a number, phone or email is shared | Action | Asked when you send it | Asked when you send it | Tap Share or Cancel | `paying/saved-things.md` | To do | `api/saved_share.go` `api/saved_chat_share.go` |
| Save this: keep a saved thing somebody shared with you | Action | The card in the chat, Save this | The card in the chat, Save this | Reply "save this as @dangote" | `paying/saved-things.md` | To do | `phone:chat/saved_card#Function` `api:POST /v1/me/saved` `api/saved_chat_share.go` |
| Save as…: keep what a message says | Action | The message's menu, Save as… | The message's menu, Save as… | Reply "save this as @dangote" | `paying/saved-things.md` | To do | `web:pages/SaveAs#useSaveAs` `phone:chat/saved_accounts#SavedThingSheet` `api:POST /v1/me/saved/read` |
| Fill a form from something saved (an account, a phone, an address, a date) | Action | Saved, beside the box | Saved, beside the box | Name it, like @warehouse | `paying/saved-things.md` | To do | `web:pages/SavedFill#SavedFill` `phone:chat/saved_fill#pickSaved` `phone:chat/saved_fill#pickSavedPhone` `phone:chat/saved_fill#pickSavedDate` |
| Save after an action: "Save this place for next time?" or a new customer | Action | On an order, Save | On an order, Save | Tap Save, "Keep it to myself" or Cancel after an invoice | `paying/saved-things.md` | To do | `web:pages/SaveAfter#SaveAfter` `phone:chat/save_after#SaveNameSheet` `api/saved_offer.go` |
| Deliver a purchase to a saved place (linked suppliers only) | Action | No | No | Type "deliver P-7QX4KD to @warehouse" | `stock/orders-to-suppliers.md` | Written | `chat:buying.deliver` `api/saved_deliver.go` |
| At most 500 saved things of your own | Limit | Saved | Saved | Taskiem says so | `paying/saved-things.md` | To do | `web:pages/Saved#SavedCard` `api:POST /v1/me/saved` |
| At most 2,000 saved things for a business, more on higher plans | Limit | Saved | Saved | Taskiem says so | `paying/saved-things.md` | To do | `web:pages/Saved#SavedCard` `api:POST /v1/saved` |
| A name is at most 32 letters, a title 80 and a note 200 | Limit | Saved, Save something | Saved, Save something | Taskiem says so | `paying/saved-things.md` | To do | `web:pages/Saved#AccountSheet` `phone:chat/saved_one#savedNameField` |
| A saved text is at most 4,000 letters | Limit | Save a text | Save a text | Taskiem says so | `paying/saved-things.md` | To do | `web:pages/Saved#ThingSheet` `phone:chat/saved_accounts#SavedThingSheet` |
| A saved PDF is at most 25 MB | Limit | Save a photo or document | Save a photo or document | No | `paying/saved-things.md` | To do | `web:pages/SavedKinds#FileSheet` `phone:chat/saved_files#SavedFileSheet` `api:POST /v1/saved/uploads` |
| A link to a saved file in a message works for one week | Limit | No | No | In the message an automation sent | `paying/saved-things.md` | To do | `api/saved_file_links.go` |

## Your own kinds

Making a kind of your own to save, such as a car or a tenant, with the fields you choose.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Make a kind | Action | Saved, The business's own kinds, Make a kind | Saved, Make a kind | No | `paying/your-own-kinds.md` | To do | `web:pages/SavedKinds#KindSheet` `phone:chat/saved_kinds#SavedKindSheet` `api:POST /v1/saved-kinds` `api:POST /v1/me/saved-kinds` |
| Start from a kind already drawn up | Action | Make a kind, Start from | Make a kind, Start from | No | `paying/your-own-kinds.md` | To do | `web:pages/SavedKinds#KindSheet` `phone:chat/saved_kinds#SavedKindSheet` |
| Name of the kind | Setting | Make a kind | Make a kind | No | `paying/your-own-kinds.md` | To do | `web:pages/SavedKinds#KindSheet` `phone:chat/saved_kinds#SavedKindSheet` |
| Add, move up or remove a field | Action | Make a kind, Add a field, Up, Remove | Make a kind, Add a field, Move it up, Remove this field | No | `paying/your-own-kinds.md` | To do | `web:pages/SavedKinds#KindSheet` `phone:chat/saved_kinds#SavedKindSheet` |
| What it is: words, a number, money, a date, a phone, an email, a choice, a place, a bank account, or a photo or document | Setting | Make a kind, on a field | Make a kind, on a field | No | `paying/your-own-kinds.md` | To do | `web:pages/SavedKinds#KindSheet` `phone:chat/saved_kinds#SavedKindSheet` |
| Its choices | Setting | Make a kind, on a choice field | Make a kind, on a choice field | No | `paying/your-own-kinds.md` | To do | `web:pages/SavedKinds#KindSheet` `phone:chat/saved_kinds#SavedKindSheet` |
| Required | Setting | Make a kind, on a field | Make a kind, on a field | No | `paying/your-own-kinds.md` | To do | `web:pages/SavedKinds#KindSheet` `phone:chat/saved_kinds#SavedKindSheet` |
| Sensitive | Setting | Make a kind, on a field | Make a kind, on a field | No | `paying/your-own-kinds.md` | To do | `web:pages/SavedKinds#KindSheet` `phone:chat/saved_kinds#SavedKindSheet` |
| Never share | Setting | Make a kind, on a field | Make a kind, on a field | No | `paying/your-own-kinds.md` | To do | `web:pages/SavedKinds#KindSheet` `phone:chat/saved_kinds#SavedKindSheet` |
| Change a kind | Action | The business's own kinds, Change | Saved, tap the kind, Change the kind | No | `paying/your-own-kinds.md` | To do | `web:pages/SavedKinds#KindSheet` `phone:chat/saved_one#SavedKindOneSheet` `api:PUT /v1/saved-kinds/{id}` `api:PUT /v1/me/saved-kinds/{id}` |
| Remove a kind, once nothing saved is of it | Action | The business's own kinds, Remove | Saved, tap the kind, Remove the kind | No | `paying/your-own-kinds.md` | To do | `web:pages/Saved#SavedCard` `phone:chat/saved_one#SavedKindOneSheet` `api:DELETE /v1/saved-kinds/{id}` `api:DELETE /v1/me/saved-kinds/{id}` |
| Save a thing of your own kind | Action | Saved, Save something, your kind | Saved, Save something, your kind | No | `paying/your-own-kinds.md` | To do | `web:pages/SavedKinds#CustomSheet` `web:pages/SavedKinds#BankField` `phone:chat/saved_kinds#SavedCustomSheet` `api:POST /v1/saved` `api:POST /v1/me/saved` |
| At most 40 kinds | Limit | Saved | Saved | No | `paying/your-own-kinds.md` | To do | `api:POST /v1/saved-kinds` `api:POST /v1/me/saved-kinds` |
| At most 30 fields on a kind, and 30 choices on a field | Limit | Make a kind | Make a kind | No | `paying/your-own-kinds.md` | To do | `web:pages/SavedKinds#KindSheet` `phone:chat/saved_kinds#SavedKindSheet` |
| A kind's name is at most 40 letters, a field's label 60 | Limit | Make a kind | Make a kind | No | `paying/your-own-kinds.md` | To do | `web:pages/SavedKinds#KindSheet` `phone:chat/saved_kinds#SavedKindSheet` |

## Import saved things from a file

Bringing a list of accounts, people and places in from a spreadsheet, all at once.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Import from a file | Action | Saved, Import from a file | Saved, Import a file | Choose Saved things, then "Import from a file" | `paying/import-saved-things.md` | To do | `web:pages/SavedImport#ImportSheet` `phone:chat/saved_import#SavedImportSheet` `api:POST /v1/saved/import` `chat:saved.import` |
| Download an example file | Action | Import from a file, Download an example | No | No | `paying/import-saved-things.md` | To do | `web:pages/SavedImport#ImportSheet` |
| See the columns it reads | Action | In the example file | Import from a file, Columns it reads, See all | No | `paying/import-saved-things.md` | To do | `web:pages/SavedImport#ImportSheet` `phone:chat/saved_import#SavedImportSheet` |
| Check the file before anything is saved: what it saves, what is saved already, and the lines to fix | Action | Check the file | Import from a file, What to fix, To save | No | `paying/import-saved-things.md` | To do | `web:pages/SavedImport#ImportSheet` `phone:chat/saved_import#SavedImportSheet` `api:POST /v1/saved/import` |
| At most 200 lines in one file | Limit | Import from a file | Import from a file | No | `paying/import-saved-things.md` | To do | `web:pages/SavedImport#ImportSheet` `api:POST /v1/saved/import` |
| The file is at most 256 KB | Limit | Import from a file | Import from a file | No | `paying/import-saved-things.md` | To do | `phone:chat/saved_import#SavedImportSheet` `api:POST /v1/saved/import` |

## Reminders of saved dates

Being told on the day when something you saved falls due, such as a car's insurance or a birthday.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Set a reminder for a saved date, every year or once | Action | No | No | Type "remind me when @car insurance is due"; add "just once" for one time only | `paying/reminders.md` | To do | `chat:saved.remind` |
| See your reminders | Action | No | No | Type "my reminders" | `paying/reminders.md` | To do | `chat:saved.reminders` |
| Stop a reminder | Action | No | No | Type "stop reminding me about @car" | `paying/reminders.md` | To do | `api/saved_reminders.go` |
| The reminder, told to you at 8 in the morning on the day | Message | The bell, and the Taskiem chat if you use no chat app | The bell, and the Taskiem chat if you use no chat app | WhatsApp, Telegram or Slack | `paying/reminders.md` | To do | `bell:api/saved_reminders#tellSavedReminder` |

## Smartos

Keeping everything about one person, such as their accounts, phones and addresses, under one name.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Your Smartos | Screen | Saved; or the card in the Taskiem chat | Saved; or the card in the Taskiem chat | Type "my smartos" | `paying/smartos.md` | To do | `web:pages/Saved#SavedCard` `phone:chat/saved_accounts#SavedAccountsPage` `chat:smarto.list` |
| One Smarto: all it holds | Screen | Saved, tap it; or its card in the chat | Saved, tap it; or its card in the chat | Type "smarto ade" | `paying/smartos.md` | To do | `web:pages/SavedSmart#SmartSheet` `phone:chat/saved_smart#SmartoSheet` `chat:smarto.open` |
| Make a new Smarto | Action | The Smartos card, New Smarto | The Smartos card, New Smarto | Type "new smarto", or "/smarto new tunde: 08031234567" | `paying/smartos.md` | To do | `web:pages/SmartoCard#NewSmartoSheet` `web:pages/SmartoCard#DetailForm` `phone:chat/smarto_sheets#NewSmartoSheet` `phone:chat/smarto_sheets#SmartoDetailSheet` `chat:smarto.new` |
| Who can see it: the business, or only me | Setting | New Smarto, Who can see it? | New Smarto, Who can see it? | No | `paying/smartos.md` | To do | `web:pages/SmartoCard#NewSmartoSheet` `phone:chat/smarto_sheets#NewSmartoSheet` |
| Group saved things into a Smarto | Action | Saved, Make a Smarto | Saved, group them under one name | Type "group @adeyemi-gtb and @adeyemi-mtn as @adeyemi" | `paying/smartos.md` | To do | `web:pages/SavedSmart#MakeSmartSheet` `phone:chat/saved_smart#GroupOfferSheet` `api:POST /v1/saved` `api:POST /v1/me/saved` `api/saved_smart_chat.go` |
| Group under a name that is taken, or choose another name | Action | "Group under @name?" when saving | "Group under @name?" when saving | Tap the answer Taskiem offers | `paying/smartos.md` | To do | `web:pages/SavedSmart#GroupOfferSheet` `phone:chat/saved_smart#GroupOfferSheet` |
| Take up a grouping Taskiem suggests, or say Not now | Action | Saved, the suggestions, Group or Not now | Saved, the suggestions, Group or Not now | No | `paying/smartos.md` | To do | `web:pages/Saved#SavedCard` `phone:chat/saved_accounts#SavedAccountsPage` `api:POST /v1/saved/suggestions/dismiss` `api:POST /v1/me/saved/suggestions/dismiss` |
| Add something new: an account, phone, email or address | Action | The Smarto, Add something new | The Smarto, Add something new | Type "/smarto add ade Opay 9128940507" | `paying/smartos.md` | To do | `web:pages/SmartoCard#AddToSmartoSheet` `web:pages/SmartoCard#DetailForm` `phone:chat/smarto_sheets#SmartoDetailSheet` `api:PUT /v1/saved/{id}/parts` `api:PUT /v1/me/saved/{id}/parts` |
| Add something saved already | Action | The Smarto, Something saved already | The Smarto, Add a part | Type "add @adeyemi-opay to @adeyemi" | `paying/smartos.md` | To do | `web:pages/SavedSmart#SmartSheet` `phone:chat/saved_smart#SmartoSheet` `api:PUT /v1/saved/{id}/parts` `api:PUT /v1/me/saved/{id}/parts` |
| Make one account or phone the main one | Action | The Smarto, Make main | The Smarto, Make main | Type "make @adeyemi-opay main" | `paying/smartos.md` | To do | `web:pages/SavedSmart#SmartSheet` `phone:chat/saved_smart#SmartoSheet` `api:PUT /v1/saved/{id}/parts` `api:PUT /v1/me/saved/{id}/parts` |
| Rename the label of one part | Action | The Smarto, Rename | The Smarto, Rename label | Type "label @adeyemi-office as office" | `paying/smartos.md` | To do | `web:pages/SavedSmart#LabelSheet` `phone:chat/saved_smart#_LabelSheet` `api:PUT /v1/saved/{id}/parts` `api:PUT /v1/me/saved/{id}/parts` |
| Take a part out of a Smarto | Action | The Smarto, Remove | The Smarto, Remove from it | Type "remove @adeyemi-opay from @adeyemi" | `paying/smartos.md` | To do | `web:pages/SavedSmart#SmartSheet` `phone:chat/saved_smart#SmartoSheet` `phone:chat/saved_smart#offerNameBack` `api:PUT /v1/saved/{id}/parts` `api:PUT /v1/me/saved/{id}/parts` |
| Change the name of a Smarto | Action | The Smarto, Change the name | The Smarto, Change the name | Type "/smarto edit ade" | `paying/smartos.md` | To do | `web:pages/SavedSmart#NameSheet` `phone:chat/saved_smart#_SmartoNameSheet` `api:PUT /v1/saved/{id}` `api:PUT /v1/me/saved/{id}` |
| Ungroup a Smarto, keeping its parts saved | Action | The Smarto, Ungroup | The Smarto, Ungroup | Type "ungroup @adeyemi" or "/smarto delete ade" | `paying/smartos.md` | To do | `web:pages/SavedSmart#SmartSheet` `phone:chat/saved_smart#SmartoSheet` `api:POST /v1/saved/{id}/ungroup` `api:POST /v1/me/saved/{id}/ungroup` |
| Use a Smarto from its card: pay, buy airtime, deliver or invoice | Action | The card in the Taskiem chat, its buttons | The card in the Taskiem chat, its buttons | Name it, like "send 5k to @ade" | `paying/smartos.md` | To do | `web:pages/SmartoCard#AddToSmartoSheet` `phone:chat/saved_smart#SmartoSheet` `api/saved_smarto_chat.go` |
| At most 20 parts in a Smarto, and 5 of one kind | Limit | The Smarto | The Smarto | Taskiem says so | `paying/smartos.md` | To do | `web:pages/SavedSmart#SmartSheet` `api:PUT /v1/saved/{id}/parts` |
| A label is at most 20 letters | Limit | The Smarto, Rename | The Smarto, Rename label | Taskiem says so | `paying/smartos.md` | To do | `web:pages/SavedSmart#LabelSheet` `phone:chat/saved_smart#_LabelSheet` |

## Belonging to other pages

Parts found beside paying whose help is on another area's page.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Paid to your bank: the payouts of each payment company | Screen | Money, Paid to your bank | Money, Payouts | No | `money/paid-to-your-bank.md` | Written | `route:/money/payouts` `phone:chat/payouts_page#PayoutsPage` |
| One payout and the sales in it | Screen | Paid to your bank, tap a payout | Payouts, tap a payout | No | `money/paid-to-your-bank.md` | Written | `route:/money/payouts/:id` `phone:chat/payouts_page#PayoutPage` |
| A message to send the payment company about money that did not arrive | Action | The payout, Copy message | The payout, Copy message | No | `money/paid-to-your-bank.md` | Written | `phone:chat/payouts_page#AskCompany` `route:/money/payouts/:id` |
| A day of sales on your terminals | Screen | Paid to your bank, tap a day | Payouts, tap a day | No | `money/paid-to-your-bank.md` | Written | `route:/money/payouts/terminals/:day` |
| One sale on a terminal | Screen | The day, tap a sale | The day, tap a sale | No | `money/paid-to-your-bank.md` | Written | `route:/money/payouts/sales/:entry` |
| Payments: receive money with Taskiem | Screen | Settings, Payments | No | No | `money/receive-money.md` | Written | `route:/settings/payments` |
| Undo a payment matched to an order | Action | The order, Money matched, Undo the match | The order, Money, Undo the match | Undo on "Matched to order", if it was matched from a card | `money/match-money-to-orders.md` | Written | `api:POST /v1/money/order-payments/{id}/undo` |
| Forget a payer Taskiem remembers for a customer | Action | The invoice, Forget this payer | The invoice, Forget this payer | No | `invoices/match-money-to-invoices.md` | Written | `api:DELETE /v1/money/payers/{id}` |
| Read handwriting with AI (owners only) | Setting | Settings, reading photos with AI | Settings, For everyone here | No | `settings/reading-photos.md` | To do | `web:pages/AIPhotoReading#AIPhotoReadingSwitch` `api:PUT /v1/settings/ai-photo-reading` `api:POST /v1/photo-text` |
| At most 30 photos an hour read with AI for one person | Limit | From a photo | Fill from a photo | No | `settings/reading-photos.md` | To do | `api:POST /v1/photo-text` |
| Payment on a form: none, when they order or book, or after you accept | Setting | The page's form, Payment | No | No | `shop/form-payments.md` | Written | `web:pages/StorefrontForms#PaymentOptions` |
| Paystack, or Payments connection: which account takes a form's payments | Setting | The page's form, Payment | No | Paystack can be connected: type `connect paystack` | `shop/form-payments.md` | Written | `web:pages/StorefrontForms#PaymentsConnection` |
| Deposit (per cent) | Setting | The page's form, Payment | No | No | `shop/form-payments.md` | Written | `web:pages/StorefrontForms#PaymentOptions` |
| Keep the deposit when a customer cancels a paid booking | Setting | The page's booking form, Payment | No | No | `shop/form-payments.md` | Written | `web:pages/StorefrontForms#PaymentOptions` |
| Paying when ordering or booking needs a verified business and a plan that includes it | Limit | The page's form, when saved | No | No | `shop/form-payments.md` | Written | `api/moderation.go` `engine/billing/service.go` |
| A customer pays on their order's or booking's page, by card or by transfer to a one-time account number | Action | The customer's order page | The same page, in the browser | No | `shop/form-payments.md` | Written | `engine/publicweb/ordertransfer.go` `engine/publicweb/status.go` |
| How long a customer has to pay: a day after you accept; 30 minutes when paying first, an hour for an order once an account number is asked for | Limit | The customer's order page | The same page, in the browser | No | `shop/form-payments.md` | Written | `engine/storefront/orders.go` |
| The rest after a deposit is not asked for or recorded | Limit | The order, "Money matched" | The order | No | `shop/form-payments.md` | Written | `templates/library/storefront-order.json` `templates/library/storefront-booking.json` |
| `turn on orders` turns on the order and booking forms, and keeps the settings of one set up before | Action | No | No | Type `turn on orders` | `shop/form-payments.md` | Written | `api/chat_publish.go` |
| Pay within a day; payment received; the link expired; not paid in full in time | Message | No | No | To the customer: SMS, email or their chat | `shop/form-payments.md` | Written | `engine/lang/messages/en.json` |
| Send back what was part paid: an order closed before it was paid in full | Message | Notifications | Notifications | To the business: its chat with Taskiem | `shop/form-payments.md` | Written | `engine/lang/messages/en.json` `engine/storefront/orders.go` |
| Saved addresses: where your own orders are delivered | Screen | You, Your addresses | You, Saved addresses | No | `you/saved-addresses.md` | To do | `phone:chat/addresses#SavedAddressesPage` |
| When is it due: pick the day, and the end of the day or a time | Action | New invoice, Due date | New invoice, When is it due? | Add "by Friday 5pm" to a message with one amount | `invoices/send-an-invoice.md` | Written | `phone:chat/due_when#DueByChips` `phone:chat/due_when#_DueSheet` `phone:chat/due_when#_ClockSheet` |
| What this code starts: scan a code and choose what it opens or runs | Screen | No | Home, Scan a code | No | `chat/scan-a-code.md` | To do | `phone:chat/scan_start#ScanOffersScreen` `phone:chat/scan_start#_ScanOffersScreenOpen` |
