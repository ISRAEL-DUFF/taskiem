# People: everything in it

Chats between people on Taskiem: finding someone, message requests, groups, contacts, what others see of you, blocking and reporting. Chats with businesses are in the you list.

## Start a chat with someone

Finding a person by number, link, QR code or your phone's contacts, and writing to them first.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| New chat | Screen | You, Chats, New chat | Chats, New chat | No | `people/start-a-chat.md` | Written | `route:/you/people/*` `web:pages/People#NewChatSheet` `phone:chat/people_find#NewPeopleChatScreen` |
| Find someone by their phone number | Action | New chat, By phone number, Find | New chat, Their phone number, Find | No | `people/start-a-chat.md` | Written | `web:pages/People#NewChatSheet` `phone:chat/people_find#NewPeopleChatScreen` `api:POST /v1/people/lookup` |
| The person you found, with Chat or Message, and Add to contacts | Screen | New chat | New chat | No | `people/start-a-chat.md` | Written | `web:pages/People#FoundPerson` `phone:chat/people_find#FoundPerson` `api:POST /v1/me/people` |
| Open someone's link that you type or paste | Action | New chat, By their link, Open | New chat, Open their link | No | `people/start-a-chat.md` | Written | `web:pages/People#NewChatSheet` `phone:chat/people_find#_OpenLinkSheet` |
| Scan someone's QR code | Action | No | New chat, Scan their QR code | No | `people/start-a-chat.md` | Written | `phone:chat/people_scan#_ScanScreen` `phone:chat/people_scan#ScanView` |
| Find friends from your phone's contacts, if you agree | Action | No (New chat says it is in the app) | New chat, From your contacts, Agree and check my contacts | No | `people/start-a-chat.md` | Written | `phone:chat/people_contacts#ContactsMatchScreen` `api:POST /v1/me/contacts/match` |
| Invite someone who is not on Taskiem | Action | New chat, "Invite on WhatsApp", "Invite by text", or Copy | New chat, Invite (it goes from your phone) | No | `people/start-a-chat.md` | Written | `web:pages/People#NewChatSheet` `phone:chat/people_find#NewPeopleChatScreen` |
| "N of your contacts are on Taskiem" | Message | No | You, Chats | No | `people/start-a-chat.md` | Written | `phone:screens/you#YouHome` |
| At most 50 numbers looked up a day (the page says there is a limit, not the number) | Limit | New chat | New chat | No | `people/start-a-chat.md` | Written | `api:POST /v1/people/lookup` `engine/people/find.go` |
| At most 5,000 of your phone's numbers checked a day (1,000 in your first week) | Limit | No | From your contacts | No | `people/start-a-chat.md` | Written | `phone:chat/people_contacts#ContactsMatchScreen` `api:POST /v1/me/contacts/match` `engine/people/find.go` |
| At most 10 new chats an hour and 30 a day, half in your first week (the page says there is a limit, not the number) | Limit | New chat | New chat | No | `people/start-a-chat.md` | Written | `api:POST /v1/me/people` `api/people_chats.go` |
| Only a few first messages may wait unanswered at once: 2 in your first week, more as people accept you (the page gives no number) | Limit | The chat | The chat | No | `people/start-a-chat.md` | Written | `api:POST /v1/me/people/{id}/messages` `api/people_messages.go` |
| Your first message, and what you see until they accept | Action | The chat | The chat | No | `people/start-a-chat.md` | Written | `web/src/pages/PeopleChat.tsx` `mobile/lib/chat/people_chat.dart` `api/people_messages.go` |
| "Nobody you can find by that number": not on Taskiem, or may not be found by number, never which | Message | New chat | New chat | No | `people/start-a-chat.md` | Written | `engine/people/people.go` `web/src/pages/People.tsx` `mobile/lib/chat/people_find.dart` |

## Your link and QR code

The link that lets people chat with you without knowing your number.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Your link and QR code | Screen | Settings, Chats with people, Your link and QR code; or New chat | Settings, Your link and QR code; or New chat | No | `people/your-link.md` | Written | `route:/you/settings` `web:pages/People#NewChatSheet` `phone:chat/people_find#MyPersonLinkScreen` |
| Copy or share your link | Action | Your link, Copy or Share | Your link, Copy or Share | No | `people/your-link.md` | Written | `web:pages/People#NewChatSheet` `phone:chat/people_find#LinkOnGreen` |
| Replace your link: the old link and QR code stop working | Action | Your link, Replace link | Your link, Replace the link | No | `people/your-link.md` | Written | `web:pages/People#NewChatSheet` `phone:chat/people_find#MyPersonLinkScreen` `api:POST /v1/me/link` |
| The page someone's link opens: Chat on Taskiem | Screen | The link | The link, Chat or Add to contacts | No | `people/your-link.md` | Written | `route:/p/:code` `phone:chat/people_find#PersonLinkScreen` `api:POST /v1/me/people` |
| "This link no longer works", when its owner replaced it | Message | The link | The link | No | `people/your-link.md` | Written | `route:/p/:code` `phone:chat/people_find#PersonLinkScreen` `phone:chat/people_find#_OpenLinkSheet` |
| Let someone scan your QR code | Action | Your link and QR code, Show | Your link and QR code | No | `people/your-link.md` | Written | `web/src/pages/People.tsx` `phone:chat/people_find#LinkOnGreen` |
| "Link not found", when a link was never made or was replaced more than 30 days ago | Message | The link | The link | No | `people/your-link.md` | Written | `route:/p/:code` `engine/people/links.go` |

## Chat with a person

