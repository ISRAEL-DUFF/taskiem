// A film: count your stock (Money and stock, Episode 5), for Ada's Kitchen. Ada adds
// flour, something she uses and does not sell, then counts the shelf: 4 bags of rice
// should be there, 1 is, "rats". The count says what is missing; she sets the
// limit above which a missing count is a leak. Set-up from stock_page_test.dart
// ("Add something to count asks Do you sell it?", "counts and losses"). Skipped
// unless VIDEO_DIR:
//
//   VIDEO_DIR=<out> flutter test test/film_money_count_your_stock_test.dart

import 'dart:convert';

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:taskiem/chat/stock_items.dart' show AddToCountSheet;
import 'package:taskiem/kit/modal.dart' show TkModal;
import 'package:taskiem/chat/stock_page.dart' show StockPage;

import 'film.dart';
import 'film_money_b5_world.dart';
import 'support.dart';

void main() {
  setUpAll(loadFonts);

  testWidgets('film: money count your stock', (t) async {
    final items = <Map<String, Object?>>[
      b5Item('si-rice', 'Rice, 25kg bag', 4, 'bag', lowLevel: 2, cost: 3250000, supplier: 'Bayo Rice Mills', sold: [b5Sold('rice', 'Jollof rice')]),
      b5Item('si-beans', 'Beans, 25kg bag', 18, 'bag', lowLevel: 6, cost: 3000000),
    ];
    final counts = <Map<String, dynamic>>[];
    Map<String, dynamic>? shrink;
    Map<String, dynamic> stock() => {
      'keeps_stock': true,
      'catalogue': 'products',
      'low': 0,
      'items': [
        for (final i in items) {'id': i['id'], 'name': i['name'], 'available': true, 'stock': i['count'], 'unit': i['unit'], 'reorder_level': i['low_level'], if (i['material'] == true) 'material': true},
      ],
    };
    var limit = false;
    await b5Chat(t, (req, f) async {
      final p = req.url.path;
      if (req.method == 'GET') {
        if (p == '/v1/stock') return b5Ok(stock());
        if (p == '/v1/stock/stock-items') return b5Ok({'keeps_stock': true, 'value_kobo': 29000000, 'low': 0, 'items': items});
        if (p == '/v1/stock/purchases') return b5Ok({'purchases': <Object>[]});
        if (p == '/v1/stock/settings') return b5Ok({'settings': {'purchase_limit_kobo': null, 'count_limit_kobo': limit ? 1000000 : null}});
        return b5StockSide(req, counts: counts, shrink: shrink);
      }
      final body = req.body.isEmpty ? <String, dynamic>{} : jsonDecode(req.body) as Map<String, dynamic>;
      if (p == '/v1/stock/items') {
        items.add({...b5Item('si-flour', body['name'] as String, body['quantity'] as int, body['unit'] as String), 'material': true});
        return b5Ok({'item': {'id': 'si-flour'}});
      }
      if (p == '/v1/stock/counts') {
        final n = (body['lines'] as List).first as Map;
        items.firstWhere((i) => i['id'] == n['item_id'])['count'] = n['count'];
        counts.add({
          'id': 'K1',
          'reference': 'CT-0003',
          'lines': [{}],
          'full': false,
          'reason': body['reason'],
          'lost_kobo': 9750000,
          'by': 'Ada',
          'counted_at': '2026-11-12T11:30:00Z',
          'changed': 1,
        });
        shrink = {
          'from': '2026-11-01',
          'to': '2026-11-12',
          'received': 20,
          'sold': 13,
          'lost': 3,
          'lost_kobo': 9750000,
          'items': [
            {'item_id': 'si-rice', 'item': 'Rice, 25kg bag', 'received': 20, 'sold': 13, 'lost': 3, 'lost_kobo': 9750000},
          ],
        };
        return b5Ok({});
      }
      if (p == '/v1/stock/settings') {
        limit = true;
        return b5Ok({});
      }
      return null;
    });

    final film = Film.start(t, 'money-count-your-stock');
    Finder tile(String n) => find.bySemanticsLabel(RegExp('^$n, '));
    film.say('Ada opens Stock to add flour and count her shelf.', who: "Ada · Ada's Kitchen");
    await film.play(2.4);
    await film.tap(find.bySemanticsLabel('Open tools'), then: 1.0);
    await film.settle();
    await film.tap(tile('Stock'), then: 1.4);
    await film.settle();
    await film.tap(find.bySemanticsLabel('Open stock'), then: 1.4);
    await film.settle();
    film.say('She taps the plus, Add something to count, for the new flour.');
    await film.hold(1.8);
    await film.tap(find.bySemanticsLabel('Add something to count'), then: 1.2);
    await film.settle();
    final boxes = find.descendant(of: find.byType(AddToCountSheet), matching: find.byType(EditableText));
    film.say('She types Flour, 20 and kg: the name, how many, the unit.');
    await film.hold(0.8);
    await film.tap(boxes.at(0), then: 0.2);
    await film.keyboard(true, kind: 'text');
    await film.type(boxes.at(0), 'Flour', perKey: 0.12);
    await film.keyboard(false);
    await t.ensureVisible(boxes.at(1));
    await t.pump();
    await film.tap(boxes.at(1), then: 0.2);
    await film.keyboard(true);
    await film.type(boxes.at(1), '20', perKey: 0.2);
    await film.keyboard(false);
    await t.ensureVisible(boxes.at(2));
    await t.pump();
    await film.tap(boxes.at(2), then: 0.2);
    await film.keyboard(true, kind: 'text');
    await film.type(boxes.at(2), 'kg', perKey: 0.15);
    await film.keyboard(false);
    await film.hold(1.0);
    film.say('Do you sell it? Not flour: she taps No, I don’t.');
    await film.hold(1.6);
    await t.ensureVisible(find.text('No, I don’t'));
    await t.pump();
    await film.hold(0.4);
    await film.tap(find.text('No, I don’t'), then: 1.2);
    await t.ensureVisible(find.bySemanticsLabel('Add it'));
    await t.pump();
    await film.tap(find.bySemanticsLabel('Add it'), then: 1.0);
    await film.settle();
    film.say('Flour added. It is counted, but not for sale.');
    await film.hold(3.0);
    final count = find.text('Count the shelf');
    final scroller = find.descendant(of: find.byType(StockPage), matching: find.byType(Scrollable)).first;
    await t.scrollUntilVisible(count, 300, scrollable: scroller);
    await t.ensureVisible(count);
    await t.pump(const Duration(milliseconds: 400));
    await film.hold(0.6);
    film.say('Under Counts and losses, she taps Count the shelf.');
    await film.hold(1.8);
    await film.tap(count, then: 1.4);
    await film.settle();
    final cb = find.descendant(of: find.byType(TkModal), matching: find.byType(EditableText));
    film.say('Rice should be 4 bags. She counts 1: 3 fewer.');
    await film.hold(1.2);
    await film.tap(cb.at(0), then: 0.2);
    await film.keyboard(true);
    await film.type(cb.at(0), '1', perKey: 0.3);
    await film.hold(2.4);
    film.say('Why they differ: she types rats, then Record the count.');
    final why = cb.last;
    await film.tap(why, then: 0.2);
    await film.keyboard(true, kind: 'text');
    await film.type(why, 'rats', perKey: 0.18);
    await film.keyboard(false);
    await film.hold(1.2);
    await film.tap(find.bySemanticsLabel('Record the count'), then: 1.0);
    await film.settle();
    film.say('The month shows 3 bags lost, ₦97,500 at cost.');
    await film.hold(3.4);
    final box = find.descendant(of: find.bySemanticsLabel(RegExp('^A count missing more')), matching: find.byType(EditableText));
    await t.scrollUntilVisible(box, 200, scrollable: scroller);
    await t.pump();
    film.say('She sets the limit: over ₦10,000 missing is a leak.');
    await film.hold(1.6);
    await film.tap(box, then: 0.2);
    await film.keyboard(true);
    await film.type(box, '10000', perKey: 0.2);
    await film.keyboard(false);
    await film.hold(0.8);
    await film.tap(find.bySemanticsLabel('Save the limit'), then: 1.0);
    await film.settle();
    film.say('Save the limit. Any larger loss is flagged for her.');
    await film.hold(3.0);
    await film.finish();
    await t.pump(const Duration(seconds: 6));
  }, skip: !filming);
}
