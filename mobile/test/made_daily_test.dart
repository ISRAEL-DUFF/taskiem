// What is made daily (a busy day, phase 5; docs/spec/busy-day.md): how an
// item is sold on its page (the choice saved, the sold-today line), We're
// out for today (with orders: Remove and Decline for who runs the shop;
// without: Mark out for today), To make today with +10 made, and the
// money to send back with Sent.

import 'dart:async';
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
import 'package:taskiem/kit/mobile.dart' show TkListRow, TkSection;
import 'package:taskiem/kit/page.dart' show TkPageScreen;
import 'package:taskiem/kit/open.dart' show TkOpen;
import 'package:taskiem/kit/sheet.dart' show TkSheet;
import 'package:taskiem/main.dart';
import 'package:taskiem/theme/theme.dart';

import 'guidelines.dart';
import 'looks.dart';
import 'support.dart';

const _main = '00000000-0000-0000-0000-000000000001';
const _ikeja = '00000000-0000-0000-0000-000000000002';

Map<String, dynamic> _order(String ref, String who, String stage, int q, {bool paid = false, int refund = 0, bool whole = false}) => {
  'reference': ref,
  'customer': who,
  'kind': 'order',
  'stage': stage,
  'quantity': q,
  'line_kobo': q * 150000,
  'paid': paid,
  if (refund > 0) 'refund_kobo': refund,
  if (whole) 'whole': true,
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

  /// The `place` each request asked by its query ('METHOD /path place').
  final asked = <String>[];

  /// Out for today at the second place (Ikeja branch).
  bool ikejaOut = false;

  /// GET /v1/orders/to-make, how many times, and the place each asked.
  int toMakeReads = 0;
  final toMakePlaces = <String?>[];

  /// The caller's places (settings' my_places; null: every place).
  List<String>? mine;

  /// The day's `to_make`: To make today's way in.
  bool toMakeOn = true;

  /// GET …/orders refused this many times more.
  int ordersFail = 0;

  /// GET /v1/storefront/catalogue answers with this.
  int catalogue = 200;

  /// POST …/out waits for this.
  Completer<void>? hold;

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
    if (req.url.queryParameters['place'] case final q?) asked.add('${req.method} $p $q');
    switch ((req.method, p)) {
      case ('GET', '/v1/order-settings'):
        return ok({'settings': <String, Object>{}, 'stages': <Object>[], 'places': places, 'my_places': ?mine});
      case ('GET', '/v1/order-items/parfait/kind'):
        return ok({
          ...kind,
          'today': [
            today,
            if (places.length > 1) {'place_id': _ikeja, 'sold': 12, 'made': 0, 'out': ikejaOut},
          ],
        });
      case ('PUT', '/v1/order-items/parfait/kind'):
        final b = (jsonDecode(req.body) as Map).cast<String, dynamic>();
        kind = {...b, 'set': true};
        return ok(kind);
      case ('GET', '/v1/order-items/parfait/orders'):
        if (ordersFail > 0) {
          ordersFail--;
          return ok({'error': 'The orders could not be read just now.'}, 500);
        }
        return ok({'orders': orders, 'count': orders.length, 'paid': _paid, 'refund_kobo': _refund});
      case ('POST', '/v1/order-items/parfait/out'):
        await hold?.future;
        final b = jsonDecode(req.body) as Map;
        final how = b['orders'] as String;
        // Changed since the person looked: nothing done.
        if (how != 'keep' && (b['expect_count'] != orders.length || b['expect_refund_kobo'] != _refund)) {
          return ok({'error': 'The orders changed.', 'count': orders.length, 'refund_kobo': _refund}, 409);
        }
        if (b['place_id'] == _ikeja) {
          ikejaOut = true;
        } else {
          today = {...today, 'out': true};
        }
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
        if (req.url.queryParameters['place'] == _ikeja) {
          ikejaOut = false;
        } else {
          today = {...today, 'out': false};
        }
        return ok({'out': false});
      case ('POST', '/v1/order-items/jollof/made'):
        return ok({'made': 20});
      case ('POST', '/v1/order-items/parfait/made'):
        made += ((jsonDecode(req.body) as Map)['add'] as num).toInt();
        return ok({'made': made});
      case ('GET', '/v1/orders/to-make'):
        toMakeReads++;
        final place = req.url.queryParameters['place'];
        toMakePlaces.add(place);
        if (place == 'all') return ok({'day': '2026-12-17', 'all': true, 'items': toMake});
        return ok({
          'day': '2026-12-17',
          if (places.length > 1) 'place_id': place ?? (mine?.first ?? _main),
          'items': place == _ikeja ? toMake.skip(1).toList() : toMake,
        });
      case ('GET', '/v1/storefront/part-refunds'):
        return ok({'part_refunds': refunds});
      case ('GET', '/v1/orders/today'):
        return ok({'day': '2026-12-17', 'orders': 214, 'total_kobo': 128400000, 'need_you': 0, 'need_rider': 0, 'to_make': toMakeOn, 'stages': []});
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
      case ('GET', '/v1/storefront/catalogue'):
        return catalogue == 200 ? ok({'items': <Object>[]}) : ok({'error': 'Not now.'}, catalogue);
    }
    if (req.method == 'POST' && p.startsWith('/v1/storefront/part-refunds/')) {
      final id = p.split('/')[4];
      final r = refunds.firstWhere((x) => x['id'] == id);
      refunds = refunds.where((x) => x['id'] != id).toList();
      return ok({...r, 'status': 'refunded'});
    }
    return null;
  }

  /// Every paid order (the server's `paid`), and what Remove gives back.
  int get _paid => orders.where((o) => o['paid'] == true).length;
  int get _refund => orders.fold<int>(0, (s, o) => s + ((o['refund_kobo'] as int?) ?? 0));
}

