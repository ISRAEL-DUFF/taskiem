// A film: send money to a supplier (Money and stock, Episode 1, Pay the people
// you owe; Ada's Kitchen). From the Wallet, Ada taps Send, Saved person, picks
// @bayo, types the amount, says what it is for, taps Continue, checks the bank's
// name on the Confirm page, taps Pay, types her PIN on the app's own keypad and
// reads the receipt. World: film_money_b1_world.dart.
//
//   VIDEO_DIR=<out> flutter test test/film_money_send_to_bayo_test.dart

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:taskiem/chat/pay_sheet.dart' show PaySheet;
import 'package:taskiem/chat/pin_pad.dart' show PinPadSheet;

import 'film.dart';
import 'film_money_b1_world.dart';
import 'support.dart';

void main() {
  setUpAll(loadFonts);

  testWidgets('film: send money to Bayo', (t) async {
    final world = MoneyB1World()..next = b1Payment('p1', first: true);
    await openMoneyHome(t, world);
    await t.tap(find.bySemanticsLabel('Wallet').last);
    for (var i = 0; i < 6; i++) {
      await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 40)));
      await t.pump();
    }
    await t.pump(const Duration(seconds: 1));
    final f = Film.start(t, 'money-send-to-bayo');

    f.say('Ada pays Bayo Rice Mills for two bags of rice.', who: "Ada · Ada's Kitchen");
    await f.play(3.0);

    f.say('On the Wallet tab, tap the round Send button.');
    await f.hold(0.6);
    await f.tap(find.bySemanticsLabel('Send money'), then: 1.0);
    await f.settle();
    await f.hold(1.0);

    f.say('Tap Saved person, for someone you have paid before.');
    await f.hold(0.8);
    await f.tap(find.text('Saved person'), then: 1.0);
    await f.settle();
    await f.hold(1.0);

    f.say('Pick @bayo from your saved people, then type ₦65,000.');
    await f.tap(find.text('@bayo'), then: 0.6);
    await f.hold(0.8);
    final boxes = find.descendant(of: find.byType(PaySheet), matching: find.byType(EditableText));
    await f.tap(boxes.at(1), then: 0.2);
    await f.keyboard(true);
    await f.type(boxes.at(1), '65000');
    await f.hold(0.6);
    await f.keyboard(false);

    f.say('Say what it is for: stock bought. Then tap Continue.');
    await t.ensureVisible(find.text('Stock bought'));
    await t.pump();
    await f.hold(0.5);
    await f.tap(find.text('Stock bought'), then: 0.9);
    await t.ensureVisible(find.text('Continue'));
    await t.pump();
    await f.tap(find.text('Continue'), then: 1.2);
    await f.settle();

    f.say('The bank names the owner and warns this is a first payment.');
    await f.hold(4.0);

    f.say('Check the name and amount, then tap Pay ₦65,000.');
    await f.hold(1.4);
    await f.tap(find.text('Pay ₦65,000'), then: 0.0);
    f.say('Type your PIN on the keypad. It pays up to ₦100,000.');
    await f.play(0.8);
    await f.settle();
    await f.hold(0.6);
    for (final d in '4829'.split('')) {
      await f.tap(find.descendant(of: find.byType(PinPadSheet), matching: find.bySemanticsLabel(d)).first, then: 0.4);
    }
    await f.settle();
    await f.hold(0.6);

    f.say('The receipt says Transfer successful. Share it or tap Done.');
    await f.hold(3.4);
    await f.tap(find.text('Done').last, then: 0.8);
    await f.settle();
    f.say('Back on the Wallet, the payment shows in Recent transactions.');
    await f.hold(3.4);
    await f.finish();
    expect(world.isPaid, isTrue);
  }, skip: !filming);
}
