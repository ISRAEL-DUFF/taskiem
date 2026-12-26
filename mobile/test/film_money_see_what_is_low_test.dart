// A film: see what is low (Money and stock, Episode 5), for Ada's Kitchen. Ada opens
// Stock from the chat's tools, sees rice and cooking oil running low, taps Order
// them, then Order on Supplies: each becomes a draft order to its supplier; she
// approves and sends the one to Bayo Rice Mills.
// Set-up from stock_page_test.dart and purchases_page_test.dart. Skipped unless VIDEO_DIR:
//
//   VIDEO_DIR=<out> flutter test test/film_money_see_what_is_low_test.dart

import 'dart:convert';

import 'package:flutter_test/flutter_test.dart';

import 'film.dart';
import 'film_money_b5_world.dart';
import 'support.dart';

void main() {
  setUpAll(loadFonts);

  testWidgets('film: money see what is low', (t) async {
    final drafts = <Map<String, dynamic>>[];
    final items = <Map<String, Object?>>[
      b5Item('si-rice', 'Rice, 25kg bag', 4, 'bag', low: true, lowLevel: 10, suggest: 20, cost: 3250000, supplier: 'Bayo Rice Mills', sold: [b5Sold('rice', 'Jollof rice')]),
      b5Item('si-oil', 'Cooking oil, 5 litres', 3, 'jerrycan', low: true, lowLevel: 6, suggest: 12, cost: 1250000, supplier: 'Surulere Oil Depot'),
      b5Item('si-beans', 'Beans, 25kg bag', 18, 'bag', lowLevel: 6, cost: 3000000),
      b5Item('si-gari', 'Gari, 25kg bag', 12, 'bag', lowLevel: 4, cost: 2000000),
    ];
    final chats = await b5Chat(t, (req, f) async {
      final p = req.url.path;
      final side = b5StockSide(req);
      if (side != null) return side;
      if (req.method == 'GET') {
        if (p == '/v1/stock') {
          return b5Ok({
            'keeps_stock': true,
            'catalogue': 'products',
            'low': 2,
            'items': [
              for (final i in items) {'id': i['id'], 'name': i['name'], 'available': true, 'stock': i['count'], 'unit': i['unit'], 'low': i['low'], 'reorder_level': i['low_level']},
            ],
          });
        }
        if (p == '/v1/stock/stock-items') return b5Ok({'keeps_stock': true, 'value_kobo': 29000000, 'low': 2, 'items': items});
        if (p == '/v1/stock/purchases') return b5Ok({'purchases': drafts});
        return null;
      }
      if (p == '/v1/stock/purchases/low') {
        drafts
          ..add(b5Purchase(id: 'P1', ref: 'PO-0014', supplier: 'Bayo Rice Mills', linkId: 'L1', lines: [b5Line('si-rice', 'Rice, 25kg bag', 20, 'bags', 3250000)]))
          ..add(b5Purchase(id: 'P2', ref: 'PO-0015', supplier: 'Surulere Oil Depot', lines: [b5Line('si-oil', 'Cooking oil, 5 litres', 12, 'jerrycans', 1250000)]));
        return b5Ok({'purchases': drafts, 'no_supplier': <String>[]});
      }
      final send = RegExp(r'^/v1/stock/purchases/(P\d)/send$').firstMatch(p);
      if (send != null) {
        final d = drafts.firstWhere((x) => x['id'] == send.group(1));
        d['status'] = 'sent';
        d['sent_at'] = '2026-11-12T11:12:00Z';
        return b5Ok({});
      }
      return null;
    });
    expect(chats.auth.me, isNotNull);

    final film = Film.start(t, 'money-see-what-is-low');
    Finder tile(String n) => find.bySemanticsLabel(RegExp('^$n, '));
    film.say('Ada opens Taskiem to see what is running low in her kitchen.', who: "Ada · Ada's Kitchen");
    await film.play(2.6);
    await film.tap(find.bySemanticsLabel('Open tools'), then: 1.0);
    await film.settle();
    film.say('She taps Stock. Rice and cooking oil show first, marked low.');
    await film.hold(1.2);
    await film.tap(tile('Stock'), then: 1.4);
    await film.settle();
    await film.hold(2.0);
    film.say('Open stock takes her to the whole page.');
    await film.tap(find.bySemanticsLabel('Open stock'), then: 1.4);
    await film.settle();
    await film.hold(1.6);
    film.say('Under Needs a look, it says Low: order 2. She taps it.');
    await film.hold(1.6);
    await film.tap(find.bySemanticsLabel(RegExp('^Low on stock')), then: 1.4);
    await film.settle();
    film.say('Supplies says 2 items are low. Each becomes an order.');
    await film.hold(2.8);
    await film.tap(find.bySemanticsLabel('Order what is low'), then: 1.2);
    await film.settle();
    await film.hold(0.6);
    film.say('Two drafts appear, one to each supplier, ready to approve.');
    await film.hold(3.0);
    final approve = find.bySemanticsLabel('Approve and send PO-0014');
    await t.ensureVisible(approve);
    await t.pump();
    film.say('She taps Approve and send on the order to Bayo Rice Mills.');
    await film.hold(1.6);
    await film.tap(approve, then: 1.0);
    await film.settle();
    film.say('PO-0014 goes to Bayo. The oil draft waits for her.');
    await film.hold(3.0);
    await film.finish();
    await t.pump(const Duration(seconds: 6));
    jsonEncode(drafts);
  }, skip: !filming);
}
