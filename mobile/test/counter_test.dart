// The counter (docs/spec/counter.md §5, §6; C0 and C1): a cashier sells one
// buyer after another on one screen; a scan adds one, again one more; a
// handheld scanner's typing is a scan and never search text; a barcode the
// shop does not know is taught to an item; a price is a manager's to
// change; cash says what was given.

import 'dart:convert';

import 'package:flutter/services.dart';
import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:taskiem/chat/chats.dart';
import 'package:taskiem/chat/code_scanner.dart';
import 'package:taskiem/chat/counter.dart';
import 'package:taskiem/kit/kit.dart';
import 'package:taskiem/kit/mobile.dart' show TkFormSheet;
import 'package:taskiem/main.dart';
import 'package:taskiem/theme/theme.dart';

import 'looks.dart';
import 'support.dart';

List<Map<String, dynamic>> _items() => [
  {'id': '1', 'name': 'Indomie Chicken 70g', 'available': true, 'stock': 48, 'price_kobo': 25000, 'code': '6151100050014'},
  {'id': '2', 'name': 'Peak Milk tin 160g', 'available': true, 'stock': 30, 'price_kobo': 70000, 'code': '6156000061122'},
  {'id': '3', 'name': 'Closeup Toothpaste', 'available': true, 'stock': 2, 'price_kobo': 150000, 'code': '6160000890013'},
  {'id': '4', 'name': 'Kings Vegetable Oil 1L', 'available': true, 'stock': 11, 'price_kobo': 420000},
  {'id': '5', 'name': 'Pure water, sachet', 'available': true, 'stock': 200, 'price_kobo': 5000},
  {'id': '6', 'name': 'Indomie carton', 'available': true, 'stock': 48, 'uses': 40, 'price_kobo': 950000, 'code': '6151100050014'},
  {'id': '7', 'name': 'Garri', 'available': true, 'stock': 4},
];

