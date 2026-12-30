// A Saved objects film (Episode 9, "One name, many parts"): in her Taskiem
// chat Bisi writes "send 20k to @ade for lunch". @ade holds two accounts and
// she said neither, so Taskiem asks "Which account for @ade?" (the server's
// own words, en.json wa.smart.which_account); she answers 1 and the pay card
// says which account it took ("@ade · GTB ••5432") with Change; she taps
// Change, picks OPay in the sheet ("Which account for @ade?", the one taken
// ticked, Main marked), and the card follows. Nothing is paid in the film.
// Real route: Chats > the Taskiem chat > the box > Send; the card's Change.
// Set-up: film_saved_world.dart + film_saved_world_d.dart; the card and its
// sheet from pay_smart_test.dart. Skipped unless VIDEO_DIR is set:
//
//   VIDEO_DIR=$S/films/saved flutter test test/film_saved_which_account_test.dart
//   python3 video/phone/compose.py --frames $S/films/saved/saved-which-account --out w.mp4 --captions --time 13:00

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';

import 'film.dart';
import 'film_saved_world.dart';
import 'film_saved_world_d.dart';
import 'support.dart' show loadFonts;

void main() {
  setUpAll(loadFonts);

  testWidgets('film: saved, which account for @ade', (t) async {
    bisiSetUp();
    final w = SavedWorldD();
    w.installChat();
    w.installAdePayment();
    w.chatAnswer = (said) {
      if (said.contains('@ade')) {
        return [
          {'text': 'Which account for @ade?\n1. GTB: GTBank ••5432\n2. Opay: OPay ••4567\n\nReply with the number, the bank or the last digits.'},
        ];
      }
      if (said == '1') {
        return [
          {
            'kind': 'pay_ready',
            'text': 'Ready to pay ₦20,000 to Ade (ADE OLUWASEUN) · @ade GTB, Guaranty Trust Bank ••5432, for lunch.\nThe fee shows after paying.',
            'payment': 'p1',
            'payment_status': 'prepared',
          },
        ];
      }
      return null;
    };
    await pumpBisiPersonal(t, w);

    final film = Film.start(t, 'saved-which-account');
    film.say('Bisi pays Ade for lunch, from her Taskiem chat.', who: 'Bisi · her phone');
    await film.hold(3.0);

    film.say('On Chats, open the Taskiem chat.');
    await film.tap(find.byKey(const ValueKey('row taskiem')), then: 1.4);
    await film.settle();
    await film.hold(1.0);

    film.say('Write the payment with @ade, and tap Send.');
    final box = find.byType(EditableText);
    await film.tap(box, then: 0.2);
    await film.keyboard(true, kind: 'text');
    await film.type(box, 'send 20k to @ade for lunch', perKey: 0.1);
    await film.hold(0.6);
    await film.tap(find.bySemanticsLabel('Send'), then: 1.2);
    await film.settle();
    await film.hold(0.6);

    film.say('Ade has two accounts and she named neither, so Taskiem asks.');
    await film.hold(4.0);
    film.say('Answer with the number: 1 is his GTBank account.');
    await film.tap(box, then: 0.2);
    await film.keyboard(true, kind: 'number');
    await film.type(box, '1', perKey: 0.4);
    await film.hold(0.4);
    await film.tap(find.bySemanticsLabel('Send'), then: 1.4);
    await film.settle();
    await film.hold(0.6);

    film.say('The card says which account it took. Tap Change.');
    await Scrollable.ensureVisible(t.element(find.bySemanticsLabel('Change the account for @ade')), alignment: 0.6);
    await t.pump();
    await film.hold(3.0);
    await film.tap(find.bySemanticsLabel('Change the account for @ade'), then: 1.4);
    await film.settle();

    film.say('The account taken is ticked. Tap OPay for this one.');
    await film.hold(3.0);
    await film.tap(find.text('Opay'), then: 1.6);
    await film.settle();
    film.say('The card follows: the payment is now to his OPay account.');
    await film.hold(3.6);
    await film.finish();
  }, skip: !filming);
}
