# Chat: everything in it

The home and Today screens, the list of chats, your own conversation with Taskiem (in the app, on the web, and on WhatsApp, Telegram and Slack), its words, menus, tools and cards, the box you write in, files, search and scanning.

## Home and Today

The first screen of the day: money, what needs you, and what ran.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Home (Today, on the phone) | Screen | Home | Today, the second tab | No | `chat/home-and-today.md` | Written | `route:/home` `web:pages/Home#Home` `phone:chat/today_tab#TodayTab` |
| The app's tabs: Chats, Today, Wallet, and one for your work | Screen | The bar along the bottom, on a small screen | The bar along the bottom | No | `chat/home-and-today.md` | Written | `phone:main#_Home` `phone:screens/home_tabs#_Tab` |
| Money in today, against a usual day | Screen | Home, the money card | Today, Money in today | Type "how did we do today" (what was sold, not what came in) | `chat/home-and-today.md` | Written | `web:pages/Home#Home` `phone:chat/today_tab#TodayTab` `chat:sales.today` |
| Orders today, and how many wait for you | Screen | Home, Today, Orders today | Today, Orders | Type "orders" | `chat/home-and-today.md` | Written | `web:pages/Home#Home` `phone:chat/today_tab#TodayTab` |
| Best hour today | Screen | Home, Today, Best hour | Today, Best hour | No | `chat/home-and-today.md` | Written | `web:pages/Home#Home` `phone:chat/today_tab#TodayTab` |
| Open orders now, by step | Screen | Home on a computer, Orders now | No | No | `chat/home-and-today.md` | Written | `web:pages/Home#Home` |
| Money of the last 7 days, from Home | Screen | Home on a computer, Money, last 7 days | No | No | `chat/home-and-today.md` | Written | `web:pages/Home#Home` |
| Who owes you, from Home | Screen | Home on a computer, Owed to you | No | No | `chat/home-and-today.md` | Written | `web:pages/Home#Home` |
| New: start an invoice, a sale, a payment or a task from any page | Action | The top of every page on a computer, but Chat and the workflow builder | No | No | `chat/home-and-today.md` | Written | `web/src/frame.tsx` |
| Jobs done this week, and any that need a look | Screen | Home, Today, Jobs done this week | Today, Jobs this week | Type "status" | `chat/home-and-today.md` | Written | `web:pages/Home#Home` `phone:chat/today_tab#TodayTab` |
| Working for you: how many workflows are live | Screen | Home, Today, Working for you (for those who do not see Orders today) | Today, Working for you (for those who do not see Orders) | No | `chat/home-and-today.md` | Written | `web:pages/Home#Home` `phone:chat/today_tab#TodayTab` |
| What would you like to do? | Action | Home, under the top part: seven topics and All topics | Today, under the money: four topics and More | Type "help" | `chat/home-and-today.md` | Written | `web:pages/Home#Home` `web:pages/ChatMenu#MenuCard` `phone:chat/today_tab#TodayTab` `api:POST /v1/chat/actions/{id}/run` |
| The answer to something you pressed on Home | Screen | Home, a sheet with the answer, Taskiem chat and Done | Today, a sheet with the answer and Done | No | `chat/home-and-today.md` | Written | `web:pages/ChatMenu#ActionAnswer` `phone:chat/today_tab#TodayTab` |
| Needs you | Screen | Home, Needs you | Today, Needs you | Type "approvals" | `chat/home-and-today.md` | Written | `web:pages/Home#Home` `phone:chat/today_tab#TodayTab` |
| Approve from Home | Action | Home, Needs you, Approve, then Confirm | Today, Needs you, Approve | Press Approve on the message | `chat/home-and-today.md` | Written | `web:pages/Home#Home` `phone:chat/today_tab#TodayTab` `phone:chat/approve#ApproveSheet` |
| A form waiting for you to fill in | Action | Home, Needs you, Fill in | Today, Needs you, the form | No | `chat/home-and-today.md` | Written | `web:pages/Home#Home` `phone:chat/today_tab#TodayTab` |
| Money to match, from Home | Action | Home, Needs you, Match | Today, Needs you, Match | No | `chat/home-and-today.md` | Written | `web:pages/Home#Home` `phone:chat/today_tab#TodayTab` |
| An order or refund waiting for you, from Home | Action | Home, Needs you, Open | Today, Needs you | No | `chat/home-and-today.md` | Written | `web:pages/Home#Home` `phone:chat/today_tab#TodayTab` |
| Activity: the last things that ran | Screen | Home, Activity, the last six, See all | Today, Activity: the last one, or how many failed; opens in the browser | Type "status" | `chat/home-and-today.md` | Written | `web:pages/Home#Home` `phone:chat/today_tab#TodayTab` |
| Finish setting up | Screen | Home, Finish setting up | Today, More, Finish setting up; the step opens in the browser | No | `chat/home-and-today.md` | Written | `web:pages/Home#Home` `phone:chat/today_tab#TodayTab` |
| Running for you: your live workflows | Screen | Home, Running for you | Today, More, Running for you; opens in the browser | No | `chat/home-and-today.md` | Written | `web:pages/Home#Home` `phone:chat/today_tab#TodayTab` |
| Voice on Today: sales by voice, notes to sort and notes waiting to send | Screen | No | Today: Needs you (Taskiem has questions, a note for today), the Today figures (Sales by voice, Voice notes waiting to send), More (Voice, notes last week) | No | `chat/home-and-today.md` | Written | `phone:chat/today_tab#TodayTab` |
| Your team on Today: who is clocked in, and your tasks | Screen | No | Today, Your team | Type "my tasks" | `chat/home-and-today.md` | Written | `phone:chat/today_tab#TodayTab` |
| Your pages on Today | Screen | No (Your pages is in the menu) | Today, Your pages | No | `chat/home-and-today.md` | Written | `phone:chat/today_tab#TodayTab` |
| Wallet and Transactions, from Today | Screen | No (Money is in the menu) | Today, More, Wallet and Transactions | No | `chat/home-and-today.md` | Written | `phone:chat/today_tab#TodayTab` |
| Offline: what was kept on this phone | Message | No | A strip over the tabs, "No connection. Showing what was kept on this phone."; "Updating…" when it is being read again | No | `chat/home-and-today.md` | Written | `phone:main#_Home` `phone:chat/chats#ChatsScreen` |
| The parts of Home each role sees | Limit | Home | Today | No | `chat/home-and-today.md` | Written | `web:pages/Home#Home` `phone:chat/today_tab#TodayTab` `engine/access/access.go` |
| Needs you shows at most 5 approvals and 3 of each other kind; the number counts all | Limit | Home, Needs you | Today, Needs you | No | `chat/home-and-today.md` | Written | `web:pages/Home#Home` `phone:chat/today_tab#TodayTab` |
| Home with Money and invoices off: only shop orders paid today are counted | Limit | Home, Money in today | Today, Money in today | No | `chat/home-and-today.md` | Written | `web:pages/Home#Home` `phone:chat/today_tab#TodayTab` |
| Add a way to sign in on a new phone, on Home | Message | Home, Add a way | Today, Add a way | No | `chat/home-and-today.md` | Written | `web/src/pages/SignInWay.tsx` `mobile/lib/screens/sign_in_way.dart` |
| The gate and the sales person have no Home: one page only | Limit | The gate; the desk | The gate; the desk | No | `chat/home-and-today.md` | Written | `web/src/App.tsx` `phone:main#_Home` `engine/access/access.go` |

## Search

Finding anything in the business, and finding words in one chat.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Search everything | Screen | The top of the page on a computer, or Ctrl K; the magnifying glass in Chat and on a small screen's Home | Chats or Today, the magnifying glass at the top | No | `chat/search.md` | Written | `route:/search` `web:frame#SearchSheet` `phone:main#_Home` |
| Search one kind: Actions, Chats, Products, Services, Invoices, Orders, Customers or Saved | Setting | Search, Kinds | Search, Kinds | No | `chat/search.md` | Written | `route:/search` `mobile/lib/chat/search_everywhere.dart` |
| Do something from search, such as "add rider" | Action | Search, Actions | Search, Actions | No | `chat/search.md` | Written | `route:/search` `mobile/lib/chat/search_everywhere.dart` `api:POST /v1/chat/actions/{id}/run` |
| Open a page from search: Wallet, Money or Transactions | Action | Search, Pages | Search, Pages | No | `chat/search.md` | Written | `route:/search` `mobile/lib/chat/search_everywhere.dart` |
| Search messages in one chat | Action | A chat with a linked business, the magnifying glass at the top | A chat with a linked business, the magnifying glass at the top; or its Contact info, Search | No | `chat/search.md` | Written | `phone:chat/search#ChatSearchScreen` `web/src/pages/ChatSearch.tsx` |
| Go to a day in a chat | Action | A chat, the magnifying glass, the calendar | A chat, the magnifying glass, Go to a day | No | `chat/search.md` | Written | `phone:chat/search#ChatSearchScreen` `web/src/pages/ChatSearch.tsx` |
| Search chats, messages and businesses | Action | Chat, the search box | Chats, Search | No | `chat/search.md` | Written | `route:/chat` `phone:chat/chats#ChatsScreen` |
| Searching needs a connection for invoices, orders, customers and saved things | Limit | Search | Search | No | `chat/search.md` | Written | `route:/search` `mobile/lib/chat/search_everywhere.dart` |
| Who finds what in search: each person finds only what their role may see | Limit | Search | Search | No | `chat/search.md` | Written | `route:/search` `mobile/lib/chat/search_everywhere.dart` `api/chat_refs_search.go` |
| Show more of one kind in search | Action | Search, Show more | Search, Show more | No | `chat/search.md` | Written | `route:/search` `mobile/lib/chat/search_everywhere.dart` |
| Find customers, and words in customers' messages (the last 1,000 messages) | Action | Chat, the search box | Chats, the search box | No | `chat/search.md` | Written | `api/customer_chat.go` `route:/chat` `phone:chat/chats#ChatsScreen` |
| Send a link request from the search box, by name or phone number | Action | Chat, the search box, Request link or Send request | Chats, the search box, Request link or Send request | No | `chat/search.md` | Written | `api/links.go` `route:/chat` `phone:chat/chats#ChatsScreen` |
| Nothing found, No messages say that, No business found | Message | Search; Chat, the search box; a chat's search | Search; Chats; a chat's search | No | `chat/search.md` | Written | `route:/search` `mobile/lib/chat/search_everywhere.dart` `web/src/pages/ChatSearch.tsx` |

