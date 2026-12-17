// What is made daily (a busy day, phase 5; docs/spec/busy-day.md): how an
// item is sold on its page (the choice saved, the sold-today line), We're
// out for today (with orders: Remove and Decline for who runs the shop;
// without: Mark out for today), To make today with +10 made, and the
// money to send back with Sent.

import 'dart:convert';

import 'package:flutter/rendering.dart';
import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:taskiem/api/api.g.dart' show Me;
import 'package:taskiem/app/auth.dart';
import 'package:taskiem/chat/made_daily.dart';
import 'package:taskiem/chat/orders_tab.dart';
import 'package:taskiem/chat/product_form.dart';
import 'package:taskiem/kit/sheet.dart' show TkSheet;
import 'package:taskiem/main.dart';
import 'package:taskiem/theme/theme.dart';

import 'guidelines.dart';
import 'looks.dart';
import 'support.dart';

const _main = '00000000-0000-0000-0000-000000000001';
const _ikeja = '00000000-0000-0000-0000-000000000002';

Map<String, dynamic> _order(String ref, String who, String stage, int q, {bool paid = false, int refund = 0}) => {
  'reference': ref,
  'customer': who,
  'kind': 'order',
  'stage': stage,
  'quantity': q,
  'line_kobo': q * 150000,
  'paid': paid,
  if (refund > 0) 'refund_kobo': refund,
};

/// The stand-in server: an item made daily, the orders that have it, To
/// make today and the money to send back.
class _Server {
  _Server({bool two = false, this.orders = const []})
    : places = [
        {'id': _main, 'name': 'Main', 'main': true, 'auto_accept': false},
        if (two) {'id': _ikeja, 'name': 'Ikeja branch', 'main': false, 'auto_accept': false},
      ];

  final List<Map<String, dynamic>> places;
  List<Map<String, dynamic>> orders;
  Map<String, dynamic> kind = {
    'kind': 'daily',
    'limits': {_main: 200},
    'set': true,
  };
  Map<String, dynamic> today = {'place_id': _main, 'sold': 143, 'made': 120, 'limit': 200, 'out': false};
  int made = 177;
  List<Map<String, dynamic>> refunds = [
    {'id': 'r1', 'reference': 'P-ABC123', 'product_id': 'parfait', 'name': 'Parfait', 'amount_kobo': 200000, 'how': 'hand', 'status': 'due', 'created_at': '2026-12-17T10:00:00Z'},
    {
      'id': 'r2',
      'reference': 'P-DEF456',
      'product_id': 'parfait',
      'name': 'Parfait',
      'amount_kobo': 150000,
      'how': 'card',
      'status': 'failed',
      'note': 'The card was closed',
      'created_at': '2026-12-17T10:05:00Z',
    },
    {'id': 'r3', 'reference': 'P-GHI789', 'product_id': 'parfait', 'name': 'Parfait', 'amount_kobo': 300000, 'how': 'card', 'status': 'due', 'created_at': '2026-12-17T10:06:00Z'},
  ];

  /// Sent: 'POST /path {body}'.
  final sent = <String>[];

  http.Response ok(Object? b, [int code = 200]) => http.Response(b == null ? '' : jsonEncode(b), code, headers: {'content-type': 'application/json'});

  List<Map<String, dynamic>> get toMake => [
    {'product_id': 'parfait', 'name': 'Parfait', 'kind': 'daily', 'sold': 200, 'made': made, 'limit': 200, 'to_make': 200 - made > 0 ? 200 - made : 0, 'out': false, 'sold_out': true},
    {'product_id': 'jollof', 'name': 'Jollof rice', 'kind': 'daily', 'sold': 40, 'made': 10, 'to_make': 30, 'out': false, 'sold_out': false},
    {
      'product_id': 'cake',
      'name': 'Birthday cake',
      'kind': 'to_order',
      'sold': 4,
      'made': 0,
      'limit': 5,
      'to_make': 4,
      'out': false,
      'sold_out': false,
      'next': [_order('P-ABC123', 'K•••', 'working', 1)],
    },
    {'product_id': 'water', 'name': 'Bottled water', 'kind': 'counted', 'sold': 15, 'made': 0, 'to_make': 15, 'out': false, 'sold_out': false, 'left': 212},
  ];

