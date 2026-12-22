// A Saved objects film (Episode 6, "Use it to pay and buy"): in the Taskiem
// chat Bisi types send 45k to @flour-man for stock bought. Taskiem prepares
// the payment as a card (Alhaji Musa's account from Saved, the bank's name,
// the fee, nothing sent yet); she taps Check and pay, checks the name and
// the amount on the Confirm page, taps Pay, types her PIN on the app's own
// keypad, and the card then says Paid. Taskiem's words are the server's
// (wa.pay.prepared). Set-up: film_saved_world.dart, film_saved_world_c.dart,
// copied from film_money_pay_in_the_chat_test.dart. Skipped unless VIDEO_DIR is set:
//
//   VIDEO_DIR=$S/films/saved flutter test test/film_saved_pay_by_name_test.dart
//   python3 video/phone/compose.py --frames $S/films/saved/saved-pay-by-name --out s.mp4 --captions --time 13:00

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:taskiem/chat/pin_pad.dart' show PinPadSheet;

import 'film.dart';
import 'film_saved_world_c.dart';
import 'support.dart';

const _words = 'send 45k to @flour-man for stock bought';

void main() {
  setUpAll(loadFonts);

  testWidgets('film: saved, pay by name', (t) async {
    final w = await openBisiChat(t);
    w.pay('p1', bisiPayment('p1', payee: 'Alhaji Musa (flour)', name: 'ALHAJI MUSA IBRAHIM', bank: 'Zenith Bank', account: '••5678', kobo: 4500000, purpose: 'stock bought', savedId: 'b-flour'));
    w.next = w.payments['p1']!;
    w.script.add(Turn(_words, [payCard('Ready to pay ₦45,000 to Alhaji Musa (flour) (ALHAJI MUSA IBRAHIM), Zenith Bank ••5678, for stock bought.\nThe fee shows after paying.', 'p1')]));

    final film = Film.start(t, 'saved-pay-by-name');
    film.say('Bisi pays her flour supplier by name, not by account number.', who: 'Bisi · Bisi’s Bakes');
    await film.hold(3.2);

    film.say('On Chats, open Taskiem. Type send, the amount and @flour-man.');
    await film.tap(find.text('Taskiem').first, then: 1.2);
    await film.settle();
    await film.hold(0.6);
    final box = chatBox(t);
    await film.tap(box, then: 0.3);
    await film.keyboard(true, kind: 'text');
    await film.type(box, _words, perKey: 0.07);
    await film.hold(0.6);
    await film.tap(find.bySemanticsLabel('Send'), then: 0.8);
    await film.settle();
    await film.hold(1.2);

    film.say('Taskiem prepares the payment as a card. Nothing is sent yet.');
    await film.hold(3.2);
    film.say('The saved account is filled in: name, bank and last digits.');
    await film.hold(2.4);
    film.say('Tap Check and pay.');
    await film.tap(find.bySemanticsLabel('Check and pay'), then: 1.0);
    await film.settle();
    await film.hold(2.4);

    film.say('Check the name and ₦45,000 on the Confirm page, then tap Pay.');
    await film.hold(2.6);
    await film.tap(find.text('Pay ₦45,000'), then: 0.0);
    film.say('Type your PIN on the keypad to send it.');
    await film.play(0.8);
    await film.settle();
    await film.hold(0.6);
    for (final d in '4829'.split('')) {
      await film.tap(find.descendant(of: find.byType(PinPadSheet), matching: find.bySemanticsLabel(d)).first, then: 0.4);
    }
    await film.settle();
    await film.hold(0.6);

    film.say('The receipt says Transfer successful. Tap Done.');
    await film.hold(3.0);
    await film.tap(find.text('Done').last, then: 0.8);
    await film.settle();

    film.say('Back in the chat, the card now says Paid.');
    await film.hold(3.4);
    await film.finish();
    expect(w.paidIds, contains('p1'));
    expect(w.unexpected, isEmpty);
  }, skip: !filming);
}
