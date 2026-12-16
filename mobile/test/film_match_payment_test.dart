// A film: match a payment to an invoice (Episode 4, Get paid). Nneka's transfer
// has come in naming no invoice. The Taskiem chat shows its payment card with
// the invoices it may be for; one tap on Match to INV-0008; the chat says it is
// paid; Invoices shows INV-0008 Paid. Set-up as money_in_card_test.dart; the
// world is film_zuri_matched_world.dart.
//
//   VIDEO_DIR=<out> flutter test test/film_match_payment_test.dart

import 'package:flutter_test/flutter_test.dart';

import 'film.dart';
import 'film_zuri_matched_world.dart';
import 'film_zuri_world.dart';
import 'support.dart';

void main() {
  setUpAll(loadFonts);

  testWidgets('film: match a payment', (t) async {
    final world = ZuriMatchedWorld();
    await openZuriChat(t, world);
    final f = Film.start(t, 'match-payment');

    f.say("Nneka's transfer arrives, naming no invoice. A card shows in the chat.", who: 'Zainab · Zuri Atelier');
    await f.play(3.6);

    f.say('The card lists the invoices it may be for. INV-0008 is Nneka’s.');
    await f.hold(3.0);

    f.say('One tap on Match to INV-0008, for the same amount.');
    await f.hold(1.0);
    await f.tap(find.bySemanticsLabel(RegExp('^Match to INV-0008')), then: 0.6);
    await f.settle();
    f.say('Matched. The chat says INV-0008 is now paid.');
    await f.hold(2.8);

    f.say("Open the chat's tools, then Invoices: INV-0008 shows Paid.");
    await f.tap(find.bySemanticsLabel('Open tools'), then: 1.0);
    await f.settle();
    await f.hold(0.6);
    await f.tap(find.bySemanticsLabel(RegExp('^Invoices, ')), then: 1.0);
    await f.settle();
    await f.hold(3.2);
    await f.finish();
    expect(world.sent.any((s) => s.startsWith('POST /v1/taskiem-chat/money-match')), isTrue);
    expect(world.paid, isTrue);
  }, skip: !filming);
}