  Future<http.Response?> answer(http.Request req) async {
    final p = req.url.path;
    if (req.method != 'GET') sent.add('${req.method} $p ${req.body}');
    switch ((req.method, p)) {
      case ('GET', '/v1/order-settings'):
        return ok({'settings': <String, Object>{}, 'stages': <Object>[], 'places': places});
      case ('GET', '/v1/order-items/parfait/kind'):
        return ok({
          ...kind,
          'today': [
            today,
            if (places.length > 1) {'place_id': _ikeja, 'sold': 12, 'made': 0, 'out': false},
          ],
        });
      case ('PUT', '/v1/order-items/parfait/kind'):
        final b = (jsonDecode(req.body) as Map).cast<String, dynamic>();
        kind = {...b, 'set': true};
        return ok(kind);
      case ('GET', '/v1/order-items/parfait/orders'):
        final paid = orders.where((o) => o['paid'] == true).length;
        final refund = orders.fold<int>(0, (s, o) => s + ((o['refund_kobo'] as int?) ?? 0));
        return ok({'orders': orders, 'count': orders.length, 'paid': paid, 'refund_kobo': refund});
      case ('POST', '/v1/order-items/parfait/out'):
        final how = (jsonDecode(req.body) as Map)['orders'] as String;
        today = {...today, 'out': true};
        return ok({
          'out': true,
          'orders': how,
          'moved': how == 'keep' ? <String>[] : [for (final o in orders.skip(1)) o['reference']],
          'not_moved': how == 'keep' || orders.isEmpty ? <Object>[] : [
            {'reference': orders.first['reference'], 'why': 'A linked business’s order: change it from the order.'},
          ],
          'refund_card_kobo': 0,
          'refund_hand_kobo': how == 'remove' ? 350000 : 0,
        });
      case ('DELETE', '/v1/order-items/parfait/out'):
        today = {...today, 'out': false};
        return ok({'out': false});
      case ('POST', '/v1/order-items/parfait/made'):
        made += ((jsonDecode(req.body) as Map)['add'] as num).toInt();
        return ok({'made': made});
      case ('GET', '/v1/orders/to-make'):
        return ok({'day': '2026-12-17', 'items': toMake});
      case ('GET', '/v1/storefront/part-refunds'):
        return ok({'part_refunds': refunds});
      case ('GET', '/v1/orders/today'):
        return ok({'day': '2026-12-17', 'orders': 214, 'total_kobo': 128400000, 'need_you': 0, 'stages': []});
      case ('GET', '/v1/orders/queue'):
        return ok({
          'stage': 'to_accept',
          'orders': [],
          'tabs': [
            {'stage': 'to_accept', 'name': 'To accept', 'orders': 0, 'total_kobo': 0},
            {'stage': 'working', 'name': 'Preparing', 'orders': 0, 'total_kobo': 0},
            {'stage': 'done', 'name': 'Done', 'orders': 0, 'total_kobo': 0},
          ],
        });
      case ('GET', '/v1/stock/purchases'):
        return ok({'purchases': []});
      case ('GET', '/v1/order-drafts'):
        return ok({'orders': []});
    }
    if (req.method == 'POST' && p.startsWith('/v1/storefront/part-refunds/')) {
      final id = p.split('/')[4];
      final r = refunds.firstWhere((x) => x['id'] == id);
      refunds = refunds.where((x) => x['id'] != id).toList();
      return ok({...r, 'status': 'refunded'});
    }
    return null;
  }
}

final _parfait = {'id': 'parfait', 'name': 'Parfait', 'price_kobo': 150000, 'available': true, 'stock': null, 'category': 'Desserts'};

final _fourteen = [
  for (var i = 0; i < 14; i++)
    _order('P-${(100000 + i).toString()}', ['Musa', 'Kemi', 'Tolu', 'Ada'][i % 4], i < 10 ? 'to_accept' : 'working', 1 + i % 4, paid: i % 2 == 0 && i < 12, refund: i % 2 == 0 && i < 12 ? 700000 : 0),
];

