---
id: you/discover
title: Discover
area: you
also_called: [find a business, find a shop, search for a shop, look for a business, businesses near me, near me, who sells this near me, marketplace, market, find food near me, shop on Taskiem, report a business, "Not in Discover", "No businesses found", "This business is not in Discover any more.", "This item is not in their shop any more.", "You are searching too fast"]
for: [customer, person, owner, staff]
who_can_see: [everyone]
who_can_change: [everyone]
needs: []
on: [web, phone]
sources: [web/src/pages/Discover.tsx, web/src/lib/discover.ts, web/src/pages/People.tsx, web/src/App.tsx, mobile/lib/chat/discover.dart, mobile/lib/chat/market.dart, mobile/lib/chat/find_look.dart, mobile/lib/chat/biz_page.dart, mobile/lib/chat/people_place.dart, mobile/lib/chat/people_cards.dart, mobile/lib/chat/my_chat_tools.dart, mobile/lib/screens/you.dart, api/discover.go, api/discover_item.go, api/customer_door.go, api/customer_door_tools.go, engine/discover/discover.go, engine/discover/market.go, engine/db/migrations/01492_discover_market.sql, engine/db/migrations/01493_discover_item_page.sql]
verified: bdc756d52
---

# Discover

## What it is

Discover is the place on **You** where you look for businesses. You search by name, by what you want, or by area. Then you can chat with the business, open its shop, or book.

On the phone, Discover also shows products and services themselves, with their prices. On the web it shows businesses only.

## When to use it

- You want jollof rice, a tailor or a gas refill, and do not know who sells it near you.
- You know a business's name, but do not have its link.
- You want to see if a shop is open now, and where it is.
- You want to compare prices, on the phone.
- A business you found is cheating people, and you want to report it.

## Words you will see

- **Open now** and **Closed now**: by the opening hours the business gave, in Lagos time. A business that gave no hours has no such mark.
- **Area**: a part of town, such as Yaba or Wuse.
- **Near me** (web) and **Nearest** (phone): the nearest first, where the businesses say where they are. **Best matches** (phone): no distances are known, so what fits best comes first.
- **Their shop**: the business's products, to order in your chat with it.
- **Book**: the business's services, to take a time.
- **A small green shield** beside a name: Taskiem checked the business, or an agent visited it.
- **Few left** or **Only 3 left**: the business has 5 or fewer of it.
- **Price on request**: the business shows no price. Ask in the chat.
- **Comes to you**: the service is done at your place.

## Where to find it

- **Web:** if you are in a business, press its name at the top of the menu and, under **Switch to**, press **You**. Then press **Discover** in the menu. On a small screen it is in the row at the top.
- **Phone:** if you are in a business, tap **Chats**, the three dots, **Switch to You or a business**, then **You**. Then tap **Discover** at the bottom.
- **Chat:** no. You cannot search Discover by writing to Taskiem.

## Who can use it

Anybody with a Taskiem account. You do not need a business. Discover is on **You**; a business that looks for other businesses uses **Find a business** instead.

To chat, order or book, your account needs a phone number. To only look, it does not.

You see the businesses that are in Discover. A business that publishes its shop page is in Discover, unless it turned that off. If a business is not there, ask it for its link.

## How to

### Find a business

**On the web**

1. On **You**, press **Discover**.
2. In the box at the top, type a name or what you want, such as `jollof`. The list changes as you type.
3. If you want, type a place in **Area**, such as `Yaba`.
4. To see only some kinds of business, press **Filters**, choose one or more, such as **Food and drinks**, and press **Show businesses**.
5. Press **See more** beside a business to open its page.

**On the phone**

1. On **You**, tap **Discover**.
2. Type in **Search food, clothes, phones**. Products with those words show first, then businesses.
3. To look in one place, tap **Area** in the search box, type it and tap **Show businesses**.
4. To see only some kinds of business, tap a kind, such as **Food and drinks**, or tap **Filters** and choose more than one.
5. Tap a business to open its page.

