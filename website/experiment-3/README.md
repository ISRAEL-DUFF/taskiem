# Website experiment 3: an animated landing page

One animated landing page for Taskiem. Its energy comes from [owo.app](https://owo.app): stacked headline blocks, colour bands beside a phone whose chat plays out, cycling words, and cards that deal out. It uses the relay brand ([brand](../../docs/brand/README.md)) and copy from [the website's structure and copy](../../docs/strategy/website.md). Like experiment 2, this is something to review, not the live site.

## Versions

| Folder | Status |
| --- | --- |
| `v1/` | **Frozen.** The first version, kept unchanged as the reference while we iterate. Preview: <https://claude.ai/artifact/8tcV54JwwbvdXLoZK6uaWw> |
| `v2/` | Brand colours only (pine, lime, mist, white, with a little mint and amber). The hero phone switches between Taskiem chat, WhatsApp and Telegram sales; an endless strip of the connectors' logos; a workflow canvas that builds and runs itself; one sale traced step by step; animated job cards; a PIN approval; the experiment-2 site's footer. **Frozen.** Preview: <https://claude.ai/artifact/72teAue6hJYHpD9Bs6ksyH> |
| `v3/` | v2's home page with a Schools link and a "Running a school?" band, and a second page, `schools.html`: a phone that switches between a parent, the proprietor and the gate; money landing on each child's own account number (Moniepoint, Flutterwave, Paystack); billing the term on the workflow canvas; the reminder ladder; cash approval and the gate; the proprietor's overview. Greenfield College and its figures are examples. Its canvases are drawn as the app draws them, and a test run ticks each step. **Frozen.** Preview: <https://claude.ai/artifact/5B3WC3vWneqTps4W9Gd8hc> |
| `v4/` | v3 with copy that presents Taskiem as one system, and new parts: trading between businesses with haggling, one order going through the whole business on a phone, the jobs told as two chapters, the phone app, and the canvas showing an order from placed to paid. **Frozen.** Preview: <https://claude.ai/artifact/UbXJKXrs68UGiFfPeFcQ9m> |
| `v5/` | A short page: hero, logos, an interactive control room, trade, the canvas, the schools band, the close. The control room is an orbit of eight jobs (sell, stock, expenses, payments, reconcile, payroll, leaks, reports) around the Taskiem core, beside a phone that plays each in Taskiem's own chat: tools, sheets, forms, cards, diary lines, the briefing and a chart. **Frozen.** Preview: <https://claude.ai/artifact/1jLSAeTUw5vhy4cpmH1hLm> |
| `v6/` | v5 with a richer hero chat (an order card that turns Paid, and a diary line), Shop as a ninth job in the control room (an order from your page, a rider, delivered), a trust strip, Trade moved up beside the logos, the logos held within the content, a calmer type scale, and a third page, `pricing.html`: the live site's pricing, with plans, inclusions and the comparison read from `deploy/plans.yaml`. **Frozen.** It becomes the live site in `website/site/`. Preview: <https://claude.ai/artifact/8mEPEVTfMbNPvPEwuTEX9J> |
| `v7/` | A new design from nothing, in the look approved for the help site: dark pine, lime, white, and the app's own screens on 3D phones. No drawings. The home page, the Schools page, the Security page and the Pricing page. The home page is grown from the help site's sample ([help-sample](../help-sample)): the hero's arc of phones that turns with the headline, a phone for each of six chapters, three chat apps (Taskiem, WhatsApp, Telegram) that each play a conversation, one sale followed along a line of light through seven screens, a deck of ten panels that slides through everything it does, a payment that waits at a phone until Approve is tapped, a wall of phones where the picked one rises, and the mark in 3D. The prices, from `deploy/plans.yaml`, are on `pricing.html`. `schools.html` tells it for schools: a phone for each person (parent, bursar, proprietor, teacher, head), a school gate that opens when a child is cleared, one term along the line of light, a report card that unrolls as the page is read, the school in the three chats, and what schools ask. `security.html` says what Taskiem does when things go wrong: a lost phone, a swapped SIM, a wrong tap, a changed account, a new cashier; then a vault that opens after two people approve, a record that breaks when an entry is changed, a customer's details sealed behind tiles, five things to do on the first day, and what people ask. **Being reviewed.** Preview: <https://claude.ai/artifact/JYPvBW6boVLYzAaD45UMky> (private) |

Each later version goes in its own folder (`v8/`, …), and no earlier one is edited.

## Opening a version

```sh
node website/experiment-3/preview.mjs   # writes dist/v1/index.html, dist/v2/index.html, … (not committed)
```

Then open `website/experiment-3/dist/v3/index.html` in a browser; its Schools links open `dist/v3/schools.html`. It needs the internet for the fonts; everything else is in the files.

The logo strip in v2 uses each service's own site icon, or a one-colour mark for the big brands, fetched once and built into the page. Before the site goes public, swap them for the official files from each company's brand page. Dojah and Lenco are missing because no usable icon could be fetched; iswallet, Payrolla and Xenibase have no public logo.

## Files in each version

| File | What it is |
| --- | --- |
| `index.html` | The page, with the logo SVGs from `docs/brand/relay` inlined |
| `src.html` | The same page with `{{MARK}}`, `{{WORD}}` and `{{WORDREV}}` where the logos go (`mark.svg`, `wordmark.svg`, `wordmark-reversed.svg`) |

v3 onwards have more than one page, so they are built rather than copied: `home-src.html` and `schools-src.html` are the sources, and `python3 website/experiment-3/<version>/build.py` writes `index.html` and `schools.html`. The schools page takes the home page's styles, footer, logos and three of its rail logos from `home-src.html`, so a change there reaches both pages. `schools.html` is a full document of its own; only `index.html` needs the viewer's wrapper.

v7 is different: its sources are in `src/`, and `cd website/experiment-3/v7/src && npm install && node build.mjs` writes `index.html`, `schools.html`, `security.html`, `pricing.html` and `stage.js`. Each page has its own HTML and CSS there, and takes the header, footer, shared styles and shared script from `top.html`, `foot.html`, `base.css` and `common.js`; the home, Schools and Security pages also share `home.css` and `parts.js` (the opening, the chats and the walk along the light). The levels of type (`--t1`, `--ts`, `--t2`, `--t3`, `--lead`) are set once, at the top of `base.css`. The pages are full documents, and they need `stage.js` and `img/` beside them. Without 3D it shows the same screens as still pictures. The screens in `img/` were taken from the app's own Flutter widgets with example data; `o0` to `o6` are the seven screens of the order that plays on the phone, and `g0` to `g3` are the approval. The conversations (`c-*`) are drawn by `src/chats/draw.cjs`, in the words of the live site; the school's (`c-s*`) use the app's own messages (`engine/lang/messages/en.json`, `docs/whatsapp.md`). For schools, `card` is a real report card drawn by `renderCards` (`engine/schools/cardpdf.go`), and `sp0` to `sp2` are the family's page as `engine/publicweb` serves it, both with a made-up school. For security, `k*` are the app's screens; in `kb0` and `kb1` the sheet is laid over the app's Chats screen, as it opens there. What `security.html` claims was checked on 28 December 2026 against `docs/governance.md`, `docs/privacy.md`, `docs/compliance.md`, `docs/spec/taskiem-for-everyone.md` (5.4) and the limits in `api/payments_pin.go` and `api/payments_fingerprint.go`: change the page when they change. Its fonts are Geologica and Inter.

Up to v6, the page is written for claude.ai's artifact viewer, which adds the `<!doctype html>`, `<head>` and `<body>` around it, so it has none of its own. `preview.mjs` adds that wrapper; do the same before serving it from an ordinary web host. It loads Plus Jakarta Sans and JetBrains Mono from Google Fonts; the main site self-hosts them.

The chats' names and naira amounts are examples. The buttons point at `#begin` until there is a WhatsApp number and an app address to link to.
