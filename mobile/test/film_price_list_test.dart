// A film of a price list for businesses (Fashion, "Sell to businesses"):
// Zainab prices Staff uniforms on the list shared with Ada's Kitchen, with a
// lower price from 50, then sets the product's lowest price that staff cannot
// go below. Reached as a person does: the chat's tools (Open tools), the
// Price lists tile, then the tools again, Products and the product's form.
// Set-up from film_put_goods_in_test.dart (the chat and its tools),
// price_lists_page_test.dart and product_form_test.dart. Skipped unless
// VIDEO_DIR is set:
//
//   VIDEO_DIR=/tmp/films flutter test test/film_price_list_test.dart
//   python3 video/phone/compose.py --frames /tmp/films/price-list --out price-list.mp4 --captions

import 'dart:convert';

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:taskiem/chat/chats.dart';
import 'package:taskiem/chat/taskiem.dart';
import 'package:taskiem/kit/forms.dart' show TkMoneyField;
import 'package:taskiem/kit/sheet.dart' show TkSheet;
import 'package:taskiem/main.dart';
import 'package:taskiem/theme/theme.dart';

import 'film.dart';
import 'film_zuri_shop_world.dart';
import 'support.dart';

void main() {
  setUpAll(loadFonts);

  testWidgets('film: a price list', (t) async {
    final f = Fixture('chat-tools');
    final uniform = <String, dynamic>{'id': 'uniform', 'name': 'Staff uniform', 'category': 'Uniforms', 'available': true, 'stock': 120, 'unit': 'set', 'price_kobo': 2000000};
    final items = <Map<String, dynamic>>[
      uniform,
      {'id': 'apron', 'name': 'Apron', 'category': 'Uniforms', 'available': true, 'stock': 40, 'unit': 'piece', 'price_kobo': 500000},
      {'id': 'k3', 'name': 'Wrap dress', 'category': 'Dresses', 'available': true, 'stock': 3, 'unit': 'piece', 'price_kobo': 3200000},
    ];
    // The stand-in server keeps what the list's Save sends, as the real one does.
    var listed = <dynamic>[
      {'item_id': 'uniform', 'price_kobo': 1800000, 'min_quantity': 1, 'available': true, 'breaks': <Object>[]},
    ];
    final chats = ChatsData(
      f.auth(also: (req) async {
        final base = zuriBase(req, f);
        if (base != null) return base;
        final p = req.url.path;
        if (req.method == 'GET') {
          return switch (p) {
            '/v1/stock' => okJson({'keeps_stock': true, 'catalogue': 'products', 'low': 0, 'published': false, 'stuck': <Object>[], 'items': items}),
            '/v1/stock/stock-items' => okJson({'items': <Object>[]}),
            '/v1/storefront/catalogue' => okJson({'items': <Object>[], 'synced_at': null, 'error': null}),
            '/v1/price-lists' => okJson({
              'lists': [
                {
                  'id': 'PL1',
                  'name': 'Uniforms for businesses',
                  'links': ['K1'],
                  'items': listed,
                },
              ],
            }),
            '/v1/links' => okJson({
              'links': [
                {'id': 'K1', 'business': 'b-ada', 'name': "Ada's Kitchen", 'state': 'active', 'asked_by_us': false, 'role': 'both', 'requested_at': '2026-11-01T09:00:00Z', 'expires_at': '2027-01-01T09:00:00Z'},
                {'id': 'K2', 'business': 'b-island', 'name': 'Island Caterers', 'state': 'active', 'asked_by_us': false, 'role': 'both', 'requested_at': '2026-11-01T09:00:00Z', 'expires_at': '2027-01-01T09:00:00Z'},
              ],
              'sent': <Object>[],
            }),
            '/v1/trade-floors' => okJson({'floors': <String, Object>{}, 'max_discount_pct': null}),
            _ => null,
          };
        }
        if (req.method == 'PUT' && p == '/v1/price-lists/PL1/items') listed = (jsonDecode(req.body) as Map<String, dynamic>)['items'] as List<dynamic>;
        return okJson({});
      }),
      now: () => f.at,
    );
    zuriMe(chats.auth, f);
    chats.load();
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: TaskiemScreen(data: TaskiemData(chats, follow: false))));
    for (var i = 0; i < 8; i++) {
      await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 60)));
      await t.pump();
    }
    await t.pumpAndSettle();

    final film = Film.start(t, 'price-list');
    Finder tile(String n) => find.bySemanticsLabel(RegExp('^$n, '));
    Future<void> load() async {
      for (var i = 0; i < 6; i++) {
        await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 40)));
        await t.pump();
      }
      await t.pump(const Duration(milliseconds: 600));
    }

    film.say("Zainab shares a price list with Ada's Kitchen. She opens the tools.", who: 'Zainab · Zuri Atelier');
    await film.play(2.6);
    await film.tap(find.bySemanticsLabel('Open tools'), then: 1.0);
    await film.settle();

    film.say("She opens Price lists, then the list shared with Ada's Kitchen.");
    await film.hold(0.6);
    await film.tap(tile('Price lists'), then: 1.2);
    await load();
    await film.hold(1.2);
    await film.tap(find.bySemanticsLabel('Open price lists').first, then: 1.2);
    await load();
    await film.hold(0.8);
    await film.tap(find.bySemanticsLabel(RegExp('^Items of Uniforms')), then: 1.2);
    await load();

    film.say('Under Staff uniform, she taps Lower price for more.');
    final lower = find.text('+ Lower price for more');
    await t.ensureVisible(lower);
    await t.pump();
    await film.hold(1.6);
    await film.tap(lower, then: 0.8);
    final inSheet = find.descendant(of: find.byType(TkSheet).last, matching: find.byType(EditableText));
    film.say('From 50 uniforms, the price is ₦16,000 each.');
    await film.tap(inSheet.at(2), then: 0.2);
    await film.keyboard(true);
    await film.type(inSheet.at(2), '50');
    await film.tap(inSheet.at(3), then: 0.2);
    await film.type(inSheet.at(3), '16000');
    await film.hold(0.8);
    await film.keyboard(false);
    film.say('She taps Save. The lower price is kept on the list.');
    final save = find.descendant(of: find.byType(TkSheet).last, matching: find.bySemanticsLabel('Save'));
    await film.hold(0.6);
    await film.tap(save, then: 1.2);
    await load();
    await film.hold(1.0);
    film.say('She opens the list again. From 50, the price is lower.');
    await film.tap(find.bySemanticsLabel(RegExp('^Items of Uniforms')), then: 1.2);
    await load();
    await film.hold(2.6);

    // Next, the product itself: its lowest price, from Products in the tools.
    await film.tap(find.bySemanticsLabel('Close').last, then: 0.6);
    await film.settle();
    await film.tap(find.bySemanticsLabel('Back').first, then: 0.6);
    await film.settle();
    await film.tap(find.bySemanticsLabel('Back').first, then: 0.6);
    await film.settle();
    film.say('Next she opens Products, then the Staff uniform.');
    await film.hold(0.8);
    await film.tap(tile('Products'), then: 1.2);
    await film.settle();
    await film.hold(0.6);
    await film.tap(find.text('Staff uniform'), then: 1.0);
    await film.settle();

    film.say('On the product, she sets a lowest price: ₦15,000 each.');
    final lowest = find.ancestor(of: find.text('Lowest price'), matching: find.byType(TkMoneyField)).first;
    await t.ensureVisible(lowest);
    await t.pump();
    await film.hold(1.2);
    await film.tap(lowest, then: 0.2);
    await film.keyboard(true);
    await film.type(find.descendant(of: lowest, matching: find.byType(EditableText)), '15000');
    await film.hold(1.2);
    await film.keyboard(false);
    film.say('She taps Save changes. Staff like Dami cannot go under it.');
    await film.hold(0.6);
    await film.tap(find.text('Save changes'), then: 1.0);
    await film.settle();
    await film.hold(1.6);
    await film.finish();
  }, skip: !filming);
}
