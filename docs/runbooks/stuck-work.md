# Stuck work, connected services and the server's keys

For an engineer: something Taskiem should have done for a business has waited too long, a service that businesses connect does not answer, or one of the server's own keys fails or ends soon. **Stuck work** and **Connected services** in the [operator console](../operator-console.md#stuck-work) show which, whose, and since when. Home counts them.

## Who is told

- **On a single server**, the server's own check, every 5 minutes, sends an email or a webhook message to the alert address given at setup ([the single server](../vm.md)), once, when something new comes up.
- **On Kubernetes**, Prometheus's rules raise the alerts below ([alerts](../reliability.md#alerts)).

When the console cannot be reached, `taskiem alarms` says the same on the server.

| What waits | When it counts | Alert |
|---|---|---|
| Orders, and forms, not taken in | 10 minutes | `TaskiemOrdersStuck` (a page) |
| A message to a business that could not be read | At once, for 3 days | `TaskiemWorkStuck` (a ticket) |
| Requests from families, and emails, not taken in | 10 minutes | The same |
| Forms begun and not finished, not written down | An hour | The same |
| Bills and orders not copied between businesses | 5 tries | The same |
| Refunds not sent back to linked businesses | 5 tries | The same |
| Files of deleted forms not deleted | A day | The same |
| Data table keys not renewed | Under 12 days left | The same |
| Data tables not set up | Half an hour, or at once when it was refused | None: the page only |
| Webhooks lost or refused; services that cannot be asked for news | An hour | None: most are the business's own to put right |
| Businesses whose own key does not work | At once | None: the business is told |

## Orders, forms, emails and family requests

They come in sealed, and background jobs take them in within seconds.

1. Look at **Background jobs**. If the job that takes them in stopped, or shows a failure, start there ([background jobs](background-jobs.md#a-job-that-stopped)).
2. If only one business's wait, the page says how it fails. The log has the rest: search for the business's id.
3. **Try again now** takes the wait off. Nothing is lost while they wait, and none is done twice.

## Could not be read

The public pages seal what people send with a key made from `TASKIEM_PUBLIC_KEY`; one that does not open can never be read, and is dropped.

- **Many at once**: the processes have different keys, or the key was changed. Give every one the same key and restart. New ones then come in.
- Tell each business on the list what was lost, and since when. Taskiem does not know who sent it.

## Copies between businesses

Most often the other business closed, or ended the link: then the copy goes off the list by itself. Otherwise the log says what fails. It is tried again every hour by itself for as long as it takes.

One that fails for good keeps the alarm on. On the single server the line says since when the last one waits, so another that begins to fail on a later day is told again. On Kubernetes, look at the count.

## Refunds to linked businesses

An order that was paid was declined or cancelled, and the money has not gone back to the buyer. It is not one of the seller's payments on hold, nor short of money: those wait on the business and are not here. **Try again now** sends it under the same key as the last try, so it goes once. If it still fails, the log says why.

## Files of deleted forms

Taskiem promises that they go. The file storage refuses, or its settings changed: look at **Data tables** and at the storage's own page. Once it answers, try again, and see that the count is 0.

## Data tables

- **Keys not renewed**: a business's tables stop the day its key ends. The usual cause is the platform's own key: see [below](#the-servers-own-keys).
- **Not set up**: Xenibase refused, or has no room. Trying again sets the project up, as opening Tables does.

## Webhooks and services asked for news

Often the business's connection ended: it has to connect the service again, and it is told. When the same service shows for many businesses, look at Connected services. **Try again now** makes a lost webhook again.

## A business's own key

The business keeps its own encryption key, and it does not answer. Only the business can put that right. **Try again now** checks it, and its workflows go on once it works.

## Connected services

A service **fails** when, in the last hour, at least 4 calls and at least half of them got no answer, for more than one business, and it has not answered since (`TaskiemServiceFailing`, a ticket). **Some fail** is less than that.

1. Read how it fails. "Could not be reached" for many services at once is our own network, not theirs.
2. Look at the service's status page. If it is theirs, wait: steps that failed are tried again by themselves, and payments are never sent twice.
3. Open an incident on the status page when businesses notice.

**Refused** is no trouble of the service's: it answered no to what was asked, or to a business's key.

## The server's own keys

| Key | What it is | What to do |
|---|---|---|
| The key that seals secrets | OpenBao's transit key, or `TASKIEM_LOCAL_KMS_KEY`. When it does not work no connection works | See that OpenBao is open and that the server's token has not ended ([the single server](../vm.md)) |
| The Xenibase key for data tables | `TASKIEM_XENIBASE_TOKEN`. It lasts a year at most | Make a new one before it ends ([data tables](../data-tables.md#configuration)), put it in the server's settings, and restart |
| The model that hears voice notes | `TASKIEM_TRANSCRIBE_MODEL` | Set another before its provider turns it off ([languages](../languages.md#voice-notes)), and restart |

A key that does not work, or ends within 7 days, is `TaskiemServerKeyFailing` (a page). One that ends within 30 days is `TaskiemServerKeyEnds` (a ticket).

## What is not covered

- Calls that the API makes itself while someone waits, such as testing a connection. Only workflows' steps and asking for news are counted.
- What the last 20 seconds before a process stops counted.
- A connector that a business made itself.