void main() {
  setUpAll(loadFonts);

  test('the words', () {
    expect(soldTodayLine(143, 200), '143 sold of 200 today');
    expect(soldTodayLine(200, 200, out: true), '200 sold of 200 today · out for today');
    expect(soldTodayLine(12, 0), '12 sold today');
    expect(capTodayLine(4, 5), '4 of 5 today');
    expect(ordersHaveIt(_fourteen), '14 orders have it: 10 to accept, 4 being made.');
    expect(removeFoot(paid: 6, refundKobo: 4200000), 'The rest of each order stays · ₦42,000 back to 6 paid customers · each is told');
    expect(removeFoot(paid: 0, refundKobo: 0), 'The rest of each order stays · each is told');
    expect(madeLine({'made': 177, 'to_make': 23, 'sold': 200, 'limit': 200, 'sold_out': true}), '177 made · 23 to make · 200 of 200 sold · Sold out');
    expect(madeLine({'made': 10, 'to_make': 30, 'sold': 40}), '10 made · 30 to make · 40 sold');
    expect(madeLine({'made': 0, 'to_make': 0, 'sold': 0, 'out': true, 'sold_out': true}), '0 made · 0 to make · 0 sold · Out for today');
    expect(outDoneWords('Parfait', {'orders': 'remove', 'moved': List.filled(12, 'x'), 'not_moved': []}), 'Taken off 12 orders');
    expect(
      outDoneWords('Parfait', {
        'orders': 'remove',
        'moved': List.filled(12, 'x'),
        'not_moved': [
          {'reference': 'P-1', 'why': 'a'},
          {'reference': 'P-2', 'why': 'b'},
        ],
      }),
      'Taken off 12 orders. 2 could not be: P-1, P-2',
    );
    expect(outDoneWords('Parfait', {'orders': 'keep'}), 'Parfait is out for today');
    expect(partRefundsWords(_Server().refunds), '₦3,500 to send back to 2 customers');
    expect(partRefundsWords([]), isNull);
  });

  Auth auth(_Server s, {List<String>? permissions}) {
    final f = Fixture('chats');
    final a = f.auth(also: s.answer);
    if (permissions != null) a.me = Me.fromJson({...f.json('/v1/me'), 'permissions': permissions});
    return a;
  }

  Future<void> show(WidgetTester t, Widget home, {double height = 900, TkMode mode = TkMode.light}) async {
    await t.pumpWidget(const SizedBox());
    t.view.physicalSize = Size(390, height);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
    await t.pumpWidget(TaskiemApp(mode: mode, home: home));
    await settle(t);
  }

  Future<void> tap(WidgetTester t, Finder f) async {
    await t.ensureVisible(f.first);
    await t.pumpAndSettle();
    await t.tap(f.first);
    await settle(t);
  }

  Widget item(Auth a) => TkSheet(
    title: 'Parfait',
    crumb: 'Products',
    body: ProductForm(auth: a, item: _parfait, onSaved: (_) {}, onCancel: () {}),
  );

  testWidgets('an item’s page: how it is sold, its limit with today, the choice saved', (t) async {
    final s = _Server();
    await show(t, item(auth(s)), height: 1700);
    expect(find.text('How it is sold'), findsOneWidget);
    for (final w in ['Counted stock', 'Made daily', 'Made to order', 'Not limited', 'A count goes down with each sale', 'Up to a number each day, back tomorrow']) {
      expect(find.text(w), findsOneWidget, reason: w);
    }
    expect(find.text('Daily limit'), findsOneWidget);
    expect(find.text('143 sold of 200 today'), findsOneWidget);
    expect(find.text('200'), findsOneWidget);
    expect(find.text('We’re out for today'), findsOneWidget);
    await looks(t, 'item-how-sold');
    // Made to order: saved at once, its cap's row.
    await tap(t, find.text('Made to order'));
    expect(s.sent.last, 'PUT /v1/order-items/parfait/kind {"kind":"to_order"}');
    expect(find.text('Most a day'), findsOneWidget);
    expect(find.text('143 today'), findsOneWidget);
    // Its cap, set on its sheet.
    await tap(t, find.bySemanticsLabel(RegExp('^Most a day')));
    await tap(t, find.bySemanticsLabel('One more').last);
    await tap(t, find.bySemanticsLabel('Save'));
    expect(s.sent.last, 'PUT /v1/order-items/parfait/kind {"kind":"to_order","day_cap":1}');
  });

  testWidgets('several places: a limit for each; the limit changed on its sheet', (t) async {
    final s = _Server(two: true);
    await show(t, item(auth(s)), height: 1800);
    expect(find.text('Main'), findsOneWidget);
    expect(find.text('Ikeja branch'), findsOneWidget);
    expect(find.text('12 sold today'), findsOneWidget);
    await tap(t, find.bySemanticsLabel(RegExp('^Ikeja branch')));
    expect(find.text('Daily limit at Ikeja branch'), findsOneWidget);
    await tap(t, find.bySemanticsLabel('One more').last);
    await tap(t, find.bySemanticsLabel('Save'));
    expect(s.sent.last, 'PUT /v1/order-items/parfait/kind {"kind":"daily","limits":{"$_main":200,"$_ikeja":1}}');
  });

  testWidgets('who handles orders only: seen, not changed; still out for today', (t) async {
    final s = _Server();
    await show(t, item(auth(s, permissions: const ['order.handle'])), height: 1700);
    expect(find.text('143 sold of 200 today'), findsOneWidget);
    await tap(t, find.text('Counted stock'));
    expect(s.sent, isEmpty);
    await tap(t, find.text('We’re out for today'));
    expect(find.text('Parfait is out for today'), findsOneWidget);
    expect(find.text('Mark out for today'), findsOneWidget);
    expect(find.textContaining('Remove'), findsNothing);
  });

  testWidgets('out for today with no orders: one button; then Back on sale today', (t) async {
    final s = _Server();
    await show(t, item(auth(s)), height: 1700);
    await tap(t, find.text('We’re out for today'));
    expect(find.text('Parfait is out for today'), findsOneWidget);
    expect(find.text('It shows sold out in your shop until tomorrow.'), findsOneWidget);
    await tap(t, find.text('Mark out for today'));
    expect(s.sent.last, 'POST /v1/order-items/parfait/out {"orders":"keep"}');
    expect(find.text('Parfait is out for today'), findsOneWidget, reason: 'the toast');
    expect(find.text('143 sold of 200 today · out for today'), findsOneWidget);
    await tap(t, find.text('Back on sale today'));
    expect(s.sent.last, 'DELETE /v1/order-items/parfait/out ');
    expect(find.text('We’re out for today'), findsOneWidget);
  });

  testWidgets('out for today with 14 orders: three shown, See all, Remove from all', (t) async {
    final s = _Server(orders: _fourteen);
    await show(t, item(auth(s)));
    await tap(t, find.text('We’re out for today'));
    expect(find.text('It shows sold out in your shop until tomorrow. 14 orders have it: 10 to accept, 4 being made.'), findsOneWidget);
    expect(find.text('Musa · 1 × Parfait'), findsOneWidget);
    expect(find.text('Kemi · 2 × Parfait'), findsOneWidget);
    expect(find.text('Tolu · 3 × Parfait'), findsOneWidget);
    expect(find.text('Ada · 4 × Parfait'), findsNothing);
    expect(find.text('paid'), findsNWidgets(2));
    expect(find.text('not paid'), findsOneWidget);
    expect(find.text('The rest of each order stays · ₦42,000 back to 6 paid customers · each is told'), findsOneWidget);
    expect(find.text('Decline all 14'), findsOneWidget);
    await looks(t, 'item-out-sheet');
    await tap(t, find.text('See all 14'));
    expect(find.text('Orders with Parfait'), findsOneWidget);
    expect(find.text('Ada · 4 × Parfait'), findsWidgets);
    await tap(t, find.bySemanticsLabel('Back to Parfait'));
    await tap(t, find.text('Remove Parfait from all 14'));
    expect(s.sent.last, 'POST /v1/order-items/parfait/out {"orders":"remove"}');
    expect(find.textContaining('Taken off 13 orders. 1 could not be: P-100000'), findsOneWidget);
    expect(find.textContaining('₦3,500 to send back by hand'), findsOneWidget);
    await tap(t, find.text('See'));
    expect(find.text('Money to send back'), findsOneWidget);
  });

  testWidgets('Decline all asks first', (t) async {
    final s = _Server(orders: _fourteen.take(2).toList());
    await show(t, item(auth(s)), height: 1700);
    await tap(t, find.text('We’re out for today'));
    expect(find.text('See all 2'), findsNothing);
    await tap(t, find.text('Decline all 2'));
    expect(find.text('Decline all 2?'), findsOneWidget);
    await tap(t, find.bySemanticsLabel('Decline all 2').last);
    expect(s.sent.last, 'POST /v1/order-items/parfait/out {"orders":"decline"}');
    expect(find.textContaining('Declined 1 order'), findsOneWidget);
  });

  testWidgets('To make today: from the Orders tab; its rows and +10 made', (t) async {
    final s = _Server();
    await show(t, OrdersTab(auth: auth(s), now: () => DateTime.utc(2026, 12, 17, 12)), height: 1400);
    expect(find.text('₦3,500 to send back to 2 customers'), findsOneWidget);
    expect(find.text('To make today ›'), findsOneWidget);
    await snap(t, 'orders-tab-to-make');
    await tap(t, find.text('To make today ›'));
    expect(find.text('Made daily'), findsOneWidget);
    expect(find.text('Made to order'), findsOneWidget);
    expect(find.text('Counted stock'), findsOneWidget);
    expect(find.text('177 made · 23 to make · 200 of 200 sold · Sold out'), findsOneWidget);
    expect(find.text('10 made · 30 to make · 40 sold'), findsOneWidget);
    expect(find.text('4 of 5 today'), findsOneWidget);
    expect(find.text('Next: K••• · P-ABC123'), findsOneWidget);
    expect(find.text('212 left'), findsOneWidget);
    await looks(t, 'to-make-today');
    await tap(t, find.bySemanticsLabel('10 more Parfait made'));
    expect(s.sent.last, 'POST /v1/order-items/parfait/made {"add":10}');
    expect(find.text('187 made · 13 to make · 200 of 200 sold · Sold out'), findsOneWidget);
    // Corrected with a number.
    await tap(t, find.bySemanticsLabel(RegExp('^Correct how many Parfait were made')));
    await tap(t, find.bySemanticsLabel('One fewer'));
    await tap(t, find.bySemanticsLabel('Save'));
    expect(s.sent.last, 'POST /v1/order-items/parfait/made {"add":-1}');
  });

  testWidgets('money to send back: the callout opens the list; Sent asks, then sends', (t) async {
    final s = _Server();
    await show(t, OrdersTab(auth: auth(s), now: () => DateTime.utc(2026, 12, 17, 12)), height: 1400);
    await tap(t, find.bySemanticsLabel('See the money to send back'));
    expect(find.text('Money to send back'), findsOneWidget);
    expect(find.text('P-DEF456 · Card refund failed: The card was closed'), findsOneWidget);
    expect(find.text('P-GHI789 · Going back to their card'), findsOneWidget);
    expect(find.text('Sent'), findsNWidgets(2));
    await looks(t, 'money-to-send-back');
    await tap(t, find.bySemanticsLabel('Sent ₦2,000 back for P-ABC123'));
    expect(find.text('Sent ₦2,000 back?'), findsOneWidget);
    await tap(t, find.text('Yes, it’s sent'));
    expect(s.sent.last, 'POST /v1/storefront/part-refunds/r1/refunded ');
    expect(find.text('P-ABC123'), findsNothing);
    expect(find.text('Sent'), findsOneWidget);
  });

  testWidgets('a cashier: no money note; To make today all the same', (t) async {
    final s = _Server();
    s.made = 0;
    await show(t, OrdersTab(auth: auth(s, permissions: const ['order.handle']), now: () => DateTime.utc(2026, 12, 17, 12)), height: 1400);
    expect(find.textContaining('to send back'), findsNothing);
    expect(find.text('To make today ›'), findsOneWidget, reason: 'who works the orders makes them');
  });

  for (final (name, page) in [('to-make', (Auth a) => ToMakePage(auth: a)), ('send-back', (Auth a) => PartRefundsPage(auth: a))]) {
    testWidgets('$name at large text on a small phone: nothing cut off, all pressable', (t) async {
      final s = _Server();
      await expectLargeText(t, TaskiemApp(mode: TkMode.dark, home: page(auth(s))), drive: (t) async {
        await settle(t);
        await snap(t, '$name-large');
        final cut = <String>[];
        void look(RenderObject r) {
          if (r is RenderParagraph && r.didExceedMaxLines) cut.add(r.text.toPlainText());
          r.visitChildren(look);
        }

        look(t.binding.renderViews.first);
        expect(cut, isEmpty);
      });
    });
  }
}

Future<void> settle(WidgetTester t) async {
  for (var i = 0; i < 8; i++) {
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 30)));
    await t.pump();
  }
  await t.pump(const Duration(milliseconds: 800));
}
