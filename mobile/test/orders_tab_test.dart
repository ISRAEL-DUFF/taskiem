// The home's Orders tab, the queue of a busy day (docs/spec/busy-day.md,
// phase 2): the day under the title, the stages as chips with counts,
// landing where the work is, one list of customers' and linked
// businesses' orders with their marks, Show more, selecting several and
// acting on them, a swipe to move one on with Undo, Take 10, and I'm on it
// on an order's own screen; under the queue, orders to suppliers and the
// full histories, each as the person may see them.

import 'dart:convert';

import 'package:flutter/rendering.dart';
import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:taskiem/api/api.g.dart' show Me;
import 'package:taskiem/app/auth.dart';
import 'package:taskiem/chat/order_decide.dart' show decideLines;
import 'package:taskiem/chat/order_take.dart' show OrderTakeRow;
import 'package:taskiem/chat/orders_tab.dart';
import 'package:taskiem/chat/purchases_page.dart' show PurchasePage;
import 'package:taskiem/chat/storefront_orders_page.dart' show StorefrontOrderPage, StorefrontOrdersPage;
import 'package:taskiem/chat/trade_orders_page.dart' show TradeOrderPage, TradeOrdersPage;
import 'package:taskiem/main.dart';
import 'package:taskiem/theme/theme.dart';

import 'looks.dart';
import 'guidelines.dart';
import 'support.dart';

final _purchases = [
  {
    'id': 'P1',
    'reference': 'PO-0012',
    'supplier': 'Bayo Rice Mills',
    'status': 'sent',
    'seller_status': 'delivered',
    'link_id': 'L1',
    'total_kobo': 15600000,
    'lines': [],
  },
];

Map<String, dynamic> _row(
  String ref,
  String who, {
  String stage = 'to_accept',
  String? next,
  String? nextName,
  String items = '1 × Jollof rice',
  int total = 1500000,
  String payment = 'unpaid',
  Map<String, dynamic>? taken,
  bool note = false,
  bool linked = false,
  bool itself = false,
  String created = '2026-11-12T11:00:00Z',
  String fulfilment = 'pickup',
}) => {
  'id': 'id-$ref',
  'reference': ref,
  'kind': linked ? 'trade' : 'order',
  'linked': linked,
  'stage': stage,
  'stage_name': stage,
  'next': ?next,
  'next_name': ?nextName,
  'who': who,
  'items': items,
  'total_kobo': total,
  'payment': payment,
  'note': note,
  'fulfilment': fulfilment,
  'zone': '',
  'place_id': '00000000-0000-0000-0000-000000000001',
  'created_at': created,
  'accepted_by_itself': itself,
  'taken': ?taken,
};

/// The stand-in server: the queue in its stages, the day, and what is sent.
class _Server {
  _Server({this.toAccept = true, this.places = false, this.untold = false});

  /// Ready two is to be collected and its customer was not told.
  final bool untold;

  /// Two places (phase 7): today lists them, AK-2 at Lekki.
  final bool places;
  static const lekki = '00000000-0000-0000-0000-000000000003';
  final todays = <Map<String, String>>[];

  /// Whether anything waits to be accepted (else the queue lands on
  /// Preparing).
  final bool toAccept;

  /// A page of the queue, as the server cuts it.
  int page = 50;

  /// Sent: 'POST /path {body}'.
  final sent = <String>[];
  final batches = <Map<String, dynamic>>[];
  final queues = <Map<String, String>>[];

  /// The batch answers these as not moved, with why.
  Map<String, String> refuse = {};

  /// Take answers 409 (Ada is on it) this many times first.
  int takeRefusals = 1;

  late final rows = <String, List<Map<String, dynamic>>>{
    'to_accept': toAccept
        ? [
            _row('AK-1', 'Ngozi Okafor', items: '2 × Parfait, 1 × Jollof rice', payment: 'paid', created: '2026-11-12T11:00:00Z'),
            _row('AK-2', 'Tunde Bello', taken: {'user_id': 'u2', 'name': 'Cas Bello', 'mine': false, 'since': '2026-11-12T11:50:00Z'}, created: '2026-11-12T11:30:00Z'),
            _row('PO-9', 'Rivers Foods', linked: true, note: true, payment: 'credit', created: '2026-11-12T11:48:00Z'),
          ]
        : [],
    'working': [
      for (var i = 1; i <= 12; i++)
        _row(
          'PR-$i',
          'Preparing person $i',
          stage: 'working',
          next: 'ready',
          nextName: 'Ready',
          taken: i == 1 ? {'user_id': 'u1', 'name': 'Me', 'mine': true, 'since': '2026-11-12T11:50:00Z'} : null,
          itself: i == 2,
          payment: i == 3 ? 'on_delivery' : 'unpaid',
          created: '2026-11-12T${(9 + i ~/ 6).toString().padLeft(2, '0')}:${(i * 4).toString().padLeft(2, '0')}:00Z',
        ),
    ],
    'ready': [
      _row('RD-1', 'Ready one', stage: 'ready', next: 'on_the_way', nextName: 'On the way', fulfilment: 'delivery'),
      _row('RD-2', 'Ready two', stage: 'ready', next: untold ? 'tell_ready' : 'done', nextName: untold ? 'Ready to collect' : 'Done'),
      _row('RD-3', 'Ready three', stage: 'ready', next: 'deliver_self', nextName: 'I’ll deliver it', fulfilment: 'delivery'),
    ],
    'on_the_way': [_row('OW-1', 'Out one', stage: 'on_the_way', next: 'done', nextName: 'Done', fulfilment: 'delivery')],
    'done': [],
    'cancelled': [],
  };

