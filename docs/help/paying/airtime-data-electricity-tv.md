---
id: paying/airtime-data-electricity-tv
title: Airtime, data, electricity and TV
area: paying
also_called: [buy airtime, recharge card, top up, buy data, data plan, pay NEPA bill, pay light bill, buy light, electricity token, prepaid meter, postpaid meter, DStv, GOtv, renew TV, cable subscription, pay bills, buy credit for phone]
for: [owner, staff]
who_can_see: [owner]
who_can_change: [owner]
needs: [the Money and invoices part, a Taskiem wallet that is open, a passkey or a PIN]
on: [web, phone, chat]
sources: [web/src/pages/BillBuy.tsx, web/src/pages/BillCard.tsx, web/src/pages/Payments.tsx, web/src/pages/PaySheet.tsx, web/src/pages/Wallet.tsx, web/src/lib/billbuy.ts, mobile/lib/chat/bills.dart, mobile/lib/chat/pay_sheet.dart, mobile/lib/chat/wallet_page.dart, mobile/lib/chat/taskiem.dart, mobile/lib/chat/menu_card.dart, api/bills_buy.go, api/bills_chat.go, api/airtime_chat.go, api/payments.go, api/payments_pin.go, api/payments_fingerprint.go, api/payments_chat_result.go, api/chat_tools.go, api/areas.go, api/you_pay.go, engine/access/access.go, engine/lang/messages/en.json]
verified: 2f3ed8539
---

# Airtime, data, electricity and TV

## What it is

Your business buys airtime, data, electricity and TV with the money in its Taskiem wallet. You choose what to buy, Taskiem checks the number, and you confirm.

For a prepaid meter, you get the token to type into the meter.

## When to use it

- A rider needs airtime to call customers.
- The shop's data has finished.
- The light is about to go, and you need a token now.
- The shop's DStv has expired.

To pay a supplier's bill, use Supplier bills (`paying/supplier-bills`).

## Words you will see

- **Token**: the long number you type into a prepaid meter to load the light.
- **Prepaid**: a meter you load before you use the light. **Postpaid**: a meter you pay for after.
- **Smartcard** or **IUC number**: the number of your TV decoder.
- **Bouquet**: the TV package, such as DStv Compact.
- **Renew**: pay again for the bouquet you are on now.
- **From the number**: Taskiem chose the network from the first digits of the phone number.
- **To confirm**: prepared, but not bought. No money has left.
- **Waiting for the owner's OK**: a staff member bought it, and an owner must agree first.

## Where to find it

- **Web:** in the menu, under Money, choose **Pay people**, then **Airtime, data and bills**. Or open **Wallet** and press **Airtime and bills**.
- **Phone:** tap the **Wallet** tab, then **Bills**. Or, in your chat with Taskiem, tap Attach, then **Pay a bill**.
- **Chat:** type what you want, such as `recharge 500 MTN airtime to 08031234567`.

This page is about your business's wallet. If you use Taskiem for yourself, the same things are in **Wallet** on your own side, and they come out of your own wallet. Your business does not see them.

## Who can use it

An owner can buy. An owner can also let a role pay people (`paying/what-staff-may-pay`). Somebody with that role can buy too, for any number. A purchase over their limit waits for an owner's OK. Until an owner sets a limit, every purchase waits.

Other staff do not see **Pay people** in the web's menu. On the phone, **Bills** is grey. In chat, Taskiem does not understand the message.

You confirm with your passkey, or with your PIN for small amounts. The PIN can pay up to ₦100,000 at a time and ₦200,000 a day. Never give your PIN, a password or a code to anybody, Taskiem included.

An owner must turn on **Money and invoices** in **Settings**, **What your business uses**, on the web. The business must also turn on **Receive money with Taskiem**: on the web, under Settings, choose **Payments** (`money/receive-money`). The Taskiem wallet may not be on yet for every business.

## How to

You cannot take back airtime, data, a token or TV once it is bought. Check the number and the name before you confirm.

### Buy airtime

**On the web**

1. In the menu, under Money, choose **Pay people**, then **Airtime, data and bills**.
2. Press **Airtime**.
3. Type the **Phone number**, or choose a saved name or **My number**.
4. Look at **Which network?**. Taskiem chooses it from the number. If the person moved their number to another network, press the right one.
5. Choose an amount, or type it.
6. Press **Continue**.
7. On **Check and buy**, look at the number, the amount and **Balance after**. **Change** goes back.
8. Press **Pay** and confirm.

**On the phone**

1. Tap the **Wallet** tab, tap **Bills**, then **Airtime**.
2. Type the phone number, or tap **My number** or **Saved**.
3. Check the network. Tap another one if it is not right.
4. Choose or type the amount, and tap **Continue**.
5. Check it, pay and confirm.

**In chat**