**What happens next:** you see up to 20 at once. **Show more businesses** brings the next ones. No business is told that you searched.

To put what you found in another order, for example the cheapest first, see "Look through products and services". The list of businesses itself has no order by price.

**To undo it:** press **Clear**. It empties the words, the area and the kinds.

### See the nearest first

**On the web**

1. In **Discover**, press **Near me**.
2. Your browser asks if it may share where you are. Say yes.

**On the phone**

1. In **Discover**, press **See all** beside a kind, then **Sort**, and choose **Nearest**. The first time, your phone asks if Taskiem may see where you are. Say yes. Opening **Discover** alone does not ask.
2. From then on, with no area chosen, products, services and **Open near you** then show the nearest first, with how far they are. If nothing says how far it is, you read **Open now** and **Best matches** instead. The list of all businesses is not in order of distance.

**What happens next:** businesses that put their place on the map come first, with the distance. The others come after them, without one. If none of them has a distance, the web says so: "None of these says how far it is, so they are not in order of distance." On the web, your place is used for that search and is not kept. On the phone, the app remembers it until you close the app. No business is told where you are.

**To undo it:** on the web, press **Near me** again. On the phone, stop Taskiem from seeing your location in your phone's settings.

### Look through products and services

**On the web**

The web shows no products in **Discover**. Open a business and press **Their shop**.

**On the phone**

1. In **Discover**, tap a picture such as **Food**, **Fashion** or **Phones**. A tailor is under **Fashion**. **More** has the other kinds. Or type words such as `rice`, then tap **See all** beside **Products for "rice"**.
2. Choose **Products**, **Services** or **Businesses** at the top.
3. Tap **Nearest** (or **Best matches**) to change the order: **Nearest**, **Price low to high** or **Price high to low**.
4. Turn on **Open now** to see only what is sold by businesses open now.
5. Tap **Filters** for a **Lowest price** and a **Highest price**. If you chose an area, you can also tick **Delivers to** that area. Tap **Show results**.

**What happens next:** tap a product to see its photos, price, sizes, delivery areas with their prices, and who sells it. Stars show once 3 people have rated it. A service shows its length, price and free times.

**To undo it:** tap **Filters**, then **Clear**.

### Order a product you found

**On the web**

1. Open the business with **See more**.
2. Press **Their shop**. If you have no chat with the business yet, read the question and press **Start the chat**. The business then sees your name and phone number.
3. Choose what you want and send your order from there.

**On the phone**

1. Open the product and choose a size, if there are sizes.
2. Tap **Order from** and the business's name. If you have no chat with it yet, read the question and tap **Start the chat**. The business then sees your name and phone number.
3. Check the order: how many, pickup or delivery, and your address. Then send it.

**What happens next:** the order goes to the business, and your chat with it opens. Nothing is ordered until you send that last page. Order in a chat (`you/order-in-a-chat`) tells the rest.

**To undo it:** before you send, close the page. After you send, ask the business in the chat to cancel.

### Book a service you found

**On the web**

1. Open the business with **See more** and press **Book**. If you have no chat with it yet, read the question and press **Start the chat**. Nothing is booked yet. The business then sees your name and phone number.
2. The page to book opens over the chat. Choose the service and the time there.

**On the phone**

1. Open the service. Under **Pick a time**, choose a day and a time. The next free time is chosen for you already.
2. Tap the button at the foot, such as **Book today, 15:30**. If you have no chat with the business yet, read the question and tap **Start the chat**: it then books that time by itself, and you do not tap **Book** again. If you have a chat, it books at once. The business sees your name and phone number.

**What happens next:** your chat with the business opens, with your booking in it. If you want to write a note with the booking, open the business and tap **Book** there instead: that way has a place for a note.

**To undo it:** ask the business in the chat to cancel.

### See a business's page, its hours and where it is

**On the web**

