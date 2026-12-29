# Taskiem's website (taskiem.ng)

The live site. It grew out of [website experiment 3](../experiment-3/README.md) (v6) and replaces [experiment 2](../experiment-2/README.md), which stays in the repository for reference.

```sh
node website/site/build.mjs                                   # dist/
node website/site/build.mjs --whatsapp 2348000000000 --app https://app.example.ng --email hello@example.ng
node website/site/build.mjs --contact-form https://forms.example.net/embed/f/abc --waitlist-form https://forms.example.net/embed/f/def --site-verify taskiem-site-verify=…
```

It needs Go (it runs `go run ./tools/docsite -data` for the facts) and Node 22. Nothing else: no packages, no browser.

| Path | What it is |
| --- | --- |
| `pages/*.html` | One file per page: a `<!--page {"title","description","path"}-->` line, the page's own `<style>`, `{{HEADER}}`, its `<main>`, `{{FOOTER}}` and its `<script>` |
| `blog/*.html` | One file per article: a `<!--post {"title", "description", "date", "topic", "author"}-->` line, then its words. `"draft": true` keeps it off the site; `--drafts` builds drafts too |
| `assets/style.css` | The styles every page shares |
| `assets/site.js` | What every page shares: light and dark, the phone menu, the hero's light, buttons that lean, things that rise in |
| `logos/` | The services' logos, named by connector id; `order.json` is the order they scroll in |
| `vercel.json` | Clean addresses and headers; the build adds the redirects |
| `build.mjs` | Wraps each page in a full document and writes `dist/` |

## Pages

Home, Schools, Pricing, Inventory, Security, Your records (`/tables`), Your page (`/storefront`), For fintechs (`/partners`), About, Contact and 404. The previous site's How it works, Templates and Works with are gone; their addresses redirect to the home page's matching section.

## What the build fills in

| Where | From |
| --- | --- |
| Pricing: the plans, what each includes, the comparison, VAT, the free days | `deploy/plans.yaml`, through the docs generator |
| Home: the logo strip | The connectors in `connectors/` that have a logo in `logos/` |
| Every "Start free" and "Chat on WhatsApp" button | `--whatsapp` gives a `wa.me` link; otherwise `--app`'s sign-up; otherwise `/contact` |
| Contact: the ways in, and where the form's message goes | `--whatsapp`, `--email`, `--app`; each left off while empty |
| Contact: the form | `--contact-form`: Taskiem's own contact form, framed in place of the email form |
| `/waitlist`, and where "Start free" goes | `--waitlist-form`: Taskiem's own waiting-list form. While the app is not open (no `--app`), every "Start free" becomes **Join the waiting list** and leads to `/waitlist?from=<page>`; the page passes `from` to the form as its hidden `source`. Without it there is no `/waitlist` |
| `/.well-known/taskiem-site.txt` | `--site-verify`: the `taskiem-site-verify=` value(s), comma-separated, that prove the site may frame the forms ([embed sites](../../docs/embed-sites.md)) |
| `/privacy` and `/delete-account` | Forwarded to the app when `--app` is given (Google Play keeps these addresses) |

The `website` workflow passes the repository's Actions variables `SITE_WHATSAPP`, `SITE_APP`, `SITE_EMAIL`, `SITE_CONTACT_FORM`, `SITE_WAITLIST_FORM` and `SITE_VERIFY`, builds on pull requests, and publishes to Vercel from `main` (set-up steps in the [experiment 2 README](../experiment-2/README.md#publishing-taskiemng-on-vercel)).

## Before it is public

- **Logos:** each service's own site icon, or a one-colour mark for the big brands, fetched once. Swap them for each company's official files.
- **Copy rules:** only what the product does today. Not claimed yet: certifications, NDPA compliance, where production data is hosted, a live WhatsApp number.
- **Fonts** load from Google Fonts: Inter Tight for titles, figures and buttons (`--f-display`), Inter for what is read (`--f-text`, every `p`, `li`, table cell and field), JetBrains Mono only for codes and account numbers (decision 0043, amended 11 December 2026). Labels are sentence case, never spaced capitals.

## Taskiem's own forms on the site

The contact form and the waiting list are Taskiem's own [forms](../../docs/forms.md) (the founder, 21 December 2026: our dog food), so every message and sign-up lands in Taskiem: the `website_messages` and `waiting_list` tables, with the owners told on WhatsApp. They are framed from the form host's `/embed/f/<id>` pages; `site.js` fits each frame to its form (`form:height`), listening only to the form host's own origin. To switch them on, in Taskiem's own organisation on the deployment with public pages:

1. Make the tables `waiting_list` (reference, name, phone, email, business, kind, city, source, status) and `website_messages` (reference, name, phone, email, about, message, source, status).
2. Make and publish the two forms in the dashboard (they live in Taskiem's own business, not in this repository); each form's embed address is on the Forms page.
3. Add `https://www.taskiem.ng` (the address visitors are on: `taskiem.ng` redirects there) as a website that may embed them, with the **file** proof, and put its `taskiem-site-verify=` value in the `SITE_VERIFY` variable.
4. Set `SITE_CONTACT_FORM` and `SITE_WAITLIST_FORM` to the forms' links from the Forms page (`https://<form host>/f/<id>`; the `/embed/f/<id>` address works too), publish the site, then **Check** the website in Taskiem.

## Visitors: Vercel Web Analytics

Every page loads Vercel Web Analytics (`/_vercel/insights/script.js`; decided 21 December 2026). It sets no cookies and keeps no personal data, so the site needs no consent banner. It counts nothing until **Analytics** is enabled on the `taskiem-website` project in Vercel; then visitors, pages, referrers, countries and devices are in the project's Analytics tab. The forms also send a named event when one is sent ("Contact form sent", "Joined the waiting list"), which Vercel shows on plans that count custom events.

## The blog

`/blog` lists the articles, newest first, and each is at `/blog/<file name>`. While every article is a draft there is no blog, and no link to it in the footer. Agreed with the founder on 28 December 2026:

- **The owner's problem first.** An article answers something a business owner would search for, and is useful to someone who never uses Taskiem. Taskiem comes last, in `<aside class="us">`, and says only what the product does today.
- **The founder's name is on it**, so nothing is told as their own experience unless they said it.
- **Every article has a picture**: `<!--art ground-->…<!--/art-->` after the first line, on a `pine`, `deep`, `lime`, `amber` or `mint` ground, drawn in HTML with sizes in `cqw` so the front page, the cards and the article share it.
- **Not a wall of text.** Set the parts that matter as scenes: `.rule`, `.signs`, `.slow` (steps beside a chat), `.poster`, `.todo` (its ticks stay on the reader's device).
- `"soon": true` is a planned article with a picture and no words: seen only with `--drafts`, and the build refuses it otherwise.
- **`{{JOIN}}`** is the waiting-list button (or Start free, once the app is open); the sign-up's `source` is then the article's address.

The build also writes `/sitemap.xml` and `/robots.txt` for search engines, and pages name `https://www.taskiem.ng` as their address, since `taskiem.ng` redirects there.