## Your chats

The list of your chats: Taskiem, the businesses you are linked with, and your customers.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Chats | Screen | Chat | Chats, the first tab | No | `chat/your-chats.md` | Written | `route:/chat` `phone:chat/chats#ChatsScreen` |
| Show All, Unread, Starred or Archived chats | Setting | Chat, above the list | Chats, under the search box | No | `chat/your-chats.md` | Written | `route:/chat` `phone:chat/chats#ChatsScreen` |
| Starred messages from every chat | Screen | Chat, Starred | Chats, Starred | No | `chat/your-chats.md` | Written | `route:/chat` `phone:chat/chats#ChatsScreen` |
| Asks to link: Accept or Decline | Action | Chat, Asks to link | Chats, Asks to link | Type `links`, then tap "Accept" or "Decline" | `linked/linking-with-a-business.md` | Written | `route:/chat` `phone:chat/chats#_Asked` |
| Block a business that asks to link | Action | Chat, Asks to link, Block | Chats, Asks to link, the row's menu, Block | Type `links`, then tap "Block" | `linked/linking-with-a-business.md` | Written | `route:/chat` `phone:chat/chats#_Asked` |
| Waiting for an answer: requests you sent | Screen | Chat, Waiting for an answer | Chats, Waiting for an answer | No | `linked/linking-with-a-business.md` | Written | `route:/chat` `phone:chat/chats#ChatsScreen` |
| Withdraw a request you sent | Action | Chat, the search box, "Cancel request"; Linked businesses, "Withdraw request"; Find a business, "Withdraw" | Chats, the search box, "Cancel request"; Linked businesses, the business, "Withdraw request"; Find a business, "Withdraw" | No | `linked/linking-with-a-business.md` | Written | `route:/chat` `phone:chat/chats#ChatsScreen` |
| Find a business to link with | Action | Chat, Find a business | Chats, Find a business | Type `who sells rice` or `find business rice` | `linked/finding-businesses.md` | Written | `route:/chat` `phone:chat/chats#ChatsScreen` |
| Ask a business to link, and say how you trade with them | Action | Chat, the search box, "Request link" | Chats, the search box, "Request link" | Type `link Dangote`, then pick how you trade | `linked/linking-with-a-business.md` | Written | `phone:chat/chats#_RequestForm` `route:/chat` |
| Ask to link with a business you only have the phone number or page address of | Action | Chat, the search box, "Send request" (a phone number only) | Chats, the search box, "Send request" (a phone number only) | Type `link 0803 123 4567`, or `link` and the page address | `linked/linking-with-a-business.md` | Written | `route:/chat` `phone:chat/chats#_RequestForm` |
| Let other businesses find you | Setting | Linked businesses, Let other businesses find us | Chats, Let them find me | Type `find us` or `hide us` | `linked/finding-businesses.md` | Written | `phone:chat/chats#ChatsScreen` `route:/chat` |
| Sound for new orders and payments | Setting | Chat, the three dots at the top of the list; only with Chat tools on | Chats, the three dots at the top; only with Chat tools on | No | `chat/your-chats.md` | Written | `route:/chat` `phone:chat/chats#ChatsScreen` |
| More about the chats: Linked businesses, Your business in Explore, Settings | Action | Chat, the three dots: Linked businesses, Your business in Explore, Keyboard | Chats, the three dots: Linked businesses, Your business in Explore, Switch to You or a business, Settings | No | `chat/your-chats.md` | Written | `route:/chat` `phone:chat/chats#ChatsScreen` |
| Customers, in the list of chats | Screen | Chat, "Customers" | Chats, "Customers" | No | `orders/customer-chats.md` | Written | `route:/chat` `phone:chat/chats#ChatsScreen` |
| A message you started and did not send (Draft) | Screen | Chat, the row; kept until the tab is closed | Chats, the row; kept while the app is open | No | `chat/your-chats.md` | Written | `route:/chat` `phone:chat/chats#ChatsScreen` |
| How many things need you, on Taskiem's row | Screen | Chat, Taskiem | Chats, Taskiem | No | `chat/your-chats.md` | Written | `route:/chat` `phone:chat/chats#ChatsScreen` |
| Who sees customers in the list, and who sees linked businesses | Limit | Chat | Chats | No | `chat/your-chats.md` | Written | `route:/chat` `phone:chat/chats#ChatsScreen` `engine/access/access.go` |
| Opening a chat clears its number for everyone in the business | Limit | Chat, a chat | Chats, a chat | No | `chat/your-chats.md` | Written | `api/link_chat.go` `api/customer_chat.go` |
| Starred shows the last 100 starred messages | Limit | Chat, Starred | Chats, Starred | No | `chat/your-chats.md` | Written | `engine/links/reactions.go` |
| Keys to move between chats, and the list of them | Action | Chat, the three dots, Keyboard; or press ? | No | No | `chat/your-chats.md` | Written | `web/src/lib/chatKeys.ts` `web/src/pages/Links.tsx` |
| You're offline, and Some chats didn't load, on the list | Message | No | Chats, over the list | No | `chat/your-chats.md` | Written | `phone:chat/chats#ChatsScreen` |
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
| Your conversation with Taskiem | Screen | Chat, Taskiem | Chats, Taskiem | WhatsApp, Telegram or Slack: write to Taskiem | `chat/talking-to-taskiem.md` | Written | `phone:chat/taskiem#TaskiemScreen` `route:/chat` `api:POST /v1/taskiem-chat` |
| Ask Taskiem in your own words | Action | Chat, Taskiem, Ask Taskiem | Chats, Taskiem, Ask Taskiem | Type what you want | `chat/talking-to-taskiem.md` | Written | `phone:chat/taskiem#TaskiemScreen` `web:pages/ChatComposer#ComposerView` `api:POST /v1/taskiem-chat` |
| Answer Yes or No before it is saved | Action | Taskiem's message, its buttons | Taskiem's message, its buttons | Type "yes", "no" or "cancel" | `chat/talking-to-taskiem.md` | Written | `api:POST /v1/taskiem-chat` `api/whatsapp_chat.go` |
| Shall I do it?, with Change to put a detail right | Action | Taskiem's message, Change, then the first line of the menu that comes | Taskiem's message, Change, then the first line of the menu that comes | Press Change; send "same" to keep a value | `chat/talking-to-taskiem.md` | Written | `api:POST /v1/taskiem-chat` `api/chat_menus.go` `api/chat_understand.go` |
| Choose which one you meant | Action | Taskiem's message: send its number | Taskiem's message: send its number | Reply with a number | `chat/talking-to-taskiem.md` | Written | `api:POST /v1/taskiem-chat` `api/chat_menus.go` |
| Open the form, filled in from your words (a price, stock in, a service, a linked business's order) | Action | Chat, Taskiem, over the box; Chat tools on | No (send the words; Taskiem asks) | No (send the words; Taskiem asks) | `chat/talking-to-taskiem.md` | Written | `api:POST /v1/chat-tools/request` `web/src/pages/RequestChip.tsx` |
| Send Taskiem a voice note | Action | Chat, Taskiem, the microphone | Chats, Taskiem, the microphone | Send a voice note on WhatsApp or Telegram | `voice/voice-notes.md` | Written | `api:POST /v1/taskiem-chat/files` `phone:chat/taskiem#TaskiemScreen` |
| Delete the recording of your voice note | Action | The voice note's arrow or a right click, Delete the recording | Hold the voice note, Delete the recording | No | `voice/recordings.md` | Written | `api:DELETE /v1/taskiem-chat/{id}/recording` `phone:chat/taskiem#TaskiemScreen` |
| Send Taskiem a photo of a product, with its name and price | Action | Chat, Taskiem, Attach | Chats, Taskiem, Attach, Photo or Camera | Send a photo with a caption like "Jollof rice 2000" | `chat/talking-to-taskiem.md` | Written | `api:POST /v1/taskiem-chat/files` `phone:chat/taskiem#TaskiemScreen` |
| Save something you said, by a name | Action | The message's menu, Save as… | The message's menu, Save as… | Type "save mum: GTBank 0123456789" | `paying/saved-things.md` | Written | `web/src/pages/TaskiemChat.tsx` `phone:chat/taskiem#TaskiemScreen` |
| Messages from WhatsApp, Telegram and Slack show here too | Screen | Chat, Taskiem, "on WhatsApp" | Chats, Taskiem, "on WhatsApp" | No | `chat/talking-to-taskiem.md` | Written | `phone:chat/taskiem#TaskiemScreen` `api/chat_history.go` |
| What you changed in Taskiem, told as a line | Message | Chat, Taskiem | Chats, Taskiem | WhatsApp, Telegram or Slack, unless Changes you make is off | `chat/talking-to-taskiem.md` | Written | `api:POST /v1/chat-diary` `api/chat_diary.go` `api/chat_changes.go` |
| Connect a service from the chat | Action | The link's page | Connect, a sheet | Type "connect" and the service's name | `building/connect-each-service.md` | Written | `phone:chat/connect#ConnectSheet` |
| Bring a list in from an Excel or CSV file | Action | No (Tables, Import, CSV only) | No (Tables, More, Import CSV) | Send the file on WhatsApp or Telegram | `chat/talking-to-taskiem.md` | Written | `api/chat_tables_files.go` |
| A message is at most 4,000 letters | Limit | Chat, Taskiem: the box takes no more | Chats, Taskiem: the box takes no more | No | `chat/talking-to-taskiem.md` | Written | `api:POST /v1/taskiem-chat` `api/chat_history.go` |
| "Slow down: a moment between messages" | Limit | Chat, Taskiem | Chats, Taskiem | "You are sending messages too quickly" | `chat/talking-to-taskiem.md` | Written | `api:POST /v1/taskiem-chat` `api/chat_history.go` |
| A question waits 30 minutes for your answer, a task or reminder 15 | Limit | Chat, Taskiem | Chats, Taskiem | Any question from Taskiem | `chat/talking-to-taskiem.md` | Written | `api/whatsapp_chat.go` `api/staff_tasks.go` |
| With AI reading on, Taskiem looks back at the last 15 minutes, at most 10 messages, when it reads what you mean | Limit | Chat, Taskiem | Chats, Taskiem | Any message | `chat/talking-to-taskiem.md` | Written | `api/chat_window.go` |
| Your conversation is kept for 90 days, unless your Taskiem says otherwise | Limit | Chat, Taskiem | Chats, Taskiem | No | `chat/talking-to-taskiem.md` | Written | `api/chat_history.go` |
| An Excel or CSV file sent in chat is at most 2 MB and 5,000 rows | Limit | No | No | Send the file on WhatsApp or Telegram | `chat/talking-to-taskiem.md` | Written | `api/chat_tables_files.go` |
| Slack cannot take files yet | Limit | No | No | Send a file on Slack | `chat/talking-to-taskiem.md` | Written | `api/chat_tables_files.go` |
| "That button was for something earlier" | Message | An old button in Chat, Taskiem | An old button in Chats, Taskiem | An old button | `chat/talking-to-taskiem.md` | Written | `api/whatsapp_chat.go` |
| "I think you mean …": what the AI understood, shown before it is done | Message | Chat, Taskiem, where AI reading is on | Chats, Taskiem, where AI reading is on | Any words Taskiem does not know, where AI reading is on | `chat/talking-to-taskiem.md` | Written | `api/chat_understand.go` |
| "Let's leave it for now", after three answers that do not fit | Message | Chat, Taskiem | Chats, Taskiem | A menu's question | `chat/talking-to-taskiem.md` | Written | `api/chat_menus.go` |
| What your role may not do, said when you ask | Message | Chat, Taskiem | Chats, Taskiem | Any words your role does not cover | `chat/talking-to-taskiem.md` | Written | `api/whatsapp_chat.go` `engine/access/access.go` |
| Messages with a card number or mostly long numbers are not kept | Limit | Chat, Taskiem | Chats, Taskiem | No | `chat/talking-to-taskiem.md` | Written | `api/chat_history.go` |
| A chat silent for 90 days rests until you prove it is you | Limit | Account, WhatsApp, Link again | Settings, Chats you work from | Type your PIN in the form, if one comes; else link it again on the web or the phone | `settings/link-whatsapp.md` | Written | `api/chat_dormant.go` |

## Words that work everywhere

The words Taskiem knows in every topic, in the app and on WhatsApp, Telegram and Slack.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| See what you can do: the topics | Action | Chat, Taskiem | Chats, Taskiem | Type "menu", "help", "topics", "hi", "hello" or "start" | `chat/words-that-work.md` | Written | `api/chat_menus.go` |
| See one topic's menu | Action | Chat, Taskiem | Chats, Taskiem | Type "help" and the topic, like "help stock", or the topic's word | `chat/words-that-work.md` | Written | `api/chat_menus.go` |
| See every command as a list | Action | Chat, Taskiem | Chats, Taskiem | Type "help all" | `chat/words-that-work.md` | Written | `api/chat_menus.go` `api/whatsapp_chat.go` |
| Agree to what Taskiem asks | Action | Yes, on the message | Yes, on the message | Type "yes", "y", "confirm", "go" or "run it" | `chat/words-that-work.md` | Written | `api/whatsapp_chat.go` |
| Say no to what Taskiem asks | Action | No, on the message | No, on the message | Type "no" or "n" | `chat/words-that-work.md` | Written | `api/whatsapp_chat.go` |
| Stop what is in progress | Action | Chat, Taskiem | Chats, Taskiem | Type "cancel" or "stop" | `chat/words-that-work.md` | Written | `api/whatsapp_chat.go` |
| Leave a question out | Action | Chat, Taskiem | Chats, Taskiem | Type "skip" where the question offers it | `chat/words-that-work.md` | Written | `api/chat_menus.go` |
| Ask how to undo | Action | Chat, Taskiem; the record's page | Chats, Taskiem; the record's page | Type "undo": it says where to undo it | `chat/words-that-work.md` | Written | `api/whatsapp_chat.go` |
| What ran, and what failed today | Action | Activity; Chat, Taskiem | Today, Activity; Chats, Taskiem | Type "status", "what failed", "what failed today", "failed" or "failures" | `chat/words-that-work.md` | Written | `api/whatsapp_chat.go` `chat:auto.status` |
| Requests waiting for you | Action | Approvals; Chat, Taskiem | Today, Needs you; Chats, Taskiem | Type "approvals": up to 3 come | `chat/words-that-work.md` | Written | `api/whatsapp_chat.go` `chat:staff.approvals` |
| Links to your tools | Action | Chat, Taskiem, Tools, or type "/" | Chats, Taskiem, Open tools | Type "tools" or "/" and a tool, like "/products" | `chat/words-that-work.md` | Written | `api/chat_tool_requests.go` |
| Keep the answer you gave before | Action | No (the form keeps it) | No (the form keeps it) | Type "same" after Change | `chat/words-that-work.md` | Written | `api/chat_menus.go` |
| Bring the briefing back | Action | Chat, Taskiem: type "briefing" | Chats, Taskiem: type "briefing" | No | `chat/words-that-work.md` | Written | `web/src/lib/staff.ts` `mobile/lib/chat/alerts.dart` |
| Your tasks, done and can't, in words | Action | Chat, Taskiem | Chats, Taskiem | Type "my tasks", "done 1" or "can't 1" and why | `chat/words-that-work.md` | Written | `api/staff_tasks.go` |
| Clock in and out, and your own day, week or month, in words | Action | Chat, Taskiem | Chats, Taskiem | Type "in", "out", "my day", "my week" or "my month" | `chat/words-that-work.md` | Written | `api/staff_clock.go` `api/staff_figures.go` |
| Be reminded to do something, once, every day or every week | Action | Chat, Taskiem | Chats, Taskiem | Type "remind me tomorrow at 10 to call Bisi"; "stop reminding me about" ends it | `chat/words-that-work.md` | Written | `api/chat_office_find.go` `api/staff_tasks.go` |
| Words that act at once, with no question | Limit | Chat, Taskiem | Chats, Taskiem | "in", "out", "done", "can't 1" | `chat/words-that-work.md` | Written | `api/chat_said.go` |
| Work in another business | Action | Switch to | Switch to | Type "switch" and its name | `settings/switching.md` | Written | `api/whatsapp_chat.go` `chat:account.switch` |
| Change the language Taskiem answers in | Action | Chat, Taskiem, type "language" and its name | Chats, Taskiem, type "language" and its name | Type "language" and its name | `settings/languages.md` | Written | `api/languages.go` `chat:account.lang` |
| Get a link to sign in on the web | Action | No | No | Type "sign in", "log in" or "web link" | `settings/signing-in.md` | Written | `api/chat_signin.go` `chat:account.signin` |
| Set or change your password | Action | Account, Password or Set a password | Set a first password only: Add a way to sign in on a new phone, Set a password | Type "password" | `settings/forgotten-password.md` | Written | `api/chat_signin.go` |
| Sign out of the web everywhere | Action | No | No | Type "sign out everywhere" | `settings/signing-in.md` | Written | `api/chat_signin.go` |
| Set your PIN | Action | Account, Your PIN | Settings, Signing in, PIN | Type "pin" on WhatsApp, only for a first PIN when there is no password, passkey or authenticator | `settings/passkeys-and-codes.md` | Written | `api/whatsapp_pin.go` |
| Add your email | Action | Account, Add your email | Settings, Add your email | Type "email" and the address | `settings/your-account.md` | Written | `api/chat_doors.go` |
| See your plan | Action | Settings, Billing | No | Type "plan" | `settings/billing.md` | Written | `chat:account.plan` `api/chat_doors.go` |
| Pay for Taskiem | Action | Settings, Billing, Pay now | No | Type "pay" | `settings/billing.md` | Written | `api/chat_doors.go` |
| Start a business | Action | Switch to, Start something | Switch to, Start a business or workflows | Type "sign up" or "new business" | `settings/signing-up.md` | Written | `api/chat_signup.go` |
| Clock in and out | Action | Chat, Taskiem, Tools, Clock in or Clock out | Chats, Taskiem, Tools, Clock in or Clock out | Type "in" or "out" | `team/clock-in-and-out.md` | Written | `phone:chat/taskiem#TaskiemScreen` `api/whatsapp_chat.go` |
| Invite someone to the business | Action | Staff, Add staff | Team, Add staff | Type "invite", their name, phone and role | `team/add-staff.md` | Written | `api/chat_invites.go` |
| Use a saved thing in what you type | Action | Chat, Taskiem, "@" | Chats, Taskiem, "@" | Type "@" and its name, like "@mum" | `paying/saved-things.md` | Written | `api/chat_menus.go` `phone:chat/taskiem#TaskiemScreen` |
| Message a linked business from Taskiem | Action | Chat, the business | Chats, the business | Type "... @Dangote" and your message | `linked/chatting-with-a-business.md` | Written | `api/chat_direct.go` |

## Menus

Pressing instead of typing: the topics, and what each one can do.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| The topics' menu | Screen | Chat, Taskiem, Tools, What would you like to do?; Home, What would you like to do? | Chats, Taskiem, Tools, Ask Taskiem; Today | Type "menu", "help" or "topics" | `chat/menus.md` | Written | `web:pages/ChatMenu#MenuCard` `phone:chat/taskiem#TaskiemScreen` |
| All topics | Action | The menu, All topics | The menu, All topics | Type "menu" again; on WhatsApp press More | `chat/menus.md` | Written | `web:pages/ChatMenu#MenuCard` `phone:chat/taskiem#TaskiemScreen` |
| Do something from a menu | Action | A topic's menu, a row | A topic's menu, a row | Press the row, or reply with its number | `chat/menus.md` | Written | `web:pages/ChatMenu#MenuCard` `api:POST /v1/chat/actions/{id}/run` `phone:chat/taskiem#TaskiemScreen` |
| Fill in a menu's form | Action | A topic's menu, a form | A topic's menu, a form | Answer its questions one at a time | `chat/menus.md` | Written | `web:pages/ChatMenu#CommandForm` `phone:chat/taskiem#TaskiemScreen` `api:POST /v1/chat/actions/{id}/run` |
| Close a menu | Action | The menu, Close this menu | The menu, Close this menu | Type "cancel" to leave a question; the next message is read as new | `chat/menus.md` | Written | `api:POST /v1/taskiem-chat/menus/{id}/close` `web:pages/ChatMenu#MenuCard` |
| "Next time you can type" | Message | Chat, Taskiem | Chats, Taskiem | WhatsApp, Telegram or Slack | `chat/menus.md` | Written | `api/chat_menus.go` |
| "That isn't something you can do here", when your role may not | Limit | Chat, Taskiem | Chats, Taskiem | WhatsApp, Telegram or Slack | `chat/menus.md` | Written | `api/chat_menus.go` |
| Topic: Sales | Screen | The menu, Sales | The menu, Sales | Type "help sales", "sell" or "selling" | `chat/menus.md` | Written | `api/chat_actions.go` |
| Topic: Stock | Screen | The menu, Stock | The menu, Stock | Type "help stock" or "inventory" | `chat/menus.md` | Written | `api/chat_actions.go` |
| Topic: Products | Screen | The menu, Products | The menu, Products | Type "products" or "services" | `chat/menus.md` | Written | `api/chat_actions.go` |
| Topic: Your page | Screen | The menu, Your page | The menu, Your page | Type "page" or "shop" | `chat/menus.md` | Written | `api/chat_actions.go` |
| Topic: Orders | Screen | The menu, Orders | The menu, Orders | Type "help orders" | `chat/menus.md` | Written | `api/chat_actions.go` |
| Topic: Riders | Screen | The menu, Riders | The menu, Riders | Type "help riders", "rider" or "dispatch" | `chat/menus.md` | Written | `api/chat_actions.go` |
| Topic: Bookings | Screen | The menu, Bookings | The menu, Bookings | Type "help bookings" | `chat/menus.md` | Written | `api/chat_actions.go` |
| Topic: Suppliers | Screen | The menu, Suppliers | The menu, Suppliers | Type "help suppliers", "supplier" or "buying" | `chat/menus.md` | Written | `api/chat_actions.go` |
| Topic: Money | Screen | The menu, Money | The menu, Money | Type "money" or "expenses" | `chat/menus.md` | Written | `api/chat_actions.go` |
| Topic: Pay | Screen | The menu, Pay | The menu, Pay | Type "help pay", "payments" or "transfers" | `chat/menus.md` | Written | `api/chat_actions.go` |
| Topic: Debtors | Screen | The menu, Debtors | The menu, Debtors | Type "help debtors", "debts" or "credit" | `chat/menus.md` | Written | `api/chat_actions.go` |
| Topic: Staff and tasks | Screen | The menu, Staff and tasks | The menu, Staff and tasks | Type "help staff", "staff" or "team" | `chat/menus.md` | Written | `api/chat_actions.go` |
| Topic: Your lists | Screen | The menu, Your lists | The menu, Your lists | Type "lists", or "help tables" | `chat/menus.md` | Written | `api/chat_actions.go` |
| Topic: Automations | Screen | The menu, Automations | The menu, Automations | Type "automations" or "workflows" | `chat/menus.md` | Written | `api/chat_actions.go` |
| Topic: Smarto | Screen | The menu, Smarto | The menu, Smarto | Type "help smarto" | `chat/menus.md` | Written | `api/chat_actions.go` |
| Topic: Saved things | Screen | The menu, Saved things | The menu, Saved things | Type "saved" | `chat/menus.md` | Written | `api/chat_actions.go` |
| Topic: School | Screen | The menu, School | The menu, School | In a school: type "school", "students" or "fees" | `chat/menus.md` | Written | `api/chat_actions.go` |
| Topic: Your account | Screen | The menu, Your account | The menu, Your account | Type "account" or "settings" | `chat/menus.md` | Written | `api/chat_actions.go` |
| All the buttons of a topic with more than five | Action | A topic's menu, All 6 for the topic | A topic's menu, All 6 for the topic; Show fewer | Press More or All | `chat/menus.md` | Written | `web:pages/ChatMenu#MenuCard` `mobile/lib/chat/menu_card.dart` `api/chat_menus.go` |
| The topics and buttons used most in the last 30 days come first | Limit | The menu | The menu | The menu | `chat/menus.md` | Written | `api/chat_actions.go` |
| Do something from the menu in a chat with another business: the answer is a note only your side sees | Action | A business's chat, Open tools, What would you like to do? | A business's chat, Tools, Ask Taskiem | No | `chat/menus.md` | Written | `web:pages/ChatMenu#MenuCard` `api:POST /v1/chat/actions/{id}/run` `mobile/lib/chat/tools_tray.dart` |
| "Let's leave it for now." after three answers that do not fit | Limit | No | No | WhatsApp, Telegram or Slack | `chat/menus.md` | Written | `api/chat_menus.go` |
| "The menu could not be loaded." | Message | The menu, Try again | The menu, Try again | No | `chat/menus.md` | Written | `web:pages/ChatMenu#MenuCard` `mobile/lib/chat/menu_card.dart` |
| All the words you can send, in one long list | Action | Type "help all" | Type "help all" | Type "help all" | `chat/menus.md` | Written | `api/chat_menus.go` |

## Tools in the chat

Selling, checking stock, sending an invoice and more, over the chat.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Tools | Screen | A chat, Open tools | A chat, Tools | Send "tools": links that open them on the web | `chat/tools.md` | Written | `web:pages/ChatTools#ToolSheet` `phone:chat/tool_sheet#ToolSheet` `phone:chat/taskiem#TaskiemScreen` `api/chat_tool_requests.go` |
| Open a tool by its word | Action | Type "/" and its name | Type "/" and its name | Send "/" and its name, like "/stock": a link to it | `chat/tools.md` | Written | `web:pages/ChatComposer#ComposerView` `phone:chat/taskiem#TaskiemScreen` `api/chat_tool_requests.go` |
| The tools you opened last | Screen | Tools, Recent | Tools, the first ones | No | `chat/tools.md` | Written | `web/src/pages/ChatTools.tsx` `mobile/lib/chat/tools_tray.dart` |
| Search inside a tool | Action | A tool's sheet, Search | A tool's sheet, Search; or type in the message box with the tool in it | No | `chat/tools.md` | Written | `web:pages/ChatTools#ToolSheet` `phone:chat/tool_sheet#ToolSheet` |
| Show only some of a tool's things, such as Low stock or Hidden | Setting | A tool's sheet, Show | A tool's sheet, Show | No | `chat/tools.md` | Written | `web:pages/ChatTools#ToolSheet` `phone:chat/tool_sheet#ToolSheet` |
| Tool: Sell | Screen | Taskiem chat, "Open tools", Sell | Orders, "+", "Record a sale"; or Tools, Sell | Type `/sell` | `stock/recording-sales.md` | Written | `web:pages/ChatTools#ToolSheet` `phone:chat/tool_sheet#ToolSheet` `chat:sales.sell` |
| Tool: Handover, for a shift manager | Screen | Tools, Handover, or type "/handover" and press it | Tools, Handover | No | `team/hand-a-shift-over.md` | Written | `web:pages/ChatTools#ToolSheet` `phone:chat/tool_sheet#ToolSheet` `chat:sales.handover` |
| Tool: Availability (for riders and businesses that deliver for others) | Screen | Tools, Availability | Tools, Availability | No | `desk/for-riders.md` | Written | `web/src/lib/tools.ts` `phone:chat/tool_sheet#ToolSheet` `mobile/lib/chat/tools.dart` |
| Tool: Products | Screen | Tools, Products | Tools, Products | Type "/products" | `shop/products.md` | Written | `web:pages/ChatTools#ToolSheet` `phone:chat/tool_sheet#ToolSheet` |
| Tool: Services | Screen | Tools, Services; or Storefront, Bookings, "Services" | Tools, Services | Type "/services" | `shop/services.md` | Written | `web:pages/ChatTools#ToolSheet` `phone:chat/tool_sheet#ToolSheet` |
| Tool: Stock | Screen | Tools, Stock | Tools, Stock | Type "/stock" | `stock/items.md` | Written | `web:pages/ChatTools#ToolSheet` `phone:chat/tool_sheet#ToolSheet` |
| Tool: Price lists | Screen | Tools, Price lists | Tools, Price lists | Type `/prices` in the web chat with Taskiem | `stock/price-lists.md` | Written | `web:pages/ChatTools#ToolSheet` `phone:chat/tool_sheet#ToolSheet` `chat:products.prices` |
| Tool: Orders (orders from linked businesses only) | Screen | Tools, Orders, or type "/orders" | Tools, Orders | No | `orders/orders-page.md` | Written | `web:pages/ChatTools#ToolSheet` `phone:chat/tool_sheet#ToolSheet` |
| Tool: Tables | Screen | Tools, Tables | Tools, Tables | Type "/tables" for a link; "tables", "find" and "add to" for the rows | `chat/tools.md` | Written | `web:pages/ChatTools#ToolSheet` `phone:chat/tool_sheet#ToolSheet` |
| Tool: Your orders (to suppliers). For a supplier not on Taskiem it is for looking only | Screen | Tools, Your orders | Tools, Your orders | Type "/purchases" | `stock/orders-to-suppliers.md` | Written | `web:pages/ChatTools#ToolSheet` `phone:chat/tool_sheet#ToolSheet` |
| Tool: Bills | Screen | Tools, Bills | Tools, Bills | Type "/bills" | `paying/supplier-bills.md` | Written | `web:pages/ChatTools#ToolSheet` `phone:chat/tool_sheet#ToolSheet` `phone:chat/bills_page#BillsPage` `phone:chat/bills_page#_BillsPage` `chat:buying.bills` |
| Tool: Invoices | Screen | The Taskiem chat, Open tools, Invoices | The Taskiem chat, its tools, Invoices | Type "/invoices" | `invoices/send-an-invoice.md` | Written | `web:pages/ChatTools#ToolSheet` `phone:chat/tool_sheet#ToolSheet` `chat:money.invoices` |
| Send an invoice, from the chat's Money topic: asks who, how much and what for | Action | The Taskiem chat, type "money", Send an invoice | The Taskiem chat, type "money", Send an invoice | Type "money", then Send an invoice | `invoices/send-an-invoice.md` | Written | `chat:money.invoice` `api/chat_actions.go` |
| Tool: Money | Screen | Tools, Money | Tools, Money | Type "/money" | `money/money.md` | Written | `web:pages/ChatTools#ToolSheet` `phone:chat/tool_sheet#ToolSheet` `chat:money.week` |
| Tool: Customers, with your chat link and offers | Screen | Tools, "Customers" | Tools, "Customers" | No | `orders/customer-chats.md` | Written | `web:pages/CustomerChatSettings#CustomersSheet` `phone:chat/chat_link_page#_CustomersSheet` `phone:chat/tool_sheet#ToolSheet` `mobile/lib/chat/tools.dart` |
| School tools: Students, Record a payment, Debtors, Clearance (when the chat's tools are on for the business) | Screen | No (Schools, in the menu) | Tools | Type "tools" for the links, with Receipts too | `schools/school-in-chat.md` | Written | `phone:chat/taskiem#TaskiemScreen` `api/chat_tool_requests.go` |
| Briefing: today's numbers again | Action | Tools, Briefing; or type "briefing" | Tools, Briefing; or type "briefing" | No | `chat/tools.md` | Written | `phone:chat/taskiem#TaskiemScreen` `web/src/pages/ChatStaff.tsx` |
| A cashier and a shift manager see only their role's tools | Limit | Tools | Tools | Send "tools" | `chat/tools.md` | Written | `web/src/lib/tools.ts` `mobile/lib/chat/tools.dart` `api/chat_tool_requests.go` |
| The number on a tool: 5 low, 1 new, 2 to pay | Screen | Tools | Tools | No | `chat/tools.md` | Written | `web/src/lib/tools.ts` `mobile/lib/chat/tools_tray.dart` |
| "No tool called" and the word | Message | Type "/" and a word that is no tool | Type "/" and a word that is no tool | No | `chat/tools.md` | Written | `web/src/pages/ChatTools.tsx` `mobile/lib/chat/tools_tray.dart` |
| Put a list tool in the message box, look in it by typing, See all, put it away | Action | No | Tools, a tool with a list | No | `chat/tools.md` | Written | `mobile/lib/chat/tool_in_box.dart` |
| The tray in a linked business's chat: Buying, Selling, Ask Taskiem, and what is owed | Screen | No | A business's chat, Tools | No | `chat/tools.md` | Written | `mobile/lib/chat/tools_tray.dart` |
| Look in a table, search one column, sort it | Action | Tools, Tables, a table | Tools, Tables, a table, Search in and Sort | Type "find", the table and a word | `chat/tools.md` | Written | `web/src/pages/TableViewer.tsx` `mobile/lib/chat/table_tool.dart` |
| Add or change a row in the Tables tool | Action | Tools, Tables, a table, Add a row | Tools, Tables, a table, Add a row | Type "add to" and the table | `chat/tools.md` | Written | `web:pages/ChatToolForms#TableTool` `mobile/lib/chat/table_tool.dart` |
| Remove a row in the Tables tool | Action | No | Tools, Tables, a table, a row, Remove this row | No | `chat/tools.md` | Written | `mobile/lib/chat/table_tool.dart` |
| A table kept by Taskiem cannot be changed | Limit | Tools, Tables, a table | Tools, Tables, a table | Type "add to" and the table | `chat/tools.md` | Written | `web:pages/ChatToolForms#TableTool` `mobile/lib/chat/table_tool.dart` |
| Tasks: to do, and given | Screen | Tools, Tasks | Tools, Tasks | Type "my tasks" | `team/do-and-follow-tasks.md` | Written | `phone:chat/taskiem#TaskiemScreen` `chat:staff.mine` |
| Add a ready-made tool | Action | Templates, Tools for the chat | Tools, Add a tool | No | `building/templates.md` | Written | `phone:chat/taskiem#TaskiemScreen` `mobile/lib/chat/recipes.dart` |
| A product's category | Setting | Tools, Products, a product, Category | Tools, Products, a product | No | `shop/products.md` | Written | `web:pages/ChatToolForms#CategoryField` |
| Add something to count | Action | Tools, Stock, Add something to count | No: open the Stock page and tap + | Type "add 20 yards of ankara fabric" | `stock/items.md` | Written | `web:pages/ChatToolForms#CountAdd` `phone:chat/tool_sheet#ToolSheet` `chat:stock.new` |
| Counted by: the stock item a product is counted by | Setting | Tools, Products, a product, Counted by | A product's form, Counted by | No | `stock/sizes-and-colours.md` | Written | `web:pages/ChatToolForms#CountedByForm` |
| Add or change a service | Action | Tools, Services, Add service | Tools, Services, Add service | Type "add service Haircut 30 2000" to add; no word changes one | `shop/services.md` | Written | `web:pages/ChatToolForms#ServiceForm` `phone:chat/tool_sheet#ToolSheet` `chat:products.service` |
| Remove a service | Action | Tools, Services, a service, Remove this service | Tools, Services, a service, Remove this service | No | `shop/services.md` | Written | `web:pages/ChatToolForms#ServiceForm` `mobile/lib/chat/service_form.dart` |
| A service takes 5 to 480 minutes | Limit | Tools, Services | Tools, Services | Yes, the same | `shop/services.md` | Written | `web/src/lib/bookings.ts` `mobile/lib/chat/service_form.dart` |
| Take a delivery through its steps: Accept, Picked up, Arrived, Delivered | Action | Tools, Orders, a delivery | The Deliveries tab, a delivery | No | `desk/for-riders.md` | Written | `web:pages/ChatToolForms#DeliveryView` `mobile/lib/chat/deliveries_tab.dart` |
| Customer not home, and Can't take it | Action | Tools, Orders, a delivery | The Deliveries tab, a delivery | No | `desk/for-riders.md` | Written | `web:pages/ChatToolForms#DeliveryView` `mobile/lib/chat/deliveries_tab.dart` |
| Add a row to a table from the chat | Action | Tools, Tables, a table, Add a row | Tools, Tables, a table | Type "add to" and the table's name | `building/tables.md` | Written | `web:pages/ChatToolForms#TableTool` `phone:chat/tool_sheet#ToolSheet` `chat:lists.add` |
| Make one product with sizes and colours | Action | Tools, Products, "Make one product with sizes and colours" | Tools, Products, "Make one product with sizes and colours" | No | `stock/sizes-and-colours.md` | Written | `web:pages/ChatTools#ToolSheet` `phone:chat/tool_sheet#ToolSheet` |

## Your own tools in chat

Calling a workflow from the chat by a word, and what it answers. The Building area lists the rest.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Use it from chat: make a workflow a tool | Setting | A workflow's settings, Use it from chat | No | No | `chat/your-own-tools.md` | Written | `web:pages/UseFromChat#UseFromChat` |
| The word people type, like /expense | Setting | Use it from chat | No | Type "/" and the word | `chat/your-own-tools.md` | Written | `web:pages/UseFromChat#UseFromChat` |
| What a tool gives back: Total spent and the like | Setting | Use it from chat, Where it comes from | No | No | `chat/your-own-tools.md` | Written | `web:pages/UseFromChat#AddOutput` `web:pages/UseFromChat#OutputSelect` |
| What should it say back?: A sentence, A card, A list, or just that it is done | Setting | Use it from chat, What should it say back? | No | No | `chat/your-own-tools.md` | Written | `web:pages/UseFromChat#AnswerEditor` |
| A card's title, reference, status, amount and lines | Setting | Use it from chat, A card | No | No | `chat/your-own-tools.md` | Written | `web:pages/UseFromChat#AnswerEditor` `web:pages/UseFromChat#PickField` `web:pages/UseFromChat#OutputSelect` |
| A list's heading, rows and words when there are none | Setting | Use it from chat, A list | No | No | `chat/your-own-tools.md` | Written | `web:pages/UseFromChat#AnswerEditor` `web:pages/UseFromChat#OutputSelect` |
| Only a workflow you start by hand can be used from chat | Limit | Use it from chat | No | No | `chat/your-own-tools.md` | Written | `web:pages/UseFromChat#UseFromChat` |
| A tool's own page, to open from a link | Screen | The link to the tool | The link opens in the phone's browser | No | `chat/your-own-tools.md` | Written | `route:/tools/:command` |
| Open a tool from the app's icon | Action | No | Hold Taskiem's icon on your phone's home screen | No | `chat/your-own-tools.md` | Written | `mobile/lib/app/shortcuts.dart` |
| Add a ready-made tool: choose it, give it a word, save it as a draft | Action | Templates, Tools for the chat | A chat, Tools, Add a tool | No | `chat/your-own-tools.md` | Written | `web:pages/Templates#TemplateDetail` `mobile/lib/chat/recipes.dart` |
| Its name, and What it is for | Setting | Use it from chat | No | No | `chat/your-own-tools.md` | Written | `web:pages/UseFromChat#UseFromChat` |
| A word Taskiem uses, or another tool has, is refused | Limit | Use it from chat, Publish | No | No | `chat/your-own-tools.md` | Written | `web/src/lib/toolbuild.ts` `engine/wdcheck/tool.go` |
| Answers at once, Asks yes first, Asks for your passkey | Screen | Use it from chat, As published; the tool's page | The tool's sheet | No | `chat/your-own-tools.md` | Written | `web:pages/MadeToolSheet#ToolPage` `phone:chat/made_tools#MadeToolSheet` |
| Pin an answer as a page | Action | A tool's answer, Pin as a page | No | No | `chat/your-own-tools.md` | Written | `web:pages/MadeToolSheet#MadeToolSheet` |
| Buttons on an answer last 7 days; one that works once says who pressed it | Limit | A tool's answer | A tool's answer | Tap the button | `chat/your-own-tools.md` | Written | `api/tools_buttons.go` |

## Cards that need you

What Taskiem puts at the end of your conversation, and dealing with it there.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Today's briefing, from 8 in the morning | Screen | Chat, Taskiem | Chats, Taskiem | No | `chat/cards-that-need-you.md` | Written | `web/src/pages/ChatStaff.tsx` `mobile/lib/chat/alerts.dart` `api/chat_briefing.go` |
| Put the briefing away for today | Action | Today's briefing, Got it | Today's briefing, Got it | No | `chat/cards-that-need-you.md` | Written | `web/src/pages/ChatStaff.tsx` `mobile/lib/chat/alerts.dart` |
| Later: put a card off, only for you | Action | A card, Later | A card, Later; Not now on a late invoice; its cross on low stock and money not matched | No | `chat/cards-that-need-you.md` | Written | `api:POST /v1/chat-alerts/later` `web/src/pages/ChatAlerts.tsx` `mobile/lib/chat/alerts.dart` |
| Later lasts 4 hours, or 24 hours after a reminder is sent | Limit | A card, Later | A card, Later | No | `chat/cards-that-need-you.md` | Written | `api:POST /v1/chat-alerts/later` `api/chat_alerts.go` |
| At most 20 cards at a time, and 5 of one kind | Limit | Chat, Taskiem | Chats, Taskiem | No | `chat/cards-that-need-you.md` | Written | `api/chat_alerts.go` |
| Running low: reorder, or record stock in | Action | The card in the Taskiem chat, "Reorder" or "Record stock in" | The card in the Taskiem chat, "Reorder" or "Record stock in" | No | `stock/running-out.md` | Written | `web/src/pages/ChatAlerts.tsx` `mobile/lib/chat/alerts.dart` |
| A late invoice: Send reminder | Action | The card, Send reminder, then Send reminder again | The card, Send reminder, then Send reminder again | No | `invoices/change-or-cancel-an-invoice.md` | Written | `web/src/pages/ChatAlerts.tsx` `mobile/lib/chat/alerts.dart` `phone:chat/alerts#askRemind` |
| A new order from a linked business: Review order | Action | No card: the bar at the top of the chat, or Orders | No card: the bar at the top of the chat, or Orders | No | `linked/orders-from-linked-businesses.md` | Not for users: the card is off on purpose; the bar over the chat says it | `api/chat_alerts.go` |
| An order waiting for a rider: Assign rider | Action | The card, Assign rider | The card, Assign rider | Type "order TK-A1B2C3 to Musa" | `desk/giving-orders-to-riders.md` | Written | `web:pages/ChatAlerts#RiderSheet` `phone:chat/taskiem#TaskiemScreen` `chat:riders.give` |
| Money not matched: match it to an order | Action | The card, Match beside the order, or Another invoice | The card, tap the order, or Another invoice | The card in the Taskiem chat | `money/match-money-to-orders.md` | Written | `web:pages/ChatAlerts#MatchSheet` `api:POST /v1/taskiem-chat/money-match` |
| Something needs your OK: Approve or Decline | Action | The card, Approve or Decline | The card, Approve or Decline | Press Approve or Reject on the message | `building/approvals.md` | Written | `web:pages/ChatAlerts#ApproveSheet` `phone:chat/approve#ApproveSheet` |
| A comment with your decision | Setting | Approve it?, A comment | Approve it?, A comment | No | `building/approvals.md` | Written | `web:pages/ChatAlerts#ApproveSheet` `phone:chat/approve#ApproveSheet` `phone:chat/approve#TkTextBox` |
| Prove it's you to approve: your passkey, or a code from your authenticator app | Action | Approve it? | Approve it? | A payment that needs a passkey is approved in the app or on the web | `building/approvals.md` | Written | `web:pages/ChatAlerts#ApproveSheet` `phone:chat/approve#ApproveSheet` |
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
| A chart of your sales: today, yesterday, the last 7 days, the 7 days before, or this month | Screen | Chat, Taskiem: type "how did we do this week" | Chats, Taskiem: type "how did we do this week" | Type "how did we do this week" (in words, no chart) | `chat/cards-that-need-you.md` | Written | `web/src/pages/ChatStaff.tsx` `mobile/lib/chat/taskiem.dart` `chat:sales.week` |
| Bring the briefing back, or have it before 8 | Action | Type "briefing"; or Tools, Briefing | Type "briefing"; or Tools, Briefing | No | `chat/cards-that-need-you.md` | Written | `web/src/pages/ChatStaff.tsx` `web/src/lib/staff.ts` `mobile/lib/chat/taskiem.dart` `api/chat_briefing.go` |
| Every kind of card, who gets it and its buttons | Screen | Chat, Taskiem | Chats, Taskiem | No | `chat/cards-that-need-you.md` | Written | `web/src/pages/ChatAlerts.tsx` `mobile/lib/chat/alerts.dart` `api/chat_alerts.go` |
| How many cards wait: "4 things need you" | Message | Chat, Taskiem in the list | Chats, Taskiem in the list | No | `chat/cards-that-need-you.md` | Written | `web/src/pages/Links.tsx` `mobile/lib/chat/chats.dart` |
| No cards and no chart while Chat tools is off | Limit | Settings, Chat tools | Settings, For everyone here, Chat tools | No | `chat/cards-that-need-you.md` | Written | `api/chat_alerts.go` `api/chat_briefing.go` |
| A customer has waited 30 minutes for an answer | Action | The card, Answer them | The card, with only Later; open the chat from Chats | No | `chat/cards-that-need-you.md` | Written | `api/customer_app.go` `web/src/pages/ChatAlerts.tsx` `mobile/lib/chat/alerts.dart` |
| An order needs a rider: Assign rider | Action | No card: Orders | No card: Orders | No | `desk/giving-orders-to-riders.md` | Not for users: the card is off on purpose; the bar over the chat says it | `api/chat_alerts.go` |

## Writing and sending

The box at the bottom of a chat, and everything you can put in a message.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| The message box | Screen | A chat, at the bottom | A chat, at the bottom | No | `chat/writing-and-sending.md` | Written | `web:pages/ChatComposer#ComposerView` `phone:chat/taskiem#TaskiemScreen` |
| Attach a photo | Action | The clip, Photo; or drop it on the chat, or paste it | Attach, Photo | Send a photo | `chat/writing-and-sending.md` | Written | `web:pages/ChatComposer#ComposerView` `mobile/lib/chat/attach_tray.dart` |
| Take a photo to send | Action | Take a photo; or the clip, Camera | Take a photo; or Attach, Camera | Send a photo | `chat/writing-and-sending.md` | Written | `web:pages/CameraSheet#CameraSheet` `web:pages/ChatComposer#ComposerView` `mobile/lib/chat/composer.dart` |
| Attach a document | Action | A chat with a business, a person or a group: the clip, Document | A chat with a business, a person or a group: Attach, Document | WhatsApp or Telegram: the file with "... @" and the business's name as its caption | `chat/writing-and-sending.md` | Written | `web:pages/ChatComposer#ComposerView` `mobile/lib/chat/attach_tray.dart` `api/chat_direct.go` |
| Attach a saved thing | Action | Type "@", then Saved | Attach, Saved | Type "@" and its name | `paying/saved-things.md` | Written | `mobile/lib/chat/attach_tray.dart` `phone:chat/taskiem#TaskiemScreen` |
| Send money from the box | Action | No (type it, or Open tools) | Attach, Send money | Type "pay @chidi 45k" | `paying/pay-someone.md` | Written | `phone:chat/taskiem#TaskiemScreen` `chat:pay.person` |
| Pay a bill from the box (airtime, data, electricity, TV) | Action | No (type it in the chat, or use Pay people) | Taskiem chat, Attach, Pay a bill | Type "recharge 500 MTN airtime to @mum" | `paying/airtime-data-electricity-tv.md` | Written | `phone:chat/taskiem#TaskiemScreen` |
| Add a caption to a photo or a file | Action | The box, Add a caption | The box, Add a caption | The photo's caption | `chat/writing-and-sending.md` | Written | `web:pages/ChatComposer#ComposerView` `mobile/lib/chat/composer.dart` |
| Add an emoji | Action | Emoji, while Chat tools is off; else the device's own | The keyboard | The keyboard | `chat/writing-and-sending.md` | Written | `web:pages/ChatComposer#ComposerView` `phone:chat/emoji_panel#_Tab` |
| Choose the skin tone of emoji | Setting | Emoji, Skin tone (Chat tools off); or a message's menu, + | A message's menu, +, Skin tone | No | `chat/writing-and-sending.md` | Written | `web/src/pages/EmojiPanel.tsx` `phone:chat/emoji_panel#_Tab` |
| Record a voice note in a chat: hold and let go, or tap, Done and Send; slide left cancels | Action | The microphone | The microphone | Send a voice note | `voice/voice-notes.md` | Written | `web:pages/ChatComposer#ComposerView` `mobile/lib/chat/composer.dart` |
| Send a voice note in the Taskiem chat: it is read as if typed, and is not kept as a note | Action | Chat, Taskiem, the microphone | Chats, Taskiem, the microphone | Send a voice note on WhatsApp or Telegram | `voice/voice-notes.md` | Written | `api:POST /v1/taskiem-chat/files` `phone:chat/taskiem#TaskiemScreen` |
| Type by voice in a long box (not in the box of a chat) | Action | A long box, the microphone, then Done | A long box, the microphone, then Done | No | `voice/type-by-voice.md` | Written | `phone:chat/approve#TkTextBox` `web:voiceType#VoiceTextarea` |
| Tag a business, a product, an invoice, an order, a customer or a person | Action | Type "@", "#", or "/invoice ", "/bill ", "/order ", "/purchase ", "/product ", "/customer " | The same words | Name it in your words | `chat/writing-and-sending.md` | Written | `web:pages/ChatComposer#ComposerView` `phone:chat/taskiem#TaskiemScreen` `api/chat_refs.go` |
| Edit a message you sent | Action | A business's chat, the message's menu, Edit | A business's chat, the message's menu, Edit | No | `linked/chatting-with-a-business.md` | Written | `web:pages/ChatComposer#ComposerView` `mobile/lib/chat/composer.dart` `api:PATCH /v1/link-chats/{link}/messages/{id}` |
| Reply to a message | Action | The message's menu, Reply | The message's menu, Reply | Reply to the message in WhatsApp or Telegram | `linked/chatting-with-a-business.md` | Written | `web:pages/ChatComposer#ComposerView` `mobile/lib/chat/composer.dart` |
| A link's card, or send without the preview | Action | Over the box, Send without the preview (not in Taskiem's chat) | Over the box, Send without the preview (not in Taskiem's chat) | No | `chat/writing-and-sending.md` | Written | `web/src/pages/ChatLinks.tsx` `mobile/lib/chat/link_preview.dart` |
| Open, copy or share a link in a message | Action | Press the link: it opens in a new tab | Tap it to open; hold it: Open, Copy link, Share | No | `chat/writing-and-sending.md` | Written | `phone:chat/link_preview#showLinkMenu` |
| Say sure before something that cannot be undone | Action | A question with two buttons | A question with two buttons | Reply "yes" or "cancel" | `chat/writing-and-sending.md` | Written | `web:pages/ConfirmSheet#useConfirm` |
| Put a picture on a product: from your phone or computer, the camera or a link | Action | The Products tool, a product: "Take a photo", "From your computer", "Paste a link" | The product: "Camera", "Gallery", "Link" | Send a photo with a new product's name and price | `shop/products.md` | Written | `web:pages/PhotoAdd#PhotoAdd` |
| Only one file goes in a message | Limit | A chat | A chat | No | `chat/writing-and-sending.md` | Written | `web:pages/ChatComposer#ComposerView` |
| A photo is at most 10 MB in every chat, JPEG, PNG or WebP | Limit | A chat | A chat | Send a photo | `chat/writing-and-sending.md` | Written | `web:pages/ChatComposer#ComposerView` `api:POST /v1/taskiem-chat/files` `engine/media/media.go` |
| A document to a business, a person or a group is at most 25 MB | Limit | The chat | The chat | On WhatsApp or Telegram, to a business | `chat/writing-and-sending.md` | Written | `web:pages/ChatComposer#ComposerView` `engine/media/chatfile.go` |
| Taskiem's chat does not take documents | Limit | Chat, Taskiem | Chats, Taskiem | Excel and CSV only, on WhatsApp or Telegram | `chat/writing-and-sending.md` | Written | `web:pages/ChatComposer#ComposerView` `api/chat_tables_files.go` |
| Take a photo or a file off before sending | Action | Over the box, Remove | Over the box, Remove | No | `chat/writing-and-sending.md` | Written | `web:pages/ChatComposer#ComposerView` `mobile/lib/chat/composer.dart` |
| Words not sent are kept as a draft, until the browser tab or the app is closed | Action | A chat; "Draft:" in the list | A chat; "Draft:" in the list | No | `chat/writing-and-sending.md` | Written | `web/src/lib/drafts.ts` `mobile/lib/chat/chats.dart` |
| Start a new line without sending | Action | Shift and Enter | The keyboard's enter key | No | `chat/writing-and-sending.md` | Written | `web:pages/ChatComposer#ComposerView` `mobile/lib/chat/composer.dart` |
| Which things each role can tag | Limit | The list of tags | The list of tags | No | `chat/writing-and-sending.md` | Written | `api/chat_refs.go` |
| A linked business named with "@" in Taskiem's chat is sent the message (Chat tools on) | Action | Chat, Taskiem | Chats, Taskiem | The chat with Taskiem | `chat/writing-and-sending.md` | Written | `api/chat_direct.go` |
| Add a product by sending its photo with a name and a price | Action | Chat, Taskiem: a photo with a caption | Chats, Taskiem: a photo with a caption | Send a photo with a caption | `chat/writing-and-sending.md` | Written | `api/whatsapp_storefront.go` |
| A message is at most 4,000 characters | Limit | A chat | A chat | No | `chat/writing-and-sending.md` | Written | `engine/links/messages.go` `api/chat_history.go` `api/people_messages.go` |

## Files in a chat

Opening, keeping and passing on what was sent.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Open a PDF from a chat | Screen | The file: Taskiem's PDF viewer | The file: Taskiem's PDF viewer | No | `chat/files.md` | Written | `phone:chat/file_card#PdfViewerScreen` `web/src/pages/ChatFiles.tsx` |
| Save a PDF | Action | The PDF, Download | The PDF, Save | No | `chat/files.md` | Written | `phone:chat/file_card#PdfViewerScreen` `web/src/pages/ChatFiles.tsx` |
| Share a PDF | Action | No | The PDF, Share | No | `chat/files.md` | Written | `phone:chat/file_card#PdfViewerScreen` |
| Open a PDF in a new tab | Action | The PDF, Open in a new tab | No | No | `chat/files.md` | Written | `web/src/pages/ChatFiles.tsx` |
| Open a Word, Excel or other document | Action | The file: it downloads | The file: it opens in another app, or the share list if none can | No | `chat/files.md` | Written | `mobile/lib/chat/file_card.dart` `web/src/pages/ChatFiles.tsx` |
| Look at a photo in full | Action | The photo: it opens in a new tab | The photo; pinch to look closer; Close | No | `chat/files.md` | Written | `web/src/pages/Conversation.tsx` `mobile/lib/chat/attachments.dart` |
| Save a photo from a chat | Action | The photo, then the browser's own way | No | No | `chat/files.md` | Written | `web/src/pages/Conversation.tsx` `mobile/lib/chat/attachments.dart` |
| "Protected PDF": a PDF with a password shows no picture | Message | The file | The file | No | `chat/files.md` | Written | `web/src/lib/chatfiles.ts` `mobile/lib/chat/file_card.dart` |

## Scanning a code

Reading a barcode or QR code with the phone's camera.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Scan a code | Screen | No | Hold Taskiem's icon, Scan a code; a form's Scan the code; a tool's Scan | No | `chat/scan-a-code.md` | Written | `phone:chat/code_scanner#CodeScanScreen` `phone:chat/code_scanner#_CodeScanScreenOpen` `mobile/lib/chat/scan_start.dart` |
| Type the code instead | Action | No | Scan a code, Type the code instead | No | `chat/scan-a-code.md` | Written | `phone:chat/code_scanner#CodeScanScreen` |
| Scan many codes, one after another | Action | No | Count the shelf, "Scan to count"; then "Done" | No | `stock/counting-the-shelf.md` | Written | `phone:chat/code_scanner#CodeScanScreen` |
| Allow the camera | Action | No | Scan a code; the phone's settings | No | `chat/scan-a-code.md` | Written | `phone:chat/code_scanner#CodeScanScreen` |
| Scan another, after one code | Action | No | What this code starts, Scan another | No | `chat/scan-a-code.md` | Written | `phone:chat/scan_start#ScanOffersScreen` `api/scan_offers.go` |
| Scan a code into a tool's form | Action | No | A tool, Scan beside the box | No | `chat/scan-a-code.md` | Written | `phone:chat/code_scanner#CodeScanScreen` `mobile/lib/chat/made_tools.dart` |
| Who can start what a code starts: owner, admin, builder and operator | Limit | No | What this code starts | No | `chat/scan-a-code.md` | Written | `phone:chat/scan_start#ScanOffersScreen` `api/scan_offers.go` `engine/access/access.go` |
| Which codes are read: QR, EAN-13, EAN-8, UPC-A, UPC-E, Code 128 | Limit | No | Scan a code | No | `chat/scan-a-code.md` | Written | `phone:chat/code_scanner#CodeScanScreen` `engine/wd/devicefields.go` |
| Not taken; Nothing takes this code yet; That shortcut was for another business | Message | No | Scan a code; What this code starts; Taskiem's icon | No | `chat/scan-a-code.md` | Written | `phone:chat/code_scanner#CodeScanScreen` `phone:chat/scan_start#ScanOffersScreen` `api/scan_offers.go` `phone:main#_Home` |

## Taskiem on You

Your own conversation with Taskiem outside any business: your money and your saved things.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Taskiem on You | Screen | You, Taskiem | Chats on You, Taskiem | No | `chat/taskiem-on-you.md` | Written | `phone:chat/you_taskiem#YouTaskiemScreen` `api:POST /v1/me/taskiem-chat` |
| Ask about your own balance or account number | Action | You, Taskiem: type "balance" or "my account number" | Chats on You, Taskiem: the same words | No | `chat/taskiem-on-you.md` | Written | `api:POST /v1/me/taskiem-chat` `phone:chat/you_taskiem#YouTaskiemScreen` |
| Send money or buy airtime by typing | Action | You, Taskiem | Chats on You, Taskiem | Type "send 5k to @mum" or "recharge 500 MTN to 08031234567" | `you/send-money.md` | Written | `api:POST /v1/me/taskiem-chat` `phone:chat/you_taskiem#YouTaskiemScreen` |
| Do something from the menu on You | Action | You, Taskiem: type "menu" or "help", then Pay, Smarto or Saved things | Chats on You, Taskiem: the same | No | `chat/taskiem-on-you.md` | Written | `api:POST /v1/me/chat/actions/{id}/run` `phone:chat/you_taskiem#YouTaskiemScreen` |
| Close a menu on You | Action | You, Taskiem, a menu, Close this menu | Chats on You, Taskiem, a menu, Close this menu | No | `chat/taskiem-on-you.md` | Written | `api:POST /v1/me/taskiem-chat/menus/{id}/close` |
| Send Taskiem a voice note on You | Action | You, Taskiem, the microphone | Chats on You, Taskiem, the microphone | No | `chat/taskiem-on-you.md` | Written | `api:POST /v1/me/taskiem-chat/files` `phone:chat/you_taskiem#YouTaskiemScreen` |
| Delete your voice note's recording on You | Action | You, Taskiem, the voice note's menu, Delete the recording | Chats on You, Taskiem, hold the voice note, Delete the recording | No | `chat/taskiem-on-you.md` | Written | `api:DELETE /v1/me/taskiem-chat/{id}/recording` `phone:chat/you_taskiem#YouTaskiemScreen` |
| Photos are not read on You | Limit | You, Taskiem | Chats on You, Taskiem | No | `chat/taskiem-on-you.md` | Written | `api:POST /v1/me/taskiem-chat/files` `phone:chat/you_taskiem#YouTaskiemScreen` |
| It needs your wallet open first | Limit | You, Taskiem | Chats on You, Taskiem | No | `chat/taskiem-on-you.md` | Written | `api:POST /v1/me/taskiem-chat` `phone:chat/you_taskiem#YouTaskiemScreen` |
| Save, call up and ask about your own saved things by typing on You | Action | You, Taskiem: type "save mum: GTBank 0123456789", then "@mum" | Chats on You, Taskiem: the same words | No | `chat/taskiem-on-you.md` | Written | `api/you_chat.go` |
| Ask where your own order is: it points to Orders on You | Action | You, Taskiem: type "my orders" | Chats on You, Taskiem: the same words | No | `chat/taskiem-on-you.md` | Written | `api/you_chat.go` |
| A business's work typed on You: "That is for a business", with Start something | Message | You, Taskiem | Chats on You, Taskiem | No | `chat/taskiem-on-you.md` | Written | `api/you_chat.go` |
| Your wallet is on hold or closed, or its number is not ready | Message | You, Taskiem | Chats on You, Taskiem | No | `chat/taskiem-on-you.md` | Written | `api/you_chat.go` |
| A voice note's recording is kept 90 days on You | Limit | You, Taskiem | Chats on You, Taskiem | No | `chat/taskiem-on-you.md` | Written | `api/chat_voice_note.go` `api/voice_commands.go` |

## Things other pages explain

Parts found with the chat whose home is another page.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Notifications when Taskiem is closed: Notify me on this device | Setting | Settings, Notifications | Settings, Notifications, Notify me on this phone | No | `settings/notifications.md` | Written | `web:pages/ChatPush#ChatPush` `phone:screens/signed_in#NotificationsPage` |
| Choose the environment to look at: dev or prod | Setting | Activity, the editor, and Secrets & settings, the environment list | No | No | `building/environments.md` | Written | `web:environments#EnvSelect` |
| Allowed hosts | Setting | Secrets & settings, Allowed hosts, with the technical parts on | No | No | `building/workflow-settings.md` | Written | `api:POST /v1/egress` |
| Write or check a step's code | Action | A workflow, a code step | No | No | `building/code-and-json.md` | To do | `api:POST /v1/code/compile` `api:POST /v1/code/generate` |
| Write a workflow as code: the Code tab makes it and checks it | Action | A workflow's Code tab, with the technical parts on | No | No | `building/code-and-json.md` | Written | `api:POST /v1/code/compile` `api:POST /v1/code/generate` |
| Add or change a saved address | Action | Settings on You, Your addresses | Settings on You, Saved addresses | No | `you/saved-addresses.md` | Written | `phone:chat/addresses#AddressSheet` |
| One bill, and paying it | Screen | A bill opened from Tools, Bills, or from its card | Money, Bills, a bill | Type "bill INV-0042" to see it, "pay INV-0042" for an account number | `paying/supplier-bills.md` | Written | `phone:chat/bills_page#BillPage` `phone:chat/bills_page#_BillPage` |
| Say you paid a bill outside Taskiem | Action | Tools, Bills, a bill, I paid outside Taskiem | Tools, Bills, a bill, I paid outside Taskiem | No, not by typing | `paying/supplier-bills.md` | Written | `phone:chat/bills_page#_Declare` |
| Query a bill | Action | Tools, Bills, a bill, Question it | Tools, Bills, a bill, Question it | No | `paying/supplier-bills.md` | Written | `phone:chat/bills_page#_Query` |
| Erase a person's details everywhere in the business | Action | Secrets & settings, Erase a person's details | No | No | `settings/privacy-of-customers.md` | Written | `web:pages/ErasePerson#ErasePerson` `api:POST /v1/pii/erase` |
