// A film: take money out (Money and stock, Episode 3). Ada opens Wallet,
// taps Withdraw, types ₦50,000 to her own saved account (Ada Obi, GTBank
// ••6789), taps Continue, then Withdraw ₦50,000 and types her PIN on the app's
// own keypad; the page says it waits for an owner's OK. Set-up as
// wallet_page_test.dart (Withdraw on the phone); the world is
// film_money_b3_world.dart.
//
//   VIDEO_DIR=<out> flutter test test/film_money_take_money_out_test.dart

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:taskiem/chat/pin_pad.dart' show PinPadSheet;

import 'film.dart';
import 'film_money_b3_world.dart';
import 'support.dart';

void main() {
  setUpAll(loadFonts);

  testWidgets('film: money-take-money-out', (t) async {
    final world = MoneyB3World();
    await world.open(t);
    final f = Film.start(t, 'money-take-money-out');

    f.say("Ada wants ₦50,000 in her own bank account.", who: "Ada · Ada's Kitchen");
    await f.play(3.0);
    f.say('Ada taps Wallet in the bottom bar to find Withdraw.');
    await f.tap(find.bySemanticsLabel('Wallet'), then: 1.0);
    await f.settle();
    await f.hold(1.6);

    f.say('Tap Withdraw. It only pays to her saved account.');
    await f.tap(find.bySemanticsLabel('Withdraw to your bank'), then: 1.0);
    await f.settle();
    await f.hold(2.4);

    f.say('The page shows Ada Obi, GTBank, and what is available.');
    await f.hold(3.0);
    final box = find.descendant(of: find.byKey(const ValueKey('withdraw-amount')), matching: find.byType(EditableText));
    f.say('Type the amount, 50000, on the number keyboard.');
    await f.tap(box, then: 0.4);
    await f.keyboard(true, kind: 'number');
    await f.type(box, '50000');
    await f.hold(0.8);
    await f.keyboard(false);
    await f.settle();
    await f.hold(0.6);

    f.say('Tap Continue to check it before anything moves.');
    await f.tap(find.text('Continue'), then: 1.0);
    await f.settle();
    await f.hold(2.6);

    f.say('The page says You are withdrawing. Tap Withdraw ₦50,000.');
    await f.tap(find.text('Withdraw ₦50,000'), then: 1.0);
    await f.settle();
    await f.hold(1.4);

    f.say('Ada types her PIN on the app\'s own keypad.');
    await f.hold(1.8);
    for (final d in '4829'.split('')) {
      await f.tap(find.descendant(of: find.byType(PinPadSheet), matching: find.bySemanticsLabel(d)).first, then: 0.35);
    }
    await f.settle();
    await f.hold(0.8);

    f.say('The withdrawal waits for an owner\'s OK. Tap Done.');
    await f.hold(3.4);
    await f.tap(find.text('Done'), then: 1.0);
    await f.settle();
    await f.hold(2.0);
    await f.finish();
    expect(world.sent.any((s) => s.startsWith('POST /v1/receive-money/withdraw') && s.contains('"amount_kobo":5000000')), isTrue);
  }, skip: !filming);
}