1. Type `recharge 500 MTN airtime to 08031234567`, or `buy 1k airtime for @ade` for a phone number you saved.
2. If you leave something out, Taskiem asks for it.
3. Taskiem shows "Ready to buy". Press **Check and pay** and confirm.

**What happens next:** it shows **Bought** and the money leaves your wallet. The airtime goes straight to the number: there is no recharge card or PIN to load. The person whose phone it is gets no message from Taskiem. It is counted as a cost.

**To undo it:** before you confirm, close it. After it is bought, you cannot.

If the message has an `@` name, begin it with `@Taskiem`, such as `@Taskiem recharge @ade 500 airtime`. When Chat tools is on, an `@` name that starts the name of a linked business sends your message to that business instead.

### Buy data

**On the web**

1. In **Airtime, data and bills**, press **Data**.
2. Type the phone number and check the network.
3. Under **Which plan?**, choose **Daily**, **Weekly**, **Monthly** or **Other**, then the plan. Each plan shows its size, its days and its price.
4. Press **Continue**, check it, press **Pay** and confirm.

**On the phone**

1. Tap **Wallet**, **Bills**, then **Data**.
2. Type the phone number and check the network.
3. Choose how long the plan lasts, then the plan.
4. Tap **Continue**, check it, pay and confirm.

**In chat**

Type `buy 1GB data for 08031234567`. If there is more than one plan, Taskiem asks which. Then press **Check and pay** and confirm.

**What happens next:** it shows **Bought**. It is counted as a cost.

**To undo it:** before you confirm, close it. After it is bought, you cannot.

### Pay for electricity

**On the web**

1. In **Airtime, data and bills**, press **Electricity**.
2. Choose the company under **Which electricity company?**.
3. Choose **Prepaid** or **Postpaid**.
4. Type the **Meter number**. Taskiem shows **The name on the meter** and the address. If it is not your meter, stop.
5. Choose or type the amount.
6. Press **Continue**, check it, press **Pay** and confirm.
7. For a prepaid meter, the token shows. Press **Copy**, or write it down, and type it into the meter.

**On the phone**

1. Tap **Wallet**, **Bills**, then **Electricity**.
2. Choose the company and the meter type.
3. Type the meter number, or tap **Saved**. Check the name and the address.
4. Choose or type the amount, and tap **Continue**.
5. Check it, pay and confirm. Then copy **Token for the meter**.

**In chat**

1. Type `buy 5k electricity for meter 45012345678`.
2. Taskiem asks which company, and if the meter is prepaid or postpaid. Tap your answer.
3. It shows the name on the meter. Press **Check and pay** and confirm.

**What happens next:** it shows **Bought** and the token. You can see the token again: open the purchase in **Pay people**. Anybody who has the token can load it on that meter, so keep it and the receipt private.

**To undo it:** before you confirm, close it. After it is bought, you cannot.

### Pay for TV

**On the web**

1. In **Airtime, data and bills**, press **TV**.
2. Choose the provider, such as DStv.
3. Type the **Smartcard number**. Taskiem shows the name, and the bouquet it is on now.
4. Press **Renew** for the same bouquet, or choose one under **Or another bouquet**.
5. Press **Continue**, check it, press **Pay** and confirm.

**On the phone**

1. Tap **Wallet**, **Bills**, then **TV**.
2. Tap the provider and type the **Smartcard or IUC number**. Check the name.
3. Tap **Renew**, or one under **Other bouquets**.
4. Tap **Continue**, check it, pay and confirm.

**In chat**

Type `renew DStv for 7027123456`, or `renew DStv compact for @home` for a decoder you saved. If you do not say the bouquet, Taskiem lists them with prices. Tap one, then press **Check and pay** and confirm.

**What happens next:** it shows **Bought**. It is counted as a cost.

**To undo it:** before you confirm, close it. After it is bought, you cannot.

### Cancel a purchase you have not confirmed

**On the web**

1. Open **Pay people** and choose **To confirm**.
2. Open the purchase and press **Cancel the purchase**.

**On the phone**

Open the purchase and tap **Cancel this purchase**.

**In chat**

While Taskiem is still asking you something, send `cancel`. After it says "Ready to buy", do nothing, or cancel it on the web or the phone.

**What happens next:** it shows **Cancelled**: "Cancelled before it was bought. Nothing was paid."

**To undo it:** start the purchase again.

### Give the OK for what staff bought (owners)

**On the web**

Open **Approvals**. Read **What**, such as "₦12,000 9mobile airtime", then press **Approve** or **Reject**. After **Approve**, press **Confirm with your passkey**.

**On the phone**

Open your chat with Taskiem and find **Needs your OK**. Press **Approve** or **Decline**.

**In chat**

It is the same card in your chat with Taskiem.

**What happens next:** approved, it is bought from the wallet. Rejected, nothing is bought and no money leaves.

**To undo it:** you cannot, once it is approved and bought.

## Every setting

These are choices on each purchase. There is nothing to set once for all.

### Which network?

