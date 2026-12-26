# 0077 — A business's pages shop like a real shop: a cart on the page, with JavaScript and the cart kept

Date: 2026-12-19 · Status: **Accepted** 2026-12-19 · Plan: [Shopping on a business's pages](../spec/storefront-shopping-plan.md) · Amends: [0036](0036-storefronts.md) (point 4's "small enough for 3G and cheap phones" kept as a budget, not a ban on scripts; point 6's "no cookies" for the cart), [0042](0042-public-page-themes.md) ("Pages must work without JavaScript"), [0059](0059-fronts.md) and [fronts](../spec/fronts.md) ("the bag is in the address … works without a script")

## Context

The founder, 19 December 2026, from a real shop on a phone: "When a user taps on the + button, instead of adding to cart like a real e-commerce store, it just opens up another page that has a list of other products. Store fronts and pages should work as e-commerce platforms."

An audit of every look and every kind of front ([the plan](../spec/storefront-shopping-plan.md)) traced it to rules the pages were built under:

- **Pages must work without JavaScript** (0042), and **send no cookies** (0036, point 6). The first design kept a small basket script with a one-item fallback ([storefronts 5.2](../spec/storefronts.md)). Fronts then carried the bag in the page's address so it needed neither a script nor a cookie ([fronts](../spec/fronts.md), `engine/publicweb/bag.go`). Every + became a page load.
- **The script that keeps a bag between pages (`bagpill.js`) was turned on only for the shop skins**, never for the Clean, Bold and Editorial looks. Their + opens a form listing every item at 0, as the founder saw.

Modern shops (Shopify stores, Jumia, Chowdeck) do not work without JavaScript, and keep their cart in a cookie or the browser's storage. A cart kept that way is essential to the service the buyer asked for: no consent is needed for it under the NDPA or the GDPR.

## Decision

1. **The pages use JavaScript, and need it to shop.** + adds to the cart in place and says so; the count and total stay in sight; the cart opens in a drawer over the page; one checkout. Pages no longer have to work with scripts turned off. A buyer without them is told to turn them on, or offered the business's WhatsApp.
2. **The cart is kept for the buyer**, in the browser (its storage, or a first-party cookie that carries only the cart), one cart per business across its shop and its Food and Shop fronts, and sent with checkout. It holds item ids, choices and quantities, never personal data, and is emptied once the order is sent. A cart cookie is the only cookie: no sign-in, no tracking.
3. **These still hold:**
   - **Light and fast.** The byte budgets of [storefronts 8.4](../spec/storefronts.md) are raised for the cart (the shop's script, all of it, under 40 KB compressed; the page under 100 KB before images), and kept in CI. The target stays the same: usable within 3 seconds on 3G on a low-end Android phone.
   - **No business's own code**, ever (0036, point 1).
   - **The page's security header (CSP)**: scripts and styles only from the page's own files, no inline code.
   - **No trackers or analytics of others** on the pages: a separate decision if ever wanted.
   - **The server prices every order** from its own copy of the catalogue, never from what the page sends.
4. **Every look** (Clean, Bold, Editorial and the skins) gets the same cart, each in its own style.

## Consequences

- The one-page order form, every item at 0, goes as the place + leads; "Order now" opens the cart, or the menu when it is empty.
- The bag carried in the page's address (`?step=bag&q.<id>=…`) is no longer needed to shop. Old links to it keep working, filling the cart.
- `bagpill.js` gives way to the shop's one cart script, loaded on every public page that sells.
- The pages' tests change: a browser test per look for adding three items without leaving the page, checkout and the receipt, beside the server's tests.

## Alternatives considered

- **Keep working without JavaScript, the bag in the address.** Rejected: every add is a page load (9 to buy 3 items), and no real shop works that way.
- **A cart kept on the server per visitor.** Rejected for now: it needs a visitor's id in a cookie and a table for anonymous carts, for nothing the browser's own storage does not give. Kept in mind for a cart to follow the buyer across devices, once buyers sign in on the pages.
