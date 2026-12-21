# 0076 — The counter: selling at a till is a screen over the one sale record, and a scan adds to a sale

Date: 2026-12-09 · Status: **Accepted** (9 December 2026: the founder took every recommendation of the plan's §13; not built, and building has not been asked for) · Plan: [The counter](../spec/counter.md) · Builds on: [0057](0057-stock-by-chat.md) and [0070](0070-stock-apart-from-products.md) (stock), [0040](0040-pos-terminals.md) (terminals), [0060](0060-no-sheet-needed.md) (credit sales)

## Context

Selling over a counter is already recorded in Taskiem: one engine path (`stock.RecordSale`) takes a sale of several items paid in cash, by transfer, on a card terminal or on credit, from chat, voice, the web and the phone app. A stock item can hold a barcode, and the phone app scans barcodes to count stock. What a shop lacks is the counter itself: a screen to sell from all day, the scanner adding to a sale, a receipt, selling without a connection, the cashier's shift, and taking a sale back.

The founder asked on 9 December 2026 for a plan for a point of sale with barcode scanning, read against what the code has, and the same day took each recommendation of that plan as the decision, with the build to wait. This record writes down what the code will depend on when it is built.

The number follows 0075 (the e-commerce area), which is in its pull request and not yet on main.

## Decision

1. **It is called Sell.** The menu says **Sell**; guides say "the counter". Never "POS": to a Nigerian shop that is the bank's card machine, and the code's `pos` already means paying by it (§13, 1).
2. **The first customer is a small shop**, one to three people selling, five to thirty items a buyer. A supermarket's lane (a fixed scanner, a scale, sixty items a trolley) is not what this builds (§13, 2).
3. **The counter is part of Stock**, on for every business that keeps stock, with no switch of its own (§13, 3).
4. **Every sale stays one record.** The counter writes through `stock.RecordSale` as chat's `sold` does. No second way to record a sale is made.
5. **Scanning comes with the counter**, after the screen and not into today's sell sheet first (§13, 4).
6. **One way to pay a sale.** Part cash and part transfer on one sale is not built; it is asked again after a pilot (§13, 5).
7. **A scan is matched on the device** against the items the counter holds, so it is instant and works without a connection; the server offers the same lookup. A code that matches nothing asks; it never guesses.
8. **Handheld scanners are supported from the start**, on the phone app and the web, as fast typing ended by Enter, with no driver. A scanner paired to the phone and the phone's camera feed the same sale (§13, 7).
9. **No script-based reader** for browsers with none. The web says so and points to a handheld scanner or the app (§13, 6).
10. **A product may have its own code**, so a carton's barcode sells a carton; the stock item's code stays the code of the product that uses one of its item.
11. **No discounts beyond a price change**, which needs a permission of its own (`sale.price`) and is audited with the listed and the sold price (§13, 8).
12. **Credit by a cashier is a setting, off by default** (§13, 9).
13. **A cashier may be held to the counter**, a choice made when they are added, Counter only by default. It uses the one-screen session the e-commerce work makes general, and follows that work's merge (§13, 10).
14. **Receipts go by WhatsApp and as a PDF first.** Printing is a later phase, after printers are tried in a shop (§13, 11).
15. **Selling without a connection is the phone app's.** The web's counter needs a connection (§13, 12).
16. **Price** is the founder's with the pricing in [billing](../billing.md): the counter in every plan that has Stock, shifts and returns in the paid plans (§13, 13).

## Consequences

- The plan's phases C0 to C7 stand as written, each a pull request of its own. C0 (the counter) and C1 (selling by scanning) are the first two.
- [Stock](../spec/stock.md) §12 no longer lists barcodes and scanning as out of scope without saying what is built and what is planned.
- Selling by weight, several branches, batches and expiry dates, loyalty and tax receipts stay out, as the plan's §14 says.
- Before C1 is built, two or three cheap scanners are tried on a phone and a laptop in a real shop; before C5, a receipt printer (the plan's §15).
