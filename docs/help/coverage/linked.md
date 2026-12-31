# Linked businesses: everything in it

Finding other businesses on Taskiem and linking with them, chatting, taking their orders, agreeing prices, credit, and what each owes the other.

## Linking with a business

What a link is, asking for one, answering one, and ending it.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Linked businesses, on or off (a part of Taskiem your business uses) | Screen | Settings, What your business uses, "Linked businesses" | No | No | `linked/linking-with-a-business.md` | Written | `area:links` |
| Linked businesses: the ones you are linked with, and requests either way | Screen | Chat, the menu, "Linked businesses" | Chats, the menu, "Linked businesses" | Type `links` | `linked/linking-with-a-business.md` | Written | `route:/settings/links` `web:pages/Links#LinkedBusinessesPage` `phone:chat/links_screen#LinksScreen` |
| Send a link request ("Send request") | Action | Chat, the search box, "Request link", "How do you trade with them?"; or Find a business, "Connect" | Chats, the search box, "Request link"; or Find a business, "Connect" | Type `link Dangote`, then pick how you trade | `linked/linking-with-a-business.md` | Written | `api:POST /v1/links` `web:pages/Links#RequestSheet` |
| Send a link request to a phone number or page address | Action | Chat, the search box, "Send request" (a phone number only) | Chats, the search box, or Find a business, "Send request" (a phone number only) | Type `link 0803 123 4567`, or `link` and the page address | `linked/linking-with-a-business.md` | Written | `api:POST /v1/links` `web:pages/Links#RequestSheet` |
| How you trade with them (they supply you, they buy from you, or both), chosen when you ask | Setting | Chat, the search box, "Request link"; from Find a business it is always both | Chats, asking a business found by search; from Find a business it is always both | Tap "They supply us", "They buy from us" or "Both" | `linked/linking-with-a-business.md` | Written | `web:pages/Links#RequestSheet` `api:POST /v1/links` `mobile/lib/chat/chats.dart` |
| Accept a business that asks to link | Action | Linked businesses, "Accept" | Linked businesses, "Accept" | Tap "Accept" | `linked/linking-with-a-business.md` | Written | `api:POST /v1/links/{id}/{answer}` |
| Decline a request to link (they are not told) | Action | Linked businesses, "Decline" | Linked businesses, "Decline" | Tap "Decline" | `linked/linking-with-a-business.md` | Written | `api:POST /v1/links/{id}/{answer}` |
| Block a business, so its requests do not reach you | Action | Linked businesses, "Block" | Linked businesses, a business's menu, "Block" | Tap "Block" | `linked/linking-with-a-business.md` | Written | `api:POST /v1/links/{id}/{answer}` |
| Unblock a business | Action | Linked businesses, "Unblock" | Linked businesses, a business's menu, "Unblock" | No | `linked/linking-with-a-business.md` | Written | `api:POST /v1/links/{id}/{answer}` |
| Withdraw your request ("Withdraw request") | Action | Linked businesses, "Withdraw request" | Linked businesses, a business's menu, "Withdraw request" | No | `linked/linking-with-a-business.md` | Written | `api:POST /v1/links/{id}/{answer}` |
| Take a request that was not accepted, or was sent to a number, off the list | Action | Linked businesses, "Take off the list" | Linked businesses, its menu, "Take off the list" | No | `linked/linking-with-a-business.md` | Written | `api:DELETE /v1/links/sent/{id}` `api:POST /v1/links/{id}/{answer}` |
| End a link ("End link") | Action | Linked businesses, "End link"; or Contact info | Linked businesses, a business's menu, "End link"; or Contact info | No | `linked/linking-with-a-business.md` | Written | `api:POST /v1/links/{id}/{answer}` |
| Link with us on Taskiem: your business's own link and QR code | Screen | Linked businesses, "Link with us on Taskiem" | Linked businesses, the QR code button | No | `linked/linking-with-a-business.md` | Written | `web/src/pages/Links.tsx` `phone:chat/links_screen#LinksScreen` |
| Copy, share or download your business's link or QR code | Action | "Copy the link", "Download the QR code" | "Copy the link", "Share the link", "Share the QR code" | No | `linked/linking-with-a-business.md` | Written | `web/src/pages/Links.tsx` `phone:chat/links_screen#LinksScreen` |
| The page a business's link opens, with "Request link" | Screen | Opening the link | Opens on the web | No | `linked/linking-with-a-business.md` | Written | `route:/l/:code` |
| A business asks to link with you | Message | Bell | Bell | With Accept, Decline and Block, to owners and admins on WhatsApp, Telegram or Slack | `linked/linking-with-a-business.md` | Written | `bell:api/links#tellLink` `route:/links` |
| A business accepted your link | Message | Bell | Bell | To owners and admins on WhatsApp, Telegram or Slack | `linked/linking-with-a-business.md` | Written | `bell:api/links#tellLink` |
| A business ended the link, with the orders and invoices still open between you | Message | Bell | Bell | To owners and admins on WhatsApp, Telegram or Slack | `linked/linking-with-a-business.md` | Written | `bell:api/links#tellLink` |
| At most 20 requests a day to phone numbers and page addresses | Limit | The same | The same | "That is enough link requests for today" | `linked/linking-with-a-business.md` | Written | `engine/links/links.go` |
| Only an owner or admin links, answers and ends a link | Limit | The same | The same | The same | `linked/linking-with-a-business.md` | Written | `api/links.go` |
| Businesses offered to link with when you have none yet ("Link with the businesses you trade with") | Action | Chat, "Connect" | Chats, "Connect" | No | `linked/linking-with-a-business.md` | Written | `web/src/pages/Links.tsx` `mobile/lib/chat/chats.dart` |
| At most 20 requests a day to businesses found by search or by their link | Limit | The same | The same | "That is enough link requests for today" | `linked/linking-with-a-business.md` | Written | `api/links.go` |
| A request waits 30 days, then shows as "Not accepted" | Limit | The same | The same | `links` | `linked/linking-with-a-business.md` | Written | `engine/links/links.go` |

