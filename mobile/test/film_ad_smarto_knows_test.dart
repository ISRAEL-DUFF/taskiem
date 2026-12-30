// The footage of the ad "Smarto: one name, everything" (video/ads/smarto-knows):
// one Smarto, @ade, filled and then used four ways from Bisi's Taskiem chat in
// Bisi's Bakes, each from the first letter to done. @ade starts with his two
// bank accounts. Five films:
//
//   ad-knows-make      "save ade: 08031234567, ade@…" and "save ade: 12 Allen
//                      Avenue, Ikeja", both grouped under @ade; "@ade" lists them
//   ad-knows-money     "send 20k to @ade for groceries": which account, "gtb",
//                      Check and pay, the PIN, the receipt
//   ad-knows-airtime   "recharge N500 MTN airtime to @ade": his MTN line; paid
//   ad-knows-rice      "buy 2 bags of rice from @Mama Nkechi Foods, deliver to
//                      @ade": an order to a linked business, to his address; Yes
//   ad-knows-invoice   "invoice @ade 50k for cleaning services": to his email;
//                      Yes, run it
//
// Every name after "@" is picked from the composer's own picker. Taskiem's
// words are what the server itself answered to these very messages, in this
// order, in a test world (its bank names, references and balances apart).
// Skipped unless VIDEO_DIR is set:
//
//   VIDEO_RATIO=3 VIDEO_DIR=$S/films/knows flutter test test/film_ad_smarto_knows_test.dart

import 'package:flutter/widgets.dart' show EditableText;
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:taskiem/chat/pin_pad.dart' show PinPadSheet;

import 'bills_test.dart' show billPayment;
import 'film.dart';
import 'film_saved_world.dart';
import 'film_saved_world_c.dart';
import 'saved_stub.dart' show savedThing;
import 'support.dart' show loadFonts;

const _long = Timeout(Duration(minutes: 40));

/// Bisi's saved things with @ade the bakery's own Smarto, and Mama Nkechi
/// Foods, a business it is linked with.
class _World extends SavedWorld {
  _World() {
    mine.removeWhere((x) => '${x['id']}'.startsWith('m-ade'));
    final gtb = savedThing('b-ade-gtb', 'business', 'bank_account', 'ade-gtb', 'Ade', 'GTBank ••5432', {'bank_name': 'Guaranty Trust Bank', 'account_number': '••5432'}, accountName: 'ADE OLUWASEUN');
    final opay = savedThing('b-ade-opay', 'business', 'bank_account', 'ade-opay', 'Ade', 'OPay ••4567', {'bank_name': 'OPay', 'account_number': '••4567'}, accountName: 'ADE OLUWASEUN');
    final who = savedThing('b-ade-mtn', 'business', 'person', 'ade-mtn', 'Ade', '••4567', {'phone': '••4567', 'email': 'a•••@oluwaseun.example'});
    final home = savedThing('b-ade-home', 'business', 'place', 'ade-ade', 'Ade', 'Ikeja', {'line': '12 Allen Avenue', 'area': 'Ikeja'});
    business.insertAll(0, [smartoOf('b-ade', 'business', 'ade', 'Ade', [(gtb, 'GTB', true), (opay, 'Opay', false), (who, 'MTN', true), (home, 'Ade', true)]), gtb, opay, who, home]);
  }

  @override
  Future<http.Response?> also(http.Request req) async {
    if (req.method == 'GET' && req.url.path == '/v1/link-chats') {
      return SavedWorld.json({
        'conversations': [
          {
            'link': 'K1',
            'business': 'b-nkechi',
            'name': 'Mama Nkechi Foods',
            'logo': false,
            'state': 'active',
            'archived': false,
            'muted': false,
            'pinned': false,
            'typing': false,
            'last': null,
            'unread': 0,
          },
        ],
      });
    }
    return super.also(req);
  }
}

