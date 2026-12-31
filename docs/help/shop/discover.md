---
id: shop/discover
title: Be found in Discover
area: shop
also_called: [discover, be found by customers, found by the public, listing, my listing, get more customers, show my shop in the app, hide my shop, business directory, near me, category, map place, taken out of discover]
for: [owner, staff, customer, person]
who_can_see: [owner, admin]
who_can_change: [owner, admin]
needs: []
on: [web, phone]
sources: [api/trust.go, web/src/pages/DiscoverSettings.tsx, web/src/pages/Discover.tsx, web/src/pages/Settings.tsx, web/src/pages/Switch.tsx, web/src/lib/discover.ts, mobile/lib/chat/discover_settings.dart, mobile/lib/chat/discover.dart, mobile/lib/screens/signed_in.dart, mobile/lib/screens/you.dart, api/discover.go, api/server.go, engine/discover/discover.go, engine/discover/sweep.go, engine/alerts/owners.go, engine/db/migrations/01492_discover_market.sql]
verified: 983da2648
---

# Be found in Discover

## What it is

Discover is the place in Taskiem where people look for businesses. They search by name, by what they want or by area. Then they can chat with you, open your shop or book. Your **listing** is what they see of you there. This page is about your listing, with a short part for people who search.

Example: Chinedu lives in Yaba and wants jollof rice. He opens **Discover**, types `jollof` and `Yaba`, and sees Ada's Kitchen, open now. He presses **Chat** and asks for the price.

## When to use it

- You want new customers to find you.
- You do not want to be found by people you do not know.
- Your listing has no photo, area, category or opening hours.
- You were told that your listing is hidden or taken out.
- You are a customer looking for a business near you.

## Words you will see

- **Listing**: your name, photo, category, area and hours, as customers see them in Discover.
- **Found by the public in the Taskiem app**: the switch that puts you in Discover.
- **Explore**: another list, where businesses find each other. It has its own switch.
- **The default**: what the switch is when you have not chosen. It is on when your shop page is published or when other businesses can find you in Explore. If not, it is off.
- **Listed**, **Not shown yet**, **Hidden**, **Off**: how your listing stands now.
- **Category**: the kind of business you are, such as **Food and drinks**.
- **Near me**: shows the nearest businesses first.

## Where to find it

- **Web:** in the menu, under **Settings**, choose **Secrets & settings**, then **Discover**.
- **Phone:** **Settings**, then under **Customers**, tap **Discover**.
- **Chat:** not in chat. If you type `turn off discover`, Taskiem does not understand it.
- **To look for a business, web:** open the list of your businesses at the top, choose **You**, then **Discover** in the menu.
- **To look for a business, phone:** in your own part of the app, called **You**, tap **Discover** at the bottom.

## Who can use it

An owner or an admin changes the listing. Other staff do not see **Discover** in Settings. If they open its address, they see "You do not have access to this. An owner can give it to you, under Team."

Anybody with a Taskiem account can search in Discover. A person with no account cannot, but can still open your shop page with its link.

A business can be in Discover without a shop page. Its listing then has no **Their shop** or **Book** button.

## How to

### Put your business in Discover, or take it out

**On the web**

1. In the menu, under **Settings**, choose **Secrets & settings**, then **Discover**.
2. Turn **Found by the public in the Taskiem app** on or off.

**On the phone**

1. In **Settings**, tap **Discover**.
2. Turn **Found by the public in the Taskiem app** on or off.

**What happens next:** it saves at once. When it is on, the page says **Listed** and "Customers can find you in Discover." If it says **Not shown yet**, wait a minute or so. When it is off, nobody finds you by searching, but your shop page and your chat link still work. Customers are not told.

**To undo it:** turn the switch back. To let Taskiem decide again, press **Go back to the default** on the web, or tap **Use the default** on the phone.

### Fill in what customers search by

**On the web**

1. Open **Discover** in **Settings**.
2. Under **What customers search by**, choose a **Category** and type your **Area**, such as `Yaba`.
3. Press **Save**.

**On the phone**

1. Open **Discover** in **Settings**.
2. Tap **Category** and choose one.
3. Tap **Area**, type it and tap **Save**.

**What happens next:** customers see the new words, and find you when they search by them. If you leave one empty, Taskiem uses the one from your business in Explore. For the area, it can also use the one on your shop page. The names of your available products are searched too, if your shop page is published. You do not type them here.

**To undo it:** choose **From my profile** as the category, or clear the area, and save.

### Set the opening hours

