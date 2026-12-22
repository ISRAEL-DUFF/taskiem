// A Saved objects film (Episode 6, "Use it to pay and buy", the third): in
// the Taskiem chat Bisi types invoice @tolu 25k for a cake. Taskiem reads
// Tolu from Saved (title, email), asks Send Tolu Bankole an invoice for
// ₦25,000: a cake? with its buttons, and she taps Yes, run it. Then she types
// deliver P-7QX4KD to @shop and Taskiem sets the order's delivery to the
// saved place. Taskiem's words are the server's (wa.invoice.confirm,
// wa.invoice.sent, wa.deliver.set). Set-up: film_saved_world.dart,
// film_saved_world_c.dart. Skipped unless VIDEO_DIR is set:
//
//   VIDEO_DIR=$S/films/saved flutter test test/film_saved_invoice_and_deliver_test.dart
//   python3 video/phone/compose.py --frames $S/films/saved/saved-invoice-and-deliver --out s.mp4 --captions --time 13:00

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';

import 'film.dart';
import 'film_saved_world_c.dart';
import 'support.dart';

void main() {
  setUpAll(loadFonts);

  testWidgets('film: saved, invoice and deliver', (t) async {
    final w = await openBisiChat(t);
    w.script.addAll([
      Turn('invoice @tolu 25k for a cake', [
        says('Send Tolu Bankole (t•••@tolu.example) an invoice for ₦25,000: a cake?', buttons: [('yes', 'Yes, run it'), ('cancel', 'Cancel')]),
      ]),
      Turn('Yes, run it', [says('Sent INV-0014 to Tolu Bankole for ₦25,000. You can see it under Invoices in the web app.')], reply: 'yes'),
      Turn('deliver P-7QX4KD to @shop', [says('P-7QX4KD will be delivered to @shop: 5 Adeniran Ogunsanya Street, Surulere (Beside the pharmacy).')]),
    ]);

    Future<void> ask(Film film, String words) async {
      final box = chatBox(t);
      await film.tap(box, then: 0.3);
      await film.keyboard(true, kind: 'text');
      await film.type(box, words, perKey: 0.07);
      await film.hold(0.5);
      await film.tap(find.bySemanticsLabel('Send'), then: 0.8);
      await film.settle();
    }

    final film = Film.start(t, 'saved-invoice-and-deliver');
    film.say('Bisi invoices a customer and sends a flour order to her shop.', who: 'Bisi · Bisi’s Bakes');
    await film.hold(3.0);

    film.say('In the Taskiem chat, type invoice, @tolu, the amount and what for.');
    await film.tap(find.text('Taskiem').first, then: 1.2);
    await film.settle();
    await film.hold(0.6);
    await ask(film, 'invoice @tolu 25k for a cake');
    await film.hold(1.0);

    film.say('Taskiem reads Tolu from Saved and asks before it sends.');
    await film.hold(3.4);
    film.say('Tap Yes, run it. The invoice goes to Tolu’s email.');
    await film.tap(find.text('Yes, run it'), then: 0.8);
    await film.settle();
    await film.hold(3.4);

    film.say('A saved place is where an order is delivered: @shop.');
    await ask(film, 'deliver P-7QX4KD to @shop');
    await film.hold(1.0);
    film.say('Taskiem sets the delivery to the shop’s street and landmark.');
    await film.hold(4.0);
    await film.finish();
    expect(w.unexpected, isEmpty);
  }, skip: !filming);
}