1. In **Discover**, press **See more**.
2. Read its photos, **Opening hours** and **Where they are**.
3. Press **Open in your map** to see the place in a map, or **Visit their page** to open its shop page in a new tab.

**On the phone**

1. In **Discover**, tap the business.
2. Tap the line under **Opening hours** to see the whole week.
3. Under **Where they are**, tap **Open in your map** or **Visit their page**.

**What happens next:** the business is not told that you looked. A part that the business did not fill in is not there.

**To undo it:** there is nothing to undo.

### Chat with a business you found

If you have no chat with the business yet, Taskiem asks first, such as "Start a chat with Mama's Kitchen?", and says what the business will see: your name and phone number. Press **Start the chat** to go on, or **Not now**. Until you press **Start the chat**, nothing is sent to the business.

**On the web**

1. Press **Chat** beside the business, or on its page.
2. The first time, read the question and press **Start the chat**.
3. Write your question.

**On the phone**

1. Tap **Chat** beside the business, on its page, or at the foot of a product.
2. The first time, read the question and tap **Start the chat**.
3. Write your question.

**What happens next:** you get a chat of your own with the business. The first time, a line in the chat says again what the business sees and that Taskiem can read messages with businesses, to help with your orders. Press **OK** to put the line away. Everything about the chat is in Chat with a business (`you/chat-with-a-business`).

**To undo it:** press **Not now** when it asks. After that, you can block the business from the chat's menu. It keeps the name and number it saw.

### Share a business or a product with a friend

**On the web**

1. Open the business with **See more**.
2. At the foot, press **Share** with the business's name and **with someone**.
3. Press **Send** beside a person or a group.

**On the phone**

1. For a business, open it and tap **Share**. For a product, open it and tap the share sign at the top. A service has no share button.
2. Choose people or groups and send.

**What happens next:** a card goes into the chat at once. Your friend opens it from there. The business is not told.

**To undo it:** delete the message in that chat.

### Report a business

You cannot take a report back.

**On the web**

1. Open the business with **See more**.
2. At the foot, press **Report** and the business's name.
3. Choose what is wrong: **They are trying to cheat people**, **They are pretending to be someone else**, **They sell something not allowed**, **Rude or offensive** or **Something else**.
4. If you want, write more under **Tell us more**, and press **Send report**.

**On the phone**

1. Open the business and tap **Report** and its name, at the foot.
2. Choose what is wrong. If you want, write more.
3. Tap **Send report**.

**What happens next:** you read "Thank you. Taskiem's moderators will look at this business." The business is not told who sent it. From then on, the phone does not show you that business's products and services in Discover. The business itself still shows.

**To undo it:** you cannot.

If you already paid and got nothing, a report does not bring your money back. Tell your bank at once. Then, on **You**, open **Settings**, go to **Help**, and ask a person at Taskiem.

## Every setting

There is nothing to set up. The area, the filters and the order you choose are only for what you are looking at now. They are not saved as settings.

If you own a business and want to be found, or not found, that is another page: Be found in Discover (`shop/discover`).

## Messages it sends

Discover sends no messages. Looking, searching and reading a page tell nobody. A business hears from you only once you have a chat with it: Taskiem asks before it starts the first one.

## If something goes wrong

