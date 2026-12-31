// Low stock grouped, and Reorder under a stock answer (stock_card.dart;
// the demo's "Low stock, grouped" and "Order from a stock answer"): two or
// more low-stock alerts are one card, an item a row with its bar, one
// Reorder per supplier with all its items in the bag, an item no supplier
// sells with Record stock in on its row, Later putting each off; one alone
// keeps its own card. "stock" answered keeps the same card, items already
// ordered On order. "how many" of a low item a supplier sells: Reorder and
// Not now as answer pills, what it comes to under them.

import 'dart:convert';

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:taskiem/api/api.g.dart';
import 'package:taskiem/chat/chats.dart';
import 'package:taskiem/chat/order_sheet.dart' show OrderSheet;
import 'package:taskiem/chat/stock_card.dart';
import 'package:taskiem/chat/taskiem.dart';
import 'package:taskiem/main.dart';
import 'package:taskiem/theme/theme.dart';

import 'looks.dart';
import 'support.dart';

const _dangote = '11111111-1111-1111-1111-111111111111';
const _bayo = '22222222-2222-2222-2222-222222222222';

Map<String, dynamic> _item(String id, String name, int left, int level, String line, {int? target, Map<String, dynamic>? reorder, String? onOrder}) => {
  'key': 'low_stock:$id',
  'kind': 'low_stock',
  'at': '2026-11-11T13:24:23Z',
  'id': id,
  'name': name,
  'title': '$name is running low',
  'line': line,
  'left': left,
  'reorder_level': level,
  'target_level': ?target,
  'reorder': ?reorder,
  'on_order': ?onOrder,
};

Map<String, dynamic> _from(String link, String supplier, String seller, int quantity, int price) => {
  'link': link,
  'supplier': supplier,
  'seller_item_id': seller,
  'quantity': quantity,
  'price_kobo': price,
};

final _rice = _item('rice', 'Rice, 25kg bag', 3, 5, '3 bags left · you reorder at 5', target: 13, reorder: _from(_dangote, 'Dangote Stores', 's-rice', 10, 3950000));
final _oil = _item('oil', 'Vegetable oil, 5L', 1, 3, '1 keg left · you reorder at 3', reorder: _from(_dangote, 'Dangote Stores', 's-oil', 6, 1200000));
final _paste = _item('paste', 'Tomato paste, carton', 2, 4, '2 cartons left · you reorder at 4');
final _salt = _item('salt', 'Salt', 0, 2, 'None left · you reorder at 2', reorder: _from(_bayo, 'Bayo Mills', 's-salt', 4, 50000));