void main() {
  setUpAll(loadFonts);

  /// The words typed, "@name|" picked from the picker where the bar stands.
  Future<void> say(WidgetTester t, Film film, String words, {double perKey = 0.0667, double wait = 1.8}) async {
    final box = chatBox(t);
    String now() => (t.widget(box) as EditableText).controller.text;
    await film.tap(box, then: 0.2);
    await film.keyboard(true, kind: 'text');
    film.say('type');
    final parts = words.split('|');
    for (final (i, p) in parts.indexed) {
      var had = now();
      if (p.startsWith(',') && had.endsWith(' ')) {
        had = had.trimRight(); // the space a pick leaves, taken back before a comma
        await t.enterText(box, had);
        await film.play(0.0667);
      }
      final add = i > 0 && had.endsWith(' ') ? p.replaceFirst(RegExp('^ '), '') : p;
      if (add.isNotEmpty) await film.type(box, had + add, from: had.length, perKey: perKey);
      if (i == parts.length - 1) break;
      await film.hold(0.5);
      film.say('pick');
      final name = p.substring(p.lastIndexOf('@') + 1);
      final row = find.bySemanticsLabel(RegExp('^${name == 'ade' ? 'ade, Ade' : 'Mama Nkechi'}'));
      await film.tap(row.first, then: 0.3);
    }
    await film.hold(0.3);
    film.say('send');
    await film.tap(find.bySemanticsLabel('Send'), then: 0.8);
    await film.settle();
    await film.hold(wait);
  }

  Future<void> payUp(WidgetTester t, Film film, String amount) async {
    film.say('check');
    await film.tap(find.bySemanticsLabel('Check and pay'), then: 1.0);
    await film.settle();
    await film.hold(1.6);
    film.say('pay');
    await film.tap(find.text('Pay $amount'), then: 0.8);
    await film.settle();
    await film.hold(0.4);
    film.say('pin');
    for (final d in '4829'.split('')) {
      await film.tap(find.descendant(of: find.byType(PinPadSheet), matching: find.bySemanticsLabel(d)).first, then: 0.1);
    }
    film.say('sending');
    await film.play(0.4);
    await film.settle();
    film.say('receipt');
    await film.hold(2.4);
  }

  void one(String name, Future<void> Function(WidgetTester t, BisiChat w, Future<Film> Function() open) body) {
    testWidgets('film: $name', (t) async {
      final w = await openBisiChat(t, world: _World());
      await body(t, w, () async {
        final film = Film.start(t, name);
        await film.hold(0.6);
        await film.tap(find.text('Taskiem').first, then: 1.0);
        await film.settle();
        await film.hold(0.8);
        return film;
      });
      expect(w.unexpected, isEmpty);
      expect(w.script, isEmpty);
    }, skip: !filming, timeout: _long);
  }

  const save = [('yes', 'Save'), ('mine', 'Keep it to myself'), ('cancel', 'Cancel')];

  one('ad-knows-make', (t, w, open) async {
    w.script.addAll([
      Turn('save ade: 08031234567, ade@oluwaseun.example', [
        says('You already have @ade. Save this too and group them under @ade?\n\nAde\nPhone: +2348031234567\nEmail: ade@oluwaseun.example\n\nIt goes in Bisi’s Bakes’s saved things. Each keeps its own name too.', buttons: save),
      ]),
      Turn('Save', [says('Grouped under @ade: @ade-gtb (GTB), @ade-opay (Opay), @ade-mtn (MTN). Type @ade to see them; "send 20k to @ade" pays its main account.')], reply: 'yes'),
      Turn('save ade: 12 Allen Avenue, Ikeja', [
        says('You already have @ade. Save this too and group them under @ade?\n\nAde\nAddress: 12 Allen Avenue\nArea: Ikeja\n\nIt goes in Bisi’s Bakes’s saved things. Each keeps its own name too.', buttons: save),
      ]),
      Turn('Save', [says('Grouped under @ade: @ade-gtb (GTB), @ade-opay (Opay), @ade-mtn (MTN), @ade-ade (Ade). Type @ade to see them; "send 20k to @ade" pays its main account.')], reply: 'yes'),
    ]);
    final film = await open();
    await say(t, film, 'save ade: 08031234567, ade@oluwaseun.example');
    film.say('save');
    await film.tap(find.text('Save').last, then: 0.8);
    await film.settle();
    await film.hold(1.4);
    await say(t, film, 'save ade: 12 Allen Avenue, Ikeja');
    film.say('save');
    await film.tap(find.text('Save').last, then: 0.8);
    await film.settle();
    await film.hold(2.0);
    await film.finish();
  });

  one('ad-knows-money', (t, w, open) async {
    final p = {
      ...bisiPayment('p1', payee: 'Ade', name: 'ADE OLUWASEUN', bank: 'Guaranty Trust Bank', account: '••5432', kobo: 2000000, purpose: 'other', savedId: 'b-ade-gtb'),
      'purpose_note': 'groceries',
      'smart': {'id': 'b-ade', 'name': 'ade', 'label': 'GTB'},
    };
    w.pay('p1', p);
    w.paidAs['p1'] = {...p, 'status': 'paid', 'fee_kobo': 2500};
    w.script.addAll([
      Turn('send 20k to @ade for groceries', [
        says('Which account for @ade?\n1. GTB: GTBank ••5432\n2. Opay: OPay ••4567\n\nReply with the number, the bank or the last digits.'),
      ]),
      Turn('gtb', [payCard('Ready to pay ₦20,000 to Ade (ADE OLUWASEUN), Guaranty Trust Bank ••5432, for groceries.\nThe fee shows after paying.', 'p1')]),
    ]);
    final film = await open();
    await say(t, film, 'send 20k to @ade| for groceries', wait: 2.2);
    await say(t, film, 'gtb', perKey: 0.1);
    await payUp(t, film, '₦20,000');
    await film.finish();
  });

  one('ad-knows-airtime', (t, w, open) async {
    Map<String, dynamic> a(String status) => billPayment('a1', category: 'airtime', biller: 'MTN', billerId: 'mtn', kobo: 50000, customer: '••4567', status: status);
    w.pay('a1', a('prepared'));
    w.paidAs['a1'] = {...a('paid'), 'fee_kobo': 0};
    w.script.add(Turn('recharge N500 MTN airtime to @ade', [payCard('Ready to buy ₦500 MTN airtime for @ade: MTN ••4567.\nBalance after: ₦249,500.', 'a1')]));
    final film = await open();
    await say(t, film, 'recharge N500 MTN airtime to @ade|');
    await payUp(t, film, '₦500');
    await film.finish();
  });

  one('ad-knows-rice', (t, w, open) async {
    w.script.addAll([
      Turn('buy 2 bags of rice from @Mama Nkechi Foods, deliver to @ade', [
        says(
          'Order P-W4T36M from *Mama Nkechi Foods*: 2 bags Rice, ₦144,000. Send it to them?\nDelivered to @ade-ade: 12 Allen Avenue, Ikeja.\n\nReply *yes* to go ahead, or *cancel*.',
          buttons: [('yes', 'Yes'), ('cancel', 'Cancel')],
        ),
      ]),
      Turn('Yes', [says('Sent P-W4T36M to Mama Nkechi Foods. You are told when they confirm.')], reply: 'yes'),
    ]);
    final film = await open();
    await say(t, film, 'buy 2 bags of rice from @mama|, deliver to @ade|');
    film.say('yes');
    await film.tap(find.text('Yes').last, then: 0.8);
    await film.settle();
    await film.hold(2.4);
    await film.finish();
  });

  one('ad-knows-invoice', (t, w, open) async {
    w.script.addAll([
      Turn('invoice @ade 50k for cleaning services', [
        says('Send Ade (a•••@oluwaseun.example) an invoice for ₦50,000: cleaning services?', buttons: [('yes', 'Yes, run it'), ('cancel', 'Cancel')]),
      ]),
      Turn('Yes, run it', [says('Sent INV-0015 to Ade for ₦50,000. You can see it under Invoices in the web app.')], reply: 'yes'),
    ]);
    final film = await open();
    await say(t, film, 'invoice @ade| 50k for cleaning services');
    film.say('yes');
    await film.tap(find.text('Yes, run it'), then: 0.8);
    await film.settle();
    await film.hold(2.4);
    await film.finish();
  });
}
