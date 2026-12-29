---
id: linked/finding-businesses
title: Finding businesses
area: linked
also_called: [find a business, explore, search businesses, find suppliers, who sells, business directory, near me, let businesses find me, be found, hide my business, find us, hide us, what do you sell, categories, trusted on Taskiem, featured, popular]
for: [owner, staff]
who_can_see: [owner, admin, shift_manager, operator, cashier, auditor, viewer]
who_can_change: [owner, admin]
needs: [links]
on: [web, phone, chat]
sources: [api/explore.go, api/explore_market.go, api/chat_links.go, api/links.go, api/business_profile.go, engine/links/explore.go, engine/links/profile.go, engine/links/categories.go, engine/links/links.go, engine/discover/discover.go, engine/db/migrations/00427_explore_sections.sql, engine/db/migrations/00430_explore_scores.sql, engine/db/migrations/01491_explore_area.sql, engine/access/access.go, engine/lang/messages/en.json, web/src/pages/Explore.tsx, web/src/pages/Links.tsx, web/src/lib/links.ts, web/src/pages/BusinessCardSheet.tsx, web/src/pages/BusinessProfile.tsx, web/src/pages/CategoryPicker.tsx, mobile/lib/chat/explore.dart, mobile/lib/chat/market.dart, mobile/lib/chat/find_look.dart, mobile/lib/chat/links_screen.dart, mobile/lib/chat/profile_screen.dart, mobile/lib/chat/chats.dart]
verified: 21ea06e43
---

# Finding businesses

## What it is

**Find a business** is where businesses on Taskiem look for each other. You search by a name, by what they sell, or by their area, and ask to link with the one you want.

Only businesses that chose to be found are there. You choose for your own business too.

It is for businesses. Customers look for you in Discover, which has its own switch.

## When to use it

- You need a new supplier, or one nearer to you.
- You want to know whether a business you trade with is on Taskiem.
- You want other businesses to find you, or to stop finding you.
- You were asked "What do you sell?" and want to know why.

## Words you will see

- **Near you**: businesses whose area is the same as yours.
- **Across Nigeria**: businesses from anywhere. It shows when there is none in your area.
- **Featured**: a few businesses Taskiem shows first.
- **Trusted on Taskiem**: the business passed one of Taskiem's checks, has a logo, a line about itself and at least two photos, and was active in the last 30 days. It is not a promise that they will deliver.
- **Popular**: businesses that linked with at least three others in the last 90 days.
- **Delivery**: businesses that say they deliver for others.
- **New on Taskiem**: the newest.
- **Recently viewed**: the last businesses you looked at, on this phone or in this browser only.
- **Your business in Explore**: your own card, which the others see.

## Where to find it

- **Web:** in the menu, choose **Chat**, then **Find a business** at the top of the list. The switch for being found is under the three dots there, in **Linked businesses**.
- **Phone:** tap the **Chats** tab, then **+** at the top. The switch for being found is under the three dots there, in **Linked businesses**.
- **Chat:** type `who sells rice`, with what you need in place of rice.

## Who can use it

**To search and look:** everyone in the business.

**To connect, withdraw or answer a request, and to choose whether others find you:** an owner or an admin. Others see **Not linked**, and "An owner or admin can connect."

**Linked businesses** must be on for your business. An owner turns it on under **Settings**, **What your business uses**, on the web. While it is off you cannot search, and nobody finds you.

## How to

### Look for a business

**On the web**

1. In the menu, choose **Chat**, then **Find a business**.
2. Type a name, what they sell, or an area in the search box. Use few words: a business shows only if it has all of them.
3. To see one kind of business, press **Filters**, choose one or more, then **Show businesses**.
4. Press **Show more** under a group to see the rest of it.

**On the phone**

1. Tap the **Chats** tab, then **+** at the top.
2. Type a name or what they sell in the search box.
3. To see one kind of business, tap it in the row under the search box, or tap **Filters**.
4. Tap a business to open its page.

