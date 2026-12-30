// A film: pay a customer back from the order (Money and stock, Episode 3).
// Chidi's party tray was paid by transfer and then cancelled, so the order is
// Refund due on the Orders tab. Ada opens it, taps Pay it back, types Chidi's
// account number, picks the bank, taps Continue, Pay ₦37,500 and her PIN, then
// Mark refunded. Set-up as storefront_orders_page_test.dart (a refund due by
// transfer), pay_finished_test.dart (Pay it back) and pay_test.dart (the PIN);
// the world is film_money_b3_world.dart.
//
//   VIDEO_DIR=<out> flutter test test/film_money_pay_it_back_test.dart

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:taskiem/chat/pay_sheet.dart' show PaySheet;
import 'package:taskiem/chat/pin_pad.dart' show PinPadSheet;

import 'film.dart';
import 'film_money_b3_world.dart';
import 'support.dart';

void main() {
  setUpAll(loadFonts);

  testWidgets('film: money-pay-it-back', (t) async {
    final world = MoneyB3World();
    await world.open(t);
    final f = Film.start(t, 'money-pay-it-back');

    f.say("Chidi's party tray was cancelled. Ada owes him ₦37,500.", who: "Ada · Ada's Kitchen");
    await f.play(3.0);
    f.say('Tap Orders. The red order says money is due back.');
    await f.tap(find.bySemanticsLabel('Orders'), then: 1.0);
    await f.settle();
    await f.hold(2.4);

    f.say("Tap Chidi's order in the list to open its page.");
    await f.tap(find.text('Chidi Okonkwo'), then: 1.0);
    await f.settle();
    await f.hold(2.6);

    f.say('The order says Chidi is owed it back. Tap Pay it back.');
    await f.hold(1.4);
    await f.tap(find.bySemanticsLabel('Pay it back'), then: 1.0);
    await f.settle();
    await f.hold(2.0);

    f.say('The amount, ₦37,500, and "a refund" are already filled in.');
    await f.hold(3.0);
    final boxes = find.descendant(of: find.byType(PaySheet), matching: find.byType(EditableText));
    f.say("Type Chidi's account number on the number keyboard.");
    await f.tap(boxes.at(0), then: 0.4);
    await f.keyboard(true, kind: 'number');
    await f.type(boxes.at(0), '0123456789');
    await f.hold(0.6);
    await f.keyboard(false);
    await f.settle();
    await f.hold(0.6);

    f.say('Tap Choose the bank, then pick his bank from the list.');
    await f.tap(find.text('Choose the bank'), then: 1.0);
    await f.settle();
    await f.hold(2.0);
    await f.tap(find.text('Guaranty Trust Bank').first, then: 1.0);
    await f.settle();
    f.say('The bank says CHIDI OKONKWO, so Ada taps Continue.');
    await f.hold(2.8);
    await f.tap(find.text('Continue'), then: 1.0);
    await f.settle();
    await f.hold(1.6);

    f.say('Check the name and amount. Tap Pay ₦37,500.');
    await f.hold(2.8);
    await f.tap(find.text('Pay ₦37,500'), then: 1.0);
    await f.settle();
    await f.hold(1.2);

    f.say("Ada types her PIN on the app's own keypad.");
    await f.hold(1.6);
    for (final d in '4829'.split('')) {
      await f.tap(find.descendant(of: find.byType(PinPadSheet), matching: find.bySemanticsLabel(d)).first, then: 0.35);
    }
    await f.settle();
    await f.hold(0.8);

    f.say('Transfer successful. Tap Done to go back to the order.');
    await f.hold(3.0);
    await f.tap(find.text('Done').last, then: 1.0);
    await f.settle();
    await f.hold(1.4);

    f.say('Tap Mark refunded so the order shows it is settled.');
    await f.tap(find.bySemanticsLabel('Mark refunded'), then: 1.0);
    await f.settle();
    await f.hold(2.2);
    await f.tap(find.bySemanticsLabel('Mark refunded').last, then: 1.0);
    await f.settle();
    await f.hold(2.6);
    await f.finish();
    expect(world.refundPaid, isTrue);
    expect(world.sent.any((s) => s.startsWith('POST /v1/payments {') && s.contains('"purpose":"refund"')), isTrue);
    expect(world.sent.any((s) => s.contains('/AK-2044/refunded')), isTrue);
  }, skip: !filming);
}