Writing, replying, reacting, and what the ticks and the menu do.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| A chat with a person | Screen | You, Chats, the person | Chats, the person | No | `people/chat-with-a-person.md` | Written | `route:/you/people/:id` `phone:chat/people_chat#PeopleChatScreen` |
| Send words, a photo, a voice note or a document | Action | The chat's box | The chat's box, or the share menu | No | `people/chat-with-a-person.md` | Written | `route:/you/people/:id` `phone:chat/people_chat#PeopleChatScreen` `api:POST /v1/me/people/{id}/messages` `api:POST /v1/me/people/{id}/files` |
| A message is at most 4,000 letters | Limit | The chat's box | The chat's box | No | `people/chat-with-a-person.md` | Written | `api:POST /v1/me/people/{id}/messages` `api:POST /v1/me/groups/{id}/messages` `api/people_messages.go` `api/people_group_messages.go` |
| A photo is at most 10 MB, and a document 25 MB | Limit | The chat's box | The share menu | No | `people/chat-with-a-person.md` | Written | `api:POST /v1/me/people/{id}/files` `api:POST /v1/me/groups/{id}/files` `mobile/lib/chat/people_cards.dart` |
| At most 20 messages a minute to one person or group, half in your first week (the page says there is a limit, not the number) | Limit | The chat | The chat | No | `people/chat-with-a-person.md` | Written | `api:POST /v1/me/people/{id}/messages` `api:POST /v1/me/groups/{id}/messages` `api/people_chats.go` `api/people_groups.go` |
| The ticks: sent, delivered, read | Screen | On your message | On your message | No | `people/chat-with-a-person.md` | Written | `route:/you/people/:id` `phone:chat/people_chat#PeopleChatScreen` `api:POST /v1/me/people/{id}/read` |
| Online, last seen, and typing | Screen | On top of the chat | On top of the chat | No | `people/chat-with-a-person.md` | Written | `route:/you/people/:id` `phone:chat/people_chat#PeopleChatScreen` `api:POST /v1/me/people/{id}/typing` `api:POST /v1/me/presence` |
| React to a message | Action | The small arrow on the message, then an emoji | Hold the message, then an emoji | No | `people/chat-with-a-person.md` | Written | `route:/you/people/:id` `phone:chat/people_chat#PeopleChatScreen` `api:PUT /v1/me/people/{id}/messages/{message}` |
| Reply to one message | Action | The message, Reply | Hold the message, Reply | No | `people/chat-with-a-person.md` | Written | `route:/you/people/:id` `phone:chat/people_chat#PeopleChatScreen` `api:POST /v1/me/people/{id}/messages` |
| Edit a message you sent | Action | The message, Edit | Hold the message, Edit | No | `people/chat-with-a-person.md` | Written | `route:/you/people/:id` `phone:chat/people_chat#PeopleChatScreen` `api:PATCH /v1/me/people/{id}/messages/{message}` |
| A message can be edited for 30 minutes after it is sent | Limit | The message | The message | No | `people/chat-with-a-person.md` | Written | `api:PATCH /v1/me/people/{id}/messages/{message}` `api:PATCH /v1/me/groups/{id}/messages/{message}` `engine/links/edits.go` |
| Delete a message for me, or for everyone | Action | The message, Delete | Hold the message, Delete | No | `people/chat-with-a-person.md` | Written | `web:pages/PeopleChat#DeleteAsk` `phone:chat/people_chat#PeopleChatScreen` `phone:chat/groups#pickAction` `api:DELETE /v1/me/people/{id}/messages/{message}` |
| Delete for everyone works for 24 hours after sending | Limit | The message | The message | No | `people/chat-with-a-person.md` | Written | `web:pages/PeopleChat#DeleteAsk` `api:DELETE /v1/me/people/{id}/messages/{message}` `api:DELETE /v1/me/groups/{id}/messages/{message}` `api/people_chats.go` |
| Forward messages to other chats and groups | Action | The message, Forward | Hold the message, Forward | No | `people/chat-with-a-person.md` | Written | `web:pages/PeopleChat#ForwardSheet` `phone:chat/people_chat#PeopleChatScreen` `api:POST /v1/me/forward` `api:POST /v1/me/people/forward` |
| Forward to at most 5 chats at once, and to one at a time for a message forwarded many times | Limit | Forward to | Forward to | No | `people/chat-with-a-person.md` | Written | `web:pages/PeopleChat#ForwardSheet` `api:POST /v1/me/forward` `api:POST /v1/me/people/forward` `api/people_chats.go` |
| Save a phone, an account or an address from a message | Action | The message, Save as… | Hold the message, Save as… | No | `people/chat-with-a-person.md` | Written | `route:/you/people/:id` `phone:chat/people_chat#PeopleChatScreen` |
| Pay the account on a photo in a group or in a chat with a person (there are no buttons under words there) | Action | The photo's menu, Pay this account or Add to the list | The photo's menu, Pay this account or Add to the list | No | `paying/pay-from-messages.md` | Written | `web/src/pages/PersonChats.tsx` `web/src/pages/GroupChat.tsx` `phone:chat/people_chat#PeopleChatScreen` `phone:chat/pay_collect#PayListBar` |
| Send money to a person from the chat | Action | No | The chat's attach menu, Send money | No | `you/send-money.md` | Written | `phone:chat/people_chat#PeopleChatScreen` `phone:chat/wallet_page#openWalletSend` |
| Mute or unmute a person's notifications | Action | The chat's menu | The chat's menu | No | `people/chat-with-a-person.md` | Written | `route:/you/people/:id` `phone:chat/people_chat#PeopleChatScreen` `api:PUT /v1/me/people/{id}` |
| Archive or bring back a chat with a person | Action | The chat's menu | The chat's menu | No | `people/chat-with-a-person.md` | Written | `route:/you/people/:id` `phone:chat/people_chat#PeopleChatScreen` `api:PUT /v1/me/people/{id}` |
| Delete a chat: they keep their copy | Action | The chat's menu, Delete chat | The chat's menu, Delete this chat | No | `people/chat-with-a-person.md` | Written | `route:/you/people/:id` `phone:chat/people_chat#PeopleChatScreen` `phone:chat/groups#askSure` `api:DELETE /v1/me/people/{id}` |
| Contact info: their name, number and photo as their settings allow | Screen | The chat's menu, Contact info | The chat's menu, About them | No | `people/chat-with-a-person.md` | Written | `web:pages/PeopleChat#InfoSheet` `phone:chat/people_chat#PersonInfoScreen` |
| How your chats are kept: sealed on Taskiem's servers, not end-to-end encrypted | Message | Privacy with people, How your chats are kept | Privacy with people, at the bottom | No | `people/privacy-with-people.md` | Written | `web:pages/People#PeoplePrivacyPage` `phone:chat/people_settings#PeoplePrivacyPage` |
| A warning on a message that looks like a scam, or that asks for a transfer | Message | In the chat | In the chat | No | `people/chat-with-a-person.md` | Written | `route:/you/people/:id` `phone:chat/people_chat#PeopleChatScreen` |
| "This account was deleted", or "can't get messages right now" | Message | In the chat | In the chat | No | `people/chat-with-a-person.md` | Written | `route:/you/people/:id` `phone:chat/people_chat#PeopleChatScreen` |
| Someone you chat with wrote to you | Message | Notification | Notification | No | `people/chat-with-a-person.md` | Written | `push:person` |
| Copy a message's words | Action | The message, Copy | Hold the message, three dots, Copy | No | `people/chat-with-a-person.md` | Written | `web/src/pages/PeopleChat.tsx` `mobile/lib/chat/menu.dart` |
| Tell me when they answer: turn on notifications for this browser | Action | Under the chat's box | No | No | `people/chat-with-a-person.md` | Written | `web/src/pages/PersonChats.tsx` |
| A message that did not go: Retry or Delete | Action | No | Under the message | No | `people/chat-with-a-person.md` | Written | `mobile/lib/chat/unsent.dart` |