## Finding businesses, and being found

Searching for businesses to trade with, and what they see of yours.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Look for a business by its name, what it sells or its area | Action | Chat, the search box or "Find a business" | Chats, "Find a business" | Type `who sells cement` or `find business cement` | `linked/finding-businesses.md` | Written | `web/src/pages/Links.tsx` `mobile/lib/chat/explore.dart` `api/chat_links.go` |
| Let other businesses find us | Setting | Linked businesses, "Let other businesses find us" | Linked businesses, the switch at the top | Type `find us` or `hide us` | `linked/finding-businesses.md` | Written | `api:PUT /v1/link-settings` `web:pages/Links#LinkedBusinessesPage` `phone:chat/links_screen#LinksScreen` |
| Your business in Explore: the card other businesses see | Screen | Linked businesses, "Your business in Explore" | Linked businesses, "Edit your card" | No | `linked/finding-businesses.md` | Written | `route:/settings/links/profile` |
| A business is found only while its storefront is published, or once you choose to be found | Limit | Linked businesses, under the switch | Linked businesses, under the switch | No | `linked/finding-businesses.md` | Written | `web/src/lib/links.ts` `phone:chat/links_screen#LinksScreen` |

## Chatting with a linked business

The conversation between two linked businesses: messages, files, and what each message's menu does.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| The conversation with a linked business | Screen | Chat, a business | Chats, a business | Their messages come to you; reply to one to answer | `linked/chatting-with-a-business.md` | Written | `web:pages/Conversation#ConversationPane` `phone:chat/conversation#ConversationScreen` `api:POST /v1/link-chats/{link}/read` `api:POST /v1/link-chats/{link}/typing` |
| Send a message to a linked business | Action | The conversation, the box at the bottom | The conversation, the box at the bottom | Type `ask Dangote` and your message, or reply to theirs | `linked/chatting-with-a-business.md` | Written | `api:POST /v1/link-chats/{link}/messages` `web:pages/Conversation#ConversationPane` `phone:chat/conversation#ConversationScreen` |
| Send a linked business a photo, document or voice note | Action | The conversation, "Attach", or the microphone | The conversation, "Attach", or the microphone | Send it with the caption `@Dangote` (chat tools on) or `... @Dangote` | `linked/chatting-with-a-business.md` | Written | `api:POST /v1/link-chats/{link}/files` `web:pages/Conversation#ConversationPane` `phone:chat/conversation#ConversationScreen` |
| Order from their shop, from the conversation | Action | The conversation, "Their shop" (chat tools on) | The conversation, "Their shop", or Attach, "Order" | No | `linked/chatting-with-a-business.md` | Written | `web/src/pages/BusinessShop.tsx` `mobile/lib/chat/business_shop.dart` |
| Make them an offer, from the conversation | Action | The conversation's tools, "Make an offer" | The conversation, Attach, "Make an offer" | No | `linked/chatting-with-a-business.md` | Written | `web:pages/Conversation#ConversationPane` `phone:chat/conversation#ConversationScreen` |
| Send them an invoice, from the conversation | Action | The conversation's tools, "Invoice them" | The conversation, Attach, "Invoice them" | No | `linked/chatting-with-a-business.md` | Written | `web:pages/Conversation#ConversationPane` `phone:chat/conversation#ConversationScreen` |
| Book one of their services | Action | The conversation's tools, "Book" | The conversation's tools, "Book" | No | `linked/chatting-with-a-business.md` | Written | `api:POST /v1/link-chats/{link}/bookings` `web/src/pages/ChatBook.tsx` |
| Share a saved thing with them | Action | The conversation, type "@", then "Share" | The conversation, Attach, "Saved" | No | `linked/chatting-with-a-business.md` | Written | `web:pages/Conversation#ConversationPane` `phone:chat/conversation#ConversationScreen` |
| Ask Taskiem in the conversation, with an answer only you see | Action | Type `@taskiem` and your question | Type `@taskiem` and your question | No | `linked/chatting-with-a-business.md` | Written | `web/src/pages/Conversation.tsx` `phone:chat/conversation#ConversationScreen` |
| Reply to one message | Action | A message's menu, "Reply" | A message's menu, "Reply" | Reply to it in WhatsApp or Telegram | `linked/chatting-with-a-business.md` | Written | `api:POST /v1/link-chats/{link}/messages` |
| React to a message, or take your reaction back | Action | A message's menu, an emoji | A message's menu, an emoji | No | `linked/chatting-with-a-business.md` | Written | `api:PUT /v1/link-chats/{link}/messages/{id}/reaction` `api:DELETE /v1/link-chats/{link}/messages/{id}/reaction` |
| Star or unstar a message | Action | A message's menu, "Star" | A message's menu, "Star" | No | `linked/chatting-with-a-business.md` | Written | `api:PUT /v1/link-chats/{link}/messages/{id}/star` `api:DELETE /v1/link-chats/{link}/messages/{id}/star` |
| Forward a message to other linked businesses | Action | A message's menu, "Forward" | A message's menu, "Forward" | No | `linked/chatting-with-a-business.md` | Written | `api:POST /v1/link-chats/{link}/forward` `web:pages/Conversation#ForwardSheet` |
| Edit a message you sent | Action | A message's menu, "Edit" | A message's menu, "Edit" | No | `linked/chatting-with-a-business.md` | Written | `api:PATCH /v1/link-chats/{link}/messages/{id}` |
| Delete a message for your side only ("Delete for me") | Action | A message's menu, "Delete for me" | A message's menu, "Delete for me" | No | `linked/chatting-with-a-business.md` | Written | `api:POST /v1/link-chats/{link}/messages/{id}/hide` |
| Message info: when it was sent and read, and who reacted | Screen | A message's menu, "Message info" | A message's menu, "Message info" | No | `linked/chatting-with-a-business.md` | Written | `web:pages/Conversation#InfoSheet` `mobile/lib/chat/conversation.dart` |
| Send again, or throw away, a message that was not sent | Action | The message, "Retry" or "Delete" | The message, "Retry" or "Delete" (a refused edit: "Send as a new message") | No | `linked/chatting-with-a-business.md` | Written | `web/src/pages/Conversation.tsx` `mobile/lib/chat/conversation.dart` |
| Send a link without its preview | Action | The box, over the message, "Send without the preview" | The box, over the message, "Send without the preview" | No | `linked/chatting-with-a-business.md` | Written | `api:POST /v1/link-preview` `web/src/pages/ChatLinks.tsx` `mobile/lib/chat/link_preview.dart` |
| Pin, mute or archive a conversation, from its menu | Setting | The conversation's three dots: Pin, Mute, Archive | The conversation's menu: Pin, Mute, Archive | No | `linked/chatting-with-a-business.md` | Written | `api:PUT /v1/link-chats/{link}` `web:pages/Conversation#ConversationPane` `phone:chat/conversation#ConversationScreen` |
| Write about one order or invoice from its own page | Action | The order's or invoice's page, "Messages about it" | The order's or invoice's page, "Messages about it" | Type `ask Dangote about INV-0042` and your message | `linked/chatting-with-a-business.md` | Written | `web:pages/Conversation#DocThread` `mobile/lib/chat/doc_thread.dart` |
| The keyboard's shortcuts in Chat | Screen | Chat, press "?" | No | No | `linked/chatting-with-a-business.md` | Written | `web:pages/Links#KeysSheet` |
| Sales to a linked business, and one sale | Screen | The three dots, "Sales" | The three dots, or Contact info, "Sales" | No | `linked/chatting-with-a-business.md` | Written | `route:/chat/link/:link/sales` `route:/chat/link/:link/sales/:sale` `mobile/lib/chat/sales.dart` |
| A linked business sent you a message, unless you muted it | Message | On the chat, as unread, and a notification | The bell, and a phone notification | On WhatsApp, Telegram or Slack, to those who write to linked businesses | `linked/chatting-with-a-business.md` | Written | `whatsapp:taskiem_link_message` `push:business` `api/link_chat.go` |
| A linked business reacted to your message | Message | On the message, and in the bell | On the message, and in the bell | On WhatsApp, Telegram or Slack | `linked/chatting-with-a-business.md` | Written | `api/link_reactions.go` |
| A message is at most 4,000 letters | Limit | The same | The same | The same | `linked/chatting-with-a-business.md` | Written | `engine/links/messages.go` |
| A message can be edited for 30 minutes after you sent it | Limit | The same | The same | No | `linked/chatting-with-a-business.md` | Written | `engine/links/edits.go` |
| Forward to at most 5 chats at once | Limit | The same | The same | No | `linked/chatting-with-a-business.md` | Written | `web:pages/Conversation#ForwardSheet` `api/link_chat.go` |
| At most 3 chats can be pinned | Limit | The same | The same | No | `linked/chatting-with-a-business.md` | Written | `engine/links/messages.go` |
| Your plan may limit messages to linked businesses in a day | Limit | The same | The same | The same | `linked/chatting-with-a-business.md` | Written | `engine/links/messages.go` |
| When a link ends you can still read the conversation, but not write | Limit | The same | The same | No | `linked/chatting-with-a-business.md` | Written | `web:pages/Conversation#ConversationPane` `phone:chat/conversation#ConversationScreen` |
| A document is at most 25 MB, a photo 10 MB, a voice note 5 minutes | Limit | The same | The same | No | `linked/chatting-with-a-business.md` | Written | `engine/media/media.go` |
| Search in one conversation | Action | The chat, "Search this conversation" | The chat, "Search this conversation", or "Go to a day" | No | `linked/chatting-with-a-business.md` | Written | `web/src/pages/Conversation.tsx` `mobile/lib/chat/search.dart` |
| The tools button in a chat, only while Chat tools is on | Screen | The chat, the button beside the box | The chat, the button beside the box | No | `linked/chatting-with-a-business.md` | Written | `web/src/pages/ChatTools.tsx` `web/src/lib/useChatTools.ts` |
| Name other linked businesses with "@" in a chat, and each gets the message (chat tools on) | Action | The chat, type "@" and the name | The chat, type "@" and the name | Type `@Dangote` and your message | `linked/chatting-with-a-business.md` | Written | `web/src/pages/Conversation.tsx` `api/chat_direct.go` |
| Report a linked business to Taskiem, with the last 20 messages | Action | The chat, Contact info, Report | The chat, Contact info, Report | No | `linked/chatting-with-a-business.md` | Written | `web:pages/ReportSheet#ReportSheet` `api:POST /v1/link-chats/{link}/report` |