Your shop page's hours show in Discover by themselves. Set other hours only if you have no shop page, or if you want different hours here.

**On the web**

1. Open **Discover** in **Settings**.
2. Under **Opening hours**, press **Set hours for Discover**. If you set some before, the button is **Change the hours**.
3. Set each day and press **Save hours**.

**On the phone**

1. Open **Discover** in **Settings**.
2. Tap **Opening hours**, set each day and tap **Save**. A day can open more than once, up to four times.

**What happens next:** customers see "Open now" or "Closed now" by these hours. Your shop page keeps its own hours, so change them there too.

**To undo it:** on the web, press **Use my page's hours**. On the phone, tap **Use your shop's hours**.

### Put your place on the map

**On the web**

1. Open **Discover** in **Settings** and find **Your place on the map**.
2. If you are at your shop now, press **Use where I am now**. Your browser asks if it may share your place. Say yes.
3. If not, press **Type the place**, type the **Latitude** and the **Longitude**, and press **Save the place**. You can copy these two numbers from a maps app.
4. Press **See your place on the map** to check it.

**On the phone**

The app has no page for this. Use your phone's browser.

**What happens next:** people who press **Near me** see businesses with a place first, the nearest at the top. Taskiem keeps your place to about 100 metres. Customers see how far you are. If you work from home, think about this before you save it.

**To undo it:** press **Remove the place**.

### See your listing as customers see it

**On the web**

Open **Discover** in **Settings** and go down to **How customers see you**. It shows your row in a search. The buttons on it do nothing there.

**On the phone**

Open **Discover** in **Settings**. Your listing is at the top, with what it offers, such as **Chat**, **Their shop** and **Book**.

**What happens next:** if something is missing, you see a line such as "Add your category so customers can see more." You are listed even without it. Your name and photo come from **Your business in Explore** or your shop page. Change them there.

**To undo it:** nothing changes when you look.

### Find a business, as a customer

**On the web**

1. Choose **You**, then **Discover**.
2. Type a name or what you want, such as `jollof`. Type an area if you like, such as `Yaba`.
3. Press **Near me** for the nearest first, or **Filters** to choose kinds of business.
4. Press **Chat** to write to a business, or **See more** for its photos, hours, **Their shop** and **Book**.

**On the phone**

1. In **You**, tap **Discover**.
2. Type in the search box, and tap **Area** to choose an area.
3. Tap the business.

**What happens next:** the business does not know that you looked. It hears from you only after you press **Start the chat**, which Taskiem asks the first time you press **Chat**, **Their shop** or **Book**. The place you share with **Near me** is used for that search and is not kept.

**To undo it:** press **Clear** to empty the search.

"Discover" in the part of this manual called You tells customers more.

### Report a business, as a customer

**On the web**

1. Open the business in **Discover** with **See more**.
2. Press **Report** with its name.
3. Choose what is wrong, and write more if you like.
4. Press **Send report**.

**On the phone**

Open the business in **Discover**, tap **Report** with its name, choose what is wrong and tap **Send report**.

**What happens next:** you see "Thank you. Taskiem's moderators will look at this business." The business is not told who sent it.

**To undo it:** you cannot take a report back.

## Every setting

### Found by the public in the Taskiem app

- **What it does:** puts your listing in Discover.
- **Choices:** on or off.
- **Starts as:** on when your shop page is published or other businesses can find you in Explore. Otherwise off.
- **When you change it:** it saves at once. Your choice stays, even if you later publish your page or take it down.
- **Who can change it:** an owner or an admin.
- **Where:** web: **Settings**, **Secrets & settings**, **Discover**. Phone: **Settings**, **Discover**.

### Category

- **What it does:** says what kind of business you are, for the search and the filters.
- **Choices:** **From my profile**, **Food and drinks**, **Building materials**, **Fashion**, **Phones and gadgets**, **Electrical and electronics**, **Beauty and personal care**, **Farm produce**, **Health and pharmacy**, **Home and furniture**, **Cars and spare parts**, **Delivery and logistics**, **Wholesale and distribution** or **Services**.
- **Starts as:** **From my profile**, which is the category of your business in Explore.
- **When you change it:** you are found under the one you choose here only.
- **Who can change it:** an owner or an admin.
- **Where:** web: **What customers search by**. Phone: **What it says**.

### Area

- **What it does:** says where you are, for people who search by area.
- **Choices:** any words, up to 80 letters.
- **Starts as:** empty, so the area of your business in Explore or of your shop page is used.
- **When you change it:** only Discover changes, not your shop page.
- **Who can change it:** an owner or an admin.
- **Where:** web: **What customers search by**. Phone: **What it says**.