void main() {
  setUpAll(loadFonts);
  setUp(() => TkField.debugHideCaret = true);

  test('the sale so far, as the web works it out', () {
    final items = _items();
    expect(sellable(items).map((x) => x['id']), ['1', '2', '3', '4', '5', '6']);
    expect(findByCode(items, ' 6151100050014 ')?['id'], '1', reason: 'the single, when a pack shares the code');
    expect(findByCode(items, '615110005001'), isNull, reason: 'never the nearest');
    expect(searchItems(items, 'milk peak').map((x) => x['id']), ['2']);
    expect(topItems(items, ['5', 'gone', '2'], 3).map((x) => x['id']), ['5', '2', '1']);
    var rows = addItem(addItem(addItem([], items[0]), items[0]), items[1]);
    expect(saleTotal(rows), 120000);
    expect(countWords(rows), '3 items');
    expect(countWords([]), 'Nothing yet');
    expect(stockNote(items[2], 1), '2 left');
    expect(stockNote(items[2], 3), 'Only 2 in stock');
    expect(stockNote(items[5], 2), 'Only 1 in stock');
    expect(stockNote(items[0], 5), isNull);
    expect(cashChoices(120000), [120000, 150000, 200000, 500000]);
    rows = [rows[0], rows[1].copy(priceKobo: 60000)];
    expect(saleBody(rows, items, 'cash', tenderedKobo: 200000), {
      'lines': [
        {'item_id': '1', 'quantity': 2},
        {'item_id': '2', 'quantity': 1, 'price_kobo': 60000},
      ],
      'paid_how': 'cash',
      'via': 'counter',
      'expect_kobo': 110000,
      'tendered_kobo': 200000,
    });
    expect(saleBody(rows, items, 'transfer', tenderedKobo: 1, customer: {'name': 'Ada'}).keys, ['lines', 'paid_how', 'via', 'expect_kobo']);
    // The same sale again has the same signature; anything changed is new.
    expect(saleSignature(rows, 'cash'), saleSignature([...rows], 'cash'));
    expect(saleSignature(rows, 'cash'), isNot(saleSignature(rows, 'transfer')));
    expect(saleSignature(rows, 'cash'), isNot(saleSignature(addItem(rows, items[0]), 'cash')));
    // A new listed price is followed, a manager's kept, what left the shelf dropped.
    final now = [
      {...items[0], 'price_kobo': 30000},
      {...items[1], 'available': false},
    ];
    expect([for (final r in repriced(rows, items, now)) '${r.id}:${r.priceKobo}'], ['1:30000']);
    expect(findByCode([{...items[1], 'code': '036000291452'}], '0036000291452')?['id'], '2', reason: 'a UPC-A read with a 0 in front');
    expect(sellable(now).map((x) => x['id']), ['1']);
  });

  test('a handheld scanner: fast keys ended by Enter, never a person’s typing', () {
    final keys = ScanKeys();
    var at = 1000;
    for (final ch in '6151100050014'.split('')) {
      expect(keys.press(ch, at += 8), isNull);
    }
    expect(keys.press('Enter', at + 8), '6151100050014');
    for (final ch in '615110'.split('')) {
      expect(keys.press(ch, at += 200), isNull);
    }
    expect(keys.press('Enter', at + 200), isNull, reason: 'slow: a person');
    for (final ch in '1234'.split('')) {
      expect(keys.press(ch, at += 8), isNull);
    }
    expect(keys.press('Enter', at + 8), isNull, reason: 'short: a person');
  });

  Future<({List<String> sent, void Function(String) camera})> open(WidgetTester t, {bool manager = false}) async {
    t.view.physicalSize = const Size(390, 844);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
    final f = Fixture('chats');
    final sent = <String>[];
    final items = _items();
    http.Response ok(Object body, [int status = 200]) => http.Response(jsonEncode(body), status, headers: {'content-type': 'application/json'});
    ValueChanged<ScannedCode>? seen;
    final kept = sellCamera;
    sellCamera = (context, formats, onCode) {
      seen = onCode;
      return const SizedBox.expand();
    };
    addTearDown(() => sellCamera = kept);
    final chats = ChatsData(
      f.auth(also: (req) async {
        final p = req.url.path;
        if (req.method == 'GET') {
          return switch (p) {
            '/v1/counter' => ok({
              'keeps_stock': true,
              'items': items,
              'top': ['5', '1'],
              'may': {'price': manager, 'credit': manager, 'add_item': manager},
              'account': {'name': 'Ada Supermarket', 'number': '0123456789', 'bank': 'Moniepoint'},
            }),
            '/v1/counter/customers' => ok({
              'customers': [
                {'key': 'book:1', 'name': 'Mama Chidi', 'phone': '…4567', 'owes_kobo': 1250000},
              ],
            }),
            _ => null,
          };
        }
        sent.add('${req.method} $p ${req.body}');
        if (p == '/v1/stock/sales') {
          final b = jsonDecode(req.body) as Map<String, dynamic>;
          final lines = [
            for (final l in (b['lines'] as List).cast<Map<String, dynamic>>())
              () {
                final it = items.firstWhere((x) => x['id'] == l['item_id']);
                final price = (l['price_kobo'] ?? it['price_kobo']) as int;
                return {'item_id': it['id'], 'item': it['name'], 'quantity': l['quantity'], 'price_kobo': price, 'line_kobo': price * (l['quantity'] as int)};
              }(),
          ];
          return ok({
            'sale': {
              'id': 's',
              'reference': 'S-7QX4KD',
              'lines': lines,
              'amount_kobo': lines.fold<int>(0, (n, l) => n + (l['line_kobo'] as int)),
              'paid_how': b['paid_how'],
              'status': b['paid_how'] == 'cash' ? 'recorded' : (b['paid_how'] == 'credit' ? 'credit' : 'waiting'),
              'tendered_kobo': ?b['tendered_kobo'],
              'by': 'user:x',
              'sold_at': '2026-12-10T09:00:00Z',
            },
          }, 201);
        }
        if (p.endsWith('/receipt/send')) return ok({'sent': 'sms', 'to': '•••• 4567'});
        return ok({'item': <String, dynamic>{}});
      }),
      now: () => f.at,
    );
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: SellScreen(auth: chats.auth)));
    for (var i = 0; i < 6; i++) {
      await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 40)));
      await t.pump();
    }
    await t.pumpAndSettle();
    return (sent: sent, camera: (String code) => seen!(ScannedCode(code, 'ean_13')));
  }

  Future<void> settle(WidgetTester t) async {
    for (var i = 0; i < 6; i++) {
      await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 30)));
      await t.pump();
    }
    await t.pumpAndSettle();
  }

  Future<void> scanner(WidgetTester t, String code) async {
    for (final ch in code.split('')) {
      await t.sendKeyDownEvent(LogicalKeyboardKey(ch.codeUnitAt(0)), character: ch);
      await t.sendKeyUpEvent(LogicalKeyboardKey(ch.codeUnitAt(0)));
    }
    await t.sendKeyDownEvent(LogicalKeyboardKey.enter);
    await t.sendKeyUpEvent(LogicalKeyboardKey.enter);
    await t.pump();
  }

  testWidgets('a cashier: the camera adds one a pass, cash with change, then the next buyer by transfer', (t) async {
    final r = await open(t);
    expect(find.text('Most sold'), findsOneWidget);
    expect(find.text('Pure water, sachet'), findsOneWidget);
    expect(find.text('Garri'), findsNothing, reason: 'no price');
    expect(find.text('Nothing yet'), findsOneWidget);
    await looks(t, 'sell-empty');

    await t.tap(find.bySemanticsLabel('Scan'));
    await t.pump();
    r.camera('6151100050014');
    r.camera('6151100050014'); // the same pass of the camera: one item
    r.camera('6156000061122');
    await t.pump();
    expect(find.text('2 items'), findsOneWidget);
    r.camera('6160000890013');
    await t.pump();
    await t.pump(const Duration(milliseconds: 300));
    expect(find.bySemanticsLabel('One more Closeup Toothpaste'), findsOneWidget, reason: 'the row just read is in view under the camera');
    await t.tap(find.bySemanticsLabel('Close the camera'));
    await t.pump();
    await t.tap(find.bySemanticsLabel('One more Closeup Toothpaste'));
    await t.pump(const Duration(milliseconds: 400));
    await t.tap(find.bySemanticsLabel('One more Closeup Toothpaste'));
    await t.pump(const Duration(milliseconds: 400));
    expect(find.text('Only 2 in stock'), findsOneWidget, reason: 'said before, never refused');
    await looks(t, 'sell-sale');
    await t.pumpAndSettle();
    for (var i = 0; i < 6 && find.bySemanticsLabel('One fewer Closeup Toothpaste').evaluate().isNotEmpty; i++) {
      await t.tap(find.bySemanticsLabel('One fewer Closeup Toothpaste'));
      await t.pump(const Duration(milliseconds: 400));
    }
    expect(find.text('Closeup Toothpaste'), findsNothing, reason: 'stepped to nothing');
    await t.tap(find.bySemanticsLabel('One more Indomie Chicken 70g'));
    await t.pump();
    expect(find.text('Take payment ₦1,200'), findsOneWidget);

    // A price is not a cashier's to change.
    await t.tap(find.bySemanticsLabel('Price of Peak Milk tin 160g: ₦700 each'));
    await t.pumpAndSettle();
    expect(find.text('Only a manager can change a price'), findsOneWidget);
    await t.tap(find.bySemanticsLabel('OK'));
    await t.pumpAndSettle();

    await t.tap(find.bySemanticsLabel('Take payment ₦1,200'));
    await t.pumpAndSettle();
    await t.tap(find.text('Cash'));
    await t.pumpAndSettle();
    await t.tap(find.text('₦2,000'));
    await t.pump();
    expect(find.text('Change ₦800'), findsOneWidget);
    await t.tap(find.bySemanticsLabel('Record sale'));
    await settle(t);
    expect(r.sent.single, 'POST /v1/stock/sales {"lines":[{"item_id":"1","quantity":2},{"item_id":"2","quantity":1}],"paid_how":"cash","via":"counter","expect_kobo":120000,"tendered_kobo":200000}');
    expect(find.bySemanticsLabel('Sold ₦1,200'), findsOneWidget);
    expect(find.text('Change'), findsOneWidget);
    expect(find.text('₦800'), findsOneWidget);
    await looks(t, 'sell-sold');

    // The buyer wants a receipt: their number typed once, as a text message.
    await t.tap(find.text('Send a receipt'));
    await t.pumpAndSettle();
    await t.enterText(find.descendant(of: find.byType(TkFormSheet), matching: find.byType(EditableText)).first, '0803 123 4567');
    await t.pump();
    await t.tap(find.bySemanticsLabel('Text message'));
    await settle(t);
    expect(r.sent.last, 'POST /v1/stock/sales/s/receipt/send {"phone":"0803 123 4567","how":"sms"}');
    expect(find.text('Sent to •••• 4567 as a text message.'), findsOneWidget);
    await t.pump(const Duration(seconds: 6)); // the toast leaves

    // The next buyer: a scan starts the sale; credit is not a cashier's;
    // a transfer shows the account to read out.
    r.camera('6156000061122');
    await t.pump();
    expect(find.bySemanticsLabel('Sold ₦1,200'), findsNothing);
    await t.tap(find.bySemanticsLabel('Take payment ₦700'));
    await t.pumpAndSettle();
    await t.tap(find.text('On credit'));
    await t.pumpAndSettle();
    expect(find.text('Only a manager can sell on credit here'), findsOneWidget);
    await t.tap(find.bySemanticsLabel('OK'));
    await t.pumpAndSettle();
    await t.tap(find.text('Transfer'));
    await t.pumpAndSettle();
    expect(find.text('0123456789'), findsOneWidget);
    await t.tap(find.bySemanticsLabel('Record sale'));
    await settle(t);
    expect(r.sent.last, 'POST /v1/stock/sales {"lines":[{"item_id":"2","quantity":1}],"paid_how":"transfer","via":"counter","expect_kobo":70000}');
    expect(find.text('Waiting for it to come in'), findsOneWidget);
    await t.tap(find.bySemanticsLabel('Next sale'));
    await t.pump();
    expect(find.text('Most sold'), findsOneWidget);
  });

  testWidgets('a manager: a handheld scanner, a new barcode taught, a price changed, on credit', (t) async {
    final r = await open(t, manager: true);
    // The scanner types into the search box's focus: none of it stays.
    await scanner(t, '6151100050014');
    expect(find.text('1 item'), findsOneWidget);
    expect(find.text('6151100050014'), findsNothing);

    // A code nobody has: which item is it?
    await scanner(t, '6159000077410');
    await t.pumpAndSettle();
    expect(find.text('This barcode is new. Which item is it?'), findsOneWidget);
    expect(find.text('Indomie Chicken 70g'), findsOneWidget, reason: 'on the sale under the sheet, not offered: it has a code');
    await t.tap(find.text('Kings Vegetable Oil 1L'));
    await settle(t);
    expect(r.sent.single, 'PATCH /v1/stock/items/4 {"code":"6159000077410"}');
    expect(find.text('2 items'), findsOneWidget);
    await scanner(t, '6159000077410');
    await t.pumpAndSettle();
    expect(find.text('This barcode is new. Which item is it?'), findsNothing, reason: 'taught: no question');
    expect(find.text('3 items'), findsOneWidget);

    await t.tap(find.bySemanticsLabel('Price of Kings Vegetable Oil 1L: ₦4,200 each'));
    await t.pumpAndSettle();
    await t.enterText(find.byType(EditableText).last, '4000');
    await t.pump();
    await t.tap(find.bySemanticsLabel('Save price'));
    await t.pumpAndSettle();
    expect(find.text('₦4,000 each, listed ₦4,200'), findsOneWidget);

    await t.tap(find.bySemanticsLabel('Take payment ₦8,250'));
    await t.pumpAndSettle();
    await t.tap(find.text('On credit'));
    await t.pumpAndSettle();
    await t.enterText(find.descendant(of: find.byType(TkFormSheet), matching: find.byType(EditableText)).first, 'mama');
    await t.pump(const Duration(milliseconds: 300));
    await settle(t);
    expect(find.text('Owes ₦12,500 · …4567'), findsOneWidget);
    await t.tap(find.text('Mama Chidi'));
    await settle(t);
    expect(r.sent.last, 'POST /v1/stock/sales {"lines":[{"item_id":"1","quantity":1},{"item_id":"4","quantity":2,"price_kobo":400000}],"paid_how":"credit","via":"counter","expect_kobo":825000,"customer":{"key":"book:1"}}');
    expect(find.text('Mama Chidi'), findsOneWidget);
    expect(find.text('On credit'), findsOneWidget);
    await t.pump(const Duration(seconds: 6)); // the toast leaves
  });
}
