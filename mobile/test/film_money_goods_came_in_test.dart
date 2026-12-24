// A film: goods came in (Money and stock, Episode 5), for Ada's Kitchen. Bayo Rice
// Mills delivered the order of 20 bags of rice; 18 came. Ada opens it from
// Stock's Orders to suppliers, says Not all came with 18, then records the payment
// she made by transfer. Set-up from purchases_page_test.dart (delivered: not all
// came; Supplies: a payment) and purchase_view_test.dart. Skipped unless VIDEO_DIR:
//
//   VIDEO_DIR=<out> flutter test test/film_money_goods_came_in_test.dart

import 'dart:convert';

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';

import 'film.dart';
import 'film_money_b5_world.dart';
import 'support.dart';

void main() {
  setUpAll(loadFonts);

  testWidgets('film: money goods came in', (t) async {
    final po = b5Purchase(
      id: 'P1',
      ref: 'PO-0013',
      supplier: 'Bayo Rice Mills',
      status: 'sent',
      linkId: 'L1',
      seller: 'delivered',
      lines: [b5Line('si-rice', 'Rice, 25kg bag', 20, 'bags', 3250000, delivered: 20)],
    );
    final items = <Map<String, Object?>>[
      b5Item('si-rice', 'Rice, 25kg bag', 4, 'bag', lowLevel: 10, cost: 3250000, supplier: 'Bayo Rice Mills'),
      b5Item('si-beans', 'Beans, 25kg bag', 18, 'bag', lowLevel: 6, cost: 3000000),
    ];
    await b5Chat(t, (req, f) async {
      final p = req.url.path;
      final side = b5StockSide(req);
      if (side != null) return side;
      if (req.method == 'GET') {
        if (p == '/v1/stock') {
          return b5Ok({
            'keeps_stock': true,
            'catalogue': 'products',
            'low': 0,
            'items': [
              for (final i in items) {'id': i['id'], 'name': i['name'], 'available': true, 'stock': i['count'], 'unit': i['unit'], 'reorder_level': i['low_level']},
            ],
          });
        }
        if (p == '/v1/stock/stock-items') return b5Ok({'keeps_stock': true, 'value_kobo': 31000000, 'low': 0, 'items': items});
        if (p == '/v1/stock/purchases') return b5Ok({'purchases': [po]});
        if (p == '/v1/stock/purchases/P1') return b5Ok({'purchase': po});
        if (p == '/v1/stock/purchases/P1/deliver-to') return b5Ok({'address': '', 'phone': '', 'own': false});
        if (p == '/v1/item-links/L1') return b5Ok({'item_links': <Object>[]});
        return null;
      }
      if (p == '/v1/stock/purchases/P1/not-all-came') {
        final counts = ((jsonDecode(req.body) as Map)['counts'] as List).cast<int>();
        final cost = (po['lines'] as List).first['cost_kobo'] as int;
        (po['lines'] as List).first['received'] = counts.first;
        po['status'] = 'part_received';
        po['short_at'] = '2026-11-12T11:20:00Z';
        po['received_kobo'] = counts.first * cost;
        po['owed_kobo'] = counts.first * cost;
        return b5Ok({});
      }
      if (p == '/v1/stock/purchases/P1/pay') {
        po['paid_kobo'] = po['owed_kobo'];
        po['owed_kobo'] = 0;
        return b5Ok({});
      }
      return null;
    });

    final film = Film.start(t, 'money-goods-came-in');
    Finder tile(String n) => find.bySemanticsLabel(RegExp('^$n, '));
    film.say('Bayo’s rice has been delivered. Ada opens Stock to check it.', who: "Ada · Ada's Kitchen");
    await film.play(2.4);
    await film.tap(find.bySemanticsLabel('Open tools'), then: 1.0);
    await film.settle();
    await film.tap(tile('Stock'), then: 1.4);
    await film.settle();
    await film.tap(find.bySemanticsLabel('Open stock'), then: 1.4);
    await film.settle();
    film.say('Orders to suppliers shows one open order. She taps it.');
    await film.hold(1.8);
    await film.tap(find.text('Orders to suppliers'), then: 1.4);
    await film.settle();
    film.say('PO-0013 is from Bayo Rice Mills: 20 bags, ₦650,000. Goods came in.');
    await film.hold(3.0);
    await film.tap(find.bySemanticsLabel('Goods came in on PO-0013'), then: 1.4);
    await film.settle();
    film.say('The order asks what came. Only 18 bags arrived: Not all came.');
    await film.hold(3.0);
    await film.tap(find.bySemanticsLabel('Not all came'), then: 1.2);
    await film.settle();
    final box = find.descendant(of: find.bySemanticsLabel(RegExp(r'^Rice, 25kg bag \(delivered 20\)')), matching: find.byType(EditableText));
    film.say('She types 18, then taps Record what came. Bayo is told.');
    await film.hold(1.0);
    await film.tap(box, then: 0.2);
    await film.keyboard(true);
    await t.enterText(box, '');
    await film.type(box, '18', perKey: 0.25);
    await film.keyboard(false);
    await film.hold(1.2);
    await film.tap(find.bySemanticsLabel('Record what came'), then: 1.0);
    await film.settle();
    await film.hold(2.4);
    film.say('Back on Supplies, the order is part received, with ₦585,000 owed.');
    await film.tap(find.bySemanticsLabel('Back to Supplies'), then: 1.4);
    await film.settle();
    await film.hold(2.4);
    final pay = find.bySemanticsLabel('Record a payment for PO-0013');
    await t.ensureVisible(pay);
    await t.pump();
    film.say('She paid Bayo by transfer, so she taps Record a payment.');
    await film.hold(1.4);
    await film.tap(pay, then: 1.4);
    await film.settle();
    film.say('The amount is filled and Transfer is chosen. Record the payment.');
    await film.hold(2.0);
    await film.tap(find.text('Transfer'), then: 0.8);
    await film.hold(1.0);
    await film.tap(find.bySemanticsLabel('Record the payment'), then: 1.0);
    await film.settle();
    film.say('The payment is recorded in her money record. Nothing is owed.');
    await film.hold(3.2);
    await film.finish();
    await t.pump(const Duration(seconds: 6));
  }, skip: !filming);
}