  List<Map<String, dynamic>> get tabs => [
    {'stage': 'to_accept', 'name': 'To accept', 'orders': rows['to_accept']!.length, 'total_kobo': 4500000},
    {'stage': 'awaiting', 'name': 'Waiting for the customer', 'orders': 0, 'total_kobo': 0},
    {'stage': 'working', 'name': 'Preparing', 'orders': 12, 'total_kobo': 18000000},
    {'stage': 'ready', 'name': 'Ready', 'orders': 2, 'total_kobo': 3000000},
    {'stage': 'on_the_way', 'name': 'On the way', 'orders': 1, 'total_kobo': 1500000},
    {'stage': 'done', 'name': 'Done', 'orders': 40, 'total_kobo': 60000000},
    {'stage': 'cancelled', 'name': 'Cancelled', 'orders': 3, 'total_kobo': 0},
  ];

  http.Response ok(Object? b, [int code = 200]) => http.Response(b == null ? '' : jsonEncode(b), code, headers: {'content-type': 'application/json'});

  Future<http.Response?> answer(http.Request req) async {
    final p = req.url.path;
    if (req.method != 'GET') sent.add('${req.method} $p ${req.body}');
    switch ((req.method, p)) {
      case ('GET', '/v1/orders/today'):
        final place = req.url.queryParameters['place'];
        todays.add(req.url.queryParameters);
        return ok({
          'day': '2026-11-12',
          'orders': 214,
          'total_kobo': 128400000,
          'need_you': place == null ? 3 : (place == lekki ? 1 : 2),
          'stages': [],
          if (places)
            'places': [
              {'id': '00000000-0000-0000-0000-000000000001', 'name': 'Ikeja kitchen', 'pickup': true, 'zones': [], 'main': true},
              {'id': lekki, 'name': 'Lekki shop', 'pickup': true, 'zones': [], 'main': false},
            ],
        });
      case ('GET', '/v1/orders/queue'):
        final q = req.url.queryParameters;
        queues.add(q);
        final stage = q['stage'] ?? 'to_accept';
        var list = [
          for (final r in rows[stage] ?? const <Map<String, dynamic>>[])
            places && r['reference'] == 'AK-2' ? {...r, 'place_id': lekki} : r,
        ];
        if (q['place'] != null) list = list.where((r) => r['place_id'] == q['place']).toList();
        if (q['kind'] != null) list = list.where((r) => (r['linked'] == true) == (q['kind'] == 'linked')).toList();
        if (q['payment'] != null) list = list.where((r) => r['payment'] == q['payment']).toList();
        final from = int.tryParse(q['cursor'] ?? '') ?? 0;
        final to = (from + page).clamp(0, list.length);
        return ok({'stage': stage, 'orders': list.sublist(from, to), 'tabs': tabs, if (to < list.length) 'next_cursor': '$to'});
      case ('POST', '/v1/orders/AK-1/place'):
        final to = (jsonDecode(req.body) as Map)['place_id'] as String;
        rows['to_accept'] = [for (final r in rows['to_accept']!) r['reference'] == 'AK-1' ? {...r, 'place_id': to} : r];
        return ok({'reference': 'AK-1', 'place_id': to});
      case ('POST', '/v1/orders/batch'):
        final b = (jsonDecode(req.body) as Map).cast<String, dynamic>();
        batches.add(b);
        final refs = (b['references'] as List).cast<String>();
        return ok({
          'action': b['action'],
          'moved': [for (final r in refs) if (!refuse.containsKey(r)) r],
          'not_moved': [for (final r in refs) if (refuse.containsKey(r)) {'reference': r, 'why': refuse[r]}],
        });
      case ('GET', '/v1/storefront/orders/AK-1'):
        return ok({
          'order': {
            'reference': 'AK-1',
            'kind': 'order',
            'status': 'received',
            'stage': 'to_accept',
            'customer': {'name': 'Ngozi Okafor'},
            'total_kobo': 1500000,
            'created_at': '2026-11-12T11:00:00Z',
            'basket': [],
          },
        });
      case ('POST', '/v1/orders/AK-1/take'):
        if (takeRefusals > 0) {
          takeRefusals--;
          return ok({
            'error': 'Ada is on it.',
            'code': 'taken',
            'taken_by': {'user_id': 'u3', 'name': 'Ada Obi', 'since': '2026-11-12T11:55:00Z'},
          }, 409);
        }
        return ok({
          'taken': {'by': 'u1', 'since': '2026-11-12T12:00:00Z', 'active_at': '2026-11-12T12:00:00Z', 'let_go_at': '2026-11-12T12:30:00Z'},
        });
      case ('POST', '/v1/orders/AK-1/let-go'):
        return ok(null, 204);
      case ('GET', '/v1/storefront/orders'):
        return ok({'orders': []});
      case ('GET', '/v1/trade-orders'):
        return ok({'orders': []});
      case ('GET', '/v1/stock/purchases'):
        return ok({'purchases': _purchases});
      case ('GET', '/v1/order-drafts'):
        return ok({'orders': []});
    }
    if (req.method == 'POST' && p.endsWith('/move')) return ok({'stage': 'working'});
    return null;
  }
}