## Orders from linked businesses

Taking an order a linked business sends you, from accepting it to agreeing what came.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Orders from linked businesses | Screen | Orders, "All linked orders" | Orders tab, "From linked businesses" | No | `linked/orders-from-linked-businesses.md` | Written | `route:/trade-orders/:id?` `phone:chat/trade_orders_page#TradeOrdersPage` |
| One order from a linked business | Screen | Orders from linked businesses, an order | Orders from linked businesses, an order | The order's card | `linked/orders-from-linked-businesses.md` | Written | `route:/trade-orders/:id?` `phone:chat/trade_orders_page#TradeOrderPage` `phone:chat/order_view#_TradeOrderView` |
| Accept a linked business's order | Action | The order, "Accept" | The order, "Accept" | Tap "Accept" | `linked/orders-from-linked-businesses.md` | Written | `api:POST /v1/trade-orders/{id}/{step}` `web:pages/TradeOrders#SellerActions` `phone:chat/order_view#_TradeOrderView` |
| Change how many you can supply, or your prices | Action | The order, "Change" | The order, "Change" | No | `linked/orders-from-linked-businesses.md` | Written | `api:POST /v1/trade-orders/{id}/{step}` `web:pages/TradeOrders#SellerActions` `phone:chat/trade_orders_page#_ChangeSheet` |
| Decline the order and say why | Action | The order, "Decline" | The order, "Decline" | Tap "Decline" | `linked/orders-from-linked-businesses.md` | Written | `api:POST /v1/trade-orders/{id}/{step}` `web:pages/TradeOrders#SellerActions` `phone:chat/trade_orders_page#_DeclineSheet` |
| Say it is ready | Action | The order, "It is ready" | The order, "It is ready" | No | `linked/orders-from-linked-businesses.md` | Written | `api:POST /v1/trade-orders/{id}/{step}` `web:pages/TradeOrders#SellerActions` |
| Say it was sent on its way | Action | The order, "Sent on its way" | The order, "Sent on its way" | No | `linked/orders-from-linked-businesses.md` | Written | `api:POST /v1/trade-orders/{id}/{step}` `web:pages/TradeOrders#SellerActions` |
| Say it was delivered, and how many of each | Action | The order, "Delivered" | The order, "Delivered" | No | `linked/orders-from-linked-businesses.md` | Written | `api:POST /v1/trade-orders/{id}/{step}` `web:pages/TradeOrders#SellerActions` `phone:chat/trade_orders_page#_DeliveredSheet` |
| Agree the count when they say not all of it came | Action | The order, "Agree their count" | The order, "Agree their count" | No | `linked/orders-from-linked-businesses.md` | Written | `api:POST /v1/trade-orders/{id}/{step}` `web:pages/TradeOrders#SellerActions` |
| Cancel an order you accepted, or keep it when they ask to cancel | Action | The order, "Cancel the order" or "Keep the order" | The order, "Cancel the order" or "Keep the order" | The card, "Cancel and refund" or "Keep the order", when they ask to cancel a paid order | `linked/orders-from-linked-businesses.md` | Written | `api:POST /v1/trade-orders/{id}/{step}` `web:pages/TradeOrders#SellerActions` |
| Say which of your own items each line is ("Your items") | Action | The order, "Your items" | The order, "Your items" | No | `linked/orders-from-linked-businesses.md` | Written | `api:PUT /v1/trade-orders/{id}/lines/{line}/item` `web:pages/TradeOrders#OwnItems` `phone:chat/trade_orders_page#_OwnSheet` |
| Draft an order for a linked business to confirm | Action | Orders from linked businesses, "Draft an order for them" | Orders from linked businesses, "Draft an order for them" | No | `linked/orders-from-linked-businesses.md` | Written | `api:POST /v1/trade-orders` `web:pages/TradeOrders#DraftOrder` `phone:chat/trade_orders_page#_DraftSheet` |
| Give their order to a rider | Action | The order, its delivery | The order, its delivery | Type `order TK-A1B2C3 to Musa` | `desk/giving-orders-to-riders.md` | Written | `web/src/pages/TradeOrders.tsx` `phone:chat/trade_orders_page#TradeOrderPage` |
| A linked business sent, drafted for, confirmed or cancelled an order | Message | Bell | Bell | With Accept and Decline on a new order | `linked/orders-from-linked-businesses.md` | Written | `api/link_orders.go` |
| They say all came, or not all came | Message | Bell | Bell | On WhatsApp, Telegram or Slack | `linked/orders-from-linked-businesses.md` | Written | `api/link_orders.go` |
| Their order was accepted by itself, or sent back at your prices | Message | Bell | Bell | On WhatsApp, Telegram or Slack | `linked/orders-from-linked-businesses.md` | Written | `api/link_orders.go` |
| No invoice could be raised for a linked business's order, because an item has no price | Message | Bell | Bell | By chat, for owners who have that on | `linked/orders-from-linked-businesses.md` | Written | `api/link_orders.go` |
| An order is at most ₦100,000,000, and one you draft at most 50 items | Limit | The same | The same | No | `linked/orders-from-linked-businesses.md` | Written | `engine/links/orders.go` `web:pages/TradeOrders#DraftOrder` `phone:chat/trade_orders_page#_DraftSheet` |

