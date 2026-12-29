// The Sale card (decided with the founder on 10 December 2026): a sale from
// the Taskiem chat's Sell sheet stays in the chat as its card: how it was
// paid, the total, what was sold, the items now at or under their reorder
// level; See the sale opens the sale's page from GET /v1/stock/sales/{id};
// Send receipt hands "Receipt from {business}: {link}" to the share menu,
// and once shared a line says so. Pictured light and dark.

import 'dart:convert';

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:taskiem/api/api.g.dart' hide SalePage;
import 'package:taskiem/api/transport.dart';
import 'package:taskiem/app/auth.dart';
import 'package:taskiem/app/session.dart';
import 'package:taskiem/chat/sale_card.dart';
import 'package:taskiem/chat/sale_page.dart';
import 'package:taskiem/kit/page.dart' show TkPageScreen;
import 'package:taskiem/main.dart';
import 'package:taskiem/theme/theme.dart';

import 'looks.dart';
import 'support.dart' show loadFonts;

const _json = {'content-type': 'application/json; charset=utf-8'};

const _card = {
  'sale_id': 's1',
  'reference': 'S-7QX4KD',
  'amount_kobo': 14400000,
  'paid_how': 'cash',
  'lines': [
    {'name': 'Rice, 25kg bag', 'quantity': 3, 'unit': 'bag', 'price_kobo': 4800000, 'line_kobo': 14400000},
  ],
  'left': [
    {'name': 'Rice, 25kg bag', 'unit': 'bag', 'left': 3, 'reorder_level': 5},
    {'name': 'Garri', 'unit': 'bag', 'left': 11, 'reorder_level': null},
  ],
};

const _sale = {
  'sale': {
    'id': 's1',
    'reference': 'S-7QX4KD',
    'lines': [
      {'item_id': 'r1', 'item': 'Rice, 25kg bag', 'quantity': 3, 'unit': 'bag', 'price_kobo': 4800000, 'line_kobo': 14400000},
    ],
    'amount_kobo': 14400000,
    'paid_how': 'cash',
    'status': 'recorded',
    'by': 'user:u1',
    'sold_at': '2026-12-10T09:14:00Z',
  },
  'business': 'Mama Put Stores',
  'receipt_url': 'https://app.taskiem.test/v1/sale-receipts/abc.def',
};