## Share things in a chat

Sending a business, a product, an order or a place to a person or a group.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| What you can share | Screen | The chat, Share a card | The chat, the share menu ("Send") | No | `people/share-in-a-chat.md` | Written | `web:pages/PeopleChat#ShareSheet` `mobile/lib/chat/people_cards.dart` |
| Share a business you chat with | Action | Share a card, A business | Send, A business | No | `people/share-in-a-chat.md` | Written | `web:pages/PeopleChat#ShareSheet` `mobile/lib/chat/people_cards.dart` |
| Share a product from a business's shop | Action | Share a card, A product | Send, A product | No | `people/share-in-a-chat.md` | Written | `web:pages/PeopleChat#ShareSheet` `mobile/lib/chat/people_cards.dart` |
| Share one of your orders, or its delivery | Action | Share a card, One of your orders | Send, One of your orders, or A delivery | No | `people/share-in-a-chat.md` | Written | `web:pages/PeopleChat#ShareSheet` `mobile/lib/chat/people_cards.dart` |
| Send a place: where you are now, sent once | Action | Share a card, A place | Send, A place | No | `people/share-in-a-chat.md` | Written | `web:pages/PeopleChat#PlaceSheet` `mobile/lib/chat/people_place.dart` |
| Name the place you send | Action | Send a place, Name it (optional) | Send, A place, A name for it | No | `people/share-in-a-chat.md` | Written | `web:pages/PeopleChat#PlaceSheet` `phone:chat/people_place#_PlaceSheet` |
| Open a place in your map app | Action | The place, See it on a map | The place's card, Open in maps | No | `people/share-in-a-chat.md` | Written | `route:/you/people/:id` `phone:chat/people_chat#PeopleChatScreen` |
| A shared card opened: its price or state now, and what you can do with it | Screen | Tap the card | Tap the card | No | `people/share-in-a-chat.md` | Written | `web:pages/PeopleChat#CardSheet` `phone:chat/people_cards#_LiveCardSheet` |
| Share an order, a business or a product with people and groups from its own page | Action | The order: Share with someone. Discover or the chat's menu: Share, with the business's name | The order: Share with someone. The business: Share. The product: Share with a friend | No | `people/share-in-a-chat.md` | Written | `web:pages/People#ShareToPerson` `phone:chat/groups#pickOneOf` `mobile/lib/chat/people_cards.dart` |

## Ask for a share of a cost

The "Your share" card that asks a friend to pay back their part.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Ask for someone's share of something you paid | Action | Share a card, Your share | Send, Your share | No | `people/your-share.md` | Written | `web:pages/PeopleChat#SplitSheet` `phone:chat/people_cards#_SplitForm` `api:POST /v1/me/people/{id}/messages` |
| Say how much, and what it is for (at most 120 letters) | Action | Your share, Amount and What for | Your share, Their share and What it is for | No | `people/your-share.md` | Written | `web:pages/PeopleChat#SplitSheet` `phone:chat/people_cards#_SplitForm` |
| Choose the account they pay to: your saved one or another | Action | Your share, Pay to, Another account | Your share, Use another account | No | `people/your-share.md` | Written | `web:pages/PeopleChat#AccountFields` `phone:chat/people_cards#_SplitForm` |
| A share is at least ₦1 | Limit | Your share | Your share | No | `people/your-share.md` | Written | `web:pages/PeopleChat#SplitSheet` `phone:chat/people_cards#_SplitForm` |
| Copy the account number from a share card | Action | The card, Copy number | The card, Copy number | No | `people/your-share.md` | Written | `route:/you/people/:id` `phone:chat/people_chat#PeopleChatScreen` |
| Mark a share as paid, or not paid yet | Action | The card, Mark as paid | The card, Mark as paid | No | `people/your-share.md` | Written | `route:/you/people/:id` `phone:chat/people_chat#PeopleChatScreen` `api:POST /v1/me/people/{id}/messages/{message}/paid` `api:POST /v1/me/groups/{id}/messages/{message}/paid` |
| Pay a share from your wallet | Action | The card, Pay from my wallet | The card, Pay from my wallet | Type "pay my share to @tolu" in your Taskiem chat on You | `you/pay-from-my-wallet.md` | Written | `web:pages/WalletPay#WalletPayFlow` `phone:chat/pay_from_wallet#WalletPayPage` |

## Message requests and invites