## Following an order you sent

The buyer's side of a linked order, on the Stock pages.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Say all came, not all came, accept the change, or cancel, on the order's own page | Action | The order to the supplier | The order to the supplier | The order's card, "Accept the change" and "All came"; "Not all came" and "Cancel" by opening the order | `stock/orders-to-a-linked-supplier.md` | Written | `web:pages/TradeOrders#BuyerActions` `mobile/lib/chat/purchases_page.dart` |
| Choose where this one order is delivered: a saved place or an address you type | Action | The order, "Delivered to", "Change" | The order, "Deliver to a saved place" (a saved place only) | Type `deliver P-7QX4KD to @warehouse` | `stock/orders-to-a-linked-supplier.md` | Written | `web:pages/TradeOrders#DeliverToModal` `api:PUT /v1/stock/purchases/{id}/deliver-to` |

## Paying for an order between businesses

An order is paid as soon as the seller accepts it, unless the seller lets that business pay later.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Choose how you will pay: Pay now, or Pay later where the seller gives it | Action | Sending or confirming an order, "How will you pay?" | The same | The buttons "Pay now" and "Pay later" | `stock/orders-to-a-linked-supplier.md` | Written | `web:pages/OrderPay#PayHowPick` `web:pages/OrderPay#AskHowSheet` `web:pages/ChatBuySlip#How` `phone:chat/order_pay#askHowToPay` |
| Confirm an order a seller wrote for you, and pay for it in one go | Action | The order's card, "Confirm" | The order's card, "Confirm" | The card in the chat with the supplier | `stock/orders-to-a-linked-supplier.md` | Written | `web/src/pages/OrderPay.tsx` `phone:chat/order_pay#confirmQuote` |
| Pay for an accepted order, from the wallet, by transfer or on the supplier's own checkout | Action | The order's card or page, "Pay" | The order's card or page, "Pay" | The card in the chat with the supplier, "Pay from wallet" or "Pay by transfer" | `stock/orders-to-a-linked-supplier.md` | Written | `web:pages/OrderPay#OrderPaySheet` `web:pages/OrderPay#PayOf` `phone:chat/order_pay#OrderPaySheet` |
| Mark a refund you sent the buyer yourself as sent | Action | The order, "Mark it sent" | The order, "Mark it sent" | The card in the chat with them, "Mark it sent" | `linked/orders-from-linked-businesses.md` | Written | `web/src/pages/OrderPay.tsx` `phone:chat/order_pay#markRefundSent` |
| Accept, decline or mark ready a linked business's order from the list (the way for a shift manager or a cashier) | Action | Orders, tick the order, "Accept 1", "Decline" or "Mark ready" | Orders tab, swipe the order | Tap "Accept" or "Decline" on a new order | `linked/orders-from-linked-businesses.md` | Written | `web:pages/OrderQueue#Queue` `phone:chat/orders_tab#_Orders` `api/link_orders.go` |
| A linked business's paid order: 1 day to pay, or it cancels itself | Limit | The order says until when | The order says until when | The message says until when | `linked/orders-from-linked-businesses.md` | Written | `engine/links/paynow.go` |
| A linked business paid, or did not pay in time, or a refund needs you | Message | Bell | Bell | On WhatsApp, Telegram or Slack | `linked/orders-from-linked-businesses.md` | Written | `api/link_pay_now.go` |
| What came is taken as your count when they do not answer within a day | Limit | The same | The same | The same | `linked/orders-from-linked-businesses.md` | Written | `engine/links/orders.go` |