| What you see | Why | What to do |
| --- | --- | --- |
| "No businesses found" or "Nothing here yet" | Nobody in Discover fits your words, area and filters. A phone number finds nobody. | Check the spelling, use one short word, or take away the area or the filters. On the phone, tap **Look anywhere in Nigeria**. |
| "You are searching too fast. Wait a moment and try again." | You searched many times in a short time. | Wait a minute, then press **Try again** on the web, or pull the page down on the phone. |
| "That is as far as this search goes. Add a word or an area to find fewer businesses." | A search stops after about 200. | Add a word or an area. |
| "Your browser did not share where you are. You can still search by area." | You said no, or your browser blocks it. | Allow location for this site in your browser, or type an area. |
| "Finding where you are took too long. Try again, or search by area." or "Your place could not be found. You can still search by area." | Your device could not find the place. | Try again outside or near a window, or type an area. |
| "Taskiem can't tell where you are, so these are the best matches.", or no distances show, on the phone | The phone did not share its place, or the businesses gave none. | Allow location for Taskiem in your phone's settings, then choose **Nearest** again. |
| "Not in Discover" and "This business is not in Discover any more." | It turned its listing off, or it was taken out. On a product of a business you reported you read "You reported this business, so its products and services are not shown to you." | If you have a chat with it, use the chat. If not, ask it for its link. |
| "This item is not in their shop any more." | The business took it away. | Look at their other things, or ask in the chat. |
| **Sold out** | None is left, or none of the size you want. | Choose another size, or ask in the chat. |
| "… does not take bookings in the app right now. Ask them in the chat." | The business turned booking off. | Tap **Chat** and ask for a time. |
| "No free times right now. Ask them in the chat." | Everything is taken. | Ask in the chat. |
| "That time was just taken. Please choose another." | Somebody booked it before you. You have no booking. | Choose another time. |
| "… is not taking chats in Taskiem right now." | The business turned chats off. | Press **Visit their page**, if it is there. |
| "Add your phone number first: businesses need it for your orders and deliveries." | Your account has no phone number. | Add one in **Settings** on **You**. |
| "You have started many new chats today. Try again later." | You opened chats with many businesses. | Use the chats you have, or wait until tomorrow. |
| "Write the prices in naira, like 5,000." or "The lowest price is more than the highest." | The price filter is not right. | Correct it. |
| "Start a chat with someone first: New chat on your Chats." | You have no chat with a person to share into. | Start one, then share. |
| "You have reported this business several times today. Taskiem's moderators have your reports." | You can report one business three times in a day. | Nothing more is needed. |
| "You have sent many reports. Try again later." On the phone: "You have sent a lot of reports. Please wait a while before you send another." | Many reports in a short time. The phone says this also when it was one business three times. | Wait some hours. |

### How long and how many

- What you search for: at most 100 letters. An area: at most 80.
- What you write with a report: at most 500 letters.

## What it does not do

- It does not show products or prices on the web.
- It does not show every business in Nigeria, only those on Taskiem that are in Discover.
- It does not keep a list of businesses you like. Share one with yourself in a chat, or start a chat with it.
- It does not promise that a business is honest. The shield says that Taskiem checked who the business is. It says nothing about its goods.
- It does not take your money. You pay when you order.

## Questions people ask

**Does the business know that I looked at it?** No. It knows of you only after you press **Start the chat**.

**Why does the business have my number? I wrote nothing.** You pressed **Start the chat**, or opened a chat from its link. A business sees the name and phone number of everybody who has a chat with it.

**Why can't I find a shop I know?** It may have turned Discover off, or it is not on Taskiem. Ask it for its link.

**I found it on my phone but not on my laptop. Why?** On the phone you found a product. The web shows businesses only. Search for the business's name there.

**Are the first ones better, or did they pay?** With words, the best match comes first. Without words, businesses are in order of the alphabet, or the nearest first if you asked for that.

**Can I use Discover without an account?** No. You can open a shop's page with its link without one.

**Who sees where I am?** No business does. Your place is used to put the nearest first.

**Does it cost anything?** Looking is free. You pay for what you order.

## Related

- Chat with a business (`you/chat-with-a-business`): what happens in the chat, and how to block.
- Order in a chat (`you/order-in-a-chat`): choose, send and follow an order.
- Book with a business (`you/book-with-a-business`): take a time, and change it.
- Share a business, an order or a place in a chat (`people/share-in-a-chat`): every way to share.
- Be found in Discover (`shop/discover`): for owners who want customers to find them.
- Finding businesses (`linked/finding-businesses`): how a business finds other businesses.