final _parfait = {'id': 'parfait', 'name': 'Parfait', 'price_kobo': 150000, 'available': true, 'stock': null, 'category': 'Desserts'};

/// Ten to accept, one waiting to be paid, three being made; six paid, of
/// which four get money back (P-100008 and P-100010 are all Parfait:
/// declined, refunded whole).
final _fourteen = [
  for (var i = 0; i < 14; i++)
    _order(
      'P-${(100000 + i).toString()}',
      ['Musa', 'Kemi', 'Tolu', 'Ada'][i % 4],
      i < 10 ? 'to_accept' : (i == 10 ? 'awaiting' : 'working'),
      1 + i % 4,
      paid: i % 2 == 0 && i < 12,
      refund: i % 2 == 0 && i < 8 ? 700000 : 0,
      whole: i == 8 || i == 10,
    ),
];

void main() {
  setUpAll(loadFonts);

  test('the words', () {
    expect(soldTodayLine(143, 200), '143 sold of 200 today');
    expect(soldTodayLine(200, 200, out: true), '200 sold of 200 today · out for today');
    expect(soldTodayLine(12, 0), '12 sold today');
    expect(capTodayLine(4, 5), '4 of 5 today');
    expect(ordersHaveIt(_fourteen), '14 orders have it: 10 to accept, 1 waiting to be paid, 3 being made.');
    expect(ordersHaveIt([_order('P-1', 'A', 'awaiting', 1)]), '1 order has it: 1 waiting to be paid.');
    expect(paidBack(_fourteen), 4, reason: 'the paid orders that are all Parfait are declined, not part-refunded');
    expect(removeFoot(n: 14, paid: 6, refundKobo: 4200000), 'The rest of each order stays · ₦42,000 back to 6 paid customers · each is told');
    expect(removeFoot(n: 14, paid: 0, refundKobo: 0), 'The rest of each order stays · each is told');
    expect(removeFoot(n: 1, paid: 1, refundKobo: 200000), 'The rest of the order stays · ₦2,000 back to the customer · the customer is told');
    expect(removeFoot(n: 1, paid: 0, refundKobo: 0), 'The rest of the order stays · the customer is told');
    expect(madeLine({'made': 177, 'to_make': 23, 'sold': 200, 'limit': 200, 'sold_out': true}), '177 of 200 made · sold out');
    expect(madeLine({'made': 10, 'to_make': 30, 'sold': 40}), '10 of 40 made · 40 sold');
    expect(madeLine({'made': 0, 'to_make': 0, 'sold': 0, 'out': true, 'sold_out': true}), '0 of 0 made · 0 sold · out for today');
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

  Widget item(Auth a) => TkOpen(
    child: TkSheet(
      title: 'Parfait',
      whole: true,
      body: ProductForm(auth: a, item: _parfait, onSaved: (_) {}, onCancel: () {}),
    ),
  );

  testWidgets('an item’s page: how it is sold, its limit with today, the choice saved', (t) async {
    final s = _Server();
    await show(t, item(auth(s)), height: 1700);
    expect(find.text('How it is sold'), findsOneWidget);
    for (final w in ['Counted stock', 'Made daily', 'Made to order', 'Not limited', 'A count goes down with each sale', 'Up to a number each day, back tomorrow']) {
      expect(find.text(w), findsOneWidget, reason: w);
    }
    expect(find.text('Daily limit'), findsOneWidget);
    expect(find.text('143 sold of 200'), findsOneWidget);
    expect(find.text('200'), findsOneWidget);
    expect(find.text('We’re out for today'), findsOneWidget);
    await looks(t, 'item-how-sold');
    // Made to order: saved at once, its cap's row.
    await tap(t, find.text('Made to order'));
    expect(s.sent.last, 'PUT /v1/order-items/parfait/kind {"kind":"to_order"}');
    expect(find.text('Most a day'), findsOneWidget);
    expect(find.text('143 sold'), findsOneWidget);
    // Its cap, set on its sheet, once the notice has gone.
    await t.pump(const Duration(seconds: 4));
    await settle(t);
    await tap(t, find.bySemanticsLabel(RegExp('^Most a day')));
    await tap(t, find.bySemanticsLabel('One more').last);
    await tap(t, find.bySemanticsLabel('Save'));
    expect(s.sent.last, 'PUT /v1/order-items/parfait/kind {"kind":"to_order","day_cap":1}');
  });

  testWidgets('no storefront set up: no photos yet, and one can be added; not read: said, and Try again', (t) async {
    final s = _Server()..catalogue = 404;
    await show(t, item(auth(s)), height: 1700);
    expect(find.text('Its photos did not load.'), findsNothing);
    expect(find.text('Camera'), findsOneWidget);
    await t.pumpWidget(const SizedBox());
    s.catalogue = 500;
    await show(t, item(auth(s)), height: 1700);
    expect(find.text('Its photos did not load.'), findsOneWidget);
    expect(find.text('Camera'), findsNothing);
    s.catalogue = 200;
    await tap(t, find.text('Try again'));
    expect(find.text('Its photos did not load.'), findsNothing);
    expect(find.text('Camera'), findsOneWidget);
  });

  testWidgets('several places: a limit for each; the limit changed on its sheet', (t) async {
    final s = _Server(two: true);
    await show(t, item(auth(s)), height: 1800);
    expect(find.text('Main'), findsOneWidget);
    expect(find.text('Ikeja branch'), findsOneWidget);
    expect(find.text('Daily limit · 12 sold today'), findsOneWidget);
    await tap(t, find.bySemanticsLabel(RegExp('^Ikeja branch')));
    expect(find.text('Daily limit at Ikeja branch'), findsOneWidget);
    await tap(t, find.bySemanticsLabel('One more').last);
    await tap(t, find.bySemanticsLabel('Save'));
    expect(s.sent.last, 'PUT /v1/order-items/parfait/kind {"kind":"daily","limits":{"$_main":200,"$_ikeja":1}}');
  });

  testWidgets('who handles orders only: seen, not changed; still out for today', (t) async {
    final s = _Server();
    await show(t, item(auth(s, permissions: const ['order.handle'])), height: 1700);
    expect(find.text('143 sold of 200'), findsOneWidget);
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
    expect(find.text('143 sold of 200 · out for today'), findsOneWidget);
    await tap(t, find.text('Back on sale today'));
    expect(s.sent.last, 'DELETE /v1/order-items/parfait/out ');
    expect(find.text('We’re out for today'), findsOneWidget);
  });

  testWidgets('out for today with 14 orders: three shown, See all, Remove from all', (t) async {
    final s = _Server(orders: _fourteen);
    await show(t, item(auth(s)));
    await tap(t, find.text('We’re out for today'));
    expect(find.text('It shows sold out in your shop until tomorrow. 14 orders have it: 10 to accept, 1 waiting to be paid, 3 being made.'), findsOneWidget);
    expect(find.text('Musa · 1 × Parfait'), findsOneWidget);
    expect(find.text('Kemi · 2 × Parfait'), findsOneWidget);
    expect(find.text('Tolu · 3 × Parfait'), findsOneWidget);
    expect(find.text('Ada · 4 × Parfait'), findsNothing);
    expect(find.text('paid'), findsNWidgets(2));
    expect(find.text('not paid'), findsOneWidget);
    // Six are paid; two of them are all Parfait (declined, refunded
    // whole): money goes back to four.
    expect(find.text('The rest of each order stays · ₦28,000 back to 4 paid customers · each is told'), findsOneWidget);
    expect(find.text('Decline all 14'), findsOneWidget);
    expect(find.text('Only mark it out; keep the orders'), findsOneWidget);
    expect(find.text(outKeptLine), findsNothing);
    await looks(t, 'item-out-sheet');
    await tap(t, find.text('See all 14'));
    expect(find.text('Orders with Parfait'), findsOneWidget);
    expect(find.text('Ada · 4 × Parfait'), findsWidgets);
    expect(find.text('P-100010 · waiting to be paid'), findsOneWidget);
    expect(find.text('P-100011 · being made'), findsOneWidget);
    expect(find.text('P-100009 · to accept'), findsOneWidget);
    await tap(t, find.bySemanticsLabel('Back to Parfait'));
    await tap(t, find.text('Remove Parfait from all 14'));
    expect(s.sent.last, 'POST /v1/order-items/parfait/out {"orders":"remove","expect_count":14,"expect_refund_kobo":2800000}');
    expect(find.textContaining('Taken off 13 orders. 1 could not be: P-100000'), findsOneWidget);
    expect(find.textContaining('₦3,500 to send back by hand'), findsOneWidget);
    await tap(t, find.text('See'));
    expect(find.text('Money to send back'), findsOneWidget);
    expect(find.bySemanticsLabel('Back to Parfait'), findsOneWidget, reason: 'opened from the item, back goes there');
    expect(find.bySemanticsLabel('Back to Orders'), findsNothing);
  });

  testWidgets('who runs the shop may also only mark it out, the orders kept', (t) async {
    final s = _Server(orders: _fourteen);
    await show(t, item(auth(s)), height: 1200);
    await tap(t, find.text('We’re out for today'));
    await tap(t, find.text('Only mark it out; keep the orders'));
    expect(s.sent.last, 'POST /v1/order-items/parfait/out {"orders":"keep"}');
    expect(find.text('Parfait is out for today'), findsOneWidget, reason: 'the toast');
  });

  testWidgets('who handles orders only, with orders: told the orders keep it', (t) async {
    final s = _Server(orders: _fourteen.take(2).toList());
    await show(t, item(auth(s, permissions: const ['order.handle'])), height: 1700);
    await tap(t, find.text('We’re out for today'));
    expect(find.text(outKeptLine), findsOneWidget);
    expect(find.textContaining('Remove'), findsNothing);
    expect(find.textContaining('Decline'), findsNothing);
    await tap(t, find.text('Mark out for today'));
    expect(s.sent.last, 'POST /v1/order-items/parfait/out {"orders":"keep"}');
  });

  testWidgets('one order: said as one', (t) async {
    final s = _Server(orders: [_fourteen.first]);
    await show(t, item(auth(s)), height: 1700);
    await tap(t, find.text('We’re out for today'));
    expect(find.text('It shows sold out in your shop until tomorrow. 1 order has it: 1 to accept.'), findsOneWidget);
    expect(find.text('Remove Parfait from the order'), findsOneWidget);
    expect(find.text('Decline the order'), findsOneWidget);
    expect(find.text('The rest of the order stays · ₦7,000 back to the customer · the customer is told'), findsOneWidget);
    expect(find.textContaining('all 1'), findsNothing);
    await tap(t, find.text('Decline the order'));
    expect(find.text('Decline the order?'), findsOneWidget);
    await tap(t, find.bySemanticsLabel('Decline the order').last);
    expect(s.sent.last, 'POST /v1/order-items/parfait/out {"orders":"decline","expect_count":1,"expect_refund_kobo":700000}');
  });

  testWidgets('with several places: the place it is out at in the title', (t) async {
    final s = _Server(two: true);
    await show(t, item(auth(s)), height: 1800);
    await tap(t, find.text('We’re out for today'));
    expect(find.text('Parfait is out for today at Main'), findsOneWidget);
  });

  testWidgets('the orders changed while the sheet was open: not acted on, read again, said', (t) async {
    final s = _Server(orders: _fourteen.take(2).toList());
    await show(t, item(auth(s)), height: 1700);
    await tap(t, find.text('We’re out for today'));
    expect(find.text('Remove Parfait from all 2'), findsOneWidget);
    // A third order comes in, paid, meanwhile.
    s.orders = [..._fourteen.take(2), _fourteen[2]];
    await tap(t, find.text('Remove Parfait from all 2'));
    expect(s.sent.last, 'POST /v1/order-items/parfait/out {"orders":"remove","expect_count":2,"expect_refund_kobo":700000}');
    expect(s.today['out'], isFalse, reason: 'nothing done');
    expect(find.text(outChangedLine), findsOneWidget);
    expect(find.text('Parfait is out for today'), findsOneWidget, reason: 'the sheet stays open');
    expect(find.text('Remove Parfait from all 3'), findsOneWidget, reason: 'the new numbers');
    expect(find.text('The rest of each order stays · ₦14,000 back to 2 paid customers · each is told'), findsOneWidget);
    await tap(t, find.text('Remove Parfait from all 3'));
    expect(s.sent.last, 'POST /v1/order-items/parfait/out {"orders":"remove","expect_count":3,"expect_refund_kobo":1400000}');
    expect(find.text(outChangedLine), findsNothing);
    expect(find.textContaining('Taken off 2 orders'), findsOneWidget);
  });

  testWidgets('the orders could not be read: Try again, and Mark out for today still works', (t) async {
    final s = _Server(orders: _fourteen.take(2).toList())..ordersFail = 1;
    await show(t, item(auth(s)), height: 1700);
    await tap(t, find.text('We’re out for today'));
    expect(find.text('The orders could not be read just now.'), findsOneWidget);
    expect(find.text('Try again'), findsOneWidget);
    await tap(t, find.text('Try again'));
    expect(find.text('Remove Parfait from all 2'), findsOneWidget);
    expect(find.text('Try again'), findsNothing);
    await tap(t, find.bySemanticsLabel('Close').last);
    s.ordersFail = 1;
    await tap(t, find.text('We’re out for today'));
    expect(find.text('Try again'), findsOneWidget);
    await tap(t, find.text('Mark out for today'));
    expect(s.sent.last, 'POST /v1/order-items/parfait/out {"orders":"keep"}');
  });

  testWidgets('while it is sent the button says so, and the others wait', (t) async {
    final s = _Server(orders: _fourteen.take(2).toList())..hold = Completer<void>();
    await show(t, item(auth(s)), height: 1700);
    await tap(t, find.text('We’re out for today'));
    await t.tap(find.text('Remove Parfait from all 2'));
    await t.pump();
    await t.pump();
    expect(find.text('Removing…'), findsOneWidget);
    await t.tap(find.text('Decline all 2'), warnIfMissed: false);
    await t.pump();
    expect(find.text('Decline all 2?'), findsNothing, reason: 'nothing else while one is sent');
    s.hold!.complete();
    await settle(t);
    expect(s.sent.where((x) => x.startsWith('POST /v1/order-items/parfait/out')).length, 1);
    expect(find.textContaining('Taken off 1 order'), findsOneWidget);
  });

  testWidgets('Decline all asks first', (t) async {
    final s = _Server(orders: _fourteen.take(2).toList());
    await show(t, item(auth(s)), height: 1700);
    await tap(t, find.text('We’re out for today'));
    expect(find.text('See all 2'), findsNothing);
    await tap(t, find.text('Decline all 2'));
    expect(find.text('Decline all 2?'), findsOneWidget);
    await tap(t, find.bySemanticsLabel('Decline all 2').last);
    expect(s.sent.last, 'POST /v1/order-items/parfait/out {"orders":"decline","expect_count":2,"expect_refund_kobo":700000}');
    expect(find.textContaining('Declined 1 order'), findsOneWidget);
  });

  testWidgets('To make today: from the Orders tab; its rows and +10 made', (t) async {
    final s = _Server();
    await show(t, OrdersTab(auth: auth(s), now: () => DateTime.utc(2026, 12, 17, 12)), height: 1400);
    expect(find.text('₦3,500 to send back to 2 customers'), findsOneWidget);
    expect(find.text('To make today'), findsOneWidget);
    expect(find.textContaining('›'), findsNothing, reason: 'no chevrons');
    expect(s.toMakeReads, 0, reason: "the day's to_make says whether to show it");
    await snap(t, 'orders-tab-to-make');
    await tap(t, find.text('To make today'));
    expect(find.text('Made daily'), findsOneWidget);
    expect(find.text('Made to order'), findsOneWidget);
    expect(find.text('Counted stock'), findsOneWidget);
    expect(find.text('177 of 200 made · sold out'), findsOneWidget);
    expect(find.text('10 of 40 made · 40 sold'), findsOneWidget);
    expect(find.text('4 of 5'), findsOneWidget);
    expect(find.text('today'), findsOneWidget, reason: 'under the count');
    expect(find.text('Next: K••• · P-ABC123'), findsOneWidget);
    expect(find.text('212 left'), findsOneWidget);
    await looks(t, 'to-make-today');
    await tap(t, find.bySemanticsLabel('10 more Parfait made'));
    expect(s.sent.last, 'POST /v1/order-items/parfait/made {"add":10}');
    expect(find.text('187 of 200 made · sold out'), findsOneWidget);
    // Corrected with a number: 186, from the 187 shown.
    await tap(t, find.bySemanticsLabel(RegExp('^Correct how many Parfait were made')));
    await tap(t, find.bySemanticsLabel('One fewer'));
    // Meanwhile the kitchen added 10 more: the change is from what is made now.
    s.made = 197;
    // The last one's word is over the sheet's foot for its 3 s.
    await t.pump(const Duration(seconds: 4));
    await tap(t, find.bySemanticsLabel('Save'));
    expect(s.sent.last, 'POST /v1/order-items/parfait/made {"add":-11}');
    expect(s.made, 186);
    expect(find.text('186 of 200 made · sold out'), findsOneWidget, reason: "the server's count");
    expect(find.text('Parfait: 186 made today'), findsOneWidget);
  });

  for (final mode in [TkMode.light, TkMode.dark]) {
  testWidgets('To make today at two places: the place chip, the server’s place first, the one picked read and made at (${mode.name})', (t) async {
    final s = _Server(two: true);
    await show(t, ToMakePage(auth: auth(s)), mode: mode);
    expect(find.text('Place: Main'), findsOneWidget);
    expect(s.toMakePlaces.first, isNull, reason: 'the server chooses first');
    await snap(t, 'to-make-places-${mode.name}');
    await tap(t, find.bySemanticsLabel('Place: Main. Change the place'));
    expect(find.text('All places'), findsOneWidget, reason: 'two or more of theirs');
    await snap(t, 'to-make-places-picker-${mode.name}');
    await tap(t, find.text('Ikeja branch'));
    expect(find.text('Place: Ikeja branch'), findsOneWidget);
    expect(s.toMakePlaces.last, _ikeja);
    expect(find.text('Parfait'), findsNothing);
    await tap(t, find.bySemanticsLabel('10 more Jollof rice made'));
    expect(s.sent.last, 'POST /v1/order-items/jollof/made {"add":10,"place_id":"$_ikeja"}');
  });
  }

  for (final mode in [TkMode.light, TkMode.dark]) {
    testWidgets('To make today under All places: read with place=all, nothing made recorded there (${mode.name})', (t) async {
      final s = _Server(two: true);
      await show(t, ToMakePage(auth: auth(s)), mode: mode);
      await tap(t, find.bySemanticsLabel('Place: Main. Change the place'));
      await tap(t, find.text('All places'));
      expect(s.toMakePlaces.last, 'all');
      expect(find.text('Place: All places'), findsOneWidget);
      expect(find.text('177 of 200 made · sold out'), findsOneWidget, reason: 'the counts, added up by the server');
      expect(find.text('+10 made'), findsNothing);
      expect(find.bySemanticsLabel(RegExp('^Correct how many')), findsNothing);
      expect(find.text(toMakeAllLine), findsOneWidget);
      await snap(t, 'to-make-all-${mode.name}');
      // Polled again: still all places.
      await t.pump(const Duration(seconds: 16));
      await settle(t);
      expect(s.toMakePlaces.last, 'all');
      // A place again: its buttons back.
      await tap(t, find.bySemanticsLabel('Place: All places. Change the place'));
      await tap(t, find.text('Ikeja branch'));
      expect(s.toMakePlaces.last, _ikeja);
      expect(find.text('+10 made'), findsWidgets);
      expect(find.text(toMakeAllLine), findsNothing);
      expect(s.sent.where((x) => x.contains('/made')), isEmpty);
    });
  }

  for (final mode in [TkMode.light, TkMode.dark]) {
    testWidgets('an item’s page at two of the person’s places: the place chip says where out, back on sale and made act (${mode.name})', (t) async {
      final s = _Server(two: true);
      await show(t, item(auth(s)), height: 1900, mode: mode);
      expect(find.text('Place: Main'), findsOneWidget, reason: 'today’s first');
      expect(find.text('Made today at Main'), findsOneWidget);
      await snap(t, 'item-places-${mode.name}');
      await tap(t, find.bySemanticsLabel('Place: Main. Change the place'));
      // The sheet's (the page has the place's limit row too).
      await tap(t, find.text('Ikeja branch').last);
      expect(find.text('Place: Ikeja branch'), findsOneWidget);
      expect(find.text('Made today at Ikeja branch'), findsOneWidget);
      // Out at Ikeja branch: its orders read there, marked out there.
      await tap(t, find.text('We’re out for today'));
      expect(find.text('Parfait is out for today at Ikeja branch'), findsOneWidget);
      expect(s.asked, contains('GET /v1/order-items/parfait/orders $_ikeja'));
      await tap(t, find.text('Mark out for today'));
      expect(s.sent.last, 'POST /v1/order-items/parfait/out {"orders":"keep","place_id":"$_ikeja"}');
      expect(find.text('Back on sale today'), findsOneWidget, reason: 'out at Ikeja branch');
      // Back on sale there.
      await tap(t, find.text('Back on sale today'));
      expect(s.sent.last, startsWith('DELETE /v1/order-items/parfait/out'));
      expect(s.asked.last, 'DELETE /v1/order-items/parfait/out $_ikeja');
      expect(find.text('Parfait is on sale again today at Ikeja branch'), findsOneWidget);
      // Made there, once the notice has gone.
      await t.pump(const Duration(seconds: 4));
      await settle(t);
      await tap(t, find.byKey(const ValueKey('made today')));
      await tap(t, find.bySemanticsLabel('One more').last);
      await tap(t, find.bySemanticsLabel('Save'));
      expect(s.sent.last, 'POST /v1/order-items/parfait/made {"add":1,"place_id":"$_ikeja"}');
    });
  }

  testWidgets('an item’s page at one of the person’s places: no chip, nothing named sent', (t) async {
    final s = _Server();
    await show(t, item(auth(s)), height: 1700);
    expect(find.textContaining('Place:'), findsNothing);
    expect(find.text('Made today'), findsOneWidget);
    await tap(t, find.text('We’re out for today'));
    await tap(t, find.text('Mark out for today'));
    expect(s.sent.last, 'POST /v1/order-items/parfait/out {"orders":"keep"}');
    expect(s.asked, isEmpty);
  });

  testWidgets('To make today: one place, or staff limited to one of two: no chip', (t) async {
    final one = _Server();
    await show(t, ToMakePage(auth: auth(one)));
    expect(find.textContaining('Place:'), findsNothing);
    final limited = _Server(two: true)..mine = [_ikeja];
    await show(t, ToMakePage(auth: auth(limited)));
    expect(find.textContaining('Place:'), findsNothing);
    expect(find.text('Ikeja branch'), findsOneWidget, reason: 'their place named under the title');
  });

  testWidgets('To make today is not shown when nothing is made daily or to order; never read on polls', (t) async {
    final s = _Server()..toMakeOn = false;
    await show(t, OrdersTab(auth: auth(s), now: () => DateTime.utc(2026, 12, 17, 12)), height: 1400);
    expect(find.text('To make today'), findsNothing);
    await t.pump(const Duration(seconds: 31));
    await settle(t);
    expect(s.toMakeReads, 0);
  });

  testWidgets('money to send back: the callout opens the list; Sent asks, then sends', (t) async {
    final s = _Server();
    await show(t, OrdersTab(auth: auth(s), now: () => DateTime.utc(2026, 12, 17, 12)), height: 1400);
    await tap(t, find.bySemanticsLabel('See the money to send back'));
    expect(find.text('Money to send back'), findsOneWidget);
    expect(find.text('card refund failed: The card was closed'), findsOneWidget);
    expect(find.text('P-GHI789 · Going back to their card'), findsOneWidget);
    expect(find.text('Mark sent'), findsNWidgets(2), reason: 'the failed one is sent by hand too');
    await looks(t, 'money-to-send-back');
    await tap(t, find.bySemanticsLabel(RegExp('^Sent ₦2,000 back for P-ABC123')));
    expect(find.text('Sent the money back?'), findsOneWidget);
    await tap(t, find.text('Yes, it’s sent'));
    expect(s.sent.last, 'POST /v1/storefront/part-refunds/r1/refunded ');
    expect(find.textContaining('P-ABC123'), findsNothing);
    expect(find.text('Mark sent'), findsOneWidget, reason: 'the failed one still waits');
    expect(find.bySemanticsLabel('Back to Orders'), findsOneWidget);
  });

  testWidgets('money to send back: a double tap on Sent asks once; No leaves it to tap again', (t) async {
    final s = _Server();
    await show(t, PartRefundsPage(auth: auth(s)), height: 1000);
    final sent = find.bySemanticsLabel(RegExp('^Sent ₦2,000 back for P-ABC123'));
    // Two presses before the question is drawn (the navigator lets the
    // second through no more than the first).
    final press = t.widget<TkListRow>(find.byKey(const ValueKey('refund r1'))).onTap!;
    press();
    press();
    await settle(t);
    expect(find.text('Sent the money back?'), findsOneWidget);
    await tap(t, find.text('Not yet'));
    expect(find.text('Sent the money back?'), findsNothing);
    expect(s.sent, isEmpty);
    await tap(t, sent);
    expect(find.text('Sent the money back?'), findsOneWidget, reason: 'asked again after Not yet');
  });

  testWidgets('a row with only the part still to come draws it from nought', (t) async {
    await show(t, TkPageScreen(title: 'Row', children: [TkSection(children: [TkListRow(title: 'Parfait', levelAfter: 0.5, chevron: false)])]));
    expect(
      find.byWidgetPredicate((w) => w is FractionallySizedBox && w.widthFactor == 0.5),
      findsOneWidget,
    );
  });

  testWidgets('a cashier: no money note; To make today all the same', (t) async {
    final s = _Server();
    s.made = 0;
    await show(t, OrdersTab(auth: auth(s, permissions: const ['order.handle']), now: () => DateTime.utc(2026, 12, 17, 12)), height: 1400);
    expect(find.textContaining('to send back'), findsNothing);
    expect(find.text('To make today'), findsOneWidget, reason: 'who works the orders makes them');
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
