// A film of a price list for resellers (Food, "Sell to businesses"): Ada
// prices the Party pack, 10 plates on the list shared with Rivers Foods
// Ltd, with a lower price from 10 packs, then sets the product's lowest price that staff
// cannot go below. Reached as a person does: the chat's tools (Open tools),
// the Price lists tile, then the tools again, Products and the product's form.
// Adapted from film_gadgets_price_list_test.dart (on the current app). Skipped unless VIDEO_DIR is set:
//
//   VIDEO_DIR=/tmp/films flutter test test/film_food_price_list_test.dart
//   python3 video/phone/compose.py --frames /tmp/films/food-price-list --out food-price-list.mp4 --captions

import 'dart:convert';

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:taskiem/api/api.g.dart' show Me;
import 'package:taskiem/chat/chats.dart';
import 'package:taskiem/chat/taskiem.dart';
import 'package:taskiem/kit/forms.dart' show TkMoneyField;
import 'package:taskiem/kit/sheet.dart' show TkSheet;
import 'package:taskiem/main.dart';
import 'package:taskiem/theme/theme.dart';

import 'film.dart';
import 'support.dart';

http.Response _ok(Object body) => http.Response.bytes(utf8.encode(jsonEncode(body)), 200, headers: {'content-type': 'application/json; charset=utf-8'});

Map<String, dynamic> _adaJson(Fixture f) {
  final me = Map<String, dynamic>.from(f.json('/v1/me'));
  me['tenant_name'] = 'Ada’s Kitchen';
  me['user'] = {...(me['user'] as Map<String, dynamic>), 'name': 'Ada Obi', 'email': 'ada@adaskitchen.test'};
  return me;
}

