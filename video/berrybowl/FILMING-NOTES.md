# Berrybowl Kitchen: one pitch video for a restaurant owner (about 5 to 6 minutes, five chapters)

Audience: the owner of a real prospect (a fresh-fruit parfait and grill business that takes orders
only on its own website). **Never use the prospect's name, brand, logo, photos, store names or exact prices.**
The business here is invented: **Berrybowl Kitchen**, a fresh-fruit parfait and grill shop in Lagos.
App version frozen at main 5436991b.

## Rules
- Read `video/series/FILM-GUIDE.md` (founder's rule: every step a real button and route a viewer can repeat),
  `mobile/CLAUDE.md`, `video/recording-app.md`, `video/howto/*.mjs`.
- **Show only what is built.** Never mention, hint at or show anything Taskiem cannot do (no loyalty points,
  referral, branches, delivery apps, fees by order type, delivery codes, tips, tiered cancellation, shipping).
- **No words about stand-ins, tests, demos or fakes** in captions or narration. Captions match the frame.
- Paying works fully in the app and on the web (founder, 2026-12-15): show a customer paying a business for an order (in the app: Pay from my wallet, then the confirm and the receipt). Never say or imply payments do not work. Paying other people (the Pay sheet to a person, Send, Withdraw, payroll) is not part of this video.
- Taskiem works with chats; never say it replaces WhatsApp. No encryption claims, no "save X hours", no numbers about customers.
- Captions 8 to 12 words, present tense, none under 2 s, first with `who:`. Light theme.
- Story: owner **Bisi Adeyemi**; cashier **Tunde**; shift manager **Sam**; riders **Kunle** and **Ibrahim** (as the demo world has them);
  customer **Chiamaka Eze** (Lekki). Invented prices only (the seed's).
- Do not edit `mobile/lib`, `web/src` or engine code. New files only. Do not commit; report files, outputs, times,
  captions, the real route (exact labels), and anything that differs from the real app.

## Chapters
1. **The customer orders on the web page** (video/berrybowl/public-order.mjs works): item, size, bag, checkout, Delivery + area + fee,
   Pay by bank transfer, the account number.
2. **The customer in the Taskiem chat app** (Flutter film): Discover, Berrybowl Kitchen, Their shop, Place order, Orders on You progress.
3. **The back office with staff** (web, same world and same order as chapter 1): the order arrives, the owner or staff accept it,
   Assign rider, the rider takes it and moves it to Delivered (photo), the customer is texted.
4. **The money** (web, same order): the transfer arrives, the order shows Money matched, the receipt appears in the chat.
5. **Running the rest** (phone app Flutter films with Berrybowl names): Record a sale, Handover, the morning briefing,
   low stock with Reorder, the weekly money card.
