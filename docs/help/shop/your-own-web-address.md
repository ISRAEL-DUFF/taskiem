---
id: shop/your-own-web-address
title: Your own web address
area: shop
also_called: [domain, my own domain, custom domain, website name, .ng, .com, use my domain, DNS, DNS records, TXT record, CNAME, connect my domain, adakitchen.ng]
for: [owner]
who_can_see: [owner, admin]
who_can_change: [owner, admin]
needs: [storefront]
on: [web]
sources: [web/src/pages/StorefrontDomains.tsx, web/src/pages/Storefront.tsx, web/src/lib/domains.ts, web/src/lib/registrars.ts, api/storefront_domains.go, engine/storefront/domains.go, engine/storefront/check.go, engine/publicnames/publicnames.go, engine/embedsites/embedsites.go, engine/alerts/owners.go, engine/publicweb/publicweb.go, engine/access/access.go]
verified: bdc756d52
---

# Your own web address

## What it is

If you own a web address, such as adakitchen.ng, your shop page can open there instead of at its Taskiem address. A web address you own is called a **domain**.

You must buy the domain first, from a company that sells them. Taskiem does not sell domains. You then copy a few lines from Taskiem into that company's website. They prove that the domain is yours and send visitors to your page.

## When to use it

- You already have a domain and want customers to type it to reach your shop.
- You want a short, professional address on your signboard and cards.
- Your page stopped opening on your own address.

## Words you will see

- **Domain**: a web address you own, such as adakitchen.ng.
- **DNS**: the settings of a domain. They say where it leads. You change them at the company you bought it from.
- **Record**: one line in those settings. Each has a type, a name and a value.
- **TXT record**: the record that proves the domain is yours. Its name is `_taskiem-verify`.
- **CNAME**, **ALIAS** and **A**: the records that send visitors to your page.
- **Pending**: Taskiem has not found the proof yet.
- **Live**: your page opens there.
- **Primary**: your page's main address. Your other addresses send visitors to it.
- **Unverified**: it was live, but the proof was missing for over a day, so your page stopped showing there.

## Where to find it

- **Web:** in the menu, under **Selling**, choose **Storefront**. On the **Page** tab, go down to **Your own domain**. It shows once you have saved your page.
- **Phone:** it is not on the phone. Use the web.
- **Chat:** you cannot do this by typing.

## Who can use it

An owner and an admin, and anyone given a role of your own making that includes managing the shop. Others do not see **Storefront** in the menu.

You also need to be able to sign in at the company where you bought the domain. If somebody else bought it for you, ask them to do that part.

Using your own web address may not be on yet for every business.

## How to

### Put your page on your own domain

Use a computer if you can. You will move between two websites. Create all the records before you press **Check now**. Taskiem starts sending your visitors to the domain only when it finds the proof and the record that points the domain at your page.

If a website is on the domain already, these records take its place. To keep that website, use a part of the domain instead, such as shop.adakitchen.ng.

**On the web**

1. Choose **Storefront** and find **Your own domain**.
2. Type your **Domain**, such as `adakitchen.ng`, and press **Add domain**. This covers www.adakitchen.ng too.
3. Under **Where did you buy** it, choose the company: **Whogohost**, **Qservers**, **DomainKing**, **GoDaddy**, **Namecheap** or **Another company**. The steps for that company show.
4. In another tab, sign in to that company and open the screen it names.
5. Add each record it lists. Use **Copy** for each value, so that you do not mistype it. To see them all together, or to send them to somebody, open **The records as a table**.
6. Come back to Taskiem and press **Check now**.

**On the phone**

You cannot do this on the phone. Use the web.

**In chat**

You cannot do this by typing. Use the web.

**What happens next:** Taskiem lists each record, with a tick or a cross and what to fix. Records can take from a few minutes to a few hours to show, so check again later if one is missing. When the proof is found, and the domain opens your page, you see that the domain "is live. Your page's address is now" your domain. Your Taskiem address still works: it sends visitors to the new one. No customer is told.

Keep the `_taskiem-verify` record for as long as you use the domain. Taskiem looks for it every few hours.

**To undo it:** press **Remove** beside the domain.

### Choose which domain is the main one

Use this when you have more than one domain that is **Live**.

**On the web**

1. Choose **Storefront** and find **Your own domain**.
2. Beside the one you want, press **Make main address**.

**On the phone**

You cannot do this on the phone. Use the web.

**In chat**

You cannot do this by typing. Use the web.

**What happens next:** your page opens at that address, and all your other addresses send visitors there.

**To undo it:** press **Make main address** beside the old one.

### Stop using a domain

**On the web**

1. Choose **Storefront** and find **Your own domain**.
2. Press **Remove** beside it. You are asked, such as "Stop serving your page on adakitchen.ng?"

**On the phone**

You cannot do this on the phone. Use the web.

**In chat**

You cannot do this by typing. Use the web.