void main() {
  setUpAll(loadFonts);

  testWidgets('film: food price list', (t) async {
    final f = Fixture('chat-tools');
    final pack = <String, dynamic>{'id': 'pack', 'name': 'Party pack, 10 plates', 'category': 'Party packs', 'available': true, 'stock': 40, 'unit': 'pack', 'price_kobo': 4800000};
    final items = <Map<String, dynamic>>[
      pack,
      {'id': 'zobo', 'name': 'Zobo, 1 litre', 'category': 'Drinks', 'available': true, 'stock': 30, 'unit': 'bottle', 'price_kobo': 150000},
      {'id': 'jollof', 'name': 'Jollof rice, one plate', 'category': 'Meals', 'available': true, 'stock': 60, 'unit': 'plate', 'price_kobo': 350000},
    ];
    // The stand-in server keeps what the list's Save sends, as the real one does.
    var listed = <dynamic>[
      {'item_id': 'pack', 'price_kobo': 4500000, 'min_quantity': 1, 'available': true, 'breaks': <Object>[]},
    ];
    final chats = ChatsData(
      f.auth(also: (req) async {
        if (req.method == 'GET') {
          switch (req.url.path) {
            case '/v1/me':
              return _ok(_adaJson(f));
            case '/v1/taskiem-chat':
              return _ok({'messages': <Object>[]});
            case '/v1/chat-alerts':
              return _ok({'alerts': <Object>[]});
            case '/v1/chat-refs':
              return _ok({'refs': <Object>[]});
            case '/v1/chat-briefing':
              return _ok({'ready': false, 'day': '2026-11-12', 'key': 'briefing:2026-11-12', 'put_off': true});
          }
        }
        final p = req.url.path;
        if (req.method == 'GET') {
          return switch (p) {
            '/v1/stock' => _ok({'keeps_stock': true, 'catalogue': 'products', 'low': 0, 'published': false, 'stuck': <Object>[], 'items': items}),
            '/v1/stock/stock-items' => _ok({'items': <Object>[]}),
            '/v1/storefront/catalogue' => _ok({'items': <Object>[], 'synced_at': null, 'error': null}),
            '/v1/price-lists' => _ok({
              'lists': [
                {
                  'id': 'PL1',
                  'name': 'Packs for businesses',
                  'links': ['K1'],
                  'items': listed,
                },
              ],
            }),
            '/v1/links' => _ok({
              'links': [
                {'id': 'K1', 'business': 'b-rivers', 'name': 'Rivers Foods Ltd', 'state': 'active', 'asked_by_us': false, 'role': 'both', 'requested_at': '2026-11-01T09:00:00Z', 'expires_at': '2027-01-01T09:00:00Z'},
                {'id': 'K2', 'business': 'b-eko', 'name': 'Eko Events Co.', 'state': 'active', 'asked_by_us': false, 'role': 'both', 'requested_at': '2026-11-01T09:00:00Z', 'expires_at': '2027-01-01T09:00:00Z'},
              ],
              'sent': <Object>[],
            }),
            '/v1/trade-floors' => _ok({'floors': <String, Object>{}, 'max_discount_pct': null}),
            _ => null,
          };
        }
        if (req.method == 'PUT' && p == '/v1/price-lists/PL1/items') listed = (jsonDecode(req.body) as Map<String, dynamic>)['items'] as List<dynamic>;
        return _ok({});
      }),
      now: () => f.at,
    );
    chats.auth.me = Me.fromJson(_adaJson(f));
    chats.load();
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: TaskiemScreen(data: TaskiemData(chats, follow: false))));
    for (var i = 0; i < 8; i++) {
      await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 60)));
      await t.pump();
    }
    await t.pumpAndSettle();

    final film = Film.start(t, 'food-price-list');
    Finder tile(String n) => find.bySemanticsLabel(RegExp('^$n, '));
    Future<void> load() async {
      for (var i = 0; i < 6; i++) {
        await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 40)));
        await t.pump();
      }
      await t.pump(const Duration(milliseconds: 600));
    }

    film.say("Ada shares a price list with Rivers Foods. She opens tools.", who: 'Ada · Ada’s Kitchen');
    await film.play(2.6);
    await film.tap(find.bySemanticsLabel('Open tools'), then: 1.0);
    await film.settle();

    film.say("She opens Price lists, then the list shared with Rivers Foods.");
    await film.hold(0.6);
    await film.tap(tile('Price lists'), then: 1.2);
    await load();
    await film.hold(1.2);
    await film.tap(find.bySemanticsLabel('Open price lists').first, then: 1.2);
    await load();
    await film.hold(0.8);
    await film.tap(find.bySemanticsLabel(RegExp('^Items of Packs')), then: 1.2);
    await load();

    film.say('Under Party pack, she taps Lower price for more.');
    final lower = find.text('+ Lower price for more');
    await t.ensureVisible(lower);
    await t.pump();
    await film.hold(1.6);
    await film.tap(lower, then: 0.8);
    final inSheet = find.descendant(of: find.byType(TkSheet).last, matching: find.byType(EditableText));
    film.say('From 10 packs, the price is ₦43,000 each.');
    await film.tap(inSheet.at(2), then: 0.2);
    await film.keyboard(true);
    await film.type(inSheet.at(2), '10');
    await film.tap(inSheet.at(3), then: 0.2);
    await film.type(inSheet.at(3), '43000');
    await film.hold(0.8);
    await film.keyboard(false);
    film.say('She taps Save. The lower price is kept on the list.');
    final save = find.descendant(of: find.byType(TkSheet).last, matching: find.bySemanticsLabel('Save'));
    await film.hold(0.6);
    await film.tap(save, then: 1.2);
    await load();
    await film.hold(1.0);
    film.say('She opens the list again. From 10 packs, the price is lower.');
    await film.tap(find.bySemanticsLabel(RegExp('^Items of Packs')), then: 1.2);
    await load();
    await film.hold(2.6);

    // Next, the product itself: its lowest price, from Products in the tools.
    await film.tap(find.bySemanticsLabel('Close').last, then: 0.6);
    await film.settle();
    await film.tap(find.bySemanticsLabel('Back').first, then: 0.6);
    await film.settle();
    await film.tap(find.bySemanticsLabel('Back').first, then: 0.6);
    await film.settle();
    film.say('Next she opens Products, then the Party pack.');
    await film.hold(0.8);
    await film.tap(tile('Products'), then: 1.2);
    await film.settle();
    await film.hold(0.6);
    await film.tap(find.text('Party pack, 10 plates'), then: 1.0);
    await film.settle();

    film.say('On the product, she sets a lowest price: ₦41,500 each.');
    final lowest = find.ancestor(of: find.text('Lowest price'), matching: find.byType(TkMoneyField)).first;
    await t.ensureVisible(lowest);
    await t.pump();
    await film.hold(1.2);
    await film.tap(lowest, then: 0.2);
    await film.keyboard(true);
    await film.type(find.descendant(of: lowest, matching: find.byType(EditableText)), '41500');
    await film.hold(1.2);
    await film.keyboard(false);
    film.say('She taps Save changes. Staff like Tunde cannot go under it.');
    await film.hold(0.6);
    await film.tap(find.text('Save changes'), then: 1.0);
    await film.settle();
    await film.hold(1.6);
    await film.finish();
  }, skip: !filming);
}
