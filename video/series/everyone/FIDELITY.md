# How the "Taskiem for you" footage differs from the real app

The footage is the phone app's own customer screens, drawn by its test runner, with
Tobi Adewale's data (`mobile/test/film_you_*_test.dart` and their world files). It is **not**
a recording of a live server. Read this before publishing; if a caption or a line says
more than the app shows, trim it.

## For every film
- The server is a stand-in: its answers are made up in the story's names, amounts and
  dates. No real money moves, no real customer or business data is shown. All names, phone
  numbers, addresses and references are invented.
- Light theme only. The phone clock follows `films.json`: 13:00 for every film except
  `you-follow-orders` 13:08 and `you-order-together` 13:55.
- The phone, status bar, keyboards and the tap ring are drawn by the compositor, not the app.
- Other people's phones (Mama Tobi's in Episode 7, Bola's and Kemi's in Episode 9) are
  separate set-ups, not one live run.
- Positioning: Taskiem sits beside WhatsApp and Telegram. The films and lines never say
  it replaces them.
- Films are re-rendered on the current app (main 5436991b), eleven films in all.
- **Never claimed, because the app does not do it or it is not true:** end-to-end
  encryption (the app says chats are **not** end-to-end encrypted, and Episode 10 says so),
  calls, a download from the app stores (the app is not in them yet), a browser chat without
  installing the app, a passkey or app lock for customers (no customer screens).
- **Paying a business is in the app, in two ways:** Pay by transfer and Pay from my wallet. The
  films confirm with the **PIN**; the app's order is fingerprint, then PIN, then passkey. The
  filled **Pay** button and **Pay my share** open the web pay page, which is **not filmed** and
  not narrated.

## Where the series is reshaped, because the phone app differs from the first outline
- **Episode 1 is the welcome screen**: the phone number, the six-digit code, then **Make your
  account** (name, "I'm 18 or over", the terms) and Create. It lands on Chats, with Wallet,
  Orders and Discover. The caption says the code goes to his WhatsApp; the narration just says
  a code is sent.
- **Episode 2 has no "near you".** Discover says Near me is not here yet. The film uses the
  **Area chip, which opens a sheet** (type Yaba, Show businesses) and the **category chips**
  (Food and drinks). The business page opens with **Chat**; **Their shop and Share are round
  buttons**. The Discover **name search** is *not filmed*, so it is not narrated.
- **Episode 3 starts from the chat-link card**, not a phone browser: the browser-without-installing
  way is **not in the phone app** and is not shown or said. Ada's own messages (the note on what
  Ada sees, "Ada asks about offers", her reply with prices) are the stand-in's.
- **Episode 4: the order is built in Their shop** (plus, View bag, Check out, Deliver it to me,
  area, address, Place order). After Ada accepts, her order card offers **two ways to pay**,
  both **inside the app**. `you-order-pay` follows **Pay by transfer**: account number, bank and
  name with Copy, the exact amount and its time limit, the card following the payment by itself,
  then Paid. `you-order-pay-wallet` follows **Pay from wallet**: the Confirm page, Pay, the PIN on
  the app's own keypad, the receipt (Transfer successful, Done), then Paid. The **filled Pay
  button opens the web pay page; it is not filmed** and nothing is said about it.
- **Episode 5**: Orders on the You tab, the order's page, the delivery steps. The **delivery
  update is a pull-to-refresh**. New **rating tail**: a day after delivery Ada's chat asks how it
  was; five stars, a sheet rates each item, Send, and the chat says he rated it.
- **Episode 6: customers have no Bookings page.** A booking is a **row in Orders**, kind
  booking, made through the chat's tools, **Book**. **No booking card** is filmed or narrated.
  The business is "Kola" in the app fixture and the service is a haircut (open question in
  `README.md`).
- **Episode 7**: the round **Share** button on the business page, an order shared the same way,
  and a stranger's first message waiting as a **message request** on Mama Tobi's phone (a
  separate set-up).
- **Episode 8**: **New group** with a purpose (Description), people added, the group's info;
  the film ends on the tools button offering Order together. It does not film an order.
- **Episode 9: Order together is real**: one shared basket from **one business**, each person
  adds items, the person holding the basket closes it and places it. The film chooses **I'll
  pay all**, then pays with **Pay from my wallet** (₦13,500, PIN, Transfer successful). **Each
  pays their share** exists, but its **Pay my share opens the web pay page and is not
  filmed**. Bola's and Kemi's items arrive from their phones (stand-ins).
- **Episode 10**: Mute, About (the app says chats are not end-to-end encrypted), Block, then
  **Settings**: the **PIN page** (what your PIN can pay) and **turning on the fingerprint**
  (Pay with my fingerprint, the PIN, "up to ₦500,000"), Privacy (what a business sees: your name
  and number), and **Delete your account**, whose page is shown but **deletion is not
  completed**. The **passkey and the app lock are not shown or said**: they are not customer
  screens.

## Per film
Phone clocks: all 13:00 except you-follow-orders 13:08 and you-order-together 13:55. No film is trimmed.

**you-sign-up** (Ep 1): the code digits and the name are typed on the compositor's keyboard. 28.9 s.
**you-find** (Ep 2): Ada's Kitchen is the only food business in Yaba in the stand-in's list. 33.2 s.
**you-chat-business** (Ep 3): 30.4 s. Two captions merged in `captions/you-chat-business.json`
(a 1.8 s slot at 5.8 s joins the one at 4.0 s).
**you-order-pay** (Ep 4): 75.2 s. Prices are the story's: jollof ₦3,500 twice, zobo ₦1,500, three
items ₦8,500, delivery ₦1,500, total ₦10,000. The transfer's account details are invented, and
the card is held about 10 s while it waits for the transfer (57.0 to 67.6 s).
**you-order-pay-wallet** (Ep 4): 31.2 s, a second run on the same order. The PIN is typed on the
app's own keypad; the receipt is held about 8 s.
**you-follow-orders** (Ep 5): 36.9 s. Two captions merged in `captions/you-follow-orders.json`
(a 1.5 s slot at 15.8 s joins the one at 17.3 s). Clock 13:08.
**you-book** (Ep 6): 33.8 s. The booking is Thursday 26 November, 14:00.
**you-share** (Ep 7): 50.6 s. The cut to Mama Tobi's phone is at about 29 s.
**you-groups** (Ep 8): 44.3 s. The group's info page is held for 8 s while it is read.
**you-order-together** (Ep 9): 87.6 s. Clock 13:55. The total is ₦13,500.
**you-keep-safe** (Ep 10): 83.1 s. The About page is held for 6 s while the encryption line is
read; that is deliberate. The PIN and fingerprint steps are the app's own; the fingerprint
prompt itself is not filmed.
Caption lines never claim more than the film shows; the one on "Nothing is deleted yet" is the
app's own note.

## Episode 0
The reel is eleven stretches of 8 s (88 s in all): one from each film in episode order, with
Episode 4 given two (Pay by transfer, then Pay from your wallet). Each has its own caption and
chapter tag. It never shows or says more than the chapters do.