**In chat**

1. Type `who sells rice` or `find business rice`.
2. Read the list. To ask one to link, reply with its number.
3. To stop, type `cancel`.

**What happens next:** a search shows at most 20 businesses. A business is not told that you looked at it.

**To undo it:** nothing is changed. Press **Clear** to see everything again.

### Look in another area

**On the web**

You cannot choose the place. **Near you** uses the area of your own business. Type the area in the search box instead.

**On the phone**

1. Tap the **Chats** tab, then **+** at the top.
2. Tap the area inside the search box.
3. Choose **Near my business**, **Anywhere in Nigeria**, or a place under **Busy areas**. You can also type an area or a town.

**In chat**

Type the area with what you need, for example `who sells rice ikorodu`.

**What happens next:** on the phone, every group is shown again for that place.

**To undo it:** on the phone, choose **Near my business** again.

### See products and services other businesses sell

**On the web**

Not possible in Find a business. Open one business to see it.

**On the phone**

1. Tap the **Chats** tab, then **+** at the top.
2. Tap one of the kinds at the top, or **See all** beside a row of products or services.
3. To narrow the list, open the sorting and filters: the nearest first, the lowest or the highest price first, **Open now**, or delivery to your area.
4. Tap a product to open it, then **Order from** and the business's name. For a service, tap **Connect to book**.

These rows show only when businesses have products or services to list.

**In chat**

Type `who sells` and the product. It lists businesses, not products.

**What happens next:** ordering a product opens the business's shop. A service can be booked only once you are linked.

**To undo it:** looking changes nothing.

### Connect with a business you found

**On the web**

1. Find the business. Its card shows its name, area, photos and what it says about itself.
2. Press **Connect**. The request goes at once, unless the business takes orders without linking. Then Taskiem asks first: press **Ask to connect**.
3. If it asked you first, press **Accept** or **Not now** instead.

**On the phone**

1. Find the business and tap it to open its page.
2. Tap **Connect**. If the business takes orders without linking, the big button is **Order**, and **Connect** is beside it.
3. If it asked you first, tap **Accept** or **Not now** instead.

**In chat**

Type `who sells rice`, reply with the number, then tap how you trade.

A business that somebody names with @ in a chat opens the same card when you press its name, with the same buttons.

**What happens next:** the card says **Requested** until they answer. Their owners and admins are told. When you are linked, the button is **Message** and opens your chat. **Not now** says no to their request, and they are not told.

**To undo it:** press **Withdraw** on the card.

### Let other businesses find you, or stop it

**On the web**

1. In the menu, choose **Chat**, press the three dots at the top of the list, then **Linked businesses**.
2. Turn **Let other businesses find us** on or off.

**On the phone**

1. Tap the **Chats** tab, then the three dots, then **Linked businesses**.
2. Turn the switch at the top on or off.

**In chat**

Type `find us` to be found. To stop being found, use the switch on the web or the phone.

**What happens next:** it changes at once. When it is off, no business finds you by searching. Those you are linked with stay linked. Someone with your phone number, your page address or your business's own link can still ask you.

**To undo it:** turn the switch back.

### Say what you sell

**On the web**

1. In the menu, choose **Chat**, then the three dots, then **Your business in Explore**.
2. Under **What you sell**, choose one or two kinds.
3. Press **Save**.

**On the phone**

1. Tap the **Chats** tab, then the three dots, then **Your business in Explore**.
2. Under **What you sell**, tap one or two kinds.
3. Tap **Save**.

**In chat**

Not possible. Use the web or the phone.

**What happens next:** businesses that use that filter see you. Your category in Discover follows it too, unless you chose another one there.

**To undo it:** take the kind off and save again.

If you turn on being found from the list of chats and have no kind yet, Taskiem asks "What do you sell?". Choose and press **Save**, or press **Not now**.

## Every setting