## Buying from a business you are not connected to

Ordering from another business's shop at its shop prices, paid once it accepts, with no ask to connect first.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Order from a business you are not connected to | Action | Find a business, the card, "Order" | Find a business, the business, "Order" | Type `order` and what you want, with the shop's name (only if you keep stock) | `linked/buying-without-connecting.md` | Written | `api:POST /v1/explore/{business}/shop` `web/src/pages/Meet.tsx` |
| Who they are, in the chat: the first order between you, and Connect | Screen | The chat with them | The chat with them | No | `linked/buying-without-connecting.md` | Written | `web/src/pages/Meet.tsx` `phone:chat/meet#LinkFacts` |
| Block a business that buys from you: what happens to its open orders is said first | Action | Its chat or its order, "Block" | Its chat or its order, "Block" | Type `links`, "Block", only if they asked to connect; the orders are not said first | `linked/buying-without-connecting.md` | Written | `api:POST /v1/links/{id}/{answer}` `phone:chat/meet#blockBusiness` |
| Connect with a business you already trade with, or answer its request | Action | The chat with them, "Connect", "Withdraw", "Accept" or "Not now" | The same | Type `links` to answer a request | `linked/buying-without-connecting.md` | Written | `web/src/pages/Meet.tsx` |
| Before connecting: shop prices only, paid once accepted, no offers and no paying later | Limit | The same | The same | The same | `linked/buying-without-connecting.md` | Written | `engine/links/shop.go` `web/src/pages/ChatBuyer.tsx` |