First messages from people you do not know, and invites to groups, that wait for your answer.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Message requests | Screen | You, Chats, Message requests | Chats, Message requests | No | `people/message-requests.md` | Written | `route:/you/people/requests` `phone:chat/people_find#PeopleRequestsScreen` |
| One request, read before you answer: they are not told you read it | Screen | Message requests, tap it | Message requests, tap it | No | `people/message-requests.md` | Written | `route:/you/people/requests/:id` `phone:chat/people_chat#PeopleChatScreen` |
| Accept a request | Action | The request, Accept | The request, Accept | No | `people/message-requests.md` | Written | `route:/you/people/requests/:id` `phone:chat/people_chat#PeopleChatScreen` `api:POST /v1/me/people/{id}/accept` |
| Delete a request: they are not told | Action | The request, Delete | The request, Delete | No | `people/message-requests.md` | Written | `route:/you/people/requests/:id` `phone:chat/people_chat#PeopleChatScreen` `api:POST /v1/me/people/{id}/decline` |
| Block and report someone who sent a request | Action | The request, Block and report | The request, Block and report | No | `people/message-requests.md` | Written | `web:pages/PeopleChat#PeopleReportSheet` `phone:chat/people_chat#_ReportSheet` `api:POST /v1/me/people/{id}/report` |
| Invites to groups | Screen | Message requests, Invites to groups | Message requests, Invites to groups | No | `people/message-requests.md` | Written | `route:/you/groups/invites` `phone:chat/group_new#GroupInvitesSection` |
| Accept an invite to a group | Action | Invites to groups, Accept | Invites to groups, Accept | No | `people/message-requests.md` | Written | `route:/you/groups/invites` `phone:chat/group_new#GroupInvitesSection` `api:POST /v1/me/groups/invites/{id}/accept` |
| Decline an invite to a group: they are not told | Action | Invites to groups, Decline | Invites to groups, Decline | No | `people/message-requests.md` | Written | `route:/you/groups/invites` `phone:chat/group_new#GroupInvitesSection` `api:POST /v1/me/groups/invites/{id}/decline` |
| Your message waits for them to accept it | Message | In the chat | In the chat | No | `people/message-requests.md` | Written | `route:/you/people/:id` `phone:chat/people_chat#PeopleChatScreen` |
| Someone new wrote to you | Message | Notification | Notification | No | `people/message-requests.md` | Written | `push:request` |
| You were invited to a group | Message | Notification | Notification | No | `people/message-requests.md` | Written | `push:group_invite` |
| Accepting adds the person to your contacts | Message | Not said on the screen | Contact info, "Accepting a chat adds them" | No | `people/message-requests.md` | Written | `api/people_chats.go` `api/people_join.go` `mobile/lib/chat/people_chat.dart` |

## Your contacts

The people you added on Taskiem, and the names you give them.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Your contacts | Screen | Settings, Chats with people, Your contacts | Settings, Your contacts; or New chat | No | `people/your-contacts.md` | Written | `route:/you/people/contacts` `web:pages/People#ContactsPage` `phone:chat/people_contacts#PeopleContactsScreen` |
| Add someone to your contacts | Action | The person you found, Add to contacts | The person you found, Add to contacts | No | `people/your-contacts.md` | Written | `web:pages/People#FoundPerson` `phone:chat/people_find#FoundPerson` `phone:chat/people_contacts#ContactsMatchScreen` `api:POST /v1/me/contacts` |
| Change the name you gave someone: only you see it | Action | Your contacts, Rename; or Contact info | Your contacts, tap them, Rename; or Contact info | No | `people/your-contacts.md` | Written | `web:pages/People#ContactsPage` `web:pages/PeopleChat#InfoSheet` `phone:chat/people#_NameForm` `api:PUT /v1/me/contacts/{person}` |
| Remove a contact: your chat with them stays | Action | Your contacts, Remove | Your contacts, tap them, Remove from contacts | No | `people/your-contacts.md` | Written | `web:pages/People#ContactsPage` `phone:chat/people_contacts#PeopleContactsScreen` `api:DELETE /v1/me/contacts/{person}` |
| Chat with a contact | Action | Your contacts, Message | Your contacts, tap them, Chat | No | `people/your-contacts.md` | Written | `web:pages/People#ContactsPage` `phone:chat/people_contacts#PeopleContactsScreen` `api:POST /v1/me/people` |
| At most 5,000 contacts | Limit | Your contacts | Your contacts | No | `people/your-contacts.md` | Written | `api:POST /v1/me/contacts` `engine/people/people.go` |

## Search and starred messages

Finding words in your chats, and keeping messages you want again.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Search all your chats with people and groups | Action | You, Chats, Search messages | Chats, the magnifying glass, Search chats with people | No | `people/search-and-starred.md` | Written | `route:/you/people/search` `phone:chat/people_search#PeopleSearchScreen` |
| Search in one chat or group | Action | The chat's menu, Search in this chat | The chat, the search button | No | `people/search-and-starred.md` | Written | `route:/you/people/:id` `route:/you/groups/:id` `phone:chat/people_search#PeopleSearchScreen` |
| A search needs a word of two letters or more, and finds words by how they start | Limit | Search | Search | No | `people/search-and-starred.md` | Written | `route:/you/people/search` `phone:chat/people_search#PeopleSearchScreen` |
| Star or unstar a message | Action | The message, Star | Hold the message, Star | No | `people/search-and-starred.md` | Written | `route:/you/people/:id` `phone:chat/people_chat#PeopleChatScreen` `api:PUT /v1/me/people/{id}/messages/{message}` `api:PUT /v1/me/groups/{id}/messages/{message}` |
| Starred messages | Screen | You, Chats, Starred; or Settings, Starred messages | Chats, Search chats with people, Starred messages | No | `people/search-and-starred.md` | Written | `route:/you/people/starred` `phone:chat/people_search#PeopleStarredScreen` |
| Unstar a message | Action | The message, Unstar | Hold the message, Unstar | No | `people/search-and-starred.md` | Written | `route:/you/people/:id` `route:/you/groups/:id` `phone:chat/people_chat#PeopleChatScreen` `phone:chat/group_chat#GroupChatScreen` |
| "No messages found." or "Nothing found" | Message | Search messages | Search chats with people | No | `people/search-and-starred.md` | Written | `route:/you/people/search` `phone:chat/people_search#PeopleSearchScreen` |
| Only so many searches in a short time | Limit | Search messages | Search chats with people | No | `people/search-and-starred.md` | Written | `api/people_search.go` |
| Search chats: makes the list of chats shorter by name and last message | Action | No | Chats, the box Search chats | No | `people/search-and-starred.md` | Written | `phone:screens/you#YouHome` |