void main() {
  setUpAll(loadFonts);

  Future<void> settle(WidgetTester t) async {
    for (var i = 0; i < 8; i++) {
      await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 40)));
      await t.pump();
    }
    await t.pump(const Duration(milliseconds: 600));
  }

  ({Auth auth, List<http.Request> calls}) api() {
    final calls = <http.Request>[];
    final a = Auth(
      transport: Transport(
        base: 'http://localhost',
        token: 'tok',
        client: MockClient((req) async {
          calls.add(req);
          switch ('${req.method} ${req.url.path}') {
            case 'GET /v1/stock/sales/s1':
              return http.Response(jsonEncode(_sale), 200, headers: _json);
            case 'POST /v1/stock/sales/s1/undo':
              return http.Response(jsonEncode({'sale': _sale['sale'] ?? _sale}), 200, headers: _json);
            case 'POST /v1/chat-diary':
              return http.Response(
                jsonEncode({
                  'line': {'id': 'd1', 'channel': 'web', 'inbound': false, 'kind': 'diary', 'text': 'Receipt for S-7QX4KD shared', 'created_at': '2026-12-10T09:15:00Z'},
                }),
                201,
                headers: _json,
              );
          }
          return http.Response(jsonEncode({'error': 'not here'}), 404, headers: _json);
        }),
      ),
      store: SessionStore(MemoryKeyStore(), describe: () async => (name: 'Test phone', platform: 'android')),
    );
    a.me = Me.fromJson({
      'tenant_id': 't1',
      'tenant_name': 'Mama Put Stores',
      'personal': false,
      'roles': ['owner'],
      'permissions': ['table.read', 'table.edit'],
      'auth_method': 'phone',
      'user': {'id': 'u1', 'name': 'Ngozi Eze', 'email': 'ngozi@mama.test', 'phone': '+2348031230000'},
      'businesses': <Object>[],
    });
    a.state = AuthState.signedIn;
    return (auth: a, calls: calls);
  }

  Future<void> pump(WidgetTester t, Auth auth, {Map<String, Object?> card = _card, Future<void> Function()? onDiary}) async {
    t.view.physicalSize = const Size(360, 700);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
    await t.pumpWidget(TaskiemApp(
      mode: TkMode.light,
      home: TkPageScreen(
        title: 'Taskiem',
        children: [SaleChatCard(auth: auth, card: SaleCardData.parse(jsonEncode(card))!, when: 'You, 10:14', onDiary: onDiary)],
      ),
    ));
    await settle(t);
  }

  test('reads its words', () {
    final c = SaleCardData.parse(jsonEncode(_card))!;
    expect(c.reference, 'S-7QX4KD');
    expect(soldWords(c.lines), '3 Rice, 25kg bag at ₦48,000');
    expect(lowWords(c.left), ['Rice, 25kg bag: 3 left · you reorder at 5']);
    final garri = (name: 'Garri', quantity: 1, unit: 'bag', priceKobo: 3800000, lineKobo: 3800000);
    final oil = (name: 'Oil', quantity: 2, unit: '', priceKobo: 100, lineKobo: 200);
    expect(soldWords([...c.lines, garri]), '3 Rice, 25kg bag, 1 Garri');
    expect(soldWords([...c.lines, garri, oil]), '3 Rice, 25kg bag, 1 Garri and 1 more');
    expect([for (final h in ['cash', 'transfer', 'pos']) paidHowWords(h)], ['Cash', 'Transfer', 'POS']);
    expect(receiptShareWords('Mama Put Stores', 'https://x/r'), 'Receipt from Mama Put Stores: https://x/r');
    expect(SaleCardData.parse('Sold 3 Rice'), isNull);
    expect(SaleCardData.parse(jsonEncode({'reference': 'S-1'})), isNull);
  });

  testWidgets('The card: how paid, the total, what was sold, the low item; pictured', (t) async {
    final a = api();
    await pump(t, a.auth);
    expect(find.text('Sale S-7QX4KD'), findsOneWidget);
    expect(find.text('Cash'), findsOneWidget);
    expect(find.text('₦144,000'), findsOneWidget);
    expect(find.text('3 Rice, 25kg bag', findRichText: true), findsOneWidget);
    expect(find.text('at ₦48,000', findRichText: true), findsOneWidget);
    expect(find.text('Rice, 25kg bag: 3 left. You reorder at 5', findRichText: true), findsOneWidget);
    expect(find.textContaining('Garri'), findsNothing);
    expect(find.text('See the sale'), findsOneWidget);
    expect(find.text('Send receipt'), findsOneWidget);
    expect(find.text('You, 10:14'), findsOneWidget);
    await looks(t, 'sale-card');
  });

  testWidgets('Nothing low: no stock line', (t) async {
    final a = api();
    await pump(t, a.auth, card: {..._card, 'paid_how': 'pos', 'left': <Object>[]});
    expect(find.text('POS'), findsOneWidget);
    expect(find.textContaining('ou reorder at', findRichText: true), findsNothing);
  });

  testWidgets('See the sale opens its page, read from the sale', (t) async {
    final a = api();
    await pump(t, a.auth);
    await t.tap(find.text('See the sale'));
    await settle(t);
    expect(find.byType(SalePage), findsOneWidget);
    expect(find.text('₦144,000'), findsWidgets);
    expect(a.calls.where((c) => c.url.path == '/v1/stock/sales/s1'), hasLength(1));
  });

  testWidgets('a sale recorded by mistake: undone after a yes, never without one', (t) async {
    final a = api();
    await pump(t, a.auth);
    await t.tap(find.text('See the sale'));
    await settle(t);
    await looks(t, 'sale-page-undo');
    Iterable<http.Request> undone() => a.calls.where((c) => c.url.path == '/v1/stock/sales/s1/undo');
    await t.ensureVisible(find.text('Recorded by mistake? Undo this sale'));
    await t.tap(find.text('Recorded by mistake? Undo this sale'));
    await settle(t);
    expect(find.textContaining('goes back into your stock'), findsOneWidget);
    expect(undone(), isEmpty);
    await t.tap(find.text('Undo the sale'));
    await settle(t);
    expect(undone(), hasLength(1));
    expect(find.text('Sale undone, and its items are back in stock'), findsOneWidget);
    await t.pump(const Duration(seconds: 5));
  });

  testWidgets('Send receipt shares the link; shared, the chat says so', (t) async {
    final a = api();
    final shared = <String>[];
    var ok = false;
    final was = shareSaleReceipt;
    shareSaleReceipt = (w) async {
      shared.add(w);
      return ok;
    };
    addTearDown(() => shareSaleReceipt = was);
    var pulled = 0;
    await pump(t, a.auth, onDiary: () async => pulled++);

    // Put away without sharing: no line.
    await t.tap(find.text('Send receipt'));
    await settle(t);
    expect(shared, ['Receipt from Mama Put Stores: https://app.taskiem.test/v1/sale-receipts/abc.def']);
    expect(a.calls.where((c) => c.url.path == '/v1/chat-diary'), isEmpty);

    // Shared: the line, and the chat read again.
    ok = true;
    await t.tap(find.text('Send receipt'));
    await settle(t);
    final diary = a.calls.where((c) => c.url.path == '/v1/chat-diary').toList();
    expect(diary, hasLength(1));
    expect(jsonDecode(diary.single.body), {'where': 'taskiem', 'text': 'Receipt for S-7QX4KD shared'});
    expect(pulled, 1);
  });
}
