# Message channels

For an engineer: WhatsApp, texts, email or another service that carries messages is down, or is about to be. **Message channels** in the [operator console](../operator-console.md#message-channels) shows which, since when, and what it answered. Home counts them.

## Who is told

- **On a single server**, the server's own check, every 5 minutes, sends an email or a webhook message to the alert address given at setup (`ALERT_EMAIL`, `ALERT_WEBHOOK`; [the single server](../vm.md)), once, when something new comes up. **An email outage cannot be told by email**: set `ALERT_WEBHOOK` as well, to a chat your team reads.
- **On Kubernetes**, Prometheus's rules raise `TaskiemChannelDown` (a page) for WhatsApp, texts and email, `TaskiemOtherChannelDown` (a ticket) for the others, and `TaskiemChannelWarns` (a ticket) for one that will stop ([alerts](../reliability.md#alerts)).

An outage shows within about five minutes of its start, and its alarm goes when the channel works again. When the console cannot be reached, `taskiem alarms` says the same on the server.

## First, for any of them

1. Read what it answered on the page.
2. 401, 403, "refused our key" or "unauthorized": the key ended or was changed. Make a new one at the provider, put it in the server's settings, and restart.
3. No answer, a timeout, or 5xx: look at the provider's status page. If it is theirs, wait.
4. Open an incident on [the status page](../operator-console.md) when people notice: sign-in codes and approvals go by these.

What goes on meanwhile: a sign-in code that WhatsApp does not take goes by text, and a text goes by the second provider when there are two ([how a message travels](../messages.md#how-a-message-travels)).

## WhatsApp

- **It does not answer, with "access token"**: the system user's key ended. Make a new one in Meta Business settings and set `TASKIEM_WHATSAPP_ACCESS_TOKEN`.
- **Meta says that the number is disconnected, restricted or banned**: open WhatsApp Manager, Account quality, and ask for a review there.
- **It refuses what we send**: most often the account is not paid for (code 131042) or is locked (131031). Both are put right in Meta Business settings.

## Texts

- **It answers, and refuses what we send**: the balance is gone, or the sender ID is no longer approved. The provider's dashboard says which.
- Set up the second provider if there is only one ([settings](../messages.md#for-operators)).

## Email

The check signs in to the mail server of `TASKIEM_SMTP_URL`. A refused password, or an address the server may no longer send from, is put right at the mail provider.

## Telegram

- **The bot has no webhook**: restart the API, which tells Telegram where to send messages. If it comes back, another program uses the same bot.
- **Messages wait at Telegram**: it cannot reach our public address. Check the domain and its certificate.

## Slack

The check only says whether Slack answers. A workspace that removed our app shows in that business's own connections.

## Email in

The mail server rings itself. When it does not answer, or was not checked, its process is down: check that the `mail` role runs, and that port 25 is open to the world, which this check cannot see.

## USSD

Callers were told to try again later, three in a row: the database was slow or could not be reached. There is nothing to ask when nobody calls, so no calls raise no alarm. Look at **Last message in** when you expect calls.

## No longer set up

Nothing has checked it for 15 minutes. Either its settings were taken off the server (say so with **It was taken off on purpose**), or the API is not running, when every channel says the same and [background jobs](background-jobs.md) do too.

## Before it stops

- **The money left is running out**: under `TASKIEM_SMS_LOW_BALANCE`, 5,000 by default, in the provider's own money. Pay the provider.
- **Quality is low, or the number is flagged**: too many people block or report it. Meta lowers how many people it may write to, then stops it. Find what is sent that people do not want; a business's own number is switched off on the same page.
- **Templates refused or stopped by Meta, or not submitted**: see [Message templates](../operator-console.md#message-templates).

## A business's own number

Meta is asked about each every hour. One that does not work is the business's to put right, and its Channels page says so. It raises no alarm: only the page has it.

## What is not covered

- Whether a text or an email reached the person: a provider that takes a message and loses it is not seen here.
- Push notifications and calls to the app's own services: failing pushes are in [background jobs](background-jobs.md).
- Slack workspaces and Telegram groups one by one.