**What happens next:** your page stops opening there within about a minute. It still opens at its Taskiem address. You still own the domain, and the records stay at the company until you delete them there.

**To undo it:** add the domain again. The proof has a new value, so you must change the TXT record too.

## Every setting

### Domain

- **What it does:** the address you own that opens your page.
- **Choices:** a domain, such as adakitchen.ng, or a part of one, such as shop.adakitchen.ng. Up to 5. You cannot use a government address (.gov.ng), or one with the name of a bank or another big company in it.
- **Starts as:** none. Your page has only its Taskiem address.
- **When you change it:** you cannot edit a domain. Remove it and add another.
- **Who can change it:** an owner and an admin.
- **Where:** web, under **Your own domain**.

### Main address

- **What it does:** the one address that all the others lead to.
- **Choices:** any domain of yours that is **Live**.
- **Starts as:** the first domain that goes live.
- **When you change it:** links and QR codes with your other addresses still work, and lead to the new one.
- **Who can change it:** an owner and an admin.
- **Where:** web, **Make main address**. It shows when a live domain is not the main one.

## Messages it sends

If the proof is missing for over a day, owners are told "Your page stopped showing on" the domain, with what to check. It comes to the bell, and to WhatsApp or Telegram if they linked it. An owner can turn off the WhatsApp or Telegram one in **Settings**, **Notifications**, under **Things to put right**.

Customers are not told anything.

## If something goes wrong

### Check now says a record is missing

| What it says | What to do |
| --- | --- |
| The record "is not there yet" | Wait a few hours and check again. If it is still missing, see that you added it on the right domain and pressed save. |
| "There is a TXT record named _taskiem-verify, but its value is not the one Taskiem gave you." | Copy the value again and paste it over the old one. |
| An address "points at" something else, or "points somewhere else" | An older record is in the way. Change it to the value shown, and delete the other records for that name. |
| "The domain is yours, but it does not open your page yet" | The proof is there, but the record that points the domain at Taskiem is not. Put it right and check again. If the domain is behind a service such as Cloudflare, Taskiem may not see the record: open the domain yourself, and press **use it anyway** only if it is set to open your page. |
| "Taskiem could not look" it "up just now. Try again in a few minutes." | Try again later. |

### It was refused

| What it says | What to do |
| --- | --- |
| "that domain cannot be used: type the whole domain, such as adakitchen.com" | Type the whole domain, with its ending, such as adakitchen.ng. |
| It "is not a website address" | Take out spaces and other signs. |
| "that domain cannot be used: it is only an ending" | You typed only an ending, such as com.ng. Type your own name in front. |
| "that domain cannot be used: it is a government domain" | Government addresses cannot be used. |
| "protected name:" and a name | The domain has the name of a bank or a big company in it. Use another one. |
| "the domain is already added" | It is in your list. www and the name without it count as one domain. |
| "too many domains: at most 5" | The box to add one goes away when you have 5. Remove one first. |
| "the domain is in use by another page" | Another business's page uses it. Remove it there first. |
| "save the storefront first" | Save your shop page, then add the domain. |

### My page stopped opening on my domain

- The TXT record was deleted, or changed. Put it back, then press **Check now**.
- The domain was not renewed. Renew it at the company you bought it from.
- The records were changed, for example by a new web designer. Compare them with **The records as a table**. If the domain is **Live** the table is hidden: ask the designer to put back what they changed.

Try to put the records right first, then press **Check now**. If it will take long, press **Remove** beside the domain and share your Taskiem address, which is under **Page address**. While the domain says **Live**, the Taskiem address leads to it too, so customers cannot open that either. If you add the domain again later, you get a new TXT value to put in.

### I can't find Your own domain

It shows only on the web, on the **Page** tab of **Storefront**, after you have saved your page.

## What it does not do

- Taskiem does not sell, renew or move domains. You pay the company you bought it from.
- It does not give you an email address on your domain.
- It does not put your shop inside a website you already have. See Your page on your website.
- It cannot change the records for you.
- It is not on the phone or in chat.

## Questions people ask

**Do I need my own domain?** No. Your page always has a free Taskiem address.

**Where can I buy one?** From any company that sells domains. Taskiem has steps for Whogohost, Qservers, DomainKing, GoDaddy and Namecheap, and general steps for others.

**Will my old QR codes still work?** Yes. The Taskiem address sends people to your new one.

**I don't understand the records. Who can help me?** The company you bought the domain from. Show them the screen in Taskiem: it says what to add.

**Can I use only a part of my domain, because I have a website on it?** Yes. Add something like shop.adakitchen.ng. Your website stays where it is.

**How long does it take?** From a few minutes to a few hours after you save the records.

## Related

- Set up your shop page (`shop/set-up-your-shop`): the page, and its free Taskiem address.
- Your page on your website (`shop/your-page-on-your-website`): showing the shop inside a website you have.
- More pages (`shop/more-pages`): your other pages open on the same domain.