## Offers and prices in a chat

Bargaining over an order's price in the conversation, and keeping a price for a customer.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| An offer or counter in the conversation, with how the price moved | Screen | The conversation, the order's card | The conversation, the order's card | The message about the offer | `linked/agreeing-a-price.md` | Written | `web:pages/ChatDeal#DealActions` `phone:chat/deal#DealSlip` |
| Accept their price | Action | The card, "Accept" and the amount | The card, "Accept" and the amount | Tap "Accept" under the message | `linked/agreeing-a-price.md` | Written | `web:pages/ChatDeal#DealActions` `phone:chat/deal#DealSlip` `api:POST /v1/trade-orders/{id}/{step}` |
| Send your own price ("Counter") | Action | The card, "Counter" | The card, "Counter" | Type `counter 750k`, or `counter P-7QX4KD 750k` | `linked/agreeing-a-price.md` | Written | `web:pages/ChatDeal#DealActions` `phone:chat/deal#DealSlip` `api/trade_deals.go` |
| Decline their price (seller), or cancel your order (buyer) | Action | The card, "Decline" or "Cancel" | The card, "Decline" or "Cancel" | Tap "Decline", for the seller | `linked/agreeing-a-price.md` | Written | `web:pages/ChatDeal#DealActions` `phone:chat/deal#DealSlip` |
| Keep this price for them (this order only, 7, 14 or 30 days) | Setting | The card, "Keep this price for them" | The card, "Keep this price for them" | No | `linked/agreeing-a-price.md` | Written | `web:pages/ChatDeal#DealActions` `phone:chat/deal#DealSlip` |
| Somebody agreed a price under your lowest, and it waits for your OK | Message | Bell, and a card in the chat with Taskiem, "Agree" and the amount | Bell, and a card in the chat with Taskiem | To owners and admins, to answer in the app | `linked/agreeing-a-price.md` | Written | `api/trade_deals.go` |
| They offered a price, or answered yours | Message | Bell | Bell | With Accept, or type `counter 750k` | `linked/agreeing-a-price.md` | Written | `api/link_orders.go` |
| An offer lapses 48 hours after it was made | Limit | The card says how long is left | The card says how long is left | The same | `linked/agreeing-a-price.md` | Written | `engine/links/deals.go` |
| Only the last 20 prices of an order are kept, and its card shows the last 4; there is no limit to how many are sent | Limit | The same | The same | The same | `linked/agreeing-a-price.md` | Written | `engine/links/deals.go` |
| Staff's own counter under the lowest price is refused | Limit | The card says so | The card says so | The answer says so | `linked/agreeing-a-price.md` | Written | `api/trade_deals.go` |

