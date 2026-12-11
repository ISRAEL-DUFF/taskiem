// An ad: "Stop chasing." Ada sends an invoice by SMS to Okoro & Sons Ltd (Taskiem chat's tools,
// Invoices, New invoice, Send it); later their transfer comes in, the chat's money card asks
// "Is this for INV-0014?", one tap on Yes and it is paid. World: film_ad_stop_chasing_world.dart.
//
//   VIDEO_DIR=<out> flutter test test/film_ad_stop_chasing_test.dart

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:taskiem/chat/money_sheets.dart' show InvoiceAdd;

import 'film.dart';
import 'film_ad_stop_chasing_world.dart';
import 'support.dart';

void main() {
  setUpAll(loadFonts);

  testWidgets('film: ad stop chasing', (t) async {
    final world = StopChasingWorld();
    await openStopChasingChat(t, world);
    final f = Film.start(t, 'ad-stop-chasing');
    Finder fields() => find.descendant(of: find.byType(InvoiceAdd), matching: find.byType(EditableText));

    f.say('Stop chasing customers for money. Send an invoice.', who: 'Ada · Ada\'s Kitchen');
    await f.play(2.2);

    f.say('Open tools, then Invoices, then New invoice.');
    await f.tap(find.bySemanticsLabel('Open tools'), then: 0.8);
    await f.settle();
    await f.hold(0.4);
    await f.tap(find.bySemanticsLabel(RegExp('^Invoices, ')), then: 0.8);
    await f.settle();
    await f.hold(0.4);
    await f.tap(find.bySemanticsLabel('New invoice'), then: 0.8);
    await f.settle();
    await f.hold(0.4);

    f.say('Add Okoro & Sons Ltd, their number and the amount.');
    await f.tap(fields().at(0), then: 0.2);
    await f.keyboard(true, kind: 'text');
    await f.type(fields().at(0), adCustomer, perKey: 0.06);
    await f.tap(fields().at(1), then: 0.2);
    await f.keyboard(true, kind: 'number', swap: true);
    await f.type(fields().at(1), '08033120456', perKey: 0.05);
    await f.tap(fields().at(2), then: 0.2);
    await f.keyboard(true, kind: 'text', swap: true);
    await f.type(fields().at(2), 'Office catering, 40 packs', perKey: 0.05);
    await f.tap(fields().at(3), then: 0.2);
    await f.keyboard(true, kind: 'number', swap: true);
    await f.type(fields().at(3), '85000', perKey: 0.1);
    await f.hold(0.5);
    await f.keyboard(false);
    await f.hold(0.4);

    f.say('Tap Send it. They get the invoice by SMS.');
    await f.tap(find.bySemanticsLabel('Send it'), then: 0.8);
    await f.settle();
    await f.hold(1.4);

    // A cut to later: their transfer has come in; Ada opens the Taskiem chat again.
    world.transferIn = true;
    await openStopChasingChat(t, world);
    f.say('Later, their transfer arrives. Taskiem asks: is this it?');
    await f.hold(2.2);

    f.say('One tap on Yes, and the invoice is paid.');
    await f.tap(find.text('Yes, INV-0014'), then: 0.8);
    await f.settle();
    await f.hold(2.6);
    await f.finish();
    expect(world.sent.any((s) => s.startsWith('POST /v1/invoices/I14/send')), isTrue);
    expect(world.state, 'paid');
  }, skip: !filming);
}