### Let other businesses find us

- **What it does:** decides whether other businesses see you in Find a business. On **Your business in Explore** the same switch is called **Be found in Explore**.
- **Choices:** on or off.
- **Starts as:** on while your shop page is published, and off when it is not. Once you choose, your choice stays.
- **When you change it:** it changes at once. Links you have are not touched. Discover, for customers, follows this switch until you choose there.
- **Who can change it:** an owner or an admin.
- **Where:** **Linked businesses**, or **Your business in Explore**, on the web and the phone. In chat, `find us` turns it on.

### What you sell

- **What it does:** says what kinds of business you are, for the filters.
- **Choices:** one or two of **Food and drinks**, **Building materials**, **Fashion**, **Phones and gadgets**, **Electrical and electronics**, **Beauty and personal care**, **Farm produce**, **Health and pharmacy**, **Home and furniture**, **Cars and spare parts**, **Delivery and logistics**, **Wholesale and distribution** and **Services**.
- **Starts as:** none. Businesses can still find you by your name, your words and your area.
- **When you change it:** the filters use the new kinds after you save.
- **Who can change it:** an owner or an admin.
- **Where:** **Your business in Explore**, on the web and the phone.

## Messages it sends

Searching and looking send nothing. **Connect** tells the other business's owners and admins that you ask to link.

## If something goes wrong

| What it says | What to do |
| --- | --- |
| "No business found for" and your words | Use fewer words, take off the filters, or look anywhere. The business may not let others find it. |
| "Add your area in Your business in Explore to see the businesses near you." | Open **Your business in Explore**, fill in **Area** and save. |
| "No business in Fashion can be found yet." | No business that can be found chose that kind. Take the filter off and search by words. |
| "No other business can be found yet" | Nobody has chosen to be found yet, or you are linked with all of them. |
| "pick at most 2 categories" | Take one off, then save. |
| "Two are chosen already" | Take one off before you choose another. |
| "You are searching too fast. Wait a moment and try again." | Wait a minute. |
| "that is enough link requests for today; try again tomorrow" | You sent 20 requests today. Try tomorrow. |
| "Nothing in your catalogue is called us." after typing `hide us` | Turn off **Let other businesses find us** in **Linked businesses** instead. |
| I can't see my own business there | You never see yourself. Ask another business to search, or look at the switch in **Linked businesses**. |
| I can't see a business I am linked with | The groups leave out those you are linked with. Search its name, or open it in your chats. |
| I can't see **Connect** | Only an owner or an admin has it. |

## What it does not do

- It does not find a business by its phone number. A number only sends a request, and Taskiem does not say whether anyone has it.
- It does not show a business that chose not to be found.
- It does not tell you who looked at your card.
- It does not let you choose another area on the web.
- It does not check what a business sells or how it delivers. Agree on the terms before you pay.

## Questions people ask

**Can customers see me here?** No. This is for businesses. Customers use Discover.

**What do other businesses see?** Your name, one line about you, your area, your logo and photos, what you wrote under **About**, what you sell, and whether you deliver for others. If your shop page is published, they can open that too.

**I turned it off. Why did a business still ask me?** It has your number, your page address or your business's own link.

**How do I become Trusted on Taskiem?** Pass one of Taskiem's checks, add a logo, one line about you and at least two photos, and stay active.

**Do I need a shop page?** No. Turn the switch on and fill in **Your business in Explore**.

**How many businesses are on Taskiem near me?** This page cannot say. On the phone, **Busy areas** shows how many can be found in each area.

## Related

- Linking with a business (`linked/linking-with-a-business`): asking, answering, and your own link.
- Buying without connecting (`linked/buying-without-connecting`): ordering from a shop before you link.
- Your business's profile (`settings/business-profile`): your logo, words and photos.
- Be found in Discover (`shop/discover`): being found by customers.
- Checks by Taskiem (`shop/checks-by-taskiem`): getting your business checked.