void main() {
  setUpAll(loadFonts);

  Future<void> settle(WidgetTester t) async {
    for (var i = 0; i < 6; i++) {
      await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 40)));
      await t.pump();
    }
  }

  http.Response json(Object body) => http.Response(jsonEncode(body), 200, headers: {'content-type': 'application/json'});

  /// The Taskiem chat with these alerts, its history the fixture's; what
  /// is said answered with [answer]. Returns the requests.
  Future<List<String>> open(WidgetTester t, {List<Map<String, dynamic>> alerts = const [], List<Map<String, dynamic>> answer = const []}) async {
    t.view.physicalSize = const Size(390, 844);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
    final f = Fixture('chat-taskiem');
    final asked = <String>[];
    final chats = ChatsData(
      f.auth(also: (req) async {
        asked.add('${req.method} ${req.url.path}${req.method == 'POST' ? ' ${req.body}' : ''}');
        if (req.method == 'GET' && req.url.path == '/v1/chat-alerts') return json({'alerts': alerts});
        if (req.method == 'GET' && req.url.path == '/v1/chat-briefing') return http.Response('{"error":"none"}', 404);
        if (req.method == 'POST' && req.url.path == '/v1/chat-alerts/later') return json({'key': 'x', 'until': '2026-11-11T17:00:00Z'});
        if (req.method == 'POST' && req.url.path == '/v1/taskiem-chat') {
          final body = jsonDecode(req.body) as Map<String, dynamic>;
          return json({
            'messages': [
              {'id': 'said', 'channel': 'web', 'inbound': true, 'kind': 'text', 'text': body['text'], 'created_at': '2026-11-11T13:30:00Z'},
              for (final (i, a) in answer.indexed) {'channel': 'web', 'inbound': false, 'created_at': '2026-11-11T13:30:0${i + 1}Z', ...a},
            ],
          });
        }
        return null;
      }),
      now: () => f.at,
    )..load();
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: TaskiemScreen(data: TaskiemData(chats, follow: false))));
    await settle(t);
    return asked;
  }

  Future<void> say(WidgetTester t, String words) async {
    await t.enterText(find.byType(EditableText), words);
    await t.pump();
    await t.tap(find.bySemanticsLabel('Send'));
    await settle(t);
  }

  test('the words: grouped by supplier, the bag, the bar, on order', () {
    final items = [for (final x in [_rice, _paste, _salt, _oil]) ChatAlert.fromJson(x)];
    final groups = lowBySupplier(items);
    expect([for (final g in groups) '${g.supplier}: ${g.items.map((a) => a.id).join(',')}'], ['Dangote Stores: rice,oil', 'Bayo Mills: salt']);
    expect(reorderFromWords(groups.first), 'Reorder from Dangote Stores');
    expect(reorderFromWords(groups.last), 'Reorder 4 from Bayo Mills', reason: 'one item alone, as its own card says it');
    expect(lowBag(groups.first.items).qty, {'s-rice': 10, 's-oil': 6});
    expect(lowTitle(items), '4 items are running low');
    expect(lowTitle(items.take(1).toList()), 'Rice, 25kg bag is running low');
    expect(lowLine(items), '2 from Dangote Stores · 1 from Bayo Mills');
    final more = [ChatAlert.fromJson({..._paste, 'more_low': 3}), ChatAlert.fromJson(_rice)];
    expect(lowTitle(more), '5 items are running low', reason: 'those not listed are counted');
    expect(lowLine(more), endsWith('3 more on the Stock page'));
    expect(lowFill(items[0]), closeTo(3 / 13, 1e-9), reason: 'against the target');
    expect(lowFill(items[3]), closeTo(1 / 6, 1e-9), reason: 'no target: twice the reorder level');
    final ordered = [
      for (final x in [_rice, _oil]) ChatAlert.fromJson({...x, 'on_order': 'P-K2M9PA'}..remove('reorder')),
      ChatAlert.fromJson(_paste),
    ];
    expect(lowBySupplier(ordered), isEmpty);
    expect(lowLine(ordered), '2 are on order P-K2M9PA');
    final r = ChatAlertReorder.fromJson(_from(_dangote, 'Dangote Stores', 's-rice', 10, 3950000));
    expect(reorderWords(r), 'Reorder 10 from Dangote Stores');
  });

  testWidgets('one low item keeps its own card', (t) async {
    await open(t, alerts: [_rice]);
    expect(find.text('Rice, 25kg bag is running low'), findsOneWidget);
    expect(find.bySemanticsLabel('Reorder 10 from Dangote Stores: Rice, 25kg bag is running low'), findsOneWidget);
    expect(find.byType(LowStockCard), findsNothing);
  });

  testWidgets('several low items are one card: a Reorder per supplier, all its items in the bag', (t) async {
    final asked = await open(t, alerts: [_rice, _paste, _oil]);
    final card = find.byType(LowStockCard);
    await t.ensureVisible(card);
    await t.pumpAndSettle();
    expect(card, findsOneWidget);
    expect(find.text('3 items are running low'), findsOneWidget);
    expect(find.text('2 from Dangote Stores'), findsOneWidget);
    for (final w in ['Rice, 25kg bag', '3 bags left · you reorder at 5', 'Vegetable oil, 5L', 'Tomato paste, carton', '2 cartons left · you reorder at 4']) {
      expect(find.text(w), findsOneWidget, reason: w);
    }
    // No supplier sells the paste: Record stock in, on its row.
    expect(find.bySemanticsLabel('Record stock in: Tomato paste, carton'), findsOneWidget);
    expect(find.bySemanticsLabel('Record stock in: Rice, 25kg bag'), findsNothing);
    await looks(t, 'taskiem-low-stock');

    // Reorder from Dangote Stores: their sheet, the rice and the oil in the bag.
    await t.tap(find.bySemanticsLabel('Reorder from Dangote Stores: 3 items are running low'));
    await settle(t);
    final sheet = t.widget<OrderSheet>(find.byType(OrderSheet));
    expect(sheet.business, 'Dangote Stores');
    expect(sheet.link, _dangote);
    expect(sheet.start?.qty, {'s-rice': 10, 's-oil': 6});
    Navigator.of(t.element(find.byType(OrderSheet))).pop();
    await settle(t);

    // Later: each of its items put off.
    await t.tap(find.bySemanticsLabel('Later: 3 items are running low'));
    await settle(t);
    expect(asked.where((a) => a.startsWith('POST /v1/chat-alerts/later')).map((a) => (jsonDecode(a.split(' ').skip(2).join(' ')) as Map)['key']), [
      'low_stock:rice',
      'low_stock:paste',
      'low_stock:oil',
    ]);
    expect(find.byType(LowStockCard), findsNothing);
  });

  testWidgets('two suppliers: a Reorder each', (t) async {
    await open(t, alerts: [_rice, _salt]);
    await t.ensureVisible(find.byType(LowStockCard));
    await t.pumpAndSettle();
    expect(find.text('1 from Dangote Stores'), findsOneWidget);
    expect(find.text('1 from Bayo Mills'), findsOneWidget);
    expect(find.bySemanticsLabel('Reorder 10 from Dangote Stores: 2 items are running low'), findsOneWidget);
    expect(find.bySemanticsLabel('Reorder 4 from Bayo Mills: 2 items are running low'), findsOneWidget);
  });

  testWidgets('"stock" answered: the same card, items ordered On order, no Reorder', (t) async {
    final items = [
      {..._rice, 'on_order': 'P-K2M9PA'}..remove('reorder'),
      {..._oil, 'on_order': 'P-K2M9PA'}..remove('reorder'),
      _paste,
    ];
    await open(
      t,
      answer: [
        {'id': 'w', 'kind': 'text', 'text': 'Low on stock:\n• Rice, 25kg bag: 3 bags (reorder at 5)'},
        {'id': 'card', 'kind': 'low_stock', 'text': jsonEncode({'items': items})},
      ],
    );
    await say(t, 'stock');
    final card = find.byType(LowStockCard);
    await seeInThread(t, card);
    expect(card, findsOneWidget);
    expect(find.text('3 items are running low'), findsOneWidget);
    expect(find.text('2 are on order P-K2M9PA'), findsOneWidget);
    expect(find.text('On order'), findsNWidgets(2));
    expect(find.textContaining('Reorder'), findsNothing);
    expect(find.bySemanticsLabel('Later: 3 items are running low'), findsNothing, reason: 'an answer, not an alert');
    expect(find.bySemanticsLabel('Record stock in: Tomato paste, carton'), findsOneWidget);
  });

  testWidgets('"how many": Reorder and Not now under the answer', (t) async {
    await open(
      t,
      answer: [
        {'id': 'w', 'kind': 'text', 'text': '*Rice, 25kg bag*: 3 bags. Low: you reorder at 5.\nLast: sold 3, 10:14.'},
        {'id': 'r', 'kind': 'reorder', 'text': jsonEncode({'name': 'Rice, 25kg bag', 'reorder': _from(_dangote, 'Dangote Stores', 's-rice', 10, 3950000)})},
      ],
    );
    await say(t, 'how many bags of rice?');
    final pill = find.bySemanticsLabel('Reorder 10 from Dangote Stores');
    await seeInThread(t, pill);
    expect(pill, findsOneWidget);
    expect(find.text('To reorder, from Dangote Stores'), findsOneWidget);
    expect(find.text('₦395,000'), findsOneWidget, reason: '10 at ₦39,500');
    expect(find.textContaining('at ₦39,500', findRichText: true), findsWidgets);
    await looks(t, 'taskiem-reorder-answer');

    await t.tap(pill);
    await settle(t);
    final sheet = t.widget<OrderSheet>(find.byType(OrderSheet));
    expect(sheet.business, 'Dangote Stores');
    expect(sheet.start?.qty, {'s-rice': 10});
    Navigator.of(t.element(find.byType(OrderSheet))).pop();
    await settle(t);

    await t.tap(find.bySemanticsLabel('Not now'));
    await settle(t);
    expect(find.bySemanticsLabel('Reorder 10 from Dangote Stores'), findsNothing);
    expect(find.text('₦395,000'), findsNothing);
  });
}