## Privacy with people

Who can find you, write to you, add you to groups, and what they see of you.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Privacy with people | Screen | Settings, Privacy with people | Settings, Privacy with people | No | `people/privacy-with-people.md` | Written | `route:/you/settings/people` `web:pages/People#PeoplePrivacyPage` `phone:chat/people_settings#PeoplePrivacyPage` |
| Who can find me by my number: Everyone, My contacts or Nobody | Setting | Privacy with people, Who can find me by my number | Privacy with people, By my number | No | `people/privacy-with-people.md` | Written | `web:pages/People#PeoplePrivacyPage` `phone:chat/people_settings#PeoplePrivacyPage` `phone:chat/groups#pickOneOf` `api:PUT /v1/me/privacy/people` |
| Find me from contacts: people with your number in their phone can find you, as far as Who can find me by my number lets them | Setting | Privacy with people, Find me from contacts | Privacy with people, From their contacts | No | `people/privacy-with-people.md` | Written | `web:pages/People#PeoplePrivacyPage` `phone:chat/people_settings#PeoplePrivacyPage` `api:PUT /v1/me/privacy/people` |
| Check my contacts daily (here it only turns off) | Setting | No | Privacy with people, Check my contacts daily (here it only turns off) | No | `people/privacy-with-people.md` | Written | `phone:chat/people_settings#PeoplePrivacyPage` |
| Who can message me: Everyone as a request, My contacts or Nobody | Setting | Privacy with people, Who can message me | Privacy with people, New chats | No | `people/privacy-with-people.md` | Written | `web:pages/People#PeoplePrivacyPage` `phone:chat/people_settings#PeoplePrivacyPage` `api:PUT /v1/me/privacy/people` |
| Who can add me to groups: My contacts, Everyone (anyone who has you as a contact) or Nobody; the others send an invite | Setting | Privacy with people, Who can add me to groups | Privacy with people, Who can add me to groups | No | `people/privacy-with-people.md` | Written | `web:pages/People#PeoplePrivacyPage` `phone:chat/people_settings#PeoplePrivacyPage` `api:PUT /v1/me/privacy/people` |
| Who sees when I was last here (if you hide yours, you do not see theirs) | Setting | Privacy with people, Who sees when I was last here | Privacy with people, Last seen and online | No | `people/privacy-with-people.md` | Written | `web:pages/People#PeoplePrivacyPage` `phone:chat/people_settings#PeoplePrivacyPage` `api:PUT /v1/me/privacy/people` |
| Who sees my photo: Everyone, My contacts or Nobody | Setting | Privacy with people, Who sees my photo | Privacy with people, Profile photo | No | `people/privacy-with-people.md` | Written | `web:pages/People#PeoplePrivacyPage` `phone:chat/people_settings#PeoplePrivacyPage` `api:PUT /v1/me/privacy/people` |
| Read ticks (off: you do not see theirs either) | Setting | Privacy with people, Read ticks | Privacy with people, Read ticks | No | `people/privacy-with-people.md` | Written | `web:pages/People#PeoplePrivacyPage` `phone:chat/people_settings#PeoplePrivacyPage` `api:PUT /v1/me/privacy/people` |
| Show my number to people you chat with or added, and to every member of your groups | Setting | Privacy with people, Show my number | Privacy with people, Show my number | No | `people/privacy-with-people.md` | Written | `web:pages/People#PeoplePrivacyPage` `phone:chat/people_settings#PeoplePrivacyPage` `api:PUT /v1/me/privacy/people` |
| How many requests from the authorities Taskiem received | Action | Privacy with people | Privacy with people, How many Taskiem received | No | `people/privacy-with-people.md` | Written | `web:pages/People#PeoplePrivacyPage` `phone:chat/people_settings#PeoplePrivacyPage` |
| "This person is not taking messages from people they don't know." | Message | New chat, or the chat | New chat, or the chat | No | `people/privacy-with-people.md` | Written | `api:POST /v1/me/people` `engine/people/policy.go` |

## Block and report people

