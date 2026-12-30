// A film: products and prices (Money and stock, Episode 5), for Ada's Kitchen. Ada opens
// Products from the chat's tools, then the page's menu: Hide or show products (the
// party pack switched off, then Undo), and Change a price (the party pack, ₦48,000
// to ₦52,000). Set-up from products_page_test.dart (hide or show: a switch on each
// row with Undo; change a price) and tools_panel_test.dart. Skipped unless VIDEO_DIR:
//
//   VIDEO_DIR=<out> flutter test test/film_money_products_and_prices_test.dart

import 'dart:convert';

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:taskiem/kit/forms.dart' show TkSwitch;

import 'film.dart';
import 'film_money_b5_world.dart';
import 'support.dart';

void main() {
  setUpAll(loadFonts);

  testWidgets('film: money products and prices', (t) async {
    Map<String, Object?> it(String id, String name, int price, String cat, String unit) => {'id': id, 'name': name, 'price_kobo': price, 'available': true, 'category': cat, 'stock': null, 'unit': unit, 'low': false};
    final items = <Map<String, Object?>>[
      it('jollof', 'Jollof rice', 350000, 'Food', 'plate'),
      it('fried', 'Fried rice and turkey', 420000, 'Food', 'plate'),
      it('moi', 'Moi moi', 80000, 'Food', 'wrap'),
      it('chapman', 'Chapman', 120000, 'Drinks', 'glass'),
      it('party', 'Party pack, 10 plates', 4800000, 'Party packs', 'pack'),
    ];
    await b5Chat(t, (req, f) async {
      final p = req.url.path;
      if (req.method == 'GET') {
        if (p == '/v1/stock') return b5Ok({'keeps_stock': true, 'catalogue': 'products', 'low': 0, 'published': false, 'stuck': <Object>[], 'items': items});
        if (p == '/v1/stock/stock-items') return b5Ok({'items': <Object>[]});
        if (p == '/v1/storefront/catalogue') return b5Ok({'items': <Object>[], 'synced_at': null, 'error': null});
        if (p == '/v1/price-lists') return b5Ok({'lists': <Object>[]});
        return null;
      }
      final m = RegExp(r'^/v1/stock/items/([^/]+)$').firstMatch(p);
      if (req.method == 'PATCH' && m != null) {
        final body = jsonDecode(req.body) as Map<String, dynamic>;
        final row = items.firstWhere((x) => x['id'] == m.group(1));
        row.addAll(body.cast<String, Object?>());
        return b5Ok({'item': row});
      }
      return null;
    });

    final film = Film.start(t, 'money-products-and-prices');
    Finder tile(String n) => find.bySemanticsLabel(RegExp('^$n, '));
    final scroller = find.byType(Scrollable);
    film.say('Ada opens Taskiem to look after her products and prices.', who: "Ada · Ada's Kitchen");
    await film.play(2.4);
    await film.tap(find.bySemanticsLabel('Open tools'), then: 1.0);
    await film.settle();
    film.say('She taps Products, then Open products at the end of the list.');
    await film.hold(1.2);
    await film.tap(tile('Products'), then: 1.4);
    await film.settle();
    await film.hold(1.6);
    final more = find.text('Open products');
    await t.ensureVisible(more);
    await t.pump();
    await film.tap(more, then: 1.4);
    await film.settle();
    film.say('The Products page lists everything in categories. She taps More.');
    await film.hold(2.4);
    await film.tap(find.bySemanticsLabel('More'), then: 1.0);
    await film.settle();
    film.say('Hide or show products lets her switch a product off the page.');
    await film.hold(1.8);
    await film.tap(find.text('Hide or show products'), then: 1.2);
    await film.settle();
    final search = find.byType(EditableText).first;
    film.say('She searches for party and finds the party pack.');
    await film.hold(0.8);
    await film.tap(search, then: 0.2);
    await film.keyboard(true, kind: 'text');
    await film.type(search, 'party', perKey: 0.2);
    await film.keyboard(false);
    await film.settle();
    await film.hold(1.2);
    final sw = find.byWidgetPredicate((w) => w is TkSwitch && w.label == 'Show Party pack, 10 plates on your page');
    film.say('The switch turns the party pack off. It is saved at once.');
    await film.hold(2.4);
    await film.tap(sw, then: 0.4);
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 60)));
    await t.pump();
    film.say('If that was a slip, Undo turns it back on.');
    await film.hold(1.2);
    await film.tap(find.text('Undo'), then: 1.0);
    await film.settle();
    await film.hold(1.6);
    film.say('Back on Products, More then Change a price.');
    await film.tap(find.bySemanticsLabel(RegExp('^Back')).first, then: 1.2);
    await film.settle();
    await film.tap(find.bySemanticsLabel('More'), then: 1.0);
    await film.settle();
    await film.hold(1.0);
    await film.tap(find.text('Change a price'), then: 1.2);
    await film.settle();
    await film.hold(1.0);
    film.say('She picks the party pack. Its price now is ₦48,000.');
    await film.tap(find.text('Party pack, 10 plates'), then: 1.2);
    await film.settle();
    await film.hold(2.4);
    final price = find.byType(EditableText).last;
    film.say('She types the new price, 52000. The button says the change.');
    await film.tap(price, then: 0.2);
    await film.keyboard(true);
    await film.type(price, '52000', perKey: 0.22);
    await film.keyboard(false);
    await film.hold(2.0);
    await film.tap(find.text('Change to ₦52,000'), then: 1.0);
    await film.settle();
    film.say('The party pack is now ₦52,000, on her menu at once.');
    await film.hold(3.2);
    await film.finish();
    await t.pump(const Duration(seconds: 6));
    scroller.evaluate();
  }, skip: !filming);
}
