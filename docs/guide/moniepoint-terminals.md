# Connect your Moniepoint terminals

Once connected, every sale on your Moniepoint POS terminals shows in Taskiem by itself, by terminal and by day, with cash withdrawals kept apart. You do not type sales in, and you do not need a bank statement.

**How long it takes.** About 20 minutes on a computer. You can do all of it yourself.

> We built this from Moniepoint's own published documents and have not yet run it with a live shop. The [test](#5-test-it) at the end is how you check it on your account. What we are still waiting to confirm is [listed below](#not-confirmed-yet).

## Before you start

You need:

| What | Where |
| --- | --- |
| The owner's login to **Moniepoint Business** on the web | The account your terminals belong to |
| Terminals on app version **1.11.0 or later** | Look in the terminal's settings or *About* page. Ask Moniepoint to update an older one |
| A Taskiem login that can manage connections | An owner of the business on Taskiem |
| One terminal, and a little money for test sales | You |

**Keep your keys private.** Type them into Taskiem's Connections page only. Never send them by WhatsApp, email or chat, and nobody from Taskiem will ask you for them.

You will go back and forth between the two sites: Moniepoint gives you two keys, Taskiem gives you an address, then Moniepoint gives you one last key. Keep both open in tabs.

## 1. Get your two keys from Moniepoint

In Moniepoint Business:

1. Go to **Settings > POS Terminal Configuration > POS Terminal Features**. Turn on **ERP Integration** and apply it.
2. Go to **Settings > POS Apps Developer > API Clients** and create a client. Name it *Taskiem* and choose **Production** (*Sandbox* is only for practice).
3. Copy the **client ID** and the **client secret**. The secret is shown **once**, so keep the page open until step 2 is done.

## 2. Connect on Taskiem

1. On the web, open **Connections** and press **New connection**.
2. Under **Service**, choose **Moniepoint POS terminals**. Do not choose *Moniepoint (Monnify)*: that is for payments on a website.
3. Paste the **API client ID** and the **API client secret**. Leave **More options** alone: the webhook secret comes in step 4.
4. Press **Check and save**. Taskiem signs in to Moniepoint once, to see that the keys work. No money moves.

## 3. Tell Moniepoint where to send your sales

1. On Taskiem's **Connections** page, scroll down to **Webhook for the money log**. Under **Moniepoint POS terminals**, press **Copy** beside the address.
2. In Moniepoint Business, go to **Settings > POS Apps Developer > Webhooks** and press **New Subscription**.
3. Paste the address.
4. Tick these types, **one by one**. If there is a single choice for all POS transactions, do not use it in their place: Taskiem does not read that one.

| Tick | On Taskiem it is |
| --- | --- |
| Purchase (card sales) | A sale |
| Transfer and POS transfer | A sale |
| Card transfer | A sale |
| Withdrawal | Cash you gave out, **not** a sale |

5. Submit it. One subscription covers all your terminals.

If **Purchase** is not in the list, stop and ask Moniepoint to add it (pos-integrations@moniepoint.com). Without it, card sales will not reach Taskiem.

Airtime, bill payments, pay codes and collections are not counted as sales, so you can leave them out.

## 4. Give Taskiem the last key

1. In Moniepoint, on the subscription you just made, press **Get API Secret** and copy it.
2. On Taskiem's **Connections** page, find **Moniepoint POS terminals**, press **Set webhook secret**, paste it and press **Save**.

This key proves that a sale really came from Moniepoint. **Until it is saved, Taskiem refuses every sale Moniepoint sends.** Moniepoint tries again for a while, so a sale made in between may still arrive.

## 5. Test it

Do these with real, small amounts. Give each one a minute or two.

| Do this | What you should see on Taskiem |
| --- | --- |
| Sell ₦100 by **card** | One new sale of ₦100 under **Money > Transactions** |
| Sell ₦150 by **transfer** to the terminal | One new sale of ₦150 |
| Do a small **cash withdrawal**, if you offer them | **Cash given out at your POS** goes up. Your sales do not |
| Open **Money > Paid to your bank**, then today under **Into your Moniepoint account** | Your sales and withdrawals, marked **Before charges** |
| **Cancel or reverse** a sale, if your terminal lets you | That sale leaves the total |

At closing time, compare the whole day on Taskiem with the same day in your Moniepoint app: the number of sales, and the total. **If a card sale is missing, tell us**, with its time and amount. That is the one thing we most need to know.

## What you get every day

- **The day's takings.** **Money > Paid to your bank** shows each day's sales and the cash you gave out.
- **Terminals by name.** Taskiem first shows a terminal by its serial number. On **Money**, under **By terminal**, press **Name** and call it *Counter 1* or *Ikeja shop*.
- **A sale that did not reach you.** Open the sale and press **I didn't get this**. Taskiem keeps it under **Leaks** until it is settled, and writes a message for you to send to Moniepoint.
- **Moving money to your bank is not new income.** When you send money from Moniepoint to your bank, those sales are already counted. If Taskiem asks what that money was, say it is **a payout of our sales**.

You can also turn on ready-made workflows under **Templates**: *Record every Moniepoint POS sale in a table* first, then the evening summary, the alert for big or failed payments, and the end-of-day cash-up.

## What Moniepoint does not tell us

- **Its charges.** Figures are what the customer paid, so your Moniepoint balance will be a little lower.
- **Sales from before you connected.** The record starts the day you finish step 4.
- **Sales it failed to send.** Taskiem cannot yet ask Moniepoint for one it missed, as it can with OPay. That is why the check at closing time matters, above all in the first week.
- **What you charge for a withdrawal.** If you take a fee for giving out cash, record it as cash in.

## If something goes wrong

| What you see | What to do |
| --- | --- |
| Moniepoint refuses the check in step 2 | Copy the client ID and secret again. If you no longer have the secret, delete the client in Moniepoint, make a new one, and use its two keys |
| Connected, but no sales appear | Check step 4 first: the webhook secret must be the one from **this** subscription. Then check the address, and the terminal's app version |
| Transfers appear but card sales do not | **Purchase** is not ticked on the subscription. If it is ticked, write to pos-integrations@moniepoint.com |
| One terminal shows and another does not | Check that it belongs to the same Moniepoint Business account, and that its app is 1.11.0 or later |
| You made a new subscription, or a new secret | Press **Set webhook secret** again and paste the new one |
| *Moniepoint is not connected now* | Someone disconnected it. Connect again, copy the address again, and set the webhook secret |

**To stop,** press **Disconnect** on the connection, and delete the subscription and the client in Moniepoint. What was recorded stays in your records.

## Not confirmed yet

We are waiting for a real account to show us these:

1. **Card sales.** Moniepoint's documents list card purchases among what it sends. We have not yet seen an ordinary one arrive.
2. **Failed and reversed sales.** We have not seen the exact words Moniepoint uses for them.

For developers: [Moniepoint POS terminals integration](../integrations/moniepoint_pos.md).
