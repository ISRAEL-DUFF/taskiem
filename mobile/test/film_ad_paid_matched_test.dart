// An ad: "Your customer pays. Taskiem knows." (Ada's Kitchen). A transfer has
// come in; the Taskiem chat's payment card shows the likely invoice (May be
// for); one tap on Match; the chat says it is paid; Invoices shows INV-0014
// Paid. Set-up as money_in_card_test.dart (the card) and the food match film.
//
//   VIDEO_DIR=<out> flutter test test/film_ad_paid_matched_test.dart

import 'package:flutter_test/flutter_test.dart';

import 'film.dart';
import 'film_ad_paid_matched_world.dart';
import 'film_ada_ep45_world.dart';
import 'support.dart';

void main() {
  setUpAll(loadFonts);

  testWidgets('ad: paid, matched', (t) async {
    final world = PaidMatchedWorld();
    await openAdaChat(t, world);
    final f = Film.start(t, 'ad-paid-matched');

    f.say('Your customer pays. Taskiem already knows which invoice.', who: 'Ada · Ada\'s Kitchen');
    await f.play(3.4);

    f.say('The transfer lands. The card shows the likely invoice.');
    await f.hold(2.8);

    f.say('One tap on Match, for the same amount.');
    await f.hold(1.1);
    await f.tap(find.bySemanticsLabel(RegExp('^Match to INV-0014')), then: 0.6);
    await f.settle();
    f.say('Matched. The chat says it is now paid.');
    await f.hold(2.6);

    f.say('Open Invoices: INV-0014 now shows Paid.');
    await f.tap(find.bySemanticsLabel('Open tools'), then: 1.0);
    await f.settle();
    await f.hold(0.4);
    await f.tap(find.bySemanticsLabel(RegExp('^Invoices, ')), then: 1.0);
    await f.settle();
    await f.hold(3.0);
    await f.finish();
    expect(world.sent.any((s) => s.startsWith('POST /v1/taskiem-chat/money-match')), isTrue);
    expect(world.paid, isTrue);
  }, skip: !filming);
}
