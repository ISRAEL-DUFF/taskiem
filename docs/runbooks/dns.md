# Runbook: DNS problems, and moving DNS

DNS turns `app.taskiem.ng` into the server's address. When the company that answers for the domain is down, Taskiem is unreachable for more and more people while the server itself is healthy. Nothing done on the server helps.

On 29 December 2026 both of Go54's name servers stopped answering, and production, staging and the website went with them. The domains are still there: [moving them](#move-dns-to-cloudflare) to a larger provider is recommended.

## Is it DNS?

Open these in a browser. They ask Google's DNS, so your own network's memory does not hide the problem:

- `https://dns.google/resolve?name=app.taskiem.ng&type=A`
- `https://dns.google/resolve?name=staging.ispend.name.ng&type=A`

| What it shows | Means |
| --- | --- |
| `"Status":0` and an `Answer` with the server's address | DNS works. Look at the server: `sudo taskiem-vps status` ([one VM](../vm.md#every-day)) |
| `"Status":2` and "Name servers did not respond" | The DNS provider is down: [below](#the-dns-provider-is-down) |
| `"Status":3` | The name does not exist: the record was removed, or the domain has expired |
| `"Status":0` and another address | The record was changed. Put it back |

Ask three or four times over a minute: one failure can be chance. Some people still get in during an outage, because their network remembers the address for up to four hours.

## The DNS provider is down

1. **Do not restart or change the server.**
2. Sign in at the provider and see that the domains are active and paid.
3. Write to its support, naming its name servers and the domains: "Your name servers *(from the browser's answer)* are not answering for taskiem.ng and ispend.name.ng."
4. Tell customers who ask that Taskiem is safe and will be back, and that nothing they did is lost.
5. If there is no answer within an hour or two, and the provider's control panel still opens, [move DNS](#move-dns-to-cloudflare). The change itself can take hours to reach everyone.

**It is over when** the links above answer with `"Status":0` several times in a row and `https://app.taskiem.ng/healthz` says `ok`. Someone who still cannot get in can switch between Wi-Fi and mobile data, or wait a few minutes.

## The records

What public DNS showed on 29 December 2026. **It is not the whole list:** DNS cannot be asked for every name, so copy from the provider's control panel, and use this to check nothing is missing.

| Name | Type | Value | For |
| --- | --- | --- | --- |
| `app.taskiem.ng` | A | `135.126.222.184` | Production |
| `taskiem.ng` | A | `216.198.79.1` | The website |
| `www.taskiem.ng` | CNAME | `taskiem.ng` | The website |
| `mail.taskiem.ng` | CNAME | `taskiem.ng` | |
| `taskiem.ng` | MX | `10 mx.zoho.com`, `20 mx2.zoho.com`, `50 mx3.zoho.com` | Email, at Zoho |
| `taskiem.ng` | TXT | the `v=spf1 …` line | Which servers may send its email |
| `taskiem.ng` | TXT | `zoho-verification=…`, `facebook-domain-verification=…` | Proof to Zoho and to Meta (WhatsApp) that the domain is ours |
| `_dmarc.taskiem.ng` | TXT | `v=DMARC1; p=none;` | Email |
| `staging.ispend.name.ng` | A | `162.35.181.81` | Staging |
| `ispend.name.ng` | A | `163.245.218.67` | |
| `ispend.name.ng` | MX | `0 ispend.name.ng` | Email |
| `ispend.name.ng` | TXT | the `v=spf1 …` line | Email |

Look in the control panel for these too, which public DNS does not list: names with `_domainkey` (Zoho's email signature), a wildcard (`*`) for [storefronts](../vm.md#public-pages-storefronts-and-forms), and any other subdomain.

## Move DNS to Cloudflare

The domains stay registered where they are; only who answers for them changes. Do it on a quiet day, one domain at a time, `ispend.name.ng` (staging) first.

1. **Copy every record** from the provider's control panel: a screenshot of each page, or its export (a zone file). Compare with [the records](#the-records).
2. **Turn DNSSEC off** at the registrar if it is on (neither domain had it on 29 December 2026), and wait a day before going on.
3. **Add the domain** at Cloudflare, on the free plan. It finds some records itself and always misses some: compare its list with your copy, line by line, and add what is missing.
4. **Set every A and CNAME record to "DNS only"** (the grey cloud). The orange cloud sends people through Cloudflare, which changes certificates, upload limits and the addresses Taskiem sees.
5. **Check before switching.** Cloudflare shows the two name servers it gives you. Ask one of them directly, for each record:

   ```sh
   dig +short app.taskiem.ng @NAME.ns.cloudflare.com
   dig +short MX taskiem.ng @NAME.ns.cloudflare.com
   dig +short TXT taskiem.ng @NAME.ns.cloudflare.com
   ```

   Every answer must match the table. Stop if one does not.
6. **Switch:** at the registrar, replace the domain's name servers with Cloudflare's two, and remove the old ones.
7. **Leave the old records in place** for a week: some networks go on asking the old name servers for a day or two.

**Check**, after an hour and again the next day:

- `https://dns.google/resolve?name=taskiem.ng&type=NS` names Cloudflare's servers;
- the app, the website and staging open;
- an email sent to an address at the domain arrives, and one sent from it does not land in spam;
- `sudo taskiem-vps status` shows no problems on each server.

**To go back,** put the old name servers back at the registrar. That works only while the old records are still there.

## So it is seen sooner

The server's own [alerts](../vm.md#alerts) come from the server, so they may not notice that people outside cannot find it. A free outside monitor (UptimeRobot or Better Stack, for example) that opens `https://app.taskiem.ng/healthz` every few minutes does. Have it alert a phone or an address that is **not** at `taskiem.ng`: email to the domain fails in the same outage.