Stopping someone from writing to you, and telling Taskiem's moderators.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Block a person: they are not told | Action | The chat's menu, Block | The chat's menu, or Contact info, Block | No | `people/block-and-report.md` | Written | `route:/you/people/:id` `phone:chat/people_chat#PersonInfoScreen` `phone:chat/groups#askSure` `api:POST /v1/me/people/{id}/block` |
| Unblock a person | Action | Blocked people, or the chat, Unblock | Blocked people, or the chat, Unblock | No | `people/block-and-report.md` | Written | `route:/you/settings/blocked` `phone:chat/people_settings#BlockedPeopleScreen` `api:DELETE /v1/me/people/{id}/block` |
| Blocked people | Screen | Settings, Blocked people | Settings, Blocked people | No | `people/block-and-report.md` | Written | `route:/you/settings/blocked` `phone:chat/people_settings#BlockedPeopleScreen` |
| Report a person: Spam, A scam or fraud, Abuse or threats, or Something else | Action | The chat's menu, Report | The chat's menu, Report | No | `people/block-and-report.md` | Written | `web:pages/PeopleChat#PeopleReportSheet` `phone:chat/people_chat#_ReportSheet` `phone:chat/people#PeopleReportFields` `api:POST /v1/me/people/{id}/report` |
| Block them too, as you report them | Setting | Report, Block (name) too | Report, Block (name) too | No | `people/block-and-report.md` | Written | `web:pages/PeopleChat#PeopleReportSheet` `phone:chat/people_chat#_ReportSheet` `api:POST /v1/me/people/{id}/report` |
| A report needs your yes to send the last 20 messages, and its note is at most 1,000 letters | Limit | Report | Report | No | `people/block-and-report.md` | Written | `web:pages/PeopleChat#PeopleReportSheet` `phone:chat/people#PeopleReportFields` `api:POST /v1/me/people/{id}/report` |
| Report a group, or one of its members | Action | Group info, Report group; or Group info, beside a member, Report | The group's menu, Report this group; or Group info, a member, Report | No | `people/block-and-report.md` | Written | `web:pages/Groups#GroupReportSheet` `phone:chat/group_info#reportGroupFlow` `phone:chat/group_info#_ReportSheet` `api:POST /v1/me/groups/{id}/report` |
| Block a member of a group | Action | Group info, the member, Block | Group info, the member, Block | No | `people/block-and-report.md` | Written | `web:pages/Groups#GroupInfoPage` `phone:chat/group_info#blockMemberFlow` `api:POST /v1/me/groups/{id}/members/{person}/block` |
| Taskiem's moderators stopped your account from messaging people for now | Message | In the chat, with Your standing | In the chat, with Your standing | No | `people/block-and-report.md` | Written | `route:/you/people/:id` `route:/you/groups/:id` `phone:chat/people_chat#PeopleChatScreen` `phone:chat/group_chat#GroupChatScreen` |
| Block and report from a message request: the request goes away | Action | The request, Block and report | The request, Block and report | No | `people/block-and-report.md` | Written | `web:pages/PeopleChat#PeopleReportSheet` `phone:chat/people_chat#_ReportSheet` `api:POST /v1/me/people/{id}/block` |
| After reporting in a group: leave the group, or block the person | Action | Reported, Leave the group or Block | Reported, Leave the group or Block | No | `people/block-and-report.md` | Written | `web:pages/Groups#GroupReportSheet` `phone:chat/group_info#reportGroupFlow` |
| What was written while blocked never comes, also after you unblock | Limit | The chat | The chat | No | `people/block-and-report.md` | Written | `api:POST /v1/me/people/{id}/block` `api:DELETE /v1/me/people/{id}/block` |
| Only so many reports in a short time | Limit | Report | Report | No | `people/block-and-report.md` | Written | `api:POST /v1/me/people/{id}/report` `api:POST /v1/me/groups/{id}/report` |
| You blocked this person: unblock them to write to them | Message | The chat, Unblock | The chat, Unblock | No | `people/block-and-report.md` | Written | `route:/you/people/:id` `phone:chat/people_chat#PeopleChatScreen` |

## Make or join a group

Starting a group, adding people, and joining by a link.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Make a group: its name, description and photo | Action | You, Chats, New group | New chat, New group | No | `people/make-or-join-a-group.md` | Written | `route:/you/groups/*` `web:pages/Groups#NewGroupSheet` `phone:chat/group_new#NewGroupScreen` `api:POST /v1/me/groups` `api:PUT /v1/me/groups/{id}/photo` |
| Choose the people to add | Action | New group, People | New group, Add people | No | `people/make-or-join-a-group.md` | Written | `web:pages/Groups#PeoplePicker` `phone:chat/groups#_People` |
| What happened for each person: Added, Invited, Already in the group, The group is full, or Not on Taskiem | Message | After Make the group or Add people | After Make the group or Add people | No | `people/make-or-join-a-group.md` | Written | `web:pages/Groups#NewGroupSheet` `web:pages/Groups#AddPeopleSheet` `phone:chat/groups#showGroupAdded` |
| A group has at most 256 people | Limit | New group | New group | No | `people/make-or-join-a-group.md` | Written | `api:POST /v1/me/groups` `api:POST /v1/me/groups/{id}/members` `phone:chat/group_new#NewGroupScreen` `api/people_groups.go` |
| A group's name is at most 80 letters, and its description 500 | Limit | New group | New group | No | `people/make-or-join-a-group.md` | Written | `web:pages/Groups#NewGroupSheet` `phone:chat/group_new#NewGroupScreen` `api/people_groups.go` |
| You can make only a few groups an hour and a day, fewer in your first week | Limit | New group | New group | No | `people/make-or-join-a-group.md` | Written | `api:POST /v1/me/groups` `engine/peoplesafety/groups.go` |
| The page a group's link opens | Screen | The link | The link, Join a group | No | `people/make-or-join-a-group.md` | Written | `route:/g/:code` `phone:chat/group_new#GroupJoinScreen` |
| Join a group by its link | Action | The link, Join the group | The link, Join the group | No | `people/make-or-join-a-group.md` | Written | `route:/g/:code` `phone:chat/group_new#GroupJoinScreen` `api:POST /v1/me/group-links/{code}/join` |
| Take back your request to join, while an admin has not let you in (the link says you are waiting each time you open it) | Action | The link, Take back my request | The link, Take back my request | No | `people/make-or-join-a-group.md` | Written | `route:/g/:code` `phone:chat/group_new#GroupJoinScreen` `api:DELETE /v1/me/group-links/{code}/join` |
| At most 60 people an hour can join one group by its link | Limit | The link | The link | No | `people/make-or-join-a-group.md` | Written | `api:POST /v1/me/group-links/{code}/join` `api/people_groups.go` |
| "Ada Obi added you to the group", "You are in the group now. An admin let you in." | Message | Notification | Notification | No | `people/make-or-join-a-group.md` | Written | `api/people_groups.go` |
| You can invite only so many people a day who are not in your contacts | Limit | New group, Add people | New group, Add people | No | `people/make-or-join-a-group.md` | Written | `api:POST /v1/me/groups` `api:POST /v1/me/groups/{id}/members` `engine/peoplesafety/groups.go` |
| You can join only so many groups by a link in an hour and a day | Limit | The link | The link | No | `people/make-or-join-a-group.md` | Written | `api:POST /v1/me/group-links/{code}/join` `engine/peoplesafety/groups.go` |
| "This link no longer works" or "Link not found" | Message | The link | The link, Join a group | No | `people/make-or-join-a-group.md` | Written | `route:/g/:code` `phone:chat/group_new#GroupJoinScreen` |

