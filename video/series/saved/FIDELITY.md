# How the "Taskiem saved things" footage differs from the real app

The footage is the phone app's own screens, drawn by its test runner, with Bisi Oladipo's data
(`mobile/test/film_saved_*_test.dart` and `film_saved_world*.dart`). It is **not** a recording of
a live server. Read this before publishing; if a caption or a line says more than the app shows,
trim it.

## For every film
- The server is a stand-in: its answers are made up in the story's names, amounts and dates. No
  real money moves, no real customer or business data is shown. All names, phone numbers,
  account numbers, addresses and references are invented.
- **The chat replies are the app's own wording as the server sends them.** The words Taskiem
  says in the chat (the "Save this as @mum?" card, "Saved as @mum", "Which @mum?", "Which account
  for @ade?", the prepared payment, the airtime and invoice confirmations, the reminders) are
  copied from the server's own messages (`engine/lang/messages/en.json`); the buttons are the
  real reply buttons the app draws. The phone does not draw those cards itself: it shows the
  server's reply.
- Light theme. The phone clock follows `films.json` (13:00 unless a film says otherwise).
- The phone, status bar, keyboards, the passkey and fingerprint prompts, the phone's gallery
  and photo pickers and the tap ring are drawn by the compositor, not the app.
- Other people's phones (Dami's in Episode 8, Tolu's in Episode 11) are separate set-ups, not one
  live run.
- Positioning: Taskiem sits beside WhatsApp and Telegram. The films and lines never say it
  replaces them.
- Films are rendered on the current app: the branch after merging main (`d795e4c4`).
- **Never claimed, because it is not shown or not true:** end-to-end encryption (the narration says
  only that account numbers are kept encrypted and shown as ••6789), "save N hours", customer
  numbers, a download from the app stores.

## Things a viewer will notice
- **Your own bank accounts show "Not checked".** Only a business's accounts are checked with the
  bank; your own never are. The narration does not call this a fault.
- **The bakery's Chats list** is the app's recorded fixture, so other invented businesses' chats
  may appear behind the Saved things route.
- **Reminders, "@mum?" questions, the group commands and the "Which one?" questions** are server
  behaviour in the chat; they are filmed as the server's replies to what Bisi types.
- **The CSV file chooser and the phone's photo gallery** are the phone's own and are not drawn
  by the app; the films cut from the tap to the chosen file.
- **Airtime and data** work when the business has a payments account that sells them; the films
  show that case.
- **Real passkeys:** the fingerprint or passkey prompt is drawn in the footage; film it on a
  device if you want the real thing.

## Where the series follows the code, not the first write-up
Checked against the code on the branch after merging main (`d795e4c4`): a group with two parts that
fit is always asked ("Which account for @ade?"), never the main one taken silently; Taskiem no
longer offers in the chat to make a part the main one (the Smarto sheet's Make main still exists).