## Credit and settings for a linked customer

How one linked business's orders are accepted, invoiced and paid for.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Who can pay later: the businesses you let pay after they get the goods, and how much each may owe | Screen | Orders settings, "Who can pay later" | Orders settings, "Who can pay later" | No | `linked/credit-and-settings.md` | Written | `web:pages/PayLater#PayLaterList` `phone:chat/pay_later_page#PayLaterPage` |
| Let a business pay later | Action | Orders settings, Who can pay later, "Let a business pay later" | Orders settings, Who can pay later, "Let a business pay later" or "Let another business pay later" | No | `linked/credit-and-settings.md` | Written | `web:pages/PayLater#PayLaterList` `phone:chat/pay_later_page#PayLaterPage` |
| How one linked business pays, such as "Dangote's orders" | Screen | Orders settings, Who can pay later, the business; or one of its orders, under the order | The same | No | `linked/credit-and-settings.md` | Written | `route:/orders/settings/pay-later/:link` `web:pages/PayLater#BuyerTerms` `phone:chat/pay_later_page#PayLaterTermsPage` |
| Can pay later: on, they get the goods first and then pay; off, they pay as soon as you accept | Setting | Orders settings, Who can pay later, the business, "Can pay later" | The same | No | `linked/credit-and-settings.md` | Written | `api:PUT /v1/links/{id}/trade` `web:pages/PayLater#BuyerTerms` `phone:chat/pay_later_page#PayLaterTermsPage` |
| Up to how much: A limit (₦), or No limit | Setting | The business's orders, "Up to how much" | The same | No | `linked/credit-and-settings.md` | Written | `api:PUT /v1/links/{id}/trade` `web:pages/PayLater#BuyerTerms` `phone:chat/pay_later_page#PayLaterTermsPage` |
| Days to pay (0 to 365; empty for your usual) | Setting | The business's orders, "Days to pay" | The same | No | `linked/credit-and-settings.md` | Written | `api:PUT /v1/links/{id}/trade` `web:pages/PayLater#BuyerTerms` `phone:chat/pay_later_page#PayLaterTermsPage` |
| Raise the invoice: Once the delivery is received, or When I accept an order | Setting | The business's orders, "Raise the invoice" | The same | No | `linked/credit-and-settings.md` | Written | `api:PUT /v1/links/{id}/trade` `web:pages/PayLater#BuyerTerms` `phone:chat/pay_later_page#PayLaterTermsPage` |
| Accept their orders by themselves: a business's own older switch, which can only be turned off and ends on the day shown; then the switch in Orders settings does it for everyone | Setting | The business's orders, "Accept their orders by themselves" | The same | No | `linked/credit-and-settings.md` | Written | `api:PUT /v1/links/{id}/trade` `web:pages/PayLater#BuyerTerms` `phone:chat/pay_later_page#PayLaterTermsPage` |
| A business's own accept switch stops soon: the switch in Orders settings does it for everyone | Message | Bell, and a card in the Taskiem chat, "Open Orders settings" | The same | On WhatsApp, Telegram or Slack | `linked/credit-and-settings.md` | Written | `api/link_pay_later.go` |
| A note on an order that is past their credit limit | Screen | The order, "This order is ... over their limit, so it waits for you" | The order, "... over their limit" | No | `linked/credit-and-settings.md` | Written | `web/src/pages/TradeOrders.tsx` `phone:chat/trade_orders_page#TradeOrderPage` |
| An order is over a credit limit: told to both the seller and the buyer | Message | Bell | Bell | On WhatsApp, Telegram or Slack | `linked/credit-and-settings.md` | Written | `api/link_orders.go` |
| An order that waited is within the credit limit again, told to the buyer | Message | Bell | Bell | On WhatsApp, Telegram or Slack | `linked/credit-and-settings.md` | Written | `api/link_orders.go` |
| An order past the credit limit is not accepted by itself; a person still can accept it | Limit | The same | The same | The same | `linked/credit-and-settings.md` | Written | `api/link_orders.go` |
| Stop a business paying later ("Stop it"): what they owe stays due as agreed | Action | Orders settings, Who can pay later, the business, "Can pay later" off | The same | No | `linked/credit-and-settings.md` | Written | `web:pages/PayLater#BuyerTerms` `phone:chat/pay_later_page#PayLaterTermsPage` |
| A line in the chat between two businesses when paying later is given, changed or stopped | Message | The conversation | The conversation | No | `linked/credit-and-settings.md` | Written | `api/link_pay_later.go` |