## Chat in a group

Writing in a group, mentions, who read it, and leaving.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| A group's chat | Screen | You, Chats, the group | Chats, the group | No | `people/chat-in-a-group.md` | Written | `route:/you/groups/:id` `phone:chat/group_chat#GroupChatScreen` |
| Send words, a photo, a voice note, a document or a card to a group | Action | The group's box | The group's box | No | `people/chat-in-a-group.md` | Written | `route:/you/groups/:id` `phone:chat/group_chat#GroupChatScreen` `api:POST /v1/me/groups/{id}/messages` `api:POST /v1/me/groups/{id}/files` `api:POST /v1/me/groups/{id}/typing` |
| Mention a member: type @ and their name | Action | The group's box | The group's box | No | `people/chat-in-a-group.md` | Written | `route:/you/groups/:id` `phone:chat/group_chat#GroupChatScreen` `api:POST /v1/me/groups/{id}/messages` |
| React to or reply to a message in a group | Action | The message | Hold the message | No | `people/chat-in-a-group.md` | Written | `route:/you/groups/:id` `phone:chat/group_chat#GroupChatScreen` `api:PUT /v1/me/groups/{id}/messages/{message}` `api:PATCH /v1/me/groups/{id}/messages/{message}` |
| Who reacted | Screen | The reactions | Hold the message, Who reacted | No | `people/chat-in-a-group.md` | Written | `web:pages/GroupChat#ReactionsSheet` `phone:chat/group_chat#GroupChatScreen` |
| Message info: who read your message, and who has it | Screen | Your message, Message info | Hold your message, Info | No | `people/chat-in-a-group.md` | Written | `web:pages/GroupChat#ReadBySheet` `phone:chat/group_chat#GroupChatScreen` `api:POST /v1/me/groups/{id}/read` |
| Delete a message in a group for me, or your own message for everyone within 24 hours (an admin cannot delete another member's for everyone) | Action | The message, Delete | Hold the message, Delete | No | `people/chat-in-a-group.md` | Written | `web:pages/PeopleChat#DeleteAsk` `phone:chat/group_chat#GroupChatScreen` `api:DELETE /v1/me/groups/{id}/messages/{message}` |
| Mute or archive a group from its chat | Action | The group's menu | The group's menu | No | `people/chat-in-a-group.md` | Written | `route:/you/groups/:id` `phone:chat/group_chat#GroupChatScreen` `api:PUT /v1/me/groups/{id}/me` |
| Leave a group: the others are told you left | Action | The group's menu, Leave group | The group's menu, Leave this group | No | `people/chat-in-a-group.md` | Written | `route:/you/groups/:id` `phone:chat/group_info#leaveGroupFlow` `api:POST /v1/me/groups/{id}/leave` |
| Clear your copy of a group's messages (it leaves your chats until the next message), or delete the group from your chats after you leave | Action | The group's menu, "Clear chat" or "Delete group" | The group's menu, Delete this group | No | `people/chat-in-a-group.md` | Written | `route:/you/groups/:id` `phone:chat/group_info#deleteGroupFlow` `api:DELETE /v1/me/groups/{id}` |
| "Only admins can send messages in this group.", "You left this group", or "You were removed from this group" | Message | In the group | In the group | No | `people/chat-in-a-group.md` | Written | `route:/you/groups/:id` `phone:chat/group_chat#GroupChatScreen` |
| Someone wrote in your group, or mentioned you | Message | Notification | Notification | No | `people/chat-in-a-group.md` | Written | `push:group` |
| Edit your own message in a group, within 30 minutes | Action | The message's menu, Edit; or the up arrow | Hold your message, Edit | No | `people/chat-in-a-group.md` | Written | `phone:chat/group_chat#GroupChatScreen` `api:PATCH /v1/me/groups/{id}/messages/{message}` |
| Forward a message from a group to up to 5 chats | Action | The message, Forward | Hold the message, Forward | No | `people/chat-in-a-group.md` | Written | `web:pages/PeopleChat#ForwardSheet` `phone:chat/group_chat#GroupChatScreen` `api:POST /v1/me/forward` |
| Someone who left while the only admin: the member longest in the group becomes admin; the last to leave closes the group | Message | In the group | In the group | No | `people/chat-in-a-group.md` | Written | `api:POST /v1/me/groups/{id}/leave` `api/people_groups.go` |
| Warnings on a message that asks for a transfer or looks like a scam | Message | Under the message | Under the message | No | `people/chat-in-a-group.md` | Written | `route:/you/groups/:id` `phone:chat/group_chat#GroupChatScreen` |
| A message is at most 4,000 letters, and only so many can be sent in a minute | Limit | The group's box | The group's box | No | `people/chat-in-a-group.md` | Written | `api:POST /v1/me/groups/{id}/messages` `api/people_group_messages.go` |

## Run a group

Group info: its photo and words, members, admins, the invite link and an appeal.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Group info | Screen | The group's menu, Group info | The group's menu, Group info | No | `people/run-a-group.md` | Written | `route:/you/groups/:id/info` `web:pages/Groups#GroupInfoPage` `phone:chat/group_info#GroupInfoScreen` |
| Change a group's name and description | Action | Group info, Edit name and description | Group info, Edit | No | `people/run-a-group.md` | Written | `web:pages/Groups#EditInfo` `phone:chat/group_info#_InfoForm` `api:PUT /v1/me/groups/{id}` |
| Add, change or remove a group's photo | Action | Group info, Add a photo or Change photo | Group info, the photo | No | `people/run-a-group.md` | Written | `web:pages/Groups#GroupInfoPage` `phone:chat/group_info#GroupInfoScreen` `api:PUT /v1/me/groups/{id}/photo` `api:DELETE /v1/me/groups/{id}/photo` |
| Mute notifications from a group | Setting | Group info, Your settings, Mute notifications | Group info, Notifications, Mute | No | `people/run-a-group.md` | Written | `web:pages/Groups#GroupInfoPage` `phone:chat/group_info#GroupInfoScreen` `api:PUT /v1/me/groups/{id}/me` |
| Notify me when I'm mentioned, even when muted | Setting | Group info, Your settings | Group info, Notifications, Mentions while muted | No | `people/run-a-group.md` | Written | `web:pages/Groups#GroupInfoPage` `phone:chat/group_info#GroupInfoScreen` `api:PUT /v1/me/groups/{id}/me` |
| Archive the group | Setting | Group info, Your settings, Archived | Group info, Archive | No | `people/run-a-group.md` | Written | `web:pages/Groups#GroupInfoPage` `phone:chat/group_info#GroupInfoScreen` `api:PUT /v1/me/groups/{id}/me` |
| Add people to a group | Action | Group info, Add people | Group info, Add people | No | `people/run-a-group.md` | Written | `web:pages/Groups#AddPeopleSheet` `web:pages/Groups#PeoplePicker` `phone:chat/groups#_People` `api:POST /v1/me/groups/{id}/members` |
| Make someone an admin, or remove them as admin | Action | Group info, the member, Make admin | Group info, the member, Make admin | No | `people/run-a-group.md` | Written | `web:pages/Groups#GroupInfoPage` `phone:chat/group_info#GroupInfoScreen` `api:PUT /v1/me/groups/{id}/members/{person}` |
| Stop being an admin yourself, asked first | Action | Group info, your own row | Group info, your own row | No | `people/run-a-group.md` | Written | `web:pages/Groups#GroupInfoPage` `api:PUT /v1/me/groups/{id}/members/{person}` |
| Remove a member | Action | Group info, the member, Remove | Group info, the member, Remove from the group | No | `people/run-a-group.md` | Written | `web:pages/Groups#GroupInfoPage` `phone:chat/group_info#GroupInfoScreen` `api:DELETE /v1/me/groups/{id}/members/{person}` |
| Take back an invite to the group | Action | Group info, Invited, Take back | Group info, Invited, tap them | No | `people/run-a-group.md` | Written | `web:pages/Groups#GroupInfoPage` `phone:chat/group_info#GroupInfoScreen` `api:DELETE /v1/me/groups/{id}/invites/{person}` |
| Media and files of a group | Screen | Group info, Media and files | Group info, Media and files, See all | No | `people/run-a-group.md` | Written | `web:pages/Groups#GroupInfoPage` `phone:chat/group_media#GroupMediaScreen` |
| Who can send messages: Everyone, or Only admins | Setting | Group info, Group settings | Group info, Settings | No | `people/run-a-group.md` | Written | `web:pages/Groups#AdminSettings` `phone:chat/group_info#GroupInfoScreen` `phone:chat/groups#pickOneOf` `api:PUT /v1/me/groups/{id}` |
| Everyone can edit the group's info ("Who can edit the info" on the phone) | Setting | Group info, Group settings | Group info, Settings | No | `people/run-a-group.md` | Written | `web:pages/Groups#AdminSettings` `phone:chat/group_info#GroupInfoScreen` `api:PUT /v1/me/groups/{id}` |
| Approve new members: people who join by the link wait for an admin | Setting | Group info, Group settings | Group info, Settings; or Invite link | No | `people/run-a-group.md` | Written | `web:pages/Groups#AdminSettings` `phone:chat/group_info#GroupInfoScreen` `phone:chat/group_info#GroupLinkScreen` `api:PUT /v1/me/groups/{id}` |
| Let someone in, or turn them away | Action | Group info, Waiting to join, "Let in" or "Turn away" | Group info, Waiting to join, "Let in" or "Decline" | No | `people/run-a-group.md` | Written | `web:pages/Groups#GroupInfoPage` `phone:chat/group_info#GroupInfoScreen` `api:POST /v1/me/groups/{id}/joins/{person}/approve` `api:POST /v1/me/groups/{id}/joins/{person}/decline` |
| Turn on the group's invite link and QR code, and share it | Action | Group info, Invite link, Turn on the invite link | Group info, Invite link, Turn on the link | No | `people/run-a-group.md` | Written | `web:pages/Groups#AdminSettings` `phone:chat/group_info#GroupLinkScreen` `phone:chat/people_find#LinkOnGreen` `api:POST /v1/me/groups/{id}/link` |
| Replace the invite link, or turn it off | Action | Group info, Invite link | Group info, Invite link | No | `people/run-a-group.md` | Written | `web:pages/Groups#AdminSettings` `phone:chat/group_info#GroupLinkScreen` `api:POST /v1/me/groups/{id}/link` `api:DELETE /v1/me/groups/{id}/link` |
| Closed by Taskiem's moderators, or its link turned off by them | Message | In the group, and Group info; and a notification to its admins | In the group, and Group info; and a notification to its admins | No | `people/run-a-group.md` | Written | `web:pages/Groups#ClosedCard` `phone:chat/group_info#GroupInfoScreen` `phone:chat/group_info#GroupLinkScreen` `push:you` |
| Appeal the closing of your group (admins, at most 2,000 letters) | Action | Group info, Your appeal | Group info, Appeal | No | `people/run-a-group.md` | Written | `web:pages/Groups#ClosedCard` `phone:chat/group_info#_AppealSheet` `api:POST /v1/me/groups/{id}/appeal` |
| A group must keep at least one admin | Limit | Group info | Group info | No | `people/run-a-group.md` | Written | `api:PUT /v1/me/groups/{id}/members/{person}` `api/people_groups.go` |
| Someone who was removed waits for an admin when they open the group's link again | Limit | The link | The link | No | `people/run-a-group.md` | Written | `api:POST /v1/me/group-links/{code}/join` `api/people_groups.go` |
| "Someone is waiting to join": to the admins, once while anyone is waiting | Message | Notification | Notification | No | `people/run-a-group.md` | Written | `api/people_groups.go` |
| "Taskiem closed a group you run", "Taskiem turned off your group's invite link" | Message | Notification to its admins | Notification to its admins | No | `people/run-a-group.md` | Written | `push:you` `api/ops_people_groups.go` |