- **What it does:** says which network the airtime or data is for.
- **Choices:** MTN, Airtel, Glo and 9mobile. A network that is not working just now is not shown.
- **Starts as:** the network of the number's first digits.
- **When you change it:** it is bought on the network you chose, even if the number looks like another one.
- **Who can change it:** the person buying.
- **Where:** Airtime and Data, web and phone. In chat, say the network.

### Prepaid or postpaid?

- **What it does:** says how the meter is paid.
- **Choices:** Prepaid (you get a token) or Postpaid.
- **Starts as:** nothing chosen on the web.
- **When you change it:** the meter number is checked again.
- **Who can change it:** the person buying.
- **Where:** Electricity, web and phone. In chat, Taskiem asks.

### How much?

- **What it does:** how much airtime or electricity to buy. Data and TV have fixed prices.
- **Choices:** whole naira. The least is usually ₦100, and each company has its own least and most.
- **Starts as:** empty.
- **When you change it:** the amount on the **Continue** button changes.
- **Who can change it:** the person buying. Staff have a limit an owner sets.
- **Where:** Airtime and Electricity, web and phone. In chat, say it.

## Messages it sends

Taskiem tells nobody else: not the person whose phone, meter or decoder it is.

Your own chat with Taskiem gets a line, such as "Bought ₦500 MTN airtime for ••4567".

If you started it from chat and you linked WhatsApp, Telegram or Slack, you get the result there: "Bought ₦5,000 Ikeja Electric prepaid electricity for ••5678. Token: 0123 4567 8901 2345 7101." If it failed, it says "Not bought" and why, and that the money is back in your wallet.

## If something goes wrong

### I can't see it

- You may not pay people. Ask an owner.
- "Money and invoices is not turned on for this business. An owner turns it on in Settings.": an owner opens **Settings**, **What your business uses**, on the web.
- "Bills aren't set up for this business yet.": an owner turns on **Receive money with Taskiem**.

### I paid and it is still Sending

"Paid from your wallet. This shows when it is done." The company has not answered yet. Wait. Do not buy it again, or you may pay twice.

### It says Not bought

"Any money taken is back in your balance." Look at your wallet's balance, then try again.

### I lost the token

On the web, open **Pay people**, find the purchase and open it. The token is there, with **Copy**. It is also on the receipt.

### The token does not work in the meter

Check that you typed every digit, and that the meter number on the purchase is that meter's. If it still does not load, call the electricity company with the token and the receipt.

### It was refused

| What it says | What to do |
| --- | --- |
| "A phone number is 11 digits, like 0803 123 4567." | Type the whole number. |
| "We couldn't find that number with Ikeja Electric. Check it and type it again." | Check the meter number and the company. |
| "MTN sells from ₦100." | Buy at least that much. |
| "At least ₦100." or "At most", on the phone | Choose an amount within what it says. |
| "Bills are bought in whole naira, like 500 or 1,000." | Take off the kobo. |
| "You paid ••4567 ₦500 in the last day. Pay again?" | The same was bought today. Press **Pay** again only if you mean it. |
| "This number looks like Glo. It is bought on MTN, as chosen: check before you pay." | If the number did not move network, change the network. |
| "@chidi has no phone number saved." | Save a phone number for them, or type the number. |
| "There is nothing saved by that name." | Check the `@` name. |
| "Your balance is ₦15,000: ₦3,000 short of ₦18,000. Add money first." | Add money to the wallet. |
| "That biller is unavailable right now. Choose another, or try again later." | Try again later. |
| "Airtime isn't available just now. Try again later." | Try again later. |

## What it does not do

- It does not buy by itself when your data or light is about to finish.
- It does not buy with a bank card, or from a bank account outside your Taskiem wallet.
- It does not pay for internet providers, water, school exams or betting.
- It does not send the airtime or token as a gift message. You tell the person yourself.
- It does not take a purchase back.

## Questions people ask

**Is there a charge?** **Check and buy** shows **Fee** before you pay. When it says **No fee**, there is none.

**Can I buy airtime for a customer?** Yes. Type their number. They are not told by Taskiem.

**Can I buy for many phones together?** No. Buy for one number at a time.

**Do I need to write it as an expense too?** No. It is already counted. If you write it again, it counts twice.

**Can I use my own PIN?** Yes, for small amounts, if you set one. Your PIN is yours alone.

**Does Taskiem know how many units I will get?** No. The electricity company decides that.

## Related

- Pay someone (`paying/pay-someone`): PIN, fingerprint and passkey when you pay.
- What staff may pay (`paying/what-staff-may-pay`): letting staff buy, and limits.
- Saved things (`paying/saved-things`): keeping phone numbers, meters and decoders.
- Your Taskiem wallet (`money/your-wallet`): the balance, and adding money.
- Spending by label and profit (`money/spending`): where these costs are counted.
- Supplier bills (`paying/supplier-bills`): bills from the people you buy from.
