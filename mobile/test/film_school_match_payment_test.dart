// A Schools film (Bright Hill Academy): match a payment on the phone. A transfer
// of ₦92,000 has come in naming no invoice (a parent paid from his own bank,
// not into Dayo's account number). In the Taskiem chat of the bursar, Mr Ibe,
// the card "A payment of ₦92,000 is not matched yet" says what it may be for;
// he taps Match on INV-0310 (Segun Danjuma, Dayo's First term fees); the chat
// says "Matched to INV-0310. It is now paid."; Money's To match is empty and
// Invoices shows INV-0310 Paid. Set-up copied from film_food_match_payment_test
// and money_in_card_test.dart (the card's May be for / Match); the world is
// film_bh_match_world.dart (copied from film_ada_ep45_world.dart).
//
//   VIDEO_DIR=/tmp/films flutter test test/film_school_match_payment_test.dart

import 'package:flutter_test/flutter_test.dart';

import 'film.dart';
import 'film_bh_match_world.dart';
import 'support.dart';

void main() {
  setUpAll(loadFonts);

  testWidgets('film: school, match a payment', (t) async {
    final world = BhWorld(chineduInvoice: true, transferIn: true)..alerts = [BhWorld.unmatchedAlert];
    await openBhChat(t, world);
    final f = Film.start(t, 'school-match-payment');

    f.say('A transfer arrived that names no invoice. Mr Ibe opens the Taskiem chat.', who: 'Mr Ibe · Bright Hill Academy');
    await t.ensureVisible(find.bySemanticsLabel(RegExp('^Match to INV-0310: ')));
    await t.pump();
    await f.hold(3.4);

    f.say('The card says ₦92,000 is not matched yet, and what it may be for.');
    await f.hold(3.2);

    f.say('He taps INV-0310, Segun Danjuma, the same amount.');
    await f.tap(find.bySemanticsLabel(RegExp('^Match to INV-0310: ')), then: 1.0);
    await f.settle();
    await f.hold(1.0);
    f.say('The chat says INV-0310 is now paid, with Undo if it was wrong.');
    await f.hold(3.4);

    f.say('He opens the chat’s tools, then Invoices.');
    await f.tap(find.bySemanticsLabel('Open tools'), then: 1.2);
    await f.settle();
    await f.tap(find.bySemanticsLabel(RegExp('^Invoices, ')), then: 1.2);
    await f.settle();
    f.say('INV-0310 for Segun Danjuma now shows Paid.');
    await f.hold(3.2);
    await f.finish();
    expect(world.sent.any((s) => s.startsWith('POST /v1/taskiem-chat/money-match')), isTrue);
  }, skip: !filming);
}
