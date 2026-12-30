// A film: match a payment to an invoice (Episode 4, Get paid; Techline Gadgets). Okoro & Sons'
// transfer has come in naming no invoice. The Taskiem chat shows its payment card with the
// invoices it may be for; one tap on Match to INV-0014; the chat says it is paid; Invoices shows
// INV-0014 Paid. Set-up as money_in_card_test.dart; the world is film_gadgets_matched_world.dart.
//
//   VIDEO_DIR=<out> flutter test test/film_gadgets_match_payment_test.dart

import 'package:flutter_test/flutter_test.dart';

import 'film.dart';
import 'film_gadgets_matched_world.dart';
import 'film_tech_ep45_world.dart';
import 'support.dart';

void main() {
  setUpAll(loadFonts);

  testWidgets('film: match a payment', (t) async {
    final world = TechMatchedWorld();
    await openTechChat(t, world);
    final f = Film.start(t, 'gadgets-match-payment');

    f.say('A transfer of ₦1,200,000 arrives, naming no invoice. A card shows.', who: 'Ikenna · Techline Gadgets');
    await f.play(3.6);

    f.say('The card lists the invoices it may be for. INV-0014 is Okoro’s.');
    await f.hold(3.0);

    f.say('One tap on Match to INV-0014, for the same amount.');
    await f.hold(1.6);
    await f.tap(find.bySemanticsLabel(RegExp('^Match to INV-0014')), then: 0.6);
    await f.settle();
    f.say('Matched. The chat says INV-0014 is now paid.');
    await f.hold(2.8);

    f.say("Open the chat's tools, then Invoices: INV-0014 shows Paid.");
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