### Opening hours

- **What it does:** shows when you are open.
- **Choices:** your shop page's hours, or hours only for Discover, up to four openings a day.
- **Starts as:** your shop page's hours, or none.
- **When you change it:** only Discover changes.
- **Who can change it:** an owner or an admin.
- **Where:** web: **Set hours for Discover**. Phone: **Opening hours**.

### Your place on the map

- **What it does:** lets people near you see you first.
- **Choices:** where you are now, a place you type, or none.
- **Starts as:** none.
- **When you change it:** it saves at once, to about 100 metres.
- **Who can change it:** an owner or an admin.
- **Where:** web only: **Your place on the map**.

## Messages it sends

| Who gets it | How | When | What it says |
| --- | --- | --- | --- |
| The owners | A notification in Taskiem, and WhatsApp or Telegram if they connected it | Once, when you are listed without having chosen it | "Your shop is in Discover", and where to turn it off |
| The owners and admins | A notification in Taskiem, and WhatsApp or Telegram if they connected it | When Taskiem takes your listing out | "Your listing was taken out of Discover", with the reason |
| The owners and admins | A notification in Taskiem, and WhatsApp or Telegram if they connected it | When Taskiem puts it back | "Your listing is back in Discover" |

Customers are sent nothing. You get no message when somebody looks at your listing, or while it is hidden because of reports. Open **Discover** in **Settings** to see how it stands.

## If something goes wrong

| What you see | What to do |
| --- | --- |
| "You do not have access to this. An owner can give it to you, under Team." | Ask an owner or an admin. |
| "Your listing shows in Discover in a minute or so." | Wait, then open the page again. |
| "Taskiem took your listing out of Discover", with a reason | You cannot put it back yourself. Correct what the reason says, then ask a person at Taskiem: open **Help** in the web menu, or type `talk to a person` in your chat with Taskiem. Customers can still use your chat link. |
| "Your listing is hidden while Taskiem looks at reports about it." | Wait. "It comes back if they find nothing wrong." |
| "Your listing is hidden while your shop's page is suspended." | Taskiem stopped your shop page. Ask a person at Taskiem about the page first, under **Help**. |
| "Your Orders area is off, so your listing has no Chat button." | An owner turns on orders under **Settings**, **What your business uses**. |
| "You are not taking chats, so your listing has no Chat button." | Start taking chats: **Settings**, then **Customer chats**. On the phone it is under **Customers**. |
| "A workflows workspace is not listed in Discover." | This is not a business account. Only a business can be listed. |
| "Your browser did not share where you are." | Allow it in your browser, or use **Type the place**. |
| "Your place could not be found." | Try again, or use **Type the place**. |
| "Opening hours are times like 08:00 to 18:30" | Type each time with four figures, such as 09:00. |
| "No business found", when you search | Use fewer words, fewer filters or another area. |
| "This business is not in Discover any more." | It was taken out or turned off. If you have its link, use that. |

## What it does not do

- It does not make you first in a search, and you cannot pay to be higher.
- It does not show people who have no Taskiem account your listing.
- It does not tell you how many people saw your listing.
- It does not change your shop page. Its category, area and hours are only for Discover.
- It does not put you in Explore, and Explore's switch is not the same.
- It does not show a product that you marked as not available.

## Questions people ask

**I did not turn this on. Why am I listed?** Because your shop page is published, or other businesses can find you in Explore. Turn the switch off if you do not want it.

**Will I still get orders if I turn it off?** Yes, from people who have your link.

**How do I get found more easily?** Add a category, an area, a photo and your hours, publish your shop page with your products, and put your place on the map.

**Do customers see my phone number?** Not in the listing. They write to you in a chat. Your published shop page may show other contacts.

**Why does a neighbour show before me under Near me?** They are nearer, or you have not put your place on the map.

**Can I have two categories?** Yes, but not by choosing them here, where you choose one. Leave the category on **From my profile**, and choose two for your business in Explore. You are then found under both.

**Does it cost anything?** There is no charge on this page.

## Related

- Set up your shop page (`shop/set-up-your-shop`): publish your page, with its area and hours.
- Discover (`you/discover`): everything a person can do when looking for a business.
- Finding businesses (`linked/finding-businesses`): Explore, where businesses find each other.
- Ordering from a shop page (`shop/what-customers-see`): what a customer does after finding you.
- Customer chats (`orders/customer-chats`): your chat link, and whether you take chats.
