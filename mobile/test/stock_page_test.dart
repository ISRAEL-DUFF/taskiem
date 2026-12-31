// The Stock screen (M6 part T; web StorefrontStock.tsx, lib/stock.ts):
// today's sales, what is low, each item, every change; a sale recorded,
// stock recorded with a reason, an item added and changed.

import 'dart:convert';

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:taskiem/chat/approve.dart' show TkTextBox;
import 'package:taskiem/chat/chats.dart';
import 'package:taskiem/chat/code_scanner.dart';
import 'package:taskiem/api/api.g.dart' show ListStockItemsResponse, Me;
import 'package:taskiem/chat/stock_items.dart';
import 'package:taskiem/chat/stock_page.dart';

import 'package:taskiem/kit/open_money.dart' show TkWrong;
import 'package:taskiem/kit/sheet.dart' show TkSheet;
import 'package:taskiem/main.dart';
import 'package:taskiem/theme/theme.dart';

import 'form_request_d2_test.dart' show StandInCamera;
import 'guidelines.dart';
import 'looks.dart';
import 'stock_items_fixture.dart';
import 'support.dart';

void main() {
  setUpAll(loadFonts);

  test('the stock at cost, short; the sales by the hour', () {
    expect(stockValue([
      {'stock': 4, 'cost_kobo': 850000},
      {'stock': 20},
      {'stock': -1, 'cost_kobo': 100},
    ]), 3400000);
    expect(compactNaira(124000000), '₦1.24M');
    expect(compactNaira(200000000), '₦2M');
    expect(compactNaira(86500000), '₦865k');
    expect(compactNaira(8650000), '₦86,500', reason: 'under ₦100,000, as it is');
    expect(compactNaira(950000), '₦9,500');
    final h = salesByHour([
      {'sold_at': '2026-11-12T09:00:00Z', 'amount_kobo': 1900000},
      {'sold_at': '2026-11-12T09:40:00Z', 'amount_kobo': 100000},
    ]);
    expect(h[10], 2000000, reason: '9:00 UTC is 10 am in Lagos');
    expect(h.where((x) => x > 0).length, 1);
  });

  test('the words for an item and a change', () {
    expect(plural('box'), 'boxes');
    expect(plural('battery'), 'batteries');
    expect(stockQuantity(1, 'carton'), '1 carton');
    expect(stockLine({'stock': null}), 'No count');
    expect(movementTitle({'item': 'Indomie', 'reason': 'received', 'change': 50}), 'Indomie +50');
    expect(movementTitle({'item': 'Rice', 'reason': 'count', 'set_to': 12}), 'Rice: counted 12');
    expect(movementSub({'item': 'Rice', 'reason': 'adjustment', 'note': 'spoilt', 'by_name': 'Ada Obi', 'created_at': '2026-11-12T09:00:00Z'}), endsWith(' · spoilt · by Ada Obi'));
  });

  test('what a stock item is sold as, in words; a product’s sizes under it', () {
    final rows = ListStockItemsResponse.fromJson(stockItems).items;
    String sub(String id) => stockItemSub(rows.firstWhere((r) => r.id == id));
    expect(sub('si-indomie'), 'Cost ₦8,500 · low at 10 · Dangote · order 46 cartons', reason: 'its own name not said again');
    expect(sub('si-malt'), 'Sold as Malt, pack of 6 (6 a sale)', reason: 'uses said when more than one; its own name not said again');
    expect(sub('si-nylon'), 'Not sold · low at 50');
    expect(soldAsLine(rows.firstWhere((r) => r.id == 'si-shirt-l')), 'Sold as Ankara shirt, L', reason: 'a size with its product');
    final grouped = stockRows(rows);
    expect([for (final x in grouped) x.item?.name ?? '${x.group!.name}: ${x.of.map((r) => r.name).join(', ')}'], [
      'Ankara shirt: Ankara shirt (L), Ankara shirt (M)',
      'Indomie',
      'Malt',
      'Nylon bags',
      'Rice',
    ]);
    expect([for (final r in rows) if (shows(StockShow.notSold, r)) r.name], ['Nylon bags']);
    expect(rows.where((r) => shows(StockShow.sold, r)).length, 5);
  });

  Future<List<String>> open(WidgetTester t, {Future<http.Response?> Function(http.Request req)? also, List<String>? perms}) async {
    await t.pumpWidget(const SizedBox());
    t.view.physicalSize = const Size(390, 4000);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
    final f = Fixture('chats');
    final sent = <String>[];
    http.Response ok(Object body) => http.Response(jsonEncode(body), 200, headers: {'content-type': 'application/json'});
    final chats = ChatsData(
      f.auth(also: (req) async {
        final p = req.url.path;
        final own = await also?.call(req);
        if (own != null) {
          if (req.method != 'GET') sent.add('${req.method} $p ${req.body}');
          return own;
        }
        if (req.method == 'GET') {
          if (p == '/v1/stock') {
            return ok({
              'keeps_stock': true,
              'catalogue': 'Products',
              'items': [
                {'id': 'indomie', 'name': 'Indomie', 'available': true, 'stock': 4, 'unit': 'carton', 'reorder_level': 10, 'low': true, 'price_kobo': 950000},
                {'id': 'rice', 'name': 'Rice', 'available': true, 'stock': 20, 'unit': 'bag'},
              ],
            });
          }
          if (p == '/v1/stock/stock-items') {
            sent.add('GET $p ${req.url.query}');
            return ok(stockItems);
          }
          if (p == '/v1/stock/sales') {
            return ok({
              'day': '2026-11-12',
              'total_kobo': 1900000,
              'by_how': {'cash': 1900000},
              'count': 1,
              'waiting': 0,
              'top': <Object>[],
              'unsold': [
                {'entry_id': 'E1', 'amount_kobo': 950000, 'channel': 'pos', 'at': '2026-11-12T10:00:00Z'},
              ],
              'sales': [
                {
                  'id': 'S1',
                  'reference': 'SL-1',
                  'lines': [
                    {'item': 'Indomie', 'quantity': 2, 'unit': 'carton'},
                  ],
                  'amount_kobo': 1900000,
                  'paid_how': 'cash',
                  'status': 'recorded',
                  'sold_at': '2026-11-12T09:00:00Z',
                },
              ],
            });
          }
          if (p == '/v1/stock/shrinkage') {
            return ok({
              'from': '2026-11-01',
              'to': '2026-11-12',
              'received': 40,
              'sold': 30,
              'lost': 3,
              'lost_kobo': 2550000,
              'items': [
                {'item_id': 'indomie', 'item': 'Indomie', 'received': 20, 'sold': 15, 'lost': 3, 'lost_kobo': 2550000},
              ],
            });
          }
          if (p == '/v1/stock/counts') {
            return ok({
              'counts': [
                {'id': 'K1', 'reference': 'CT-1', 'lines': [{}, {}], 'full': true, 'reason': 'rats', 'lost_kobo': 2550000, 'by': 'Ada', 'counted_at': '2026-11-10T09:00:00Z', 'changed': 1},
              ],
            });
          }
          if (p == '/v1/stock/settings') return ok({'settings': {'purchase_limit_kobo': null, 'count_limit_kobo': null}});
          if (p == '/v1/stock/movements') {
            sent.add('GET $p ${req.url.query}');
            return ok({
              'movements': [
                {'id': 'M1', 'item_id': 'rice', 'item': 'Rice', 'reason': 'received', 'status': 'done', 'change': 20, 'before': 0, 'after': 20, 'created_at': '2026-11-12T08:00:00Z'},
              ],
            });
          }
          return null;
        }
        sent.add('${req.method} $p ${req.body}');
        return ok({});
      }),
      now: () => f.at,
    );
    if (perms != null) chats.auth.me = Me.fromJson({...f.json('/v1/me'), 'permissions': perms});
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: StockPage(auth: chats.auth)));
    await settle(t);
    return sent;
  }

  testWidgets('what the page shows', (t) async {
    await open(t);
    await looks(t, 'stock');
    expect(find.text('₦19,000'), findsNWidgets(2), reason: 'today’s sales, and the sale');
    expect(find.text('1 sale'), findsOneWidget);
    expect(find.text('Cash ₦19,000'), findsOneWidget);
    expect(find.text('Terminal sales with no items'), findsOneWidget);
    expect(find.text('2 cartons Indomie'), findsOneWidget);
    expect(find.text('Running low'), findsOneWidget);
    expect(find.text('Low: order 2'), findsOneWidget, reason: 'the Low row: Indomie and a shirt’s L');
    expect(find.text('4 cartons'), findsNWidgets(2), reason: 'low, and among the items');
    expect(find.text('Rice +20'), findsOneWidget);
  });

  testWidgets('Add something to count only for someone who may change tables', (t) async {
    await open(t);
    expect(find.bySemanticsLabel('Add something to count'), findsOneWidget);
    await open(t, perms: const ['table.read', 'invoice.read']);
    expect(find.text('Running low'), findsOneWidget, reason: 'the page is still shown');
    expect(find.bySemanticsLabel('Add something to count'), findsNothing);
  });

  testWidgets('the stock items failing to load says so, not that nothing is low', (t) async {
    await open(t, also: (req) async => req.url.path == '/v1/stock/stock-items' ? http.Response('{"error":"Stock items could not be read"}', 500, headers: {'content-type': 'application/json'}) : null);
    expect(find.text('What you count did not load'), findsOneWidget);
    expect(find.text('None'), findsNothing, reason: 'no Low tile saying none');
    expect(find.text('nothing at its low level'), findsNothing);
    expect(find.text('Running low'), findsNothing);
    expect(find.text('Give what you count a low level, and it shows here when it runs low.'), findsNothing);
  });

  testWidgets('stock recorded: some spoilt, taken off, with why', (t) async {
    final sent = await open(t);
    sent.clear();
    // An item's row opens what can be done to it.
    await t.tap(find.text('Indomie').first);
    await t.pumpAndSettle();
    await sheetLooks(t, 'stock-item');
    await t.tap(find.bySemanticsLabel('Record stock'));
    await t.pumpAndSettle();
    await t.tap(find.text('Spoilt, lost or found'));
    await t.pump();
    final inSheet = find.descendant(of: find.byType(TkSheet), matching: find.byType(EditableText));
    await t.enterText(inSheet.at(0), '2');
    await t.enterText(inSheet.at(1), 'spoilt');
    await t.pump();
    expect(find.text('The count goes from 4 → 2 cartons'), findsOneWidget);
    await sheetLooks(t, 'stock-record');
    await t.tap(find.bySemanticsLabel('Take 2 cartons off'));
    await settle(t);
    expect(sent.first, 'POST /v1/stock/movements {"item_id":"indomie","reason":"adjustment","note":"spoilt","change":-2}');
    await t.pump(const Duration(seconds: 5));
  });

  testWidgets('a sale recorded: its items stepped, a price of its own, the amount as the items come to or typed', (t) async {
    final sent = await open(t);
    sent.clear();
    await t.tap(find.bySemanticsLabel('Record a sale'));
    await t.pumpAndSettle();
    Future<void> add(String item, String row) async {
      await t.tap(find.text(row));
      await t.pumpAndSettle();
      await t.tap(find.descendant(of: find.byType(TkSheet), matching: find.text(item)).last);
      await t.pumpAndSettle();
    }

    await add('Indomie', 'Choose an item');
    // The same one again is one more of it.
    await add('Indomie', 'Add another item');
    expect(find.bySemanticsLabel('Record ₦19,000'), findsOneWidget);
    await add('Rice', 'Add another item');
    expect(find.textContaining('Rice has no price'), findsOneWidget);
    await t.tap(find.bySemanticsLabel('Give the price of one Rice'));
    await t.pumpAndSettle();
    await t.enterText(find.descendant(of: find.byType(TkSheet), matching: find.byType(EditableText)).last, '2300');
    await t.pump();
    await t.tap(find.bySemanticsLabel('Use this price'));
    await t.pumpAndSettle();
    await t.tap(find.bySemanticsLabel('Transfer'));
    await t.pumpAndSettle();
    expect(find.textContaining('matched when the transfer comes in'), findsOneWidget);
    await sheetLooks(t, 'stock-sale');
    await t.tap(find.bySemanticsLabel('Record ₦21,300'));
    await settle(t);
    expect(
      sent.first,
      'POST /v1/stock/sales {"lines":[{"item_id":"indomie","quantity":2},{"item_id":"rice","quantity":1,"price_kobo":230000}],"paid_how":"transfer","note":""}',
    );
    await t.pump(const Duration(seconds: 5));
  });

  testWidgets('a sale: an amount typed is shown and is what is recorded; an item at a price of its own and at its usual one', (t) async {
    final sent = await open(t);
    await t.tap(find.bySemanticsLabel('Record a sale'));
    await t.pumpAndSettle();
    Future<void> add(String item, String row) async {
      await t.tap(find.text(row));
      await t.pumpAndSettle();
      await t.tap(find.descendant(of: find.byType(TkSheet), matching: find.text(item)).last);
      await t.pumpAndSettle();
    }

    await add('Rice', 'Choose an item');
    // No price yet: the amount is typed.
    await t.enterText(find.descendant(of: find.byType(TkSheet), matching: find.byWidgetPredicate((w) => w is TkTextBox && w.money)).last, '5000');
    await t.pump();
    await add('Indomie', 'Add another item');
    await t.tap(find.bySemanticsLabel('Give the price of one Rice'));
    await t.pumpAndSettle();
    await t.enterText(find.descendant(of: find.byType(TkSheet), matching: find.byType(EditableText)).last, '2300');
    await t.pump();
    await t.tap(find.bySemanticsLabel('Use this price'));
    await t.pumpAndSettle();
    expect(find.text('5,000'), findsOneWidget, reason: 'what was typed is still seen');
    expect(find.bySemanticsLabel('Record ₦5,000'), findsOneWidget);
    // Rice again, at its usual price: a line of its own.
    await add('Rice', 'Add another item');
    expect(find.bySemanticsLabel('One more Rice'), findsNWidgets(2));
    sent.clear();
    await t.tap(find.bySemanticsLabel('Record ₦5,000'));
    await settle(t);
    expect(sent.first, contains('"amount_kobo":500000'));
    await t.pump(const Duration(seconds: 5));
  });

  testWidgets('stock recorded: what is missing is said once something is entered', (t) async {
    await open(t);
    await t.tap(find.text('Indomie').first);
    await t.pumpAndSettle();
    await t.tap(find.bySemanticsLabel('Record stock'));
    await t.pumpAndSettle();
    await t.tap(find.text('Spoilt, lost or found'));
    await t.pump();
    expect(find.byType(TkWrong), findsNothing);
    await t.enterText(find.descendant(of: find.byType(TkSheet), matching: find.byType(EditableText)).at(0), '2');
    await t.pump();
    expect(find.byType(TkWrong), findsOneWidget);
  });

  testWidgets('no stock kept yet: what it does, and Keep my stock', (t) async {
    await open(t, also: (req) async => req.url.path == '/v1/stock' ? http.Response('{"keeps_stock":false,"items":[]}', 200, headers: {'content-type': 'application/json'}) : null);
    expect(find.text('Keep your stock here'), findsOneWidget);
    expect(find.bySemanticsLabel('Keep my stock'), findsOneWidget);
    await sheetLooks(t, 'stock-start');
  });

  testWidgets('a terminal sale said: its item, its amount and entry', (t) async {
    final sent = await open(t);
    sent.clear();
    await t.tap(find.bySemanticsLabel('Say what was sold for ₦9,500'));
    await t.pumpAndSettle();
    await t.tap(find.text('Choose an item'));
    await t.pumpAndSettle();
    await t.tap(find.descendant(of: find.byType(TkSheet), matching: find.text('Indomie')));
    await t.pumpAndSettle();
    await sheetLooks(t, 'stock-say');
    await t.tap(find.bySemanticsLabel('Record the sale'));
    await settle(t);
    expect(
      sent.first,
      'POST /v1/stock/sales {"lines":[{"item_id":"indomie","quantity":1}],"paid_how":"pos","amount_kobo":950000,"entry_id":"E1","note":""}',
    );
    await t.pump(const Duration(seconds: 5));
  });

  testWidgets('a low level emptied is cleared', (t) async {
    final sent = await open(t);
    sent.clear();
    await t.tap(find.text('Indomie').first);
    await t.pumpAndSettle();
    await t.tap(find.bySemanticsLabel('Change'));
    await t.pumpAndSettle();
    final boxes = find.descendant(of: find.byType(TkSheet), matching: find.byType(EditableText));
    await t.enterText(boxes.at(4), '');
    await t.enterText(boxes.at(3), '');
    await t.pump();
    // A price is not taken off here: said, not dropped without a word.
    expect(find.textContaining('Write the selling price.'), findsOneWidget);
    await t.enterText(boxes.at(3), '9500');
    await t.pump();
    await t.tap(find.bySemanticsLabel('Save'));
    await settle(t);
    expect(sent.first, 'PATCH /v1/stock/items/indomie {"clear":["reorder_level"]}');
    await t.pump(const Duration(seconds: 5));
  });

  testWidgets('who counts stock but does not manage the shop changes no selling price', (t) async {
    await open(t, perms: ['table.read', 'table.edit']);
    await t.tap(find.text('Indomie').first);
    await t.pumpAndSettle();
    await t.tap(find.bySemanticsLabel('Change'));
    await t.pumpAndSettle();
    expect(find.text('Selling price'), findsNothing);
    expect(find.textContaining('An owner or an admin changes what things sell for.'), findsOneWidget);
  });

  testWidgets('the sales of another day, to find a wrong one', (t) async {
    final asked = <String>[];
    await open(
      t,
      also: (req) async {
        final day = req.url.queryParameters['day'];
        if (req.url.path != '/v1/stock/sales' || day == null) return null;
        asked.add(day);
        return http.Response(
          jsonEncode({
            'day': day,
            'sales': [
              {
                'id': 'S0',
                'reference': 'SL-0',
                'lines': [
                  {'item': 'Rice', 'quantity': 3, 'unit': 'bag'},
                ],
                'amount_kobo': 14400000,
                'paid_how': 'cash',
                'status': 'recorded',
                'sold_at': '${day}T09:00:00Z',
              },
            ],
          }),
          200,
          headers: {'content-type': 'application/json'},
        );
      },
    );
    expect(find.text('Sold today'), findsOneWidget);
    await t.ensureVisible(find.text('Another day'));
    await t.tap(find.text('Another day'));
    await t.pumpAndSettle();
    await t.tap(find.text('10'));
    await t.tap(find.text('OK'));
    await settle(t);
    expect(asked, ['2026-11-10']);
    expect(find.text('Sold on Tue 10 Nov'), findsOneWidget);
    expect(find.textContaining('SL-0'), findsOneWidget);
    expect(find.textContaining('SL-1'), findsNothing);
    await looks(t, 'stock-sold-another-day');
    await t.tap(find.textContaining('3 bags').first);
    await t.pumpAndSettle();
    expect(find.text('Recorded by mistake? Undo this sale'), findsOneWidget);
  });

  testWidgets('an item changed: only what changed sent; History filters every change', (t) async {
    final sent = await open(t);
    sent.clear();
    await t.tap(find.text('Rice').first);
    await t.pumpAndSettle();
    await t.tap(find.bySemanticsLabel('Change'));
    await t.pumpAndSettle();
    await sheetLooks(t, 'stock-change');
    // Name, unit, cost, price, reorder at, order up to, supplier.
    await t.enterText(find.descendant(of: find.byType(TkSheet), matching: find.byType(EditableText)).at(4), '5');
    await t.pump();
    await t.tap(find.bySemanticsLabel('Save'));
    await settle(t);
    expect(sent.first, 'PATCH /v1/stock/items/rice {"reorder_level":5}');
    sent.clear();
    await t.tap(find.text('Rice').first);
    await t.pumpAndSettle();
    await t.tap(find.bySemanticsLabel('History'));
    await settle(t);
    expect(sent.single, 'GET /v1/stock/movements limit=50&item=rice');
    expect(find.text('Rice: every change'), findsOneWidget);
    await t.pump(const Duration(seconds: 5));
  });

  testWidgets('counts and losses: the month, the latest count; the shelf counted with why; the limit saved', (t) async {
    final sent = await open(t);
    expect(find.text('40 in, 30 sold, 3 lost (₦25,500 at cost). Lost most: Indomie (3, ₦25,500).'), findsOneWidget, reason: 'under This month, a row');
    expect(find.text('CT-1 · 2 items, every item'), findsOneWidget);
    expect(find.bySemanticsLabel(RegExp(r'^CT-1: ₦25,500 missing')), findsOneWidget, reason: 'the latest count, its figure and missing under it');
    sent.clear();
    await t.tap(find.bySemanticsLabel('Count the shelf'));
    await t.pumpAndSettle();
    final boxes = find.descendant(of: find.byType(TkSheet), matching: find.byType(EditableText));
    await t.enterText(boxes.at(0), '1');
    await t.pump();
    expect(find.text('4 → 1 carton (3 fewer)'), findsOneWidget);
    await sheetLooks(t, 'stock-shelf');
    await t.enterText(boxes.at(2), 'rats');
    await t.pump();
    await t.tap(find.bySemanticsLabel('Record the count'));
    await settle(t);
    expect(sent.first, 'POST /v1/stock/counts {"lines":[{"item_id":"indomie","count":1}],"reason":"rats"}');
    await t.pump(const Duration(seconds: 5));
    sent.clear();
    expect(find.text('A leak is more than ₦5,000 missing'), findsOneWidget);
    await t.tap(find.bySemanticsLabel('Change how much missing is a leak'));
    await t.pumpAndSettle();
    await t.enterText(find.descendant(of: find.byType(TkSheet), matching: find.byType(EditableText)), '10000');
    await t.pump();
    await sheetLooks(t, 'stock-limit');
    await t.tap(find.bySemanticsLabel('Save'));
    await settle(t);
    expect(sent.where((x) => !x.startsWith('GET')), ['PUT /v1/stock/settings {"count_limit_kobo":1000000}']);
    await t.pump(const Duration(seconds: 5));
  });

  testWidgets('a count by scanning (device fields D2): each scan adds one; a code no item has is said which item, kept on it; pictured', (t) async {
    final camera = StandInCamera();
    final was = codeScanner;
    codeScanner = DeviceCodeScanner(camera: camera.call, gap: Duration.zero);
    addTearDown(() => codeScanner = was);
    http.Response ok(Object body) => http.Response(jsonEncode(body), 200, headers: {'content-type': 'application/json'});
    final sent = await open(
      t,
      also: (req) async => req.method == 'GET' && req.url.path == '/v1/stock'
          ? ok({
              'keeps_stock': true,
              'catalogue': 'Products',
              'items': [
                // A barcode is the stock item's: on each product it counts.
                {'id': 'indomie', 'stock_item_id': 'si-indomie', 'name': 'Indomie', 'available': true, 'stock': 4, 'unit': 'carton', 'code': '6151100093217'},
                {'id': 'rice', 'stock_item_id': 'si-rice', 'name': 'Rice', 'available': true, 'stock': 20, 'unit': 'bag'},
                {'id': 'rice-5', 'stock_item_id': 'si-rice', 'name': 'Rice, 5 bags', 'available': true, 'stock': 20, 'uses': 5, 'unit': 'bag'},
                {'id': 'gift', 'name': 'Gift card', 'available': true, 'stock': null},
              ],
            })
          : req.method == 'PATCH'
          ? ok({'item': <String, Object>{}})
          : null,
    );
    sent.clear();
    await t.tap(find.bySemanticsLabel('Count the shelf'));
    await t.pumpAndSettle();
    await t.tap(find.text('Scan to count'));
    await settle(t);
    expect(camera.opened, greaterThan(0));
    for (final c in ['6151100093217', '6151100093217', '5000112637922', '6151100093217']) {
      camera.show(ScannedCode(c, 'ean_13'));
      await t.pump();
    }
    await t.pump();
    expect(find.text('×3'), findsOneWidget);
    expect(find.text('Not one of your items yet'), findsOneWidget);
    await looks(t, 'scan-count');
    await t.tap(find.text('Done · 4 scanned'));
    await t.pumpAndSettle();
    final boxes = find.descendant(of: find.byType(TkSheet), matching: find.byType(EditableText));
    expect(t.widget<EditableText>(boxes.at(0)).controller.text, '3');
    expect(find.text('Not one of your items yet: 5000112637922'), findsOneWidget);
    await t.tap(find.textContaining('Not one of your items yet: '));
    await t.pumpAndSettle();
    await t.tap(find.text('Rice').last);
    await settle(t);
    expect(sent.first, 'PATCH /v1/stock/items/si-rice {"code":"5000112637922"}', reason: 'on its stock item');
    expect(t.widget<EditableText>(boxes.at(1)).controller.text, '1');
    expect(find.textContaining('Not one of your items yet'), findsNothing);
    // Scanned again, it is Rice (sold singly), not the pack of 5.
    await t.tap(find.text('Scan to count'));
    await settle(t);
    camera.show(ScannedCode('5000112637922', 'ean_13'));
    await t.pump();
    await t.pump();
    await t.tap(find.text('Done · 1 scanned'));
    await t.pumpAndSettle();
    expect(t.widget<EditableText>(boxes.at(1)).controller.text, '2');
    expect(t.widget<EditableText>(boxes.at(2)).controller.text, '');
    await t.tap(find.bySemanticsLabel('Record the count'));
    await settle(t);
    expect(sent, contains('POST /v1/stock/counts {"lines":[{"item_id":"indomie","count":3},{"item_id":"rice","count":2}],"reason":""}'));
    await t.pump(const Duration(seconds: 5));
  });

  testWidgets('a count by scanning: a code another item has is refused in plain words, and the scans wait', (t) async {
    final camera = StandInCamera();
    final was = codeScanner;
    codeScanner = DeviceCodeScanner(camera: camera.call, gap: Duration.zero);
    addTearDown(() => codeScanner = was);
    http.Response ok(Object body) => http.Response(jsonEncode(body), 200, headers: {'content-type': 'application/json'});
    const words = 'That barcode is Nylon bags’s already. Clear it there first, or scan another.';
    final sent = await open(
      t,
      also: (req) async => req.method == 'GET' && req.url.path == '/v1/stock'
          ? ok({
              'keeps_stock': true,
              'catalogue': 'Products',
              'items': [
                {'id': 'rice', 'stock_item_id': 'si-rice', 'name': 'Rice', 'available': true, 'stock': 20, 'unit': 'bag'},
                {'id': 'si-nylon', 'material': true, 'name': 'Nylon bags', 'available': true, 'stock': 200, 'unit': 'bag', 'code': 'ABC'},
              ],
            })
          : req.method == 'PATCH'
          ? http.Response(jsonEncode({'error': words, 'code': 'code_taken'}), 409, headers: {'content-type': 'application/json'})
          : null,
    );
    sent.clear();
    await t.tap(find.bySemanticsLabel('Count the shelf'));
    await t.pumpAndSettle();
    await t.tap(find.text('Scan to count'));
    await settle(t);
    camera.show(ScannedCode('5000112637922', 'ean_13'));
    await t.pump();
    await t.pump();
    await t.tap(find.text('Done · 1 scanned'));
    await t.pumpAndSettle();
    await t.tap(find.textContaining('Not one of your items yet: '));
    await t.pumpAndSettle();
    await t.tap(find.text('Rice').last);
    await settle(t);
    expect(sent.first, 'PATCH /v1/stock/items/si-rice {"code":"5000112637922"}');
    expect(find.text(words), findsOneWidget);
    expect(find.text('Not one of your items yet: 5000112637922'), findsOneWidget, reason: 'its scans wait to be said');
    final boxes = find.descendant(of: find.byType(TkSheet), matching: find.byType(EditableText));
    expect(t.widget<EditableText>(boxes.at(0)).controller.text, '');
    await t.pump(const Duration(seconds: 5));
  });

  testWidgets('counts: the month’s figures failing leaves the counts; a refused limit and count say why where they were', (t) async {
    http.Response bad(String words, int status) => http.Response(jsonEncode({'error': words}), status, headers: {'content-type': 'application/json'});
    final sent = await open(
      t,
      also: (req) async => switch ((req.method, req.url.path)) {
        ('GET', '/v1/stock/shrinkage') => bad('The month could not be added up.', 500),
        ('PUT', '/v1/stock/settings') => bad('A limit is at most ₦10,000,000.', 400),
        ('POST', '/v1/stock/counts') => bad('Rice is not counted by the shelf.', 400),
        _ => null,
      },
    );
    expect(find.text('The month could not be added up.'), findsOneWidget);
    expect(find.text('CT-1 · 2 items, every item'), findsOneWidget, reason: 'the counts read on their own');
    await t.tap(find.bySemanticsLabel('Change how much missing is a leak'));
    await t.pumpAndSettle();
    await t.enterText(find.descendant(of: find.byType(TkSheet), matching: find.byType(EditableText)), '99999999');
    await t.pump();
    await t.tap(find.bySemanticsLabel('Save'));
    await settle(t);
    expect(find.text('A limit is at most ₦10,000,000.'), findsOneWidget, reason: 'in the sheet, which stays');
    await t.tap(find.bySemanticsLabel('Cancel'));
    await t.pumpAndSettle();
    sent.clear();
    await t.tap(find.bySemanticsLabel('Count the shelf'));
    await t.pumpAndSettle();
    await t.enterText(find.descendant(of: find.byType(TkSheet), matching: find.byType(EditableText)).at(1), '18');
    await t.pump();
    await t.tap(find.bySemanticsLabel('Record the count'));
    await settle(t);
    expect(sent.single, 'POST /v1/stock/counts {"lines":[{"item_id":"rice","count":18}],"reason":""}');
    expect(find.text('Rice is not counted by the shelf.'), findsOneWidget);
    expect(find.byType(TkSheet), findsOneWidget, reason: 'kept open, to try again');
  });

  testWidgets('what you count: each stock item sold as its products, or Not sold; All, Sold, Not sold', (t) async {
    final sent = await open(t);
    expect(sent.where((x) => x.startsWith('GET /v1/stock/stock-items')), ['GET /v1/stock/stock-items '], reason: 'every one, filtered here');
    final items = find.byKey(const ValueKey('items'));
    Finder inItems(String s) => find.descendant(of: items, matching: find.text(s));
    expect(find.text('What you count'), findsOneWidget);
    expect(inItems('Cost ₦8,500 · low at 10 · Dangote · order 46 cartons'), findsOneWidget);
    expect(inItems('Sold as Malt, pack of 6 (6 a sale)'), findsOneWidget);
    expect(inItems('Not sold · low at 50'), findsOneWidget);
    expect(inItems('200 bags'), findsOneWidget);
    // A product's sizes, grouped under it.
    expect(inItems('Ankara shirt'), findsOneWidget);
    expect(inItems('Sold in 2 sizes and colours · 1 low'), findsOneWidget);
    expect(inItems('4 pieces'), findsOneWidget, reason: 'its sizes together');
    expect(inItems('Size M'), findsOneWidget);
    expect(inItems('Size L'), findsOneWidget);
    expect(find.text('₦83,000'), findsOneWidget, reason: 'the stock at cost, as the server adds it up');

    await t.tap(find.bySemanticsLabel('Not sold'));
    await t.pumpAndSettle();
    expect(inItems('Nylon bags'), findsOneWidget);
    expect(inItems('Malt'), findsNothing);
    expect(inItems('Ankara shirt'), findsNothing);

    await t.tap(find.bySemanticsLabel('Sold'));
    await t.pumpAndSettle();
    expect(inItems('Nylon bags'), findsNothing);
    expect(inItems('Malt'), findsOneWidget);
    expect(inItems('Ankara shirt'), findsOneWidget);
  });

  testWidgets('a stock item’s actions go to the product it is sold as, or the material itself', (t) async {
    final sent = await open(t);
    sent.clear();
    final items = find.byKey(const ValueKey('items'));
    await t.tap(find.descendant(of: items, matching: find.text('Nylon bags')));
    await t.pumpAndSettle();
    await t.tap(find.bySemanticsLabel('Change'));
    await t.pumpAndSettle();
    expect(find.text('Selling price'), findsNothing, reason: 'a material has no price');
    // Name, unit, cost, low at, order up to, supplier.
    await t.enterText(find.descendant(of: find.byType(TkSheet), matching: find.byType(EditableText)).at(3), '60');
    await t.pump();
    await t.tap(find.bySemanticsLabel('Save'));
    await settle(t);
    expect(sent.first, 'PATCH /v1/stock/items/si-nylon {"reorder_level":60}');
    sent.clear();
    await t.tap(find.descendant(of: items, matching: find.text('Malt')));
    await t.pumpAndSettle();
    await t.tap(find.bySemanticsLabel('History'));
    await settle(t);
    expect(sent.where((x) => x.contains('movements')).single, 'GET /v1/stock/movements limit=50&item=malt');
    await t.pump(const Duration(seconds: 5));
  });

  testWidgets('Add something to count asks Do you sell it?: No makes a material, Yes a product with its price', (t) async {
    final sent = await open(t);
    sent.clear();
    expect(find.bySemanticsLabel('Add items'), findsNothing, reason: 'the old way in is gone');
    await t.tap(find.bySemanticsLabel('Add something to count'));
    await t.pumpAndSettle();
    expect(find.text('Do you sell it?'), findsOneWidget);
    expect(find.text('Selling price'), findsNothing, reason: 'not before Yes');
    final boxes = find.descendant(of: find.byType(AddToCountSheet), matching: find.byType(EditableText));
    await t.enterText(boxes.at(0), 'Ankara fabric');
    await t.enterText(boxes.at(1), '20');
    await t.enterText(boxes.at(2), 'yard');
    await t.pump();
    await t.tap(find.bySemanticsLabel('Add it'));
    await t.pumpAndSettle();
    expect(sent, isEmpty, reason: 'nothing goes until the question is answered');
    await t.tap(find.text('No, I don’t'));
    await t.pump();
    expect(find.text('Selling price'), findsNothing);
    await t.tap(find.bySemanticsLabel('Add it'));
    await settle(t);
    expect(sent.first, 'POST /v1/stock/items {"name":"Ankara fabric","quantity":20,"unit":"yard","material":true}');
    expect(find.text('Ankara fabric added'), findsOneWidget);
    await t.pump(const Duration(seconds: 5));

    sent.clear();
    await t.tap(find.bySemanticsLabel('Add something to count'));
    await t.pumpAndSettle();
    await t.tap(find.text('Yes, I sell it'));
    await t.pump();
    expect(find.text('Selling price'), findsOneWidget);
    await t.enterText(boxes.at(0), 'Zobo');
    await t.enterText(boxes.at(1), '12');
    await t.enterText(boxes.at(2), 'bottle');
    await t.enterText(boxes.at(3), '1,500');
    await t.pump();
    await t.tap(find.bySemanticsLabel('Add it'));
    await settle(t);
    expect(sent.first, 'POST /v1/stock/items {"name":"Zobo","quantity":12,"unit":"bottle","price_kobo":150000}');
    await t.pump(const Duration(seconds: 5));
  });

  testWidgets('what you count and Add something to count: large text cuts nothing off; each thing labelled and big enough', (t) async {
    // No counts: the latest counts' older card (chats.dart LinkSection) is
    // not this check's.
    await open(t, also: (req) async => req.url.path == '/v1/stock/counts' ? http.Response('{"counts":[]}', 200, headers: {'content-type': 'application/json'}) : null);
    t.view.physicalSize = const Size(360, 640);
    await t.pumpAndSettle();
    t.platformDispatcher.textScaleFactorTestValue = 2;
    addTearDown(t.platformDispatcher.clearTextScaleFactorTestValue);
    await t.pumpAndSettle();
    await t.scrollUntilVisible(find.text('Not sold').first, 200, scrollable: find.byType(Scrollable).first);
    await t.pumpAndSettle();
    await expectPressable(t);
    await t.tap(find.bySemanticsLabel('Add something to count'));
    await t.pumpAndSettle();
    await t.ensureVisible(find.text('No, I don’t'));
    await t.pumpAndSettle();
    await t.tap(find.text('No, I don’t'));
    await t.pumpAndSettle();
    await expectPressable(t);
  });
}

/// A sheet's picture, on a phone rather than the long page under it.
Future<void> sheetLooks(WidgetTester t, String name) async {
  final was = t.view.physicalSize;
  t.view.physicalSize = const Size(390, 844);
  await t.pumpAndSettle();
  await looks(t, name);
  t.view.physicalSize = was;
  await t.pumpAndSettle();
}

Future<void> settle(WidgetTester t) async {
  for (var i = 0; i < 8; i++) {
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 40)));
    await t.pump();
  }
  await t.pumpAndSettle();
}