void main() {
  setUpAll(loadFonts);
  final now = DateTime.utc(2026, 11, 12, 12);

  test('the tabs shown, where the queue lands, a row’s mark, a batch’s words', () {
    final tabs = _Server().tabs;
    expect(queueTabsShown(tabs).map((t) => t['stage']), ['to_accept', 'working', 'ready', 'on_the_way', 'done'], reason: 'never Cancelled; Waiting only with orders');
    expect(queueTabsShown([...tabs, {'stage': 'awaiting', 'name': 'W', 'orders': 2}]).map((t) => t['stage']), contains('awaiting'));
    expect(queueLanding(tabs), 'to_accept');
    expect(queueLanding(_Server(toAccept: false).tabs), 'working', reason: 'nothing to accept: the first open stage with work');
    expect(queueLanding([{'stage': 'to_accept', 'orders': 0}, {'stage': 'done', 'orders': 5}]), 'to_accept', reason: 'done is not work');
    expect(queueMark({'taken': {'name': 'Cas Bello', 'mine': false}, 'payment': 'paid'})?.words, 'Cas is on it');
    expect(queueMark({'taken': {'name': 'Me', 'mine': true}})?.mine, isTrue);
    expect(queueMark({'accepted_by_itself': true, 'payment': 'paid'})?.words, 'Accepted by itself');
    expect(queueMark({'payment': 'on_delivery'})?.words, 'Pay on delivery');
    expect(queueMark({'payment': 'unpaid', 'note': true})?.words, 'Note');
    expect(queueMark({'payment': 'unpaid'}), isNull);
    expect(batchWords('accept', 3, const []), 'Accepted 3');
    expect(batchWords('accept', 2, [{'reference': 'AK-2', 'why': 'Cas is on it.'}]), 'Accepted 2. 1 not: Cas is on it.');
    expect(batchWords('take', 0, [{'why': 'Ada is on it'}, {'why': 'x'}]), 'None taken. 2 not: Ada is on it.');
    expect(batchWords('tell_ready', 1, const []), 'The customer is told it’s ready');
    expect(batchWords('tell_ready', 2, const []), '2 customers are told');
    expect(batchWords('ready', 3, const [], to: 'Ready'), 'Moved 3 to Ready');
    expect(waitedWords('2026-11-12T11:20:00Z', now), '40 min');
    expect(waitedWords('2026-11-10T11:00:00Z', now), '2 days');
    expect(purchaseWaiting(_purchases.single), isTrue, reason: 'say what came');
    expect(buyStage({'status': 'sent'}), 'sent');
  });

  Auth auth(_Server s, {List<String>? permissions}) {
    final f = Fixture('chats');
    final a = f.auth(also: s.answer);
    if (permissions != null) a.me = Me.fromJson({...f.json('/v1/me'), 'permissions': permissions});
    return a;
  }

  Future<void> show(WidgetTester t, Auth a, {double height = 2400, TkMode mode = TkMode.light}) async {
    await t.pumpWidget(const SizedBox());
    t.view.physicalSize = Size(390, height);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
    await t.pumpWidget(TaskiemApp(mode: mode, home: OrdersTab(auth: a, now: () => now)));
    await settle(t);
  }

  Future<void> tap(WidgetTester t, Finder f) async {
    await t.ensureVisible(f.first);
    await t.pumpAndSettle();
    await t.tap(f.first);
    await settle(t);
  }

  testWidgets('one place: no place chip, nothing more on a row', (t) async {
    final s = _Server();
    await show(t, auth(s));
    expect(find.textContaining('Place:'), findsNothing);
    expect(find.text('2 × Parfait, 1 × Jollof rice'), findsOneWidget);
    expect(find.textContaining('Ikeja kitchen', findRichText: true), findsNothing);
    expect(s.queues.every((q) => !q.containsKey('place')), isTrue);
  });

  for (final mode in [TkMode.light, TkMode.dark]) {
  testWidgets('two places: the place chip, All places naming each row’s place, one place read with ?place= (${mode.name})', (t) async {
    final s = _Server(places: true);
    await show(t, auth(s), height: 900, mode: mode);
    expect(find.text('Place: All places'), findsOneWidget);
    expect(find.textContaining(RegExp('AK-1 · .* · Ikeja kitchen'), findRichText: true), findsOneWidget);
    expect(find.textContaining(RegExp('AK-2 · .* · Lekki shop'), findRichText: true), findsOneWidget);
    await snap(t, 'orders-places-${mode.name}');
    await tap(t, find.bySemanticsLabel('Place: All places. Change the place'));
    expect(find.text('3 to accept'), findsOneWidget);
    expect(find.text('2 to accept'), findsOneWidget);
    expect(find.text('1 to accept'), findsOneWidget);
    await snap(t, 'orders-places-picker-${mode.name}');
    await tap(t, find.text('Lekki shop'));
    expect(find.text('Place: Lekki shop'), findsOneWidget);
    expect(s.queues.last['place'], _Server.lekki);
    expect(s.todays.last['place'], _Server.lekki);
    expect(find.textContaining('AK-2 · ', findRichText: true), findsOneWidget);
    expect(find.textContaining('AK-1', findRichText: true), findsNothing);
    expect(find.textContaining(RegExp('AK-2 · .* · Lekki shop'), findRichText: true), findsNothing, reason: 'one place: rows do not name it');
    await snap(t, 'orders-places-one-${mode.name}');
  });
  }

  testWidgets('two places: a swipe left’s Move to another place posts the place picked; All places then names the new place', (t) async {
    final s = _Server(places: true);
    await show(t, auth(s), height: 900);
    expect(find.textContaining(RegExp('AK-1 · .* · Ikeja kitchen'), findRichText: true), findsOneWidget);
    await t.drag(find.text('Ngozi Okafor'), const Offset(-200, 0));
    await settle(t);
    await tap(t, find.text('Move to another place'));
    expect(find.text('Ikeja kitchen'), findsNothing, reason: 'where it is now is not a choice');
    await tap(t, find.text('Lekki shop'));
    expect(s.sent.last, 'POST /v1/orders/AK-1/place {"place_id":"${_Server.lekki}"}');
    expect(find.text('Moved AK-1 to Lekki shop'), findsOneWidget);
    expect(find.textContaining(RegExp('AK-1 · .* · Lekki shop'), findRichText: true), findsOneWidget, reason: 'read again: at its new place');
  });

  testWidgets('one place: no Move to another place among a row’s actions', (t) async {
    final s = _Server();
    await show(t, auth(s));
    await t.drag(find.text('Ngozi Okafor'), const Offset(-200, 0));
    await settle(t);
    expect(find.text('Open'), findsOneWidget);
    expect(find.text('Move to another place'), findsNothing);
  });

  testWidgets('the day, the stages with counts, To accept’s rows with their marks; each leads to its screen', (t) async {
    final s = _Server();
    await show(t, auth(s));
    expect(find.text('214 today · ₦1,284,000'), findsOneWidget);
    expect(find.bySemanticsLabel('Back'), findsNothing, reason: 'a tab of its own');
    for (final chip in ['To accept 3', 'Preparing 12', 'Ready 2', 'On the way 1', 'Done 40']) {
      expect(find.bySemanticsLabel(chip), findsOneWidget, reason: chip);
    }
    expect(find.bySemanticsLabel(RegExp('^Cancelled')), findsNothing);
    expect(find.bySemanticsLabel(RegExp('^Waiting for the customer')), findsNothing, reason: 'none waiting');
    expect(s.queues.first['stage'], 'to_accept');
    expect(s.queues.first['limit'], '50');
    // Each row: who; its mark, reference and items; the total whole; how
    // long it has waited.
    expect(find.text('Ngozi Okafor'), findsOneWidget);
    expect(find.text('2 × Parfait, 1 × Jollof rice'), findsOneWidget);
    expect(find.textContaining('Paid · AK-1 · 1 hour', findRichText: true), findsOneWidget);
    expect(find.textContaining('Cas is on it · AK-2', findRichText: true), findsOneWidget);
    expect(find.textContaining('Note ·', findRichText: true), findsNothing, reason: 'one mark: credit before the note');
    expect(find.textContaining('Credit · PO-9 · 12 min', findRichText: true), findsOneWidget);
    expect(find.text('₦15,000'), findsNWidgets(3));
    expect(find.text('Accept'), findsNWidgets(3), reason: 'what a swipe does, to be seen');
    // Oldest first, as the server sends them.
    expect(t.getTopLeft(find.text('Ngozi Okafor')).dy, lessThan(t.getTopLeft(find.text('Tunde Bello')).dy));
    // Under the queue: suppliers, then the full histories; the old top
    // card and kind chips gone.
    expect(find.text('Buying from suppliers'), findsOneWidget);
    expect(find.text('Older orders'), findsOneWidget);
    expect(find.textContaining('orders open'), findsNothing);
    expect(find.bySemanticsLabel(RegExp(r'^All · ')), findsNothing);
    await looks(t, 'orders');
    // A linked business's order opens its own screen; a customer's theirs.
    await tap(t, find.text('Rivers Foods'));
    expect(find.byType(TradeOrderPage), findsOneWidget);
    await tap(t, find.bySemanticsLabel(RegExp('^Back')));
    await tap(t, find.text('Ngozi Okafor'));
    expect(find.byType(StorefrontOrderPage), findsOneWidget);
    expect(find.bySemanticsLabel('Back to Orders'), findsOneWidget);
    await tap(t, find.bySemanticsLabel(RegExp('^Back')));
    await tap(t, find.text('Bayo Rice Mills'));
    expect(find.byType(PurchasePage), findsOneWidget);
    await tap(t, find.bySemanticsLabel(RegExp('^Back')));
    await tap(t, find.text('From customers'));
    expect(find.byType(StorefrontOrdersPage), findsOneWidget);
    await tap(t, find.bySemanticsLabel(RegExp('^Back')));
    await tap(t, find.text('From linked businesses'));
    expect(find.byType(TradeOrdersPage), findsOneWidget);
  });

  testWidgets('nothing to accept: it lands on the first stage with work; Show more pages on; the filters ask the server', (t) async {
    final s = _Server(toAccept: false)..page = 5;
    await show(t, auth(s));
    expect(s.queues.map((q) => q['stage']), ['to_accept', 'working']);
    expect(find.text('Preparing'), findsNWidgets(2), reason: 'the stage’s tab, and the section named as it');
    expect(find.text('Preparing person 1'), findsOneWidget);
    expect(find.textContaining('I’m on it · ', findRichText: true), findsOneWidget);
    expect(find.textContaining('Accepted by itself · ', findRichText: true), findsOneWidget);
    expect(find.textContaining('Pay on delivery · ', findRichText: true), findsOneWidget);
    expect(find.text('Preparing person 6'), findsNothing);
    await tap(t, find.bySemanticsLabel('Show more orders'));
    expect(s.queues.last['cursor'], '5');
    expect(find.text('Preparing person 6'), findsOneWidget);
    expect(find.text('Preparing person 1'), findsOneWidget, reason: 'the first page kept');
    await tap(t, find.bySemanticsLabel('Show more orders'));
    await t.ensureVisible(find.text('Preparing person 12'));
    expect(find.bySemanticsLabel('Show more orders'), findsNothing, reason: 'no more');
    await tap(t, find.bySemanticsLabel('Filter the orders'));
    final tall = t.view.physicalSize;
    t.view.physicalSize = const Size(390, 844);
    await t.pumpAndSettle();
    await looks(t, 'orders-filter');
    t.view.physicalSize = tall;
    await t.pumpAndSettle();
    await tap(t, find.bySemanticsLabel('Pay on delivery'));
    await tap(t, find.text('Show orders'));
    expect(s.queues.last, containsPair('payment', 'on_delivery'));
    expect(s.queues.last['cursor'], isNull);
    expect(find.text('Preparing person 1'), findsNothing);
    expect(find.text('Preparing person 3'), findsOneWidget);
    await tap(t, find.bySemanticsLabel('Filter the orders: Pay on delivery'));
    await tap(t, find.bySemanticsLabel('Linked businesses'));
    await tap(t, find.text('Show orders'));
    expect(s.queues.last, containsPair('kind', 'linked'));
    expect(s.queues.last, containsPair('payment', 'on_delivery'));
    expect(find.text('None like this here now'), findsOneWidget);
    await tap(t, find.bySemanticsLabel('To accept 0'));
    expect(s.queues.last['stage'], 'to_accept');
  });

  testWidgets('held, then Select all: Accept 3 sends one batch, and says what did not move', (t) async {
    final s = _Server()..refuse = {'AK-2': 'Cas is on it.'};
    await show(t, auth(s), height: 844);
    await t.longPress(find.text('Ngozi Okafor'));
    await settle(t);
    expect(find.text('1 selected · ₦15,000'), findsOneWidget);
    expect(find.bySemanticsLabel('New: order, sale, stock, booking'), findsNothing, reason: 'the bar in the +’s place');
    await tap(t, find.bySemanticsLabel('Select all 3 shown'));
    expect(find.text('3 selected · ₦45,000'), findsOneWidget);
    // Read again while selecting: the selection stays.
    await t.pump(const Duration(seconds: 31));
    await settle(t);
    expect(find.text('3 selected · ₦45,000'), findsOneWidget);
    await tap(t, find.bySemanticsLabel('Accept 3'));
    expect(find.text('Accept 3 orders?'), findsOneWidget);
    await looks(t, 'orders-accept-several');
    expect(find.text('₦45,000'), findsOneWidget);
    expect(s.batches, isEmpty, reason: 'asked first');
    await tap(t, find.text('Accept 3 orders'));
    expect(s.batches.single['action'], 'accept');
    expect(s.batches.single['references'], ['AK-1', 'AK-2', 'PO-9']);
    expect((s.batches.single['key'] as String).length, greaterThanOrEqualTo(8));
    expect(find.text('Accepted 2. 1 not: Cas is on it.'), findsOneWidget);
    expect(find.textContaining('selected ·'), findsNothing, reason: 'done: the selection put away');
  });

  test('the receipt’s lines: cut before a count, a name’s own comma kept', () {
    expect(decideLines('2 × Parfait, 1 × Jollof rice, large'), [(count: '2', name: 'Parfait'), (count: '1', name: 'Jollof rice, large')]);
    expect(decideLines('A cake'), [(count: '', name: 'A cake')]);
    expect(decideLines(''), isEmpty);
  });

  testWidgets('Accept on a row asks first: Not now sends nothing, Accept sends that one order', (t) async {
    final s = _Server();
    await show(t, auth(s), height: 844);
    final row = find.descendant(of: find.byKey(const ValueKey('row AK-1')), matching: find.text('Accept'));
    await tap(t, row);
    expect(find.text('Accept this order?'), findsOneWidget);
    expect(find.text('Parfait'), findsOneWidget);
    expect(find.text('× 2'), findsOneWidget);
    expect(find.text('You can’t undo this.'), findsOneWidget);
    await looks(t, 'orders-accept-sure');
    await tap(t, find.text('Not now'));
    expect(s.batches, isEmpty);
    await tap(t, row);
    await tap(t, find.text('Accept order'));
    expect(s.batches.single['action'], 'accept');
    expect(s.batches.single['references'], ['AK-1']);
    expect(find.text('Accepted AK-1'), findsOneWidget);
  });

  testWidgets('the sheet that asks, at 360 px with text twice its size: it scrolls to its buttons', (t) async {
    final s = _Server();
    await show(t, auth(s), height: 740);
    t.view.physicalSize = const Size(360, 740);
    t.platformDispatcher.textScaleFactorTestValue = 2;
    addTearDown(t.platformDispatcher.clearTextScaleFactorTestValue);
    await settle(t);
    await tap(t, find.descendant(of: find.byKey(const ValueKey('row AK-1')), matching: find.text('Accept')));
    await snap(t, 'orders-accept-large');
    await tap(t, find.text('Not now'));
    expect(find.text('Accept this order?'), findsNothing);
    expect(s.batches, isEmpty);
    expect(t.takeException(), isNull);
  });

  testWidgets('Decline asks first; Not now sends nothing', (t) async {
    final s = _Server();
    await show(t, auth(s));
    await tap(t, find.bySemanticsLabel('Select orders'));
    await tap(t, find.text('Ngozi Okafor'));
    await tap(t, find.text('Tunde Bello'));
    expect(find.text('2 selected · ₦30,000'), findsOneWidget);
    await tap(t, find.bySemanticsLabel('Decline 2'));
    expect(find.text('Decline 2 orders?'), findsOneWidget);
    await snap(t, 'orders-decline');
    await tap(t, find.text('Not now'));
    expect(s.batches, isEmpty);
    await tap(t, find.bySemanticsLabel('Decline 2'));
    await tap(t, find.text('Decline 2 orders'));
    expect(s.batches.single, containsPair('action', 'decline'));
    expect(s.batches.single['references'], ['AK-1', 'AK-2']);
    expect(find.text('Declined 2'), findsOneWidget);
  });

  testWidgets('a swipe right moves it on, Undo puts it back; one to accept is accepted, no Undo; a swipe left its actions', (t) async {
    final s = _Server();
    await show(t, auth(s));
    await t.drag(find.text('Ngozi Okafor'), const Offset(200, 0));
    await settle(t);
    expect(find.text('Accept this order?'), findsOneWidget);
    expect(s.batches, isEmpty, reason: 'asked first');
    await tap(t, find.text('Accept order'));
    expect(s.batches.last, containsPair('action', 'accept'));
    expect(s.batches.last['references'], ['AK-1']);
    expect(find.text('Accepted AK-1'), findsOneWidget);
    expect(find.text('Undo'), findsNothing);
    await tap(t, find.bySemanticsLabel('Preparing 12'));
    await t.drag(find.text('Preparing person 2'), const Offset(200, 0));
    await settle(t);
    expect(s.batches.last, containsPair('action', 'ready'));
    expect(s.batches.last['references'], ['PR-2']);
    expect(find.text('Moved to Ready'), findsOneWidget);
    await t.tap(find.text('Undo'));
    await settle(t);
    expect(s.sent.last, 'POST /v1/orders/PR-2/move {"stage":"working","back":true}');
    expect(find.text('Back in Preparing'), findsOneWidget);
    // Left: its actions.
    await t.drag(find.text('Preparing person 4'), const Offset(-200, 0));
    await settle(t);
    for (final a in ['Open', 'I’m on it', 'Move to Ready']) {
      expect(find.text(a), findsOneWidget, reason: a);
    }
    expect(find.text('Accept'), findsNothing);
    await tap(t, find.text('I’m on it'));
    expect(s.batches.last, containsPair('action', 'take'));
    expect(s.batches.last['references'], ['PR-4']);
    // Ready, for delivery: On the way, not yet Delivered.
    await tap(t, find.bySemanticsLabel('Ready 2'));
    await t.drag(find.text('Ready one'), const Offset(-200, 0));
    await settle(t);
    expect(find.text('Delivered'), findsNothing);
    expect(find.text('Move to On the way'), findsOneWidget);
    await tap(t, find.text('Move to On the way'));
    // One the business may take out itself.
    await t.drag(find.text('Ready three'), const Offset(-200, 0));
    await settle(t);
    expect(find.text('Delivered'), findsNothing);
    await tap(t, find.text('I’ll deliver it myself'));
    expect(s.batches.last, containsPair('action', 'deliver_self'));
    expect(find.text('You have RD-3. The customer is told it’s on the way'), findsOneWidget);
    // To be collected: a swipe left offers Collected.
    await t.drag(find.text('Ready two'), const Offset(-200, 0));
    await settle(t);
    // Not undone: its toast offers no Undo.
    await tap(t, find.text('Collected'));
    expect(s.batches.last, containsPair('action', 'done'));
    expect(find.text('Undo'), findsNothing);
  });

  testWidgets('to collect, the customer not told: a swipe right tells them, no Undo; so do its actions and the bar', (t) async {
    final s = _Server(untold: true);
    await show(t, auth(s));
    await tap(t, find.bySemanticsLabel('Ready 2'));
    await t.drag(find.text('Ready two'), const Offset(200, 0));
    await settle(t);
    expect(s.batches.last, containsPair('action', 'tell_ready'));
    expect(s.batches.last['references'], ['RD-2']);
    expect(find.text('The customer is told RD-2 is ready'), findsOneWidget);
    expect(find.text('Undo'), findsNothing);
    await t.drag(find.text('Ready two'), const Offset(-200, 0));
    await settle(t);
    expect(find.text('Collected'), findsNothing);
    final n = s.batches.length;
    await tap(t, find.text('Tell them it’s ready'));
    expect(s.batches.length, n + 1);
    expect(s.batches.last, containsPair('action', 'tell_ready'));
    await t.longPress(find.text('Ready two'));
    await settle(t);
    await tap(t, find.text('Tell them it’s ready'));
    expect(s.batches.length, n + 2);
    expect(s.batches.last['references'], ['RD-2']);
  });

  testWidgets('Take 10 takes the first ten nobody is on; selected in Ready, On the way only for deliveries', (t) async {
    final s = _Server();
    await show(t, auth(s));
    expect(find.bySemanticsLabel(RegExp('^Take the first')), findsNothing, reason: 'not To accept');
    await tap(t, find.bySemanticsLabel('Preparing 12'));
    await tap(t, find.bySemanticsLabel('Take the first 10 nobody is on'));
    expect(s.batches.single['action'], 'take');
    expect(s.batches.single['references'], [for (var i = 2; i <= 11; i++) 'PR-$i'], reason: 'PR-1 is mine already');
    expect(find.text('You’re on 10'), findsOneWidget);
    // Selected in Preparing: Take and Mark Ready.
    await t.longPress(find.text('Preparing person 3'));
    await settle(t);
    expect(find.bySemanticsLabel('Take 1'), findsOneWidget);
    await tap(t, find.bySemanticsLabel('Mark 1 Ready'));
    expect(s.batches.last, containsPair('action', 'ready'));
    expect(find.text('Moved 1 to Ready'), findsOneWidget);
    await tap(t, find.bySemanticsLabel('Ready 2'));
    await tap(t, find.bySemanticsLabel('Select orders'));
    await tap(t, find.bySemanticsLabel('Select all 3 shown'));
    await tap(t, find.bySemanticsLabel('Mark 1 On the way'));
    expect(s.batches.last['references'], ['RD-1'], reason: 'only the delivery');
    await tap(t, find.bySemanticsLabel('Select orders'));
    await tap(t, find.bySemanticsLabel('Select all 3 shown'));
    await tap(t, find.bySemanticsLabel('I’ll deliver 1 myself'));
    expect(s.batches.last['references'], ['RD-3']);
    await tap(t, find.bySemanticsLabel('Select orders'));
    await tap(t, find.bySemanticsLabel('Select all 3 shown'));
    await tap(t, find.bySemanticsLabel('Mark 1 delivered'));
    expect(s.batches.last, containsPair('action', 'done'));
    expect(s.batches.last['references'], ['RD-2'], reason: 'only the one that can be');
    expect(find.text('Delivered 1'), findsOneWidget);
  });

  testWidgets('an order’s own screen: I’m on it (someone else first), then Let go', (t) async {
    final s = _Server();
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: StorefrontOrderPage(auth: auth(s), reference: 'AK-1', now: () => now)));
    await settle(t);
    expect(find.text('Nobody is on it yet'), findsOneWidget);
    await tap(t, find.bySemanticsLabel('I’m on order AK-1'));
    expect(find.text('Ada is on it.'), findsOneWidget, reason: 'the server’s words');
    expect(find.text('Ada is on it'), findsOneWidget);
    await tap(t, find.bySemanticsLabel('I’m on order AK-1'));
    expect(s.sent.where((x) => x.startsWith('POST /v1/orders/AK-1/take')).length, 2);
    expect(find.text('You’re on it'), findsWidgets);
    await snap(t, 'order-take-mine');
    await tap(t, find.bySemanticsLabel('Let go of order AK-1'));
    expect(s.sent.last, startsWith('POST /v1/orders/AK-1/let-go'));
    expect(find.text('Nobody is on it yet'), findsOneWidget);
  });

  testWidgets('the order read again says who is on it now: nobody once they let go', (t) async {
    final s = _Server();
    Widget row(Map<String, dynamic> o) => TaskiemApp(mode: TkMode.light, home: OrderTakeRow(auth: auth(s), reference: 'AK-1', order: o));
    await t.pumpWidget(row({'stage': 'working', 'taken': {'name': 'Ada Obi', 'mine': false}}));
    await settle(t);
    expect(find.text('Ada is on it'), findsOneWidget);
    // Read again, nobody on it: the server leaves taken out.
    await t.pumpWidget(row({'stage': 'working'}));
    await settle(t);
    expect(find.text('Nobody is on it yet'), findsOneWidget);
    expect(find.text('Ada is on it'), findsNothing);
  });

  testWidgets('only what the person may see', (t) async {
    final s = _Server();
    await show(t, auth(s, permissions: const ['table.read']));
    expect(find.bySemanticsLabel('Stages'), findsNothing);
    expect(find.text('Older orders'), findsNothing);
    expect(find.text('Buying from suppliers'), findsOneWidget);
    expect(s.queues, isEmpty);
    await show(t, auth(s, permissions: const ['order.handle']));
    expect(find.bySemanticsLabel('To accept 3'), findsOneWidget);
    expect(find.text('Older orders'), findsOneWidget);
    expect(find.text('Buying from suppliers'), findsNothing);
  });

  testWidgets('at large text on a small phone: nothing cut off, all pressable, selecting too', (t) async {
    final s = _Server();
    s.rows['to_accept']!.first['total_kobo'] = 123456789000;
    await expectLargeText(
      t,
      TaskiemApp(mode: TkMode.dark, home: OrdersTab(auth: auth(s), now: () => now)),
      drive: (t) async {
        await settle(t);
        await t.longPress(find.text('Ngozi Okafor'));
        await settle(t);
        expect(find.bySemanticsLabel('Accept 1'), findsOneWidget);
        // Money never cut.
        final cut = <String>[];
        void look(RenderObject r) {
          if (r is RenderParagraph && r.didExceedMaxLines && r.text.toPlainText().contains('₦')) cut.add(r.text.toPlainText());
          r.visitChildren(look);
        }

        look(t.binding.renderViews.first);
        expect(cut, isEmpty);
      },
    );
  });
}

Future<void> settle(WidgetTester t) async {
  for (var i = 0; i < 8; i++) {
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 30)));
    await t.pump();
  }
  await t.pump(const Duration(milliseconds: 800));
}
