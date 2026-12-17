# The phone app: finishing touches

The founder's list of things in the phone app that work but don't feel finished:
missing feedback, rough edges and looks. Items are added as they are raised and
agreed before anything is built. Each says where it happens in the code, what
is wrong, the fix agreed, and where it stands.

Status: **Raised** (on the list, not yet looked into), **Proposed** (a fix
suggested, waiting for a yes), **Agreed** (a yes, not built), **Built** (in a
PR), **Done** (merged).

| # | Area | What's wrong | Fix | Status |
| --- | --- | --- | --- | --- |
| 1 | The cart: adding an item | When an item is added to the cart there is no feedback. The item goes in, but the user has to scroll back up to see that the cart changed. | Ideas, to choose from: the Add button turns into a − 1 + stepper or shows "Added"; a toast "Added Jollof rice · View cart"; a cart bar fixed at the bottom ("2 items · ₦7,500 · View cart") that bumps when it changes; a light vibration. | Raised |

## Notes

1. Likely the shop (`mobile/lib/chat/shop.dart`: a business's items opened from a chat, and the bag, `ShopBagScreen`); building an order for a customer (`mobile/lib/chat/new_order.dart`) adds items too. To confirm which screen was seen.

## Held for later

- **Input field colour** (17 December 2026): option A chosen, the brand's mist `#F1F4EF` for the app's shared light grey (`soft`) and the web's `--field`, `#1F2622` in dark, no edges. Kept for later; about half a day, mostly screenshot tests.
