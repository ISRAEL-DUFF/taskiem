# Chat: everything in it

The home and Today screens, the list of chats, your own conversation with Taskiem (in the app, on the web, and on WhatsApp, Telegram and Slack), its words, menus, tools and cards, the box you write in, files, search and scanning.

## Home and Today

The first screen of the day: money, what needs you, and what ran.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Home (Today, on the phone) | Screen | Home | Today, the second tab | No | `chat/home-and-today.md` | To do | `route:/home` `web:pages/Home#Home` `phone:chat/today_tab#TodayTab` |
| The app's tabs: Chats, Today, Wallet, and one for your work | Screen | The bar along the bottom, on a small screen | The bar along the bottom | No | `chat/home-and-today.md` | To do | `phone:main#_Home` `phone:screens/home_tabs#_Tab` |
| Money in today, against a usual day | Screen | Home, the money card (today's money only) | Today, Money in today | Type "how did we do today" | `chat/home-and-today.md` | To do | `web:pages/Home#Home` `phone:chat/today_tab#TodayTab` `chat:sales.today` |
| Orders today, and how many wait for you | Screen | Home, At a glance, Orders today | Today, Orders | Type "orders" | `chat/home-and-today.md` | To do | `web:pages/Home#Home` `phone:chat/today_tab#TodayTab` |
| Best hour today | Screen | No | Today, Best hour | No | `chat/home-and-today.md` | To do | `phone:chat/today_tab#TodayTab` |
| Jobs done this week, and any that need a look | Screen | Home, At a glance, Jobs done this week | Today, Jobs this week | Type "status" | `chat/home-and-today.md` | To do | `web:pages/Home#Home` `phone:chat/today_tab#TodayTab` |
| Working for you: how many workflows are live | Screen | Home, At a glance, Working for you | Today, Working for you | No | `chat/home-and-today.md` | To do | `web:pages/Home#Home` `phone:chat/today_tab#TodayTab` |
| What would you like to do? | Action | Home, What would you like to do? | Today, What would you like to do?, four topics and More | Type "help" | `chat/home-and-today.md` | To do | `web:pages/Home#Home` `web:pages/ChatMenu#MenuCard` `phone:chat/today_tab#TodayTab` `api:POST /v1/chat/actions/{id}/run` |
| The answer to something you pressed on Home | Screen | Home, a sheet with the answer | Today, a sheet with the answer | No | `chat/home-and-today.md` | To do | `web:pages/ChatMenu#ActionAnswer` `phone:chat/today_tab#TodayTab` |
| Needs you | Screen | Home, Needs you | Today, Needs you | Type "approvals" | `chat/home-and-today.md` | To do | `web:pages/Home#Home` `phone:chat/today_tab#TodayTab` |
| Approve from Home | Action | Home, Needs you, Approve | Today, Needs you, Approve | Press Approve on the message | `chat/home-and-today.md` | To do | `web:pages/Home#Home` `phone:chat/today_tab#TodayTab` `phone:chat/approve#ApproveSheet` |
| A form waiting for you to fill in | Action | Home, Needs you, Fill in | Today, Needs you | No | `chat/home-and-today.md` | To do | `web:pages/Home#Home` `phone:chat/today_tab#TodayTab` |
| Money to match, from Home | Action | Home, Needs you, Match | Today, Needs you, Match | No | `chat/home-and-today.md` | To do | `web:pages/Home#Home` `phone:chat/today_tab#TodayTab` |
| An order or refund waiting for you, from Home | Action | Home, Needs you, Open | Today, Needs you | No | `chat/home-and-today.md` | To do | `web:pages/Home#Home` `phone:chat/today_tab#TodayTab` |
| Activity: the last things that ran | Screen | Home, Activity, See all | Today, Activity | Type "status" | `chat/home-and-today.md` | To do | `web:pages/Home#Home` `phone:chat/today_tab#TodayTab` |
| Finish setting up | Screen | Home, Finish setting up | Today, Finish setting up | No | `chat/home-and-today.md` | To do | `web:pages/Home#Home` `phone:chat/today_tab#TodayTab` |
| Running for you: your live workflows | Screen | Home, Running for you | Today, Running for you | No | `chat/home-and-today.md` | To do | `web:pages/Home#Home` `phone:chat/today_tab#TodayTab` |
| Voice on Today: sales by voice, notes to sort and notes waiting to send | Screen | No | Today, Voice | No | `chat/home-and-today.md` | To do | `phone:chat/today_tab#TodayTab` |
| Your team on Today: who is clocked in, and your tasks | Screen | No | Today, Your team | Type "my tasks" | `chat/home-and-today.md` | To do | `phone:chat/today_tab#TodayTab` |
| Your pages on Today | Screen | No (Your pages is in the menu) | Today, Your pages | No | `chat/home-and-today.md` | To do | `phone:chat/today_tab#TodayTab` |
| Wallet and Transactions, from Today | Screen | No (Money is in the menu) | Today, Wallet and Transactions | No | `chat/home-and-today.md` | To do | `phone:chat/today_tab#TodayTab` |
| Offline: what was kept on this phone | Message | No | A strip at the top of a tab | No | `chat/home-and-today.md` | To do | `phone:main#_Home` `phone:chat/chats#ChatsScreen` |

## Search

Finding anything in the business, and finding words in one chat.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Search everything | Screen | Home or Chat, Search everything | Chats or Today, Search everything | No | `chat/search.md` | To do | `route:/search` `phone:main#_Home` |
| Search one kind: Actions, Chats, Products, Services, Invoices, Orders, Customers or Saved | Setting | Search, Kinds | Search, Kinds | No | `chat/search.md` | To do | `route:/search` `mobile/lib/chat/search_everywhere.dart` |
| Do something from search, such as "add rider" | Action | Search, Actions | Search, Actions | No | `chat/search.md` | To do | `route:/search` `mobile/lib/chat/search_everywhere.dart` `api:POST /v1/chat/actions/{id}/run` |
| Open a page from search: Wallet, Money or Transactions | Action | No | Search, Pages | No | `chat/search.md` | To do | `mobile/lib/chat/search_everywhere.dart` |
| Search messages in one chat | Action | A chat, its menu, Search messages | A chat's Contact info, Search | No | `chat/search.md` | To do | `phone:chat/search#ChatSearchScreen` `web/src/pages/ChatSearch.tsx` |
| Go to a day in a chat | Action | Search messages, Search by date | Search messages, Go to a day | No | `chat/search.md` | To do | `phone:chat/search#ChatSearchScreen` `web/src/pages/ChatSearch.tsx` |
| Search chats, messages and businesses | Action | Chat, the search box | Chats, Search | No | `chat/search.md` | To do | `route:/chat` `phone:chat/chats#ChatsScreen` |
| Searching needs a connection for invoices, orders, customers and saved things | Limit | Search | Search | No | `chat/search.md` | To do | `route:/search` `mobile/lib/chat/search_everywhere.dart` |

## Your chats

The list of your chats: Taskiem, the businesses you are linked with, and your customers.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Chats | Screen | Chat | Chats, the first tab | No | `chat/your-chats.md` | To do | `route:/chat` `phone:chat/chats#ChatsScreen` |
| Show All, Unread, Starred or Archived chats | Setting | Chat, Show | Chats, Show | No | `chat/your-chats.md` | To do | `route:/chat` `phone:chat/chats#ChatsScreen` |
| Starred messages from every chat | Screen | Chat, Starred | Chats, Starred | No | `chat/your-chats.md` | To do | `route:/chat` `phone:chat/chats#ChatsScreen` |
| Asks to link: Accept or Decline | Action | Chat, Asks to link | Chats, Asks to link | Type `links`, then tap "Accept" or "Decline" | `linked/linking-with-a-business.md` | Written | `route:/chat` `phone:chat/chats#_Asked` |
| Block a business that asks to link | Action | Chat, Asks to link, Block | Chats, Asks to link, the row's menu, Block | Type `links`, then tap "Block" | `linked/linking-with-a-business.md` | Written | `route:/chat` `phone:chat/chats#_Asked` |
| Waiting for an answer: requests you sent | Screen | Chat, Waiting for an answer | Chats, Waiting for an answer | No | `linked/linking-with-a-business.md` | Written | `route:/chat` `phone:chat/chats#ChatsScreen` |
| Withdraw a request you sent | Action | Chat, the search box, "Cancel request"; Linked businesses, "Withdraw request"; Find a business, "Withdraw" | Chats, the search box, "Cancel request"; Linked businesses, the business, "Withdraw request"; Find a business, "Withdraw" | No | `linked/linking-with-a-business.md` | Written | `route:/chat` `phone:chat/chats#ChatsScreen` |
| Find a business to link with | Action | Chat, Find a business | Chats, Find a business | Type `who sells rice` or `find business rice` | `linked/finding-businesses.md` | Written | `route:/chat` `phone:chat/chats#ChatsScreen` |
| Ask a business to link, and say how you trade with them | Action | Chat, the search box, "Request link" | Chats, the search box, "Request link" | Type `link Dangote`, then pick how you trade | `linked/linking-with-a-business.md` | Written | `phone:chat/chats#_RequestForm` `route:/chat` |
| Ask to link with a business you only have the phone number or page address of | Action | Chat, the search box, "Send request" (a phone number only) | Chats, the search box, "Send request" (a phone number only) | Type `link 0803 123 4567`, or `link` and the page address | `linked/linking-with-a-business.md` | Written | `route:/chat` `phone:chat/chats#_RequestForm` |
| Let other businesses find you | Setting | Linked businesses, Let other businesses find us | Chats, Let them find me | Type `find us` or `hide us` | `linked/finding-businesses.md` | Written | `phone:chat/chats#ChatsScreen` `route:/chat` |
| Sound for new orders and payments | Setting | Chat, the menu | Chats, the menu | No | `chat/your-chats.md` | To do | `route:/chat` `phone:chat/chats#ChatsScreen` |
| More about the chats: Linked businesses, Your business in Explore, Settings | Action | Chat, the menu | Chats, the menu | No | `chat/your-chats.md` | To do | `route:/chat` `phone:chat/chats#ChatsScreen` |
| Customers, in the list of chats | Screen | Chat, "Customers" | Chats, "Customers" | No | `orders/customer-chats.md` | Written | `route:/chat` `phone:chat/chats#ChatsScreen` |
| A message you started and did not send (Draft) | Screen | Chat, the row | Chats, the row | No | `chat/your-chats.md` | To do | `route:/chat` `phone:chat/chats#ChatsScreen` |
| Contact info: a business you chat with | Screen | The chat, the business's picture, or the three dots, Contact info | The chat, the business's picture, or the three dots, Contact info | No | `linked/chatting-with-a-business.md` | Written | `phone:chat/contact#ContactInfoScreen` |
| Pin or unpin a chat | Action | A chat's Contact info, or the three dots, Pin | A chat's Contact info, or the three dots, Pin | No | `linked/chatting-with-a-business.md` | Written | `phone:chat/contact#ContactInfoScreen` `api:PUT /v1/link-chats/{link}` |
| Mute notifications from a chat | Setting | A chat's Contact info, Mute notifications | A chat's Contact info, Mute notifications | No | `linked/chatting-with-a-business.md` | Written | `phone:chat/contact#ContactInfoScreen` `api:PUT /v1/link-chats/{link}` |
| Archive or unarchive a chat | Action | A chat's Contact info, Archive this chat | A chat's Contact info, Archive this chat | No | `linked/chatting-with-a-business.md` | Written | `phone:chat/contact#ContactInfoScreen` `api:PUT /v1/link-chats/{link}` |
| Media and files in a chat | Screen | A chat's Contact info | A chat's Contact info, Media and files | No | `linked/chatting-with-a-business.md` | Written | `phone:chat/contact#ContactInfoScreen` |
| End the link with a business | Action | A chat's Contact info; Linked businesses | A chat's Contact info, End link | No | `linked/linking-with-a-business.md` | Written | `phone:chat/contact#ContactInfoScreen` |
| Messages about an invoice, a bill or an order, and your reply | Action | The document's page, Messages about it | The document's page, Messages about it | No | `linked/chatting-with-a-business.md` | Written | `phone:chat/doc_thread#DocThread` |

## Talking to Taskiem

Your own conversation with Taskiem: say it in your words, answer its questions, and undo.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Your conversation with Taskiem | Screen | Chat, Taskiem | Chats, Taskiem | WhatsApp, Telegram or Slack: write to Taskiem | `chat/talking-to-taskiem.md` | To do | `phone:chat/taskiem#TaskiemScreen` `route:/chat` `api:POST /v1/taskiem-chat` |
| Ask Taskiem in your own words | Action | Chat, Taskiem, Ask Taskiem | Chats, Taskiem, Ask Taskiem | Type what you want | `chat/talking-to-taskiem.md` | To do | `phone:chat/taskiem#TaskiemScreen` `web:pages/ChatComposer#ComposerView` `api:POST /v1/taskiem-chat` |
| Answer Yes or No before anything is saved | Action | Taskiem's message, its buttons | Taskiem's message, its buttons | Type "yes" or "no" | `chat/talking-to-taskiem.md` | To do | `api:POST /v1/taskiem-chat` `api/whatsapp_chat.go` |
| Shall I do it?, with Change to put a detail right | Action | Taskiem's message, Change | Taskiem's message, Change | Press Change; send "same" to keep a value | `chat/talking-to-taskiem.md` | To do | `api:POST /v1/taskiem-chat` `api/chat_menus.go` |
| Choose which one you meant | Action | Taskiem's message, its choices | Taskiem's message, its choices | Reply with a number, or type it | `chat/talking-to-taskiem.md` | To do | `api:POST /v1/taskiem-chat` `api/chat_menus.go` |
| Open the form, filled in from your words | Action | Chat, Taskiem, over the box | No (send the words; Taskiem asks) | A link to the form comes back | `chat/talking-to-taskiem.md` | To do | `api:POST /v1/chat-tools/request` `web/src/pages/RequestChip.tsx` |
| Send Taskiem a voice note | Action | Chat, Taskiem, the microphone | Chats, Taskiem, the microphone | Send a voice note on WhatsApp or Telegram | `voice/voice-notes.md` | To do | `api:POST /v1/taskiem-chat/files` `phone:chat/taskiem#TaskiemScreen` |
| Delete the recording of your voice note | Action | The voice note's menu, Delete the recording | The voice note's menu, Delete the recording | No | `voice/recordings.md` | To do | `api:DELETE /v1/taskiem-chat/{id}/recording` `phone:chat/taskiem#TaskiemScreen` |
| Send Taskiem a photo of a product, with its name and price | Action | Chat, Taskiem, the clip | Chats, Taskiem, the clip | Send a photo with a caption like "add product Jollof rice 2000" | `chat/talking-to-taskiem.md` | To do | `api:POST /v1/taskiem-chat/files` `phone:chat/taskiem#TaskiemScreen` |
| Save something you said, by a name | Action | The message's menu, Save as… | The message's menu, Save as… | Type "save mum: GTBank 0123456789" | `paying/saved-things.md` | Written | `web/src/pages/TaskiemChat.tsx` `phone:chat/taskiem#TaskiemScreen` |
| Messages from WhatsApp, Telegram and Slack show here too | Screen | Chat, Taskiem, "Sent on" | Chats, Taskiem, "on WhatsApp" | No | `chat/talking-to-taskiem.md` | To do | `phone:chat/taskiem#TaskiemScreen` `api/chat_history.go` |
| What you changed with a tool, told as a line | Message | Chat, Taskiem | Chats, Taskiem | WhatsApp or Telegram, when Changes you make is on | `chat/talking-to-taskiem.md` | To do | `api:POST /v1/chat-diary` `api/chat_diary.go` |
| Connect a service from the chat | Action | The link's page | Connect, a sheet | Type "connect" and the service's name | `building/connect-each-service.md` | To do | `phone:chat/connect#ConnectSheet` |
| Bring a list in from an Excel or CSV file | Action | No (Tables, Import) | No (share an Excel or CSV file to Taskiem for results) | Send the file on WhatsApp or Telegram | `chat/talking-to-taskiem.md` | To do | `api/chat_tables_files.go` |
| A message is at most 4,000 letters | Limit | Chat, Taskiem | Chats, Taskiem | No | `chat/talking-to-taskiem.md` | To do | `api:POST /v1/taskiem-chat` `api/chat_history.go` |
| "Slow down: a moment between messages" | Limit | Chat, Taskiem | Chats, Taskiem | "You are sending messages too quickly" | `chat/talking-to-taskiem.md` | To do | `api:POST /v1/taskiem-chat` `api/chat_history.go` |
| A question waits 30 minutes for your answer | Limit | Chat, Taskiem | Chats, Taskiem | Any question from Taskiem | `chat/talking-to-taskiem.md` | To do | `api/whatsapp_chat.go` |
| Taskiem remembers the last 15 minutes, at most 10 messages, when it reads what you mean | Limit | Chat, Taskiem | Chats, Taskiem | Any message | `chat/talking-to-taskiem.md` | To do | `api/chat_window.go` |
| Your conversation is kept for 90 days, unless your Taskiem says otherwise | Limit | Chat, Taskiem | Chats, Taskiem | No | `chat/talking-to-taskiem.md` | To do | `api/chat_history.go` |
| An Excel or CSV file sent in chat is at most 2 MB | Limit | No | No | Send the file on WhatsApp or Telegram | `chat/talking-to-taskiem.md` | To do | `api/chat_tables_files.go` |
| Slack cannot take files yet | Limit | No | No | Send a file on Slack | `chat/talking-to-taskiem.md` | To do | `api/chat_tables_files.go` |
| A chat silent for a long time rests until you prove it is you | Limit | Account, Link again | Settings, Chats you work from | Type your PIN, or link it again | `settings/link-whatsapp.md` | To do | `api/chat_dormant.go` |

## Words that work everywhere

The words Taskiem knows in every topic, in the app and on WhatsApp, Telegram and Slack.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| See what you can do: the topics | Action | Chat, Taskiem | Chats, Taskiem | Type "help", "menu", "topics", "hi" or "hello" | `chat/words-that-work.md` | To do | `api/chat_menus.go` |
| See one topic's menu | Action | Chat, Taskiem | Chats, Taskiem | Type "help" and the topic, like "help stock", or the topic's word | `chat/words-that-work.md` | To do | `api/chat_menus.go` |
| See every command as a list | Action | Chat, Taskiem | Chats, Taskiem | Type "help all" | `chat/words-that-work.md` | To do | `api/chat_menus.go` `api/whatsapp_chat.go` |
| Agree to what Taskiem asks | Action | Yes, on the message | Yes, on the message | Type "yes", "y", "confirm" or "go" | `chat/words-that-work.md` | To do | `api/whatsapp_chat.go` |
| Say no to what Taskiem asks | Action | No, on the message | No, on the message | Type "no" or "n" | `chat/words-that-work.md` | To do | `api/whatsapp_chat.go` |
| Stop what is in progress | Action | Chat, Taskiem | Chats, Taskiem | Type "cancel" or "stop" | `chat/words-that-work.md` | To do | `api/whatsapp_chat.go` |
| Leave a question out | Action | Chat, Taskiem | Chats, Taskiem | Type "skip" where the question offers it | `chat/words-that-work.md` | To do | `api/chat_menus.go` |
| Ask how to undo | Action | Chat, Taskiem; the record's page | Chats, Taskiem; the record's page | Type "undo": it says where to undo it | `chat/words-that-work.md` | To do | `api/whatsapp_chat.go` |
| What ran, and what failed today | Action | Activity | Today, Activity | Type "status" or "what failed today" | `chat/words-that-work.md` | To do | `api/whatsapp_chat.go` `chat:auto.status` |
| Requests waiting for you | Action | Approvals | Today, Needs you | Type "approvals" | `chat/words-that-work.md` | To do | `api/whatsapp_chat.go` `chat:staff.approvals` |
| Links to your tools | Action | Chat, Taskiem, Tools | Chats, Taskiem, Tools | Type "tools" or "/" and a tool, like "/products" | `chat/words-that-work.md` | To do | `api/chat_tool_requests.go` |
| Work in another business | Action | Switch to | Switch to | Type "switch" and its name | `settings/switching.md` | To do | `api/whatsapp_chat.go` `chat:account.switch` |
| Change the language Taskiem answers in | Action | No | No | Type "language" and its name | `settings/languages.md` | To do | `api/languages.go` `chat:account.lang` |
| Get a link to sign in on the web | Action | No | No | Type "sign in", "log in" or "web link" | `settings/signing-in.md` | To do | `api/chat_signin.go` `chat:account.signin` |
| Set or change your password | Action | Account, Password | Sign in on a new phone, Set a password | Type "password" | `settings/forgotten-password.md` | To do | `api/chat_signin.go` |
| Sign out of the web everywhere | Action | No | No | Type "sign out everywhere" | `settings/signing-in.md` | To do | `api/chat_signin.go` |
| Set your PIN | Action | Account, Your PIN | Settings, PIN | Type "pin" | `settings/passkeys-and-codes.md` | To do | `api/whatsapp_pin.go` |
| Add your email | Action | Account, Add your email | Settings, Add your email | Type "email" and the address | `settings/your-account.md` | To do | `api/chat_doors.go` |
| See your plan | Action | Settings, Billing | No | Type "plan" | `settings/billing.md` | To do | `chat:account.plan` `api/chat_doors.go` |
| Pay for Taskiem | Action | Settings, Billing, Pay now | No | Type "pay" | `settings/billing.md` | To do | `api/chat_doors.go` |
| Start a business | Action | Switch to, Start something | Switch to, Start a business or workflows | Type "sign up" or "new business" | `settings/signing-up.md` | To do | `api/chat_signup.go` |
| Clock in and out | Action | Chat, Taskiem, Tools, Clock in or Clock out | Chats, Taskiem, Tools, Clock in or Clock out | Type "in" or "out" | `team/clock-in-and-out.md` | To do | `phone:chat/taskiem#TaskiemScreen` `api/whatsapp_chat.go` |
| Invite someone to the business | Action | Members, Invite a colleague | Team, Add staff | Type "invite", their name, phone and role | `team/add-staff.md` | To do | `api/chat_invites.go` |
| Use a saved thing in what you type | Action | Chat, Taskiem, "@" | Chats, Taskiem, "@" | Type "@" and its name, like "@mum" | `paying/saved-things.md` | Written | `api/chat_menus.go` `phone:chat/taskiem#TaskiemScreen` |
| Message a linked business from Taskiem | Action | Chat, the business | Chats, the business | Type "... @Dangote" and your message | `linked/chatting-with-a-business.md` | Written | `api/chat_direct.go` |

## Menus

Pressing instead of typing: the topics, and what each one can do.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| The topics' menu | Screen | Chat, Taskiem, Tools, What would you like to do?; Home, What would you like to do? | Chats, Taskiem, Tools, Ask Taskiem; Today | Type "help" | `chat/menus.md` | To do | `web:pages/ChatMenu#MenuCard` `phone:chat/taskiem#TaskiemScreen` |
| All topics | Action | The menu, All topics | The menu, All topics | Press More | `chat/menus.md` | To do | `web:pages/ChatMenu#MenuCard` `phone:chat/taskiem#TaskiemScreen` |
| Do something from a menu | Action | A topic's menu, a row | A topic's menu, a row | Press the row, or reply with its number | `chat/menus.md` | To do | `web:pages/ChatMenu#MenuCard` `api:POST /v1/chat/actions/{id}/run` `phone:chat/taskiem#TaskiemScreen` |
| Fill in a menu's form | Action | A topic's menu, a form | A topic's menu, a form | Answer its questions one at a time | `chat/menus.md` | To do | `web:pages/ChatMenu#CommandForm` `phone:chat/taskiem#TaskiemScreen` `api:POST /v1/chat/actions/{id}/run` |
| Close a menu | Action | The menu, Close this menu | The menu, Close this menu | Type "cancel" | `chat/menus.md` | To do | `api:POST /v1/taskiem-chat/menus/{id}/close` `web:pages/ChatMenu#MenuCard` |
| "Next time you can type" | Message | Chat, Taskiem | Chats, Taskiem | WhatsApp, Telegram or Slack | `chat/menus.md` | To do | `api/chat_menus.go` |
| "That isn't something you can do here", when your role may not | Limit | Chat, Taskiem | Chats, Taskiem | WhatsApp, Telegram or Slack | `chat/menus.md` | To do | `api/chat_menus.go` |
| Topic: Sales | Screen | The menu, Sales | The menu, Sales | Type "sales", "sell" or "selling" | `chat/menus.md` | To do | `api/chat_actions.go` |
| Topic: Stock | Screen | The menu, Stock | The menu, Stock | Type "help stock" or "inventory" | `chat/menus.md` | To do | `api/chat_actions.go` |
| Topic: Products | Screen | The menu, Products | The menu, Products | Type "products" or "services" | `chat/menus.md` | To do | `api/chat_actions.go` |
| Topic: Your page | Screen | The menu, Your page | The menu, Your page | Type "page" or "shop" | `chat/menus.md` | To do | `api/chat_actions.go` |
| Topic: Orders | Screen | The menu, Orders | The menu, Orders | Type "help orders" | `chat/menus.md` | To do | `api/chat_actions.go` |
| Topic: Riders | Screen | The menu, Riders | The menu, Riders | Type "help riders" or "dispatch" | `chat/menus.md` | To do | `api/chat_actions.go` |
| Topic: Bookings | Screen | The menu, Bookings | The menu, Bookings | Type "help bookings" or "appointments" | `chat/menus.md` | To do | `api/chat_actions.go` |
| Topic: Suppliers | Screen | The menu, Suppliers | The menu, Suppliers | Type "help suppliers" or "buying" | `chat/menus.md` | To do | `api/chat_actions.go` |
| Topic: Money | Screen | The menu, Money | The menu, Money | Type "money" or "expenses" | `chat/menus.md` | To do | `api/chat_actions.go` |
| Topic: Pay | Screen | The menu, Pay | The menu, Pay | Type "help pay", "payments" or "transfers" | `chat/menus.md` | To do | `api/chat_actions.go` |
| Topic: Debtors | Screen | The menu, Debtors | The menu, Debtors | Type "debts", "debtors" or "credit" | `chat/menus.md` | To do | `api/chat_actions.go` |
| Topic: Staff and tasks | Screen | The menu, Staff and tasks | The menu, Staff and tasks | Type "staff", "tasks" or "team" | `chat/menus.md` | To do | `api/chat_actions.go` |
| Topic: Your lists | Screen | The menu, Your lists | The menu, Your lists | Type "lists", or "help tables" | `chat/menus.md` | To do | `api/chat_actions.go` |
| Topic: Automations | Screen | The menu, Automations | The menu, Automations | Type "automations" or "workflows" | `chat/menus.md` | To do | `api/chat_actions.go` |
| Topic: Smarto | Screen | The menu, Smarto | The menu, Smarto | Type "smarto" or "smartos" | `chat/menus.md` | To do | `api/chat_actions.go` |
| Topic: Saved things | Screen | The menu, Saved things | The menu, Saved things | Type "saved" | `chat/menus.md` | To do | `api/chat_actions.go` |
| Topic: School | Screen | The menu, School | The menu, School | Type "school", "students" or "fees" | `chat/menus.md` | To do | `api/chat_actions.go` |
| Topic: Your account | Screen | The menu, Your account | The menu, Your account | Type "account" or "settings" | `chat/menus.md` | To do | `api/chat_actions.go` |

## Tools in the chat

Selling, checking stock, sending an invoice and more, over the chat.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Tools | Screen | A chat, Open tools | A chat, Tools | Type "tools" | `chat/tools.md` | To do | `web:pages/ChatTools#ToolSheet` `phone:chat/tool_sheet#ToolSheet` `phone:chat/taskiem#TaskiemScreen` `api/chat_tool_requests.go` |
| Open a tool by its word | Action | Type "/" and its name | Type "/" and its name | Type "/" and its name, like "/stock" | `chat/tools.md` | To do | `web:pages/ChatComposer#ComposerView` `phone:chat/taskiem#TaskiemScreen` `api/chat_tool_requests.go` |
| The tools you opened last | Screen | Tools, Recent | Tools, the first ones | No | `chat/tools.md` | To do | `web/src/pages/ChatTools.tsx` `mobile/lib/chat/tools_tray.dart` |
| Search inside a tool | Action | A tool's sheet, Search | A tool's sheet, Search; or type in the message box | No | `chat/tools.md` | To do | `web:pages/ChatTools#ToolSheet` `phone:chat/tool_sheet#ToolSheet` |
| Show only some of a tool's things, such as Low stock or Hidden | Setting | A tool's sheet, Show | A tool's sheet, Show | No | `chat/tools.md` | To do | `web:pages/ChatTools#ToolSheet` `phone:chat/tool_sheet#ToolSheet` |
| Tool: Sell | Screen | Taskiem chat, "Open tools", Sell | Orders, "+", "Record a sale"; or Tools, Sell | Type `/sell` | `stock/recording-sales.md` | Written | `web:pages/ChatTools#ToolSheet` `phone:chat/tool_sheet#ToolSheet` `chat:sales.sell` |
| Tool: Handover | Screen | Tools, Handover | Tools, Handover | Type "/handover" | `team/hand-a-shift-over.md` | To do | `web:pages/ChatTools#ToolSheet` `phone:chat/tool_sheet#ToolSheet` `chat:sales.handover` |
| Tool: Availability (for riders and businesses that deliver for others) | Screen | Tools, Availability | Tools, Availability | No | `desk/for-riders.md` | To do | `web/src/lib/tools.ts` `phone:chat/tool_sheet#ToolSheet` `mobile/lib/chat/tools.dart` |
| Tool: Products | Screen | Tools, Products | Tools, Products | Type "/products" | `shop/products.md` | Written | `web:pages/ChatTools#ToolSheet` `phone:chat/tool_sheet#ToolSheet` |
| Tool: Services | Screen | Tools, Services; or Storefront, Bookings, "Services" | Tools, Services | Type "/services" | `shop/services.md` | Written | `web:pages/ChatTools#ToolSheet` `phone:chat/tool_sheet#ToolSheet` |
| Tool: Stock | Screen | Tools, Stock | Tools, Stock | Type "/stock" | `stock/items.md` | Written | `web:pages/ChatTools#ToolSheet` `phone:chat/tool_sheet#ToolSheet` |
| Tool: Price lists | Screen | Tools, Price lists | Tools, Price lists | Type `/prices` in the web chat with Taskiem | `stock/price-lists.md` | Written | `web:pages/ChatTools#ToolSheet` `phone:chat/tool_sheet#ToolSheet` `chat:products.prices` |
| Tool: Orders (orders from linked businesses only) | Screen | Tools, Orders, or type "/orders" | Tools, Orders | No | `orders/orders-page.md` | Written | `web:pages/ChatTools#ToolSheet` `phone:chat/tool_sheet#ToolSheet` |
| Tool: Tables | Screen | Tools, Tables | Tools, Tables | Type "/tables" | `chat/tools.md` | To do | `web:pages/ChatTools#ToolSheet` `phone:chat/tool_sheet#ToolSheet` |
| Tool: Your orders (to suppliers). For a supplier not on Taskiem it is for looking only | Screen | Tools, Your orders | Tools, Your orders | Type "/purchases" | `stock/orders-to-suppliers.md` | Written | `web:pages/ChatTools#ToolSheet` `phone:chat/tool_sheet#ToolSheet` |
| Tool: Bills | Screen | Tools, Bills | Tools, Bills | Type "/bills" | `paying/supplier-bills.md` | Written | `web:pages/ChatTools#ToolSheet` `phone:chat/tool_sheet#ToolSheet` `phone:chat/bills_page#BillsPage` `phone:chat/bills_page#_BillsPage` `chat:buying.bills` |
| Tool: Invoices | Screen | The Taskiem chat, Open tools, Invoices | The Taskiem chat, its tools, Invoices | Type "/invoices" | `invoices/send-an-invoice.md` | Written | `web:pages/ChatTools#ToolSheet` `phone:chat/tool_sheet#ToolSheet` `chat:money.invoices` |
| Send an invoice, from the chat's Money topic: asks who, how much and what for | Action | The Taskiem chat, type "money", Send an invoice | The Taskiem chat, type "money", Send an invoice | Type "money", then Send an invoice | `invoices/send-an-invoice.md` | Written | `chat:money.invoice` `api/chat_actions.go` |
| Tool: Money | Screen | Tools, Money | Tools, Money | Type "/money" | `money/money.md` | Written | `web:pages/ChatTools#ToolSheet` `phone:chat/tool_sheet#ToolSheet` `chat:money.week` |
| Tool: Customers, with your chat link and offers | Screen | Tools, "Customers" | Tools, "Customers" | No | `orders/customer-chats.md` | Written | `web:pages/CustomerChatSettings#CustomersSheet` `phone:chat/chat_link_page#_CustomersSheet` `phone:chat/tool_sheet#ToolSheet` `mobile/lib/chat/tools.dart` |
| School tools: Students, Record a payment, Debtors, Clearance | Screen | No (Schools, in the menu) | Tools | Type "tools" for the links | `schools/school-in-chat.md` | To do | `phone:chat/taskiem#TaskiemScreen` `api/chat_tool_requests.go` |
| Briefing: today's numbers again | Action | Tools, Briefing | Tools, Briefing | No | `chat/tools.md` | To do | `phone:chat/taskiem#TaskiemScreen` `web/src/pages/ChatStaff.tsx` |
| Tasks: to do, and given | Screen | Tools, Tasks | Tools, Tasks | Type "my tasks" | `team/do-and-follow-tasks.md` | To do | `phone:chat/taskiem#TaskiemScreen` `chat:staff.mine` |
| Add a ready-made tool | Action | No | Tools, Add a tool | No | `building/templates.md` | To do | `phone:chat/taskiem#TaskiemScreen` `mobile/lib/chat/recipes.dart` |
| A product's category | Setting | Tools, Products, a product, Category | Tools, Products, a product | No | `shop/products.md` | Written | `web:pages/ChatToolForms#CategoryField` |
| Add something to count | Action | Tools, Stock, Add something to count | No: open the Stock page and tap + | Type "add 20 yards of ankara fabric" | `stock/items.md` | Written | `web:pages/ChatToolForms#CountAdd` `phone:chat/tool_sheet#ToolSheet` `chat:stock.new` |
| Counted by: the stock item a product is counted by | Setting | Tools, Products, a product, Counted by | A product's form, Counted by | No | `stock/sizes-and-colours.md` | Written | `web:pages/ChatToolForms#CountedByForm` |
| Add or change a service | Action | Tools, Services, Add service | Tools, Services, Add service | Type "add service Haircut 30 2000" to add; no word changes one | `shop/services.md` | Written | `web:pages/ChatToolForms#ServiceForm` `phone:chat/tool_sheet#ToolSheet` `chat:products.service` |
| Remove a service | Action | Tools, Services, a service, Remove this service | Tools, Services, a service, Remove this service | No | `shop/services.md` | Written | `web:pages/ChatToolForms#ServiceForm` `mobile/lib/chat/service_form.dart` |
| A service takes 5 to 480 minutes | Limit | Tools, Services | Tools, Services | Yes, the same | `shop/services.md` | Written | `web/src/lib/bookings.ts` `mobile/lib/chat/service_form.dart` |
| Take a delivery through its steps: Accept, Picked up, Arrived, Delivered | Action | Tools, Orders, a delivery | The Deliveries tab, a delivery | No | `desk/for-riders.md` | To do | `web:pages/ChatToolForms#DeliveryView` `mobile/lib/chat/deliveries_tab.dart` |
| Customer not home, and Can't take it | Action | Tools, Orders, a delivery | The Deliveries tab, a delivery | No | `desk/for-riders.md` | To do | `web:pages/ChatToolForms#DeliveryView` `mobile/lib/chat/deliveries_tab.dart` |
| Add a row to a table from the chat | Action | Tools, Tables, a table, Add a row | Tools, Tables, a table | Type "add to" and the table's name | `building/tables.md` | To do | `web:pages/ChatToolForms#TableTool` `phone:chat/tool_sheet#ToolSheet` `chat:lists.add` |
| Make one product with sizes and colours | Action | Tools, Products, "Make one product with sizes and colours" | Tools, Products, "Make one product with sizes and colours" | No | `stock/sizes-and-colours.md` | Written | `web:pages/ChatTools#ToolSheet` `phone:chat/tool_sheet#ToolSheet` |

## Your own tools in chat

Calling a workflow from the chat by a word, and what it answers. The Building area lists the rest.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Use it from chat | Setting | A workflow's settings, Use it from chat | No | Then type "/" and its word | `chat/your-own-tools.md` | To do | `web:pages/UseFromChat#UseFromChat` |
| The word people type, like /expense | Setting | Use it from chat | No | Type "/" and the word | `chat/your-own-tools.md` | To do | `web:pages/UseFromChat#UseFromChat` |
| What a tool gives back: Total spent and the like | Setting | Use it from chat, Where it comes from | No | No | `chat/your-own-tools.md` | To do | `web:pages/UseFromChat#AddOutput` `web:pages/UseFromChat#OutputSelect` |
| What should it say back?: A sentence, A card, A list, or just that it is done | Setting | Use it from chat, What should it say back? | No | No | `chat/your-own-tools.md` | To do | `web:pages/UseFromChat#AnswerEditor` |
| A card's title, reference, status, amount and lines | Setting | Use it from chat, A card | No | No | `chat/your-own-tools.md` | To do | `web:pages/UseFromChat#AnswerEditor` `web:pages/UseFromChat#PickField` `web:pages/UseFromChat#OutputSelect` |
| A list's heading, rows and words when there are none | Setting | Use it from chat, A list | No | No | `chat/your-own-tools.md` | To do | `web:pages/UseFromChat#AnswerEditor` `web:pages/UseFromChat#OutputSelect` |
| Only a workflow you start by hand can be used from chat | Limit | Use it from chat | No | No | `chat/your-own-tools.md` | To do | `web:pages/UseFromChat#UseFromChat` |
| A tool's own page, to open from a link | Screen | The link to the tool | The tool's sheet | No | `chat/your-own-tools.md` | To do | `route:/tools/:command` |
| Open a tool from the app's icon | Action | No | Hold Taskiem's icon on your phone's home screen | No | `chat/your-own-tools.md` | To do | `mobile/lib/app/shortcuts.dart` |

## Cards that need you

What Taskiem puts at the end of your conversation, and dealing with it there.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Today's briefing, from 8 in the morning | Screen | Chat, Taskiem | Chats, Taskiem | No | `chat/cards-that-need-you.md` | To do | `web/src/pages/ChatStaff.tsx` `mobile/lib/chat/alerts.dart` `api/chat_briefing.go` |
| Put the briefing away for today | Action | Today's briefing | Today's briefing, Got it | No | `chat/cards-that-need-you.md` | To do | `web/src/pages/ChatStaff.tsx` `mobile/lib/chat/alerts.dart` |
| Later: put a card off | Action | A card, its cross | A card, Later | No | `chat/cards-that-need-you.md` | To do | `api:POST /v1/chat-alerts/later` `mobile/lib/chat/alerts.dart` |
| Later lasts 4 hours, or 24 hours after a reminder is sent | Limit | A card, its cross | A card, Later | No | `chat/cards-that-need-you.md` | To do | `api:POST /v1/chat-alerts/later` `api/chat_alerts.go` |
| At most 20 cards at a time | Limit | Chat, Taskiem | Chats, Taskiem | No | `chat/cards-that-need-you.md` | To do | `api/chat_alerts.go` |
| Running low: reorder, or record stock in | Action | The card in the Taskiem chat, "Reorder" or "Record stock in" | The card in the Taskiem chat, "Reorder" or "Record stock in" | No | `stock/running-out.md` | Written | `web/src/pages/ChatAlerts.tsx` `mobile/lib/chat/alerts.dart` |
| A late invoice: Send reminder | Action | The card, Send reminder | The card, Send reminder | No | `invoices/change-or-cancel-an-invoice.md` | Written | `web/src/pages/ChatAlerts.tsx` `mobile/lib/chat/alerts.dart` |
| A new order from a linked business: Review order | Action | The card, Review order | The card, Review order | No | `linked/orders-from-linked-businesses.md` | Written | `web/src/pages/ChatAlerts.tsx` `mobile/lib/chat/alerts.dart` |
| An order waiting for a rider: Assign rider | Action | The card, Assign rider | The card, Assign rider | Type "order TK-A1B2C3 to Musa" | `desk/giving-orders-to-riders.md` | To do | `web:pages/ChatAlerts#RiderSheet` `phone:chat/taskiem#TaskiemScreen` `chat:riders.give` |
| Money not matched: match it to an order | Action | The card, Match beside the order, or Another invoice | The card, tap the order, or Another invoice | The card in the Taskiem chat | `money/match-money-to-orders.md` | Written | `web:pages/ChatAlerts#MatchSheet` `api:POST /v1/taskiem-chat/money-match` |
| Something needs your OK: Approve or Decline | Action | The card, Approve or Decline | The card, Approve or Decline | Press Approve or Reject on the message | `building/approvals.md` | To do | `web:pages/ChatAlerts#ApproveSheet` `phone:chat/approve#ApproveSheet` |
| A comment with your decision | Setting | Approve it?, A comment | Approve it?, A comment | No | `building/approvals.md` | To do | `web:pages/ChatAlerts#ApproveSheet` `phone:chat/approve#ApproveSheet` `phone:chat/approve#TkTextBox` |
| Prove it's you to approve: your passkey, or a code from your authenticator app | Action | Approve it? | Approve it? | A payment that needs a passkey is approved in the app or on the web | `building/approvals.md` | To do | `web:pages/ChatAlerts#ApproveSheet` `phone:chat/approve#ApproveSheet` |
| Money came in: Yes, it is for this invoice | Action | The money card, Yes | The money card, Yes | Yes on the card, or Yes, match on WhatsApp | `invoices/match-money-to-invoices.md` | Written | `api:POST /v1/taskiem-chat/money-in/{id}/answer` `mobile/lib/chat/money_in_card.dart` |
| Money came in: say which order it is for | Action | The money card, Yes, or Which is it for? | The money card, Yes, or Which is it for? | The card in the Taskiem chat; typing what the money was is not understood | `money/match-money-to-orders.md` | Written | `api:POST /v1/taskiem-chat/money-in/{id}/answer` `mobile/lib/chat/money_in_card.dart` |
| Undo a match | Action | "Matched to", Undo, with no time limit | "Matched to", Undo, with no time limit | The answer in the Taskiem chat, Undo | `money/match-money-to-orders.md` | Written | `api:POST /v1/taskiem-chat/matched/{id}/undo` |
| Save an expense you said in words | Action | The expense card, Save | The expense card, Save | WhatsApp and Telegram: reply "yes" | `money/expenses.md` | Written | `api:POST /v1/taskiem-chat/expenses/{id}/save` `mobile/lib/chat/expense_card.dart` `chat:money.spent` |
| Change an expense before saving: its label, what paid it and when | Setting | The expense card, Change | The expense card, Change | No | `money/expenses.md` | Written | `api:POST /v1/taskiem-chat/expenses/{id}/save` `mobile/lib/chat/expense_card.dart` `web/src/pages/ChatExpenseCard.tsx` |
| Save an account number you sent, by a name | Action | The account card, Save as | The account card, Save as | Type "save francis: GTBank 0123456789" | `paying/saved-things.md` | Written | `api:POST /v1/taskiem-chat/accounts/{id}/save` `mobile/lib/chat/account_card.dart` `web/src/pages/ChatAccountCard.tsx` |
| Pay an account number you sent | Action | The account card, Pay | The account card, Pay | Send the account details and answer | `paying/pay-from-messages.md` | Written | `web/src/pages/ChatAccountCard.tsx` `mobile/lib/chat/account_card.dart` |
| A sale's card: See the sale, Send receipt (only for a sale made with the Sell tool from the Taskiem chat) | Action | The sale card | The sale card | No | `stock/recording-sales.md` | Written | `web/src/pages/ChatSaleCard.tsx` `mobile/lib/chat/sale_card.dart` |
| Money of the week, with Send to my accountant | Screen | The card on Monday | The card on Monday | No | `money/money.md` | Written | `web/src/pages/ChatMoneyWeekCard.tsx` `mobile/lib/chat/money_week_card.dart` `api/chat_money_week.go` |
| What came in, by cash, transfer or POS, for today, yesterday, this or last week, this or last month | Screen | Chat with Taskiem | Chat with Taskiem | Type "money in today" | `money/money.md` | Written | `api/chat_everyday_answers.go` |
| Who paid: the first 8 payments and how many more | Screen | Chat with Taskiem | Chat with Taskiem | Type "who paid today" | `money/money.md` | Written | `api/chat_everyday_answers.go` |
| Today's cash in and out of the till | Screen | Chat with Taskiem | Chat with Taskiem | Type "cash in the till" | `money/money.md` | Written | `api/chat_everyday_answers.go` |
| A cashier and a shift manager have no Money tool in the chat | Limit | Tools | Tools | They can type their questions | `money/money.md` | Written | `web/src/lib/tools.ts` `mobile/lib/chat/tools.dart` |
| A leak Taskiem found: Recovered, Written off, Not a leak or Assign to | Action | The leak card | The leak card | No | `money/leaks.md` | Written | `web/src/pages/ChatLeakCard.tsx` `mobile/lib/chat/leak_card.dart` |
| An order's card, changing as the order moves on | Screen | The order card | The order card | Comes by itself after an order is accepted; in WhatsApp and Telegram, a message with a button | `orders/one-order.md` | Written | `web/src/pages/ChatPageOrderCard.tsx` `mobile/lib/chat/page_order_card.dart` |
| A chart of your sales: today, yesterday, this week or this month | Screen | Chat, Taskiem | Chats, Taskiem | Type "how did we do this week" | `chat/cards-that-need-you.md` | To do | `web/src/pages/ChatStaff.tsx` `mobile/lib/chat/taskiem.dart` `chat:sales.week` |

## Writing and sending

The box at the bottom of a chat, and everything you can put in a message.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| The message box | Screen | A chat, at the bottom | A chat, at the bottom | No | `chat/writing-and-sending.md` | To do | `web:pages/ChatComposer#ComposerView` `phone:chat/taskiem#TaskiemScreen` |
| Attach a photo | Action | The clip, Photo; or drop it on the chat | Attach, Photo | Send a photo | `chat/writing-and-sending.md` | To do | `web:pages/ChatComposer#ComposerView` `mobile/lib/chat/attach_tray.dart` |
| Take a photo to send | Action | Take a photo | Attach, Camera; or Take a photo | Send a photo | `chat/writing-and-sending.md` | To do | `web:pages/CameraSheet#CameraSheet` `web:pages/ChatComposer#ComposerView` `mobile/lib/chat/composer.dart` |
| Attach a document | Action | A business's chat, the clip, Document | A business's chat, Attach, Document | No | `chat/writing-and-sending.md` | To do | `web:pages/ChatComposer#ComposerView` `mobile/lib/chat/attach_tray.dart` |
| Attach a saved thing | Action | Type "@", then Saved | Attach, Saved | Type "@" and its name | `paying/saved-things.md` | Written | `mobile/lib/chat/attach_tray.dart` `phone:chat/taskiem#TaskiemScreen` |
| Send money from the box | Action | No (type it, or Open tools) | Attach, Send money | Type "pay @chidi 45k" | `paying/pay-someone.md` | Written | `phone:chat/taskiem#TaskiemScreen` `chat:pay.person` |
| Pay a bill from the box (airtime, data, electricity, TV) | Action | No (type it in the chat, or use Pay people) | Taskiem chat, Attach, Pay a bill | Type "recharge 500 MTN airtime to @mum" | `paying/airtime-data-electricity-tv.md` | Written | `phone:chat/taskiem#TaskiemScreen` |
| Add a caption to a photo | Action | The box, Add a caption | The box, Add a caption | The photo's caption | `chat/writing-and-sending.md` | To do | `web:pages/ChatComposer#ComposerView` `mobile/lib/chat/composer.dart` |
| Add an emoji | Action | Emoji | The keyboard; a message's menu, + | No | `chat/writing-and-sending.md` | To do | `web:pages/ChatComposer#ComposerView` `phone:chat/emoji_panel#_Tab` |
| Choose the skin tone of emoji | Setting | Emoji, Skin tone | A message's menu, +, Skin tone | No | `chat/writing-and-sending.md` | To do | `web/src/pages/EmojiPanel.tsx` `phone:chat/emoji_panel#_Tab` |
| Record a voice note: hold, or tap and tap again | Action | The microphone | The microphone | Send a voice note | `voice/voice-notes.md` | To do | `web:pages/ChatComposer#ComposerView` `mobile/lib/chat/composer.dart` |
| Type by voice in any box | Action | No | A text box, the microphone | No | `voice/type-by-voice.md` | To do | `phone:chat/approve#TkTextBox` |
| Tag a product, an invoice, an order, a customer or a person | Action | Type "@" or "#" | Type "@" or "#" | Name it in your words | `chat/writing-and-sending.md` | To do | `web:pages/ChatComposer#ComposerView` `phone:chat/taskiem#TaskiemScreen` |
| Edit a message you sent | Action | A business's chat, the message's menu, Edit | A business's chat, the message's menu, Edit | No | `linked/chatting-with-a-business.md` | Written | `web:pages/ChatComposer#ComposerView` `mobile/lib/chat/composer.dart` `api:PATCH /v1/link-chats/{link}/messages/{id}` |
| Reply to a message | Action | The message's menu, Reply | The message's menu, Reply | Reply to the message in WhatsApp or Telegram | `linked/chatting-with-a-business.md` | Written | `web:pages/ChatComposer#ComposerView` `mobile/lib/chat/composer.dart` |
| A link's card, or send without the preview | Action | Over the box, Send without the preview | Over the box, Send without the preview | No | `chat/writing-and-sending.md` | To do | `web/src/pages/ChatLinks.tsx` `mobile/lib/chat/link_preview.dart` |
| Open, copy or share a link in a message | Action | Press the link | Hold the link: Open, Copy link, Share | No | `chat/writing-and-sending.md` | To do | `phone:chat/link_preview#showLinkMenu` |
| Say sure before something that cannot be undone | Action | A question with two buttons | A question with two buttons | Reply "yes" or "no" | `chat/writing-and-sending.md` | To do | `web:pages/ConfirmSheet#useConfirm` |
| Put a picture on a product: from your phone or computer, the camera or a link | Action | The Products tool, a product: "Take a photo", "From your computer", "Paste a link" | The product: "Camera", "Gallery", "Link" | Send a photo with a new product's name and price | `shop/products.md` | Written | `web:pages/PhotoAdd#PhotoAdd` |
| Only one file goes in a message | Limit | A chat | A chat | No | `chat/writing-and-sending.md` | To do | `web:pages/ChatComposer#ComposerView` |
| A photo to Taskiem is at most 10 MB, JPEG, PNG or WebP | Limit | Chat, Taskiem | Chats, Taskiem | Send a photo | `chat/writing-and-sending.md` | To do | `web:pages/ChatComposer#ComposerView` `api:POST /v1/taskiem-chat/files` |
| A file to a business is at most 25 MB | Limit | A business's chat | A business's chat | No | `chat/writing-and-sending.md` | To do | `web:pages/ChatComposer#ComposerView` |
| Taskiem's chat does not take documents | Limit | Chat, Taskiem | Chats, Taskiem | Excel and CSV only, on WhatsApp or Telegram | `chat/writing-and-sending.md` | To do | `web:pages/ChatComposer#ComposerView` `api/chat_tables_files.go` |

## Files in a chat

Opening, keeping and passing on what was sent.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Open a PDF from a chat | Screen | The file, Open | The file: Taskiem's PDF viewer | No | `chat/files.md` | To do | `phone:chat/file_card#PdfViewerScreen` `web/src/pages/ChatFiles.tsx` |
| Save a PDF | Action | The PDF, Download | The PDF, Save | No | `chat/files.md` | To do | `phone:chat/file_card#PdfViewerScreen` `web/src/pages/ChatFiles.tsx` |
| Share a PDF | Action | No | The PDF, Share | No | `chat/files.md` | To do | `phone:chat/file_card#PdfViewerScreen` |
| Open a PDF in a new tab | Action | The PDF, Open in a new tab | No | No | `chat/files.md` | To do | `web/src/pages/ChatFiles.tsx` |
| Open a Word, Excel or other document | Action | The file: it downloads | The file: it opens in another app | No | `chat/files.md` | To do | `mobile/lib/chat/file_card.dart` `web/src/pages/ChatFiles.tsx` |

## Scanning a code

Reading a barcode or QR code with the phone's camera.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Scan a code | Screen | No | Hold Taskiem's icon, Scan a code; a form's scan field; counting the shelf | No | `chat/scan-a-code.md` | To do | `phone:chat/code_scanner#CodeScanScreen` `phone:chat/code_scanner#_CodeScanScreenOpen` `mobile/lib/chat/scan_start.dart` |
| Type the code instead | Action | No | Scan a code, Type the code instead | No | `chat/scan-a-code.md` | To do | `phone:chat/code_scanner#CodeScanScreen` |
| Scan many codes, one after another | Action | No | Count the shelf, "Scan to count"; then "Done" | No | `stock/counting-the-shelf.md` | Written | `phone:chat/code_scanner#CodeScanScreen` |
| Allow the camera | Action | No | Scan a code; the phone's settings | No | `chat/scan-a-code.md` | To do | `phone:chat/code_scanner#CodeScanScreen` |

## Taskiem on You

Your own conversation with Taskiem outside any business: your money and your saved things.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Taskiem on You | Screen | You, Taskiem | Chats on You, Taskiem | No | `chat/taskiem-on-you.md` | To do | `phone:chat/you_taskiem#YouTaskiemScreen` `api:POST /v1/me/taskiem-chat` |
| Ask about your own balance or account number | Action | You, Taskiem | Chats on You, Taskiem | Type "balance" or "my account number" | `chat/taskiem-on-you.md` | To do | `api:POST /v1/me/taskiem-chat` `phone:chat/you_taskiem#YouTaskiemScreen` |
| Send money or buy airtime by typing | Action | You, Taskiem | Chats on You, Taskiem | Type "send 5k to @mum" or "recharge N500 MTN" | `you/send-money.md` | To do | `api:POST /v1/me/taskiem-chat` `phone:chat/you_taskiem#YouTaskiemScreen` |
| Do something from the menu on You | Action | You, Taskiem, a menu | Chats on You, Taskiem, a menu | Type "help" | `chat/taskiem-on-you.md` | To do | `api:POST /v1/me/chat/actions/{id}/run` `phone:chat/you_taskiem#YouTaskiemScreen` |
| Close a menu on You | Action | You, Taskiem, a menu, Close this menu | Chats on You, Taskiem, a menu | No | `chat/taskiem-on-you.md` | To do | `api:POST /v1/me/taskiem-chat/menus/{id}/close` |
| Send Taskiem a voice note on You | Action | You, Taskiem, the microphone | Chats on You, Taskiem, the microphone | No | `chat/taskiem-on-you.md` | To do | `api:POST /v1/me/taskiem-chat/files` `phone:chat/you_taskiem#YouTaskiemScreen` |
| Delete your voice note's recording on You | Action | You, Taskiem, the voice note's menu | Chats on You, Taskiem, the voice note's menu | No | `chat/taskiem-on-you.md` | To do | `api:DELETE /v1/me/taskiem-chat/{id}/recording` `phone:chat/you_taskiem#YouTaskiemScreen` |
| Photos are not read on You | Limit | You, Taskiem | Chats on You, Taskiem | No | `chat/taskiem-on-you.md` | To do | `api:POST /v1/me/taskiem-chat/files` `phone:chat/you_taskiem#YouTaskiemScreen` |
| It needs your wallet open first | Limit | You, Taskiem | Chats on You, Taskiem | No | `chat/taskiem-on-you.md` | To do | `api:POST /v1/me/taskiem-chat` `phone:chat/you_taskiem#YouTaskiemScreen` |

## Things other pages explain

Parts found with the chat whose home is another page.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Notifications when Taskiem is closed: Notify me on this device | Setting | Settings, Notifications | Settings, Notifications, Notify me on this phone | No | `settings/notifications.md` | To do | `web:pages/ChatPush#ChatPush` `phone:screens/signed_in#NotificationsPage` |
| Choose the environment to look at: dev or prod | Setting | Activity, the editor, and Secrets & settings, the environment list | No | No | `building/environments.md` | To do | `web:environments#EnvSelect` |
| Allowed hosts | Setting | Secrets & settings, Allowed hosts | No | No | `building/workflow-settings.md` | To do | `api:POST /v1/egress` |
| Write or check a step's code | Action | A workflow, a code step | No | No | `building/code-and-json.md` | To do | `api:POST /v1/code/compile` `api:POST /v1/code/generate` |
| Add or change a saved address | Action | Settings on You, Saved addresses | Settings on You, Saved addresses | No | `you/saved-addresses.md` | To do | `phone:chat/addresses#AddressSheet` |
| One bill, and paying it | Screen | A bill opened from Tools, Bills, or from its card | Money, Bills, a bill | Type "bill INV-0042" to see it, "pay INV-0042" for an account number | `paying/supplier-bills.md` | Written | `phone:chat/bills_page#BillPage` `phone:chat/bills_page#_BillPage` |
| Say you paid a bill outside Taskiem | Action | Tools, Bills, a bill, I paid outside Taskiem | Tools, Bills, a bill, I paid outside Taskiem | No, not by typing | `paying/supplier-bills.md` | Written | `phone:chat/bills_page#_Declare` |
| Query a bill | Action | Tools, Bills, a bill, Question it | Tools, Bills, a bill, Question it | No | `paying/supplier-bills.md` | Written | `phone:chat/bills_page#_Query` |
| Erase a person's details everywhere in the business | Action | No | No | No | `settings/privacy-of-customers.md` | To do | `api:POST /v1/pii/erase` |