## What you owe each other

The statement between two linked businesses, and reminders.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Statement with a linked business: what is open each way | Screen | The chat, "Open tools", "Statement" (Chat tools on) | The chat, Attach, "Statement" | No | `linked/statements.md` | Written | `route:/links/:id/statement` `mobile/lib/chat/statement_page.dart` |
| Credit used and left to use, on the statement | Screen | Statement, "Credit limit", "Left to use" | Statement, "Credit limit", "Left to use" (not shown when nothing is open) | No | `linked/statements.md` | Written | `web/src/pages/Statement.tsx` `mobile/lib/chat/statement_page.dart` |
| A reminder from a linked supplier about a bill | Message | Bell and the conversation | Bell and the conversation | With "Pay", on WhatsApp, Telegram or Slack | `linked/statements.md` | Written | `api/link_credit.go` |

## Chatting with people

Parts of chatting with a person or a group that belong to the people pages.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Send where you are now to a person or group, with a name for it if you like | Action | A chat, "Share a card", "A place" | A chat, "Send", "A place" | No | `people/share-in-a-chat.md` | Written | `phone:chat/people_place#_PlaceSheet` `web:pages/PeopleChat#PlaceSheet` |
| Turn a group's invite link on, replace it or turn it off | Action | Group info, "Invite link" | Group info, "Invite link" | No | `people/run-a-group.md` | Written | `api:POST /v1/me/groups/{id}/link` `api:DELETE /v1/me/groups/{id}/link` `phone:chat/group_info#GroupLinkScreen` |
| Make a new link of your own, which stops the old one | Action | Your link, "Replace link" | Your link, "Replace the link" | No | `people/your-link.md` | Written | `api:POST /v1/me/link` `web/src/pages/People.tsx` |
