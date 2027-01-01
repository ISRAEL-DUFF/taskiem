// The Price lists screen (M6 part R; web PriceLists.tsx): lists made,
// their items priced with lower prices for more, shared, deleted after
// yes; the staff discount limit.

import 'dart:convert';

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:taskiem/chat/chats.dart';
import 'package:taskiem/chat/price_lists_page.dart';
import 'package:taskiem/kit/sheet.dart' show TkSheet;
import 'package:taskiem/main.dart';
import 'package:taskiem/theme/theme.dart';

import 'looks.dart';
import 'support.dart';

void main() {
  setUpAll(loadFonts);

  test('quantity prices: each for more, each cheaper', () {
    expect(breaksProblem(1, 4000, [(qty: 10, price: 3900), (qty: 50, price: 3800)]), '');
    expect(breaksProblem(5, 4000, [(qty: 5, price: 3900)]), 'Each quantity is more than the one before it.');
    expect(breaksProblem(1, 4000, [(qty: 10, price: 4000)]), 'Each price is lower than the one before it.');
  });

  Future<List<String>> open(WidgetTester t, {bool riceShown = true}) async {
    t.view.physicalSize = const Size(390, 3000);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
    final f = Fixture('chats');
    final sent = <String>[];
    http.Response ok(Object body) => http.Response(jsonEncode(body), 200, headers: {'content-type': 'application/json'});
    final chats = ChatsData(
      f.auth(also: (req) async {
        final p = req.url.path;
        if (req.method == 'GET') {
          return switch (p) {
            '/v1/price-lists' => ok({
              'lists': [
                {
                  'id': 'PL1',
                  'name': 'Trade',
                  'links': ['K1'],
                  'items': [
                    {'item_id': 'rice', 'price_kobo': 4000000, 'min_quantity': 1, 'available': true},
                  ],
                },
              ],
            }),
            '/v1/links' => ok({
              'links': [
                {'id': 'K1', 'name': 'Rivers Foods', 'state': 'active'},
                {'id': 'K2', 'name': 'Eko Events', 'state': 'active'},
              ],
            }),
            '/v1/stock' => ok({
              'keeps_stock': true,
              'items': [
                {'id': 'rice', 'name': 'Rice', 'unit': 'bag', 'available': riceShown, 'stock': 9, 'price_kobo': 4500000},
                {'id': 'beans', 'name': 'Beans', 'unit': 'bag', 'available': true, 'stock': 3, 'price_kobo': 3000000},
              ],
            }),
            '/v1/trade-floors' => ok({'floors': <String, Object>{}, 'max_discount_pct': null}),
            _ => null,
          };
        }
        sent.add('${req.method} $p ${req.body}');
        return ok({});
      }),
      now: () => f.at,
    );
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: PriceListsPage(auth: chats.auth)));
    await settle(t);
    return sent;
  }

  testWidgets('a list’s items: one added, a lower price for more', (t) async {
    final sent = await open(t);
    expect(find.text('1 item · shared with Rivers Foods'), findsOneWidget);
    await looks(t, 'price-lists');
    await t.tap(find.bySemanticsLabel(RegExp('^Items of Trade')));
    await settle(t);
    await t.tap(find.text('Beans bag'));
    await t.pump();
    await t.tap(find.bySemanticsLabel('Add a lower price for more of Rice'));
    await t.pump();
    // As drawn: a sheet, Cancel and Save at its foot.
    expect(find.text('Items of Trade'), findsOneWidget);
    final inModal = find.descendant(of: find.byType(TkSheet), matching: find.byType(EditableText));
    // Rice: price, at least, from, its price; then Beans: price, at least.
    await t.enterText(inModal.at(2), '10');
    await t.enterText(inModal.at(3), '38,000');
    await t.pump();
    await looks(t, 'price-list-items');
    await t.tap(find.descendant(of: find.byType(TkSheet), matching: find.bySemanticsLabel('Save')));
    await settle(t);
    expect(
      sent.single,
      'PUT /v1/price-lists/PL1/items {"items":[{"item_id":"rice","price_kobo":4000000,"min_quantity":1,"available":true,"breaks":[{"min_quantity":10,"price_kobo":3800000}]},'
      '{"item_id":"beans","price_kobo":3000000,"min_quantity":1,"available":true,"breaks":[]}]}',
    );
    await t.pump(const Duration(seconds: 5));
  });

  test('until when their own price lasts', () {
    // The year shows once it is another year's day.
    expect(keptWords({'overridden': true, 'kept_until': '2026-11-20T09:00:00Z'}), matches(RegExp(r'^Until 20 Nov( 2026)?, then the list’s\. Another price here stays until you change it\.$')));
    expect(keptWords({'overridden': true}), '');
  });

  testWidgets('something hidden from the shop: said on the list that holds it', (t) async {
    await open(t, riceShown: false);
    await t.tap(find.bySemanticsLabel(RegExp('^Items of Trade')));
    await settle(t);
    expect(find.text(hiddenWords), findsOneWidget);
    await looks(t, 'price-list-hidden');
  });

  testWidgets('shared with one more; a new list made; the discount limit', (t) async {
    final sent = await open(t);
    await t.tap(find.bySemanticsLabel('Share Trade'));
    await settle(t);
    await t.tap(find.text('Eko Events'));
    await t.pump();
    await looks(t, 'price-list-share');
    await t.tap(find.descendant(of: find.byType(TkSheet), matching: find.bySemanticsLabel('Save')));
    await settle(t);
    expect(sent.single, 'PUT /v1/price-lists/PL1/links {"links":["K1","K2"]}');
    sent.clear();
    // A new list: its row opens a sheet for the name (the review).
    await t.tap(find.text('New price list'));
    await settle(t);
    await t.enterText(find.descendant(of: find.byType(TkSheet), matching: find.byType(EditableText)), 'VIP');
    await t.pump();
    await t.tap(find.descendant(of: find.byType(TkSheet), matching: find.text('Make')));
    await settle(t);
    expect(sent.single, 'POST /v1/price-lists {"name":"VIP"}');
    sent.clear();
    // The discount: its row says it, its sheet changes it.
    expect(find.textContaining('No limit · '), findsOneWidget);
    await t.ensureVisible(find.text('Largest discount staff can agree'));
    await t.tap(find.text('Largest discount staff can agree'));
    await settle(t);
    expect(find.textContaining('Buyers can offer their own price'), findsOneWidget);
    await t.enterText(find.descendant(of: find.byType(TkSheet), matching: find.byType(EditableText)), '95');
    await t.pump();
    expect(find.text('A whole number from 1 to 90.'), findsOneWidget);
    await t.enterText(find.descendant(of: find.byType(TkSheet), matching: find.byType(EditableText)), '10');
    await t.pump();
    await t.tap(find.descendant(of: find.byType(TkSheet), matching: find.text('Save')));
    await settle(t);
    expect(sent.single, 'PUT /v1/trade-floors {"set_discount":true,"max_discount_pct":10}');
    await t.pump(const Duration(seconds: 5));
  });
}

Future<void> settle(WidgetTester t) async {
  for (var i = 0; i < 6; i++) {
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 40)));
    await t.pump();
  }
  await t.pumpAndSettle();
}
