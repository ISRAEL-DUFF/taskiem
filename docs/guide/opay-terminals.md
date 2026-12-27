# Connect your OPay terminals

Once connected, every payment on your OPay business account shows in Taskiem by itself: card sales and transfers on your POS terminals, OPay's charge on each, and what reached your OPay account. You do not type sales in, and you do not need a bank statement.

**How long it takes.** About 20 minutes on a computer, once OPay has turned the service on for you. OPay turns it on business by business, so [ask them first](#before-you-start).

> We built this from OPay's own published documents and have not yet run it with a live shop. The [test](#4-test-it) at the end is how you check it on your account. What we are still waiting to confirm is [listed below](#not-confirmed-yet).

## Before you start

You need:

| What | Who has it |
| --- | --- |
| The **Super Admin** login of your OPay Business dashboard | Usually the owner. Other logins cannot add the address in step 3 |
| OPay's agreement to turn on **API access** for your business | Your OPay sales representative |
| A Taskiem login that can manage connections | An owner of the business on Taskiem |
| One terminal, and a little money for test sales | You |

**Ask OPay first.** You can send your representative this:

> Hello. We want to connect our OPay business account to our bookkeeping software, Taskiem. Please turn on API access for our business, with **payment notifications for all transactions, including card sales on our POS terminals**, and with **Query Balance, Query Order Details and TN transaction records**. Please confirm when we can see our Business ID, client auth key and OPay's public key under Integration > Developer Tools.

**Keep your keys private.** Type them into Taskiem's Connections page only. Never send them by WhatsApp, email or chat, and nobody from Taskiem will ask you for them.

## 1. Fill in your details on Taskiem

1. On the web, open **Connections** and press **New connection**.
2. Under **Service**, choose **OPay Business (terminals)**. Do not choose the one called only *OPay*: that is OPay Checkout, for payments on a website.
3. In another tab, open the OPay Business dashboard, then **Integration > Developer Tools**. Copy these three across:

| On Taskiem | What to paste |
| --- | --- |
| **Business ID** | The number OPay gave your business |
| **Client auth key** | The 32-character key |
| **OPay's public key** | The whole block, from *BEGIN* to *END* if it has those lines |

Do not press **Check and save** yet.

## 2. Give OPay your key

OPay needs a key from you too. Taskiem makes it, so you need no other tool.

1. Under **Your business's private key**, press **Make a key pair for me**.
2. Press **Copy the public key**. It is shown **once**, so do this before you close the page.
3. On OPay's **Developer Tools** page, paste it as your **merchant public key**, and save.
4. If OPay set your shop up as a **branch** of a bigger business, open **More options** on Taskiem and type your **Branch ID**. Otherwise leave **More options** alone.
5. Now press **Check and save**.

Taskiem asks OPay for your balance, to see that the keys work. No money moves. If it is refused, see [If something goes wrong](#if-something-goes-wrong).

## 3. Tell OPay where to send your sales

1. On **Connections**, scroll down to **Webhook for the money log**. Under **OPay Business (terminals)**, press **Copy** beside the address.
2. On OPay, go to **Integration > Developer Tools > POS & Others** and press **Add Webhook URL**. You must be signed in as Super Admin.
3. Paste the address and save.

One address covers all your terminals.

## 4. Test it

Do these with real, small amounts. Give each one a minute or two.

| Do this | What you should see on Taskiem |
| --- | --- |
| Sell ₦100 by **card** | One new sale of ₦100 under **Money > Transactions** |
| Sell ₦150 by **transfer** to the terminal | One new sale of ₦150 |
| Open **Money > Paid to your bank**, then today under **Into your OPay account** (**OPay terminals** in the phone app) | Both sales, OPay's charge, and what reached your account. It should match your OPay app |
| **Cancel or reverse** a sale, if your terminal lets you | That sale leaves the total |
| Do a small **cash withdrawal**, if you offer them | See the [note on withdrawals](#not-confirmed-yet) |

At closing time, compare the whole day on Taskiem with the same day in your OPay app: the number of sales, and the total. **If a card sale is missing, tell us**, with its time and amount. That is the one thing we most need to know.

## What you get every day

- **The day's takings.** **Money > Paid to your bank** shows each day: what customers paid, OPay's charges, and what reached your OPay account.
- **Terminals by name.** Taskiem first shows a terminal by its serial number. On **Money**, under **By terminal**, press **Name** and call it *Counter 1* or *Ikeja shop*.
- **Sales OPay forgot to mention.** Every 3 hours Taskiem asks OPay for each terminal's sales. One it was not told about is added once, and the owners are told.
- **A sale that did not reach you.** Open the sale and press **I didn't get this**. Taskiem keeps it under **Leaks** until it is settled, and writes a message for you to send to OPay.
- **Moving money to your bank is not new income.** When you send money from OPay to your bank, those sales are already counted. If Taskiem asks what that money was, say it is **a payout of our sales**.

You can also turn on ready-made workflows under **Templates**: *Record every OPay payment in the POS sales table* first, then the evening summary, the settlement check and the end-of-day cash-up.

## If something goes wrong

| What you see | What to do |
| --- | --- |
| *The public key cannot be read* | Copy OPay's public key again, the whole block, with nothing missing at either end |
| OPay refuses the check | Most often OPay does not have your public key yet. Check that you pasted and **saved** it on Developer Tools (step 2), and that OPay has turned on API access |
| *The answer's signature does not verify* | The key under **OPay's public key** is not OPay's. You may have pasted your own there |
| You closed the page before copying the public key | Start again from step 1 with a new key pair. If the connection was saved, press **Disconnect** on it first. Sales already recorded stay |
| Connected, but no sales appear | Check the address on OPay (step 3): it must be under **POS & Others**, complete, with no space. Then ask OPay whether notifications for **POS card sales** are on |
| Some sales are missing | Wait 3 hours for Taskiem to ask OPay again. It can only ask about a terminal it has heard from at least once |
| *OPay is not connected now* | Someone disconnected it. Connect again with the same steps |

**To stop,** press **Disconnect** on the connection, and remove the address on OPay's side. What was recorded stays in your records.

## Not confirmed yet

We are waiting for a real account to show us these:

1. **Card sales.** OPay says it sends "all types of transactions". We have not yet seen an ordinary card sale arrive. If it does not, OPay must turn it on.
2. **Cash withdrawals.** OPay's documents do not say how a withdrawal is marked. Until we see one, **a withdrawal on an OPay terminal may be counted as a sale**. If you give out cash on your terminal, keep your own note of it for now.
3. **Sales taken back.** OPay's documents do not say how a reversal is sent. Taskiem also asks OPay about a sale that disappears from its list.

For developers: [OPay Business integration](../integrations/opay_business.md).
