// The Taskiem chat's page order card (page_order_card.dart; web
// ChatPageOrderCard.tsx): one card an order, asking only what comes next.
// Accept opens the approval sheet; then Give to a rider, or I'll deliver it
// myself; the rider asked, on the way, delivered; a pickup's It's ready,
// then They've collected it; a business with no riders. Pictured light and
// dark.

import 'dart:convert';

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:taskiem/api/api.g.dart' show Me;
import 'package:taskiem/api/transport.dart';
import 'package:taskiem/app/auth.dart';
import 'package:taskiem/app/session.dart';
import 'package:taskiem/chat/page_order_card.dart';
import 'package:taskiem/chat/words.dart' show CardTone;
import 'package:taskiem/kit/page.dart' show TkPageScreen;
import 'package:taskiem/main.dart';
import 'package:taskiem/theme/theme.dart';

import 'looks.dart';
import 'support.dart' show loadFonts;

const _json = {'content-type': 'application/json; charset=utf-8'};

class _Api {
  final calls = <http.Request>[];
  final routes = <String, Object? Function(http.Request r)>{};

  List<String> sent(String method) => [for (final c in calls.where((c) => c.method == method)) '${c.url.path} ${c.body}'];

  Auth auth({List<String> permissions = const ['storefront.manage']}) {
    final a = Auth(
      transport: Transport(
        base: 'http://localhost',
        token: 'tok',
        client: MockClient((req) async {
          calls.add(req);
          final f = routes['${req.method} ${req.url.path}'];
          if (f == null) return http.Response(jsonEncode({'error': 'not here'}), 404, headers: _json);
          final out = f(req);
          if (out is http.Response) return out;
          return http.Response(jsonEncode(out ?? {}), 200, headers: _json);
        }),
      ),
      store: SessionStore(MemoryKeyStore(), describe: () async => (name: 'Test phone', platform: 'android')),
    );
    a.me = Me.fromJson({
      'tenant_id': 't1',
      'tenant_name': 'Ada Kitchen',
      'personal': false,
      'roles': ['owner'],
      'permissions': permissions,
      'auth_method': 'phone',
      'user': {'id': 'u1', 'name': 'Ada Obi', 'email': 'ada@adakitchen.test', 'phone': '+2348031230000'},
      'businesses': <Object>[],
    });
    a.state = AuthState.signedIn;
    return a;
  }
}

Future<void> settle(WidgetTester t) async {
  for (var i = 0; i < 6; i++) {
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 30)));
    await t.pump();
  }
  await t.pump(const Duration(milliseconds: 400));
}

void phone(WidgetTester t, [double tall = 800]) {
  t.view.physicalSize = Size(360, tall);
  t.view.devicePixelRatio = 1;
  addTearDown(t.view.reset);
}

const _order = {
  'reference': 'AK-7QX4KD',
  'customer': 'Chiamaka',
  'items': '2 Jollof rice, 1 Chicken',
  'fulfilment': 'delivery',
  'zone': 'Yaba',
  'total_kobo': 1250000,
  'delivery_kobo': 150000,
  'payment': 'online',
  'paid_by': 'transfer',
  'paid': true,
};

const _approval = {
  'run_id': 'run1',
  'step_id': 'decide',
  'workflow': 'storefront-order',
  'environment': 'prod',
  'role': null,
  'required': 1,
  'approvals': 0,
  'level': 1,
  'levels': 1,
  'step_up': null,
  'policy': null,
  'step_name': 'Accept the order',
  'sole_approver': false,
  'requested_at': '2026-12-10T09:00:00Z',
  'timeout_at': null,
  'subject': {'reference': 'AK-7QX4KD', 'total_kobo': 1250000},
};

Map<String, Object?> _card(Map<String, Object?> extra) => {..._order, ...extra};

Widget _app(Auth auth, List<Map<String, Object?>> cards) => TaskiemApp(
  mode: TkMode.light,
  home: TkPageScreen(
    title: 'Taskiem',
    children: [
      for (final (i, c) in cards.indexed) ...[
        PageOrderChatCard(auth: auth, id: 'm$i', card: PageOrderCardData.parse(jsonEncode(c))!),
        const SizedBox(height: 12),
      ],
    ],
  ),
);

void main() {
  setUpAll(loadFonts);

  test('reads the card and says it as the web does', () {
    final c = PageOrderCardData.parse(jsonEncode(_card({'status': 'received', 'approval': _approval})))!;
    expect(pageOrderWhat(c), 'Chiamaka · 2 Jollof rice, 1 Chicken · Paid by transfer · delivery to Yaba, ₦1,500 inside');
    expect(pageOrderState(c), (word: 'Paid', tone: CardTone.lime, step: 0));
    expect(PageOrderCardData.parse('nope'), isNull);
    expect(PageOrderCardData.parse(jsonEncode({'total_kobo': 1})), isNull);
    PageOrderCardData read(Map<String, Object?> v) => PageOrderCardData.parse(jsonEncode(_card(v)))!;
    expect(pageOrderState(read({'status': 'received', 'paid': false, 'payment': 'on_delivery'})).word, 'New');
    expect(pageOrderPaid(read({'paid': false, 'payment': 'on_delivery'})), 'Pays at the door');
    // Its deposit paid is not the whole of it.
    expect(pageOrderPaid(read({'left_kobo': 700000})), '₦7,000 still to pay');
    expect(pageOrderState(read({'status': 'received', 'left_kobo': 700000})).word, 'New');
    final needs = read({'status': 'accepted', 'next': 'give_rider', 'also': ['deliver_self']});
    expect(pageOrderState(needs), (word: 'Needs a rider', tone: CardTone.warn, step: 0));
    expect(pageOrderSteps(needs), ['Paid', 'With rider', 'On the way', 'Delivered']);
    expect(pageOrderNext(needs), 'Give to a rider');
    PageOrderCardData musa(String status, [Map<String, Object?> more = const {}]) => read({'status': 'dispatched', 'rider': {'name': 'Musa Bello', 'status': status, ...more}});
    expect(pageOrderState(musa('offered')), (word: 'Asked Musa', tone: CardTone.warn, step: 0));
    expect(pageOrderState(musa('accepted')), (word: 'Musa has it', tone: CardTone.blue, step: 1));
    expect(pageOrderState(musa('picked_up')), (word: 'On the way', tone: CardTone.blue, step: 2));
    expect(pageOrderState(musa('arrived')).word, 'At the door');
    final now = DateTime.utc(2026, 12, 24, 13);
    expect(pageOrderRiderLine(musa('offered', {'expires_at': '2026-12-24T13:03:20Z'}).rider!, now), 'Has 4 min to accept');
    expect(pageOrderRiderLine(musa('offered', {'expires_at': '2026-12-24T12:59:00Z'}).rider!, now), 'Has not answered yet');
    expect(pageOrderRiderLine(musa('picked_up', {'picked_up_at': '2026-12-24T13:05:00Z'}).rider!, now), 'Picked up 14:05');
    final mine = read({'status': 'accepted', 'stage': 'on_the_way', 'self': true, 'next': 'delivered', 'also': ['give_rider']});
    expect(pageOrderState(mine), (word: 'You have it', tone: CardTone.blue, step: 1));
    expect(pageOrderSteps(mine), ['Paid', 'You have it', 'Delivered']);
    expect(pageOrderState(read({'status': 'accepted', 'next': 'deliver_self', 'also': ['add_rider']})).word, 'To deliver');
    expect(pageOrderSteps(read({'status': 'accepted', 'next': 'deliver_self'})), ['Paid', 'On the way', 'Delivered']);
    PageOrderCardData pickup(Map<String, Object?> v) => read({'fulfilment': 'pickup', 'zone': '', 'delivery_kobo': 0, ...v});
    expect(pageOrderState(pickup({'status': 'accepted', 'next': 'ready'})), (word: 'To collect', tone: CardTone.warn, step: 0));
    expect(pageOrderState(pickup({'status': 'accepted', 'stage': 'ready', 'next': 'collected'})), (word: 'Ready', tone: CardTone.blue, step: 1));
    expect(pageOrderState(pickup({'status': 'completed'})), (word: 'Collected', tone: CardTone.lime, step: 2));
    expect(pageOrderSteps(pickup({'status': 'accepted', 'paid': false})), ['Accepted', 'Ready', 'Collected']);
    expect(pageOrderWhat(pickup({'paid_by': ''})), 'Chiamaka · 2 Jollof rice, 1 Chicken · Paid · they collect it');
    expect(pageOrderState(read({'status': 'declined'})), (word: 'Declined', tone: CardTone.danger, step: null));
    final rated = read({'status': 'completed', 'rider': {'name': 'Musa', 'status': 'delivered', 'rating': 5}});
    expect(ratingLine(rated), 'Chiamaka rated the delivery 5 of 5');
    expect(ratingLine(read({'customer': 'C•••', 'rider': {'name': 'Musa', 'status': 'delivered', 'rating': 4}})), 'The customer rated the delivery 4 of 5');
  });

  testWidgets('New: Accept opens the approval sheet, then the card reads Accepted', (t) async {
    phone(t);
    final api = _Api();
    api.routes['POST /v1/approvals/run1/decide'] = (_) => {'status': 'approved'};
    api.routes['GET /v1/taskiem-chat/page-orders/m0'] = (_) => {
      'message': {'id': 'm0', 'channel': 'web', 'inbound': false, 'kind': 'page_order', 'created_at': '2026-12-10T09:00:00Z', 'text': jsonEncode(_card({'status': 'accepted', 'next': 'give_rider', 'also': ['deliver_self']}))},
    };
    await t.pumpWidget(_app(api.auth(), [_card({'status': 'received', 'approval': _approval})]));
    await settle(t);
    expect(find.text('Order AK-7QX4KD'), findsOneWidget);
    expect(find.text('Paid'), findsWidgets);
    expect(find.text('₦12,500'), findsOneWidget);
    for (final w in ['Chiamaka', '2 Jollof rice, 1 Chicken', 'Paid by transfer', 'Delivery to Yaba, ₦1,500 inside']) {
      expect(find.text(w), findsOneWidget, reason: w);
    }
    expect(find.text('Decline'), findsOneWidget);
    expect(find.text('Accept'), findsOneWidget);
    expect(find.text('Give to a rider'), findsNothing);
    await looks(t, 'page-order-new');

    await t.tap(find.text('Accept'));
    await settle(t);
    expect(find.text('Approve it?'), findsWidgets);
  });

  testWidgets('Needs a rider: Give to a rider opens the riders, then Asked Musa', (t) async {
    phone(t);
    final api = _Api();
    api.routes['GET /v1/riders'] = (_) => {
      'riders': [
        {'id': 'r1', 'name': 'Tunde', 'active': true, 'zones': ['Surulere'], 'presence': {'state': 'free'}, 'today': 1, 'fee_kobo': 150000},
        {'id': 'r2', 'name': 'Musa', 'active': true, 'zones': ['Yaba', 'Ikeja'], 'presence': {'state': 'free'}, 'today': 3, 'fee_kobo': 150000, 'rating': 4.8, 'ratings': 21},
        {'id': 'r3', 'name': 'Sade', 'active': true, 'zones': <String>[], 'presence': {'state': 'busy'}, 'today': 2, 'fee_kobo': 120000},
        {'id': 'r4', 'name': 'Ibrahim', 'active': true, 'zones': ['Yaba'], 'presence': {'state': 'off'}, 'fee_kobo': 150000, 'rating': 4.2, 'ratings': 5},
      ],
      'zones': <Object>[],
    };
    api.routes['POST /v1/storefront/orders/AK-7QX4KD/offer'] = (_) => {'status': 'offered', 'rider': 'Musa'};
    api.routes['GET /v1/taskiem-chat/page-orders/m0'] = (_) => {
      'message': {
        'id': 'm0', 'channel': 'web', 'inbound': false, 'kind': 'page_order', 'created_at': '2026-12-10T09:00:00Z',
        'text': jsonEncode(_card({'status': 'dispatched', 'rider': {'name': 'Musa', 'status': 'offered'}})),
      },
    };
    await t.pumpWidget(_app(api.auth(), [_card({'status': 'accepted', 'next': 'give_rider', 'also': ['deliver_self']})]));
    await settle(t);
    expect(find.text('Needs a rider'), findsOneWidget);
    expect(find.text('I’ll deliver it myself'), findsOneWidget);
    for (final no in ['Accept', 'Approve', 'Reject', 'Cancel order']) {
      expect(find.text(no), findsNothing, reason: no);
    }
    expect(find.textContaining('elivered it'), findsNothing);
    expect(find.textContaining('Mark delivered'), findsNothing);
    await looks(t, 'page-order-accepted');

    await t.tap(find.text('Give to a rider'));
    await settle(t);
    expect(find.text('Give to the next free rider'), findsOneWidget);
    expect(find.text('Free · 3 today · Yaba, Ikeja'), findsOneWidget);
    final ys = [for (final n in ['Musa', 'Sade', 'Tunde', 'Ibrahim']) t.getTopLeft(find.text(n)).dy];
    expect(ys[0] < ys[1] && ys[1] < ys[2] && ys[2] < ys[3], isTrue);
    await t.tap(find.text('Musa'));
    await t.pump();
    await looks(t, 'page-order-riders');
    await t.tap(find.text('Give to Musa'));
    await settle(t);
    expect(api.sent('POST'), ['/v1/storefront/orders/AK-7QX4KD/offer {"rider_id":"r2"}']);
    expect(find.text('Asked Musa'), findsOneWidget);
    expect(find.text('Give to a rider'), findsNothing);
    await t.pump(const Duration(seconds: 6));
  });

  /// What the card reads after an action, and what the batch answers.
  void after(_Api api, Map<String, Object?> card, {String? why}) {
    api.routes['POST /v1/orders/batch'] = (_) => {'action': 'x', 'moved': why == null ? ['AK-7QX4KD'] : <String>[], 'not_moved': [if (why != null) {'reference': 'AK-7QX4KD', 'why': why}]};
    api.routes['GET /v1/taskiem-chat/page-orders/m0'] = (_) => {
      'message': {'id': 'm0', 'channel': 'web', 'inbound': false, 'kind': 'page_order', 'created_at': '2026-12-10T09:00:00Z', 'text': jsonEncode(card)},
    };
  }

  testWidgets('With a rider: asked, on the way with Call, delivered with the fee to pay', (t) async {
    phone(t, 1240);
    final api = _Api();
    await t.pumpWidget(_app(api.auth(), [
      _card({'status': 'accepted', 'also': ['give_other'], 'rider': {'name': 'Musa', 'status': 'offered', 'expires_at': DateTime.now().toUtc().add(const Duration(minutes: 3, seconds: 50)).toIso8601String()}}),
      _card({'reference': 'AK-9TRW2C', 'customer': 'Emeka', 'status': 'dispatched', 'also': ['delivered_for_rider'], 'rider': {'name': 'Musa', 'status': 'picked_up', 'picked_up_at': '2026-12-24T13:05:00Z', 'phone': '+2348030000001'}}),
      _card({'reference': 'AK-5HJK8D', 'status': 'completed', 'also': ['pay_fee'], 'rider': {'name': 'Musa', 'status': 'delivered', 'delivered_at': '2026-12-24T13:31:00Z', 'rating': 5, 'fee_kobo': 150000}}),
    ]));
    await settle(t);
    expect(find.text('Asked Musa'), findsOneWidget);
    expect(find.text('Has 4 min to accept'), findsOneWidget);
    expect(find.text('Give to someone else'), findsOneWidget);
    expect(find.text('Picked up 14:05'), findsOneWidget);
    expect(find.text('Call'), findsOneWidget);
    expect(find.text('Delivered 14:31'), findsOneWidget);
    expect(find.text('Pay Musa’s fee, ₦1,500'), findsOneWidget);
    expect(find.text('Chiamaka rated the delivery 5 of 5'), findsOneWidget);
    // Nothing to press for Musa: only in the ⋯, asked first.
    expect(find.textContaining('Mark delivered'), findsNothing);
    expect(find.textContaining('elivered it'), findsNothing);
    await looks(t, 'page-order-rider');
    after(api, _card({'status': 'completed'}));
    api.routes['GET /v1/taskiem-chat/page-orders/m1'] = api.routes['GET /v1/taskiem-chat/page-orders/m0']!;
    await t.tap(find.bySemanticsLabel('More: Order AK-9TRW2C'));
    await settle(t);
    await t.tap(find.text('Mark delivered for Musa'));
    await settle(t);
    expect(api.sent('POST'), isEmpty);
    await t.tap(find.text('It’s delivered'));
    await settle(t);
    expect(api.sent('POST').single, startsWith('/v1/orders/batch {"action":"done","references":["AK-9TRW2C"]'));
    await t.pump(const Duration(seconds: 6));
  });

  testWidgets('A rider who said yes is let go before another is asked', (t) async {
    phone(t);
    final api = _Api();
    api.routes['GET /v1/riders'] = (_) => {
      'riders': [{'id': 'r1', 'name': 'Tunde', 'active': true, 'zones': <String>[], 'presence': {'state': 'free'}}],
      'zones': <Object>[],
    };
    api.routes['POST /v1/storefront/orders/AK-7QX4KD/release'] = (_) => {};
    api.routes['POST /v1/storefront/orders/AK-7QX4KD/offer'] = (_) => {'status': 'offered', 'rider': 'Tunde'};
    await t.pumpWidget(_app(api.auth(), [_card({'status': 'accepted', 'also': ['give_other'], 'rider': {'name': 'Musa', 'status': 'accepted'}})]));
    await settle(t);
    await t.tap(find.text('Give to someone else'));
    await settle(t);
    expect(find.text('Musa has it now. They are told it goes to someone else.'), findsOneWidget);
    await t.tap(find.text('Tunde'));
    await t.pump();
    await t.tap(find.text('Give to Tunde'));
    await settle(t);
    expect([for (final x in api.sent('POST')) x.split(' ').first.split('/').last], ['release', 'offer']);
    await t.pump(const Duration(seconds: 6));
  });

  testWidgets('No riders: I’ll deliver it myself, or add one; then I’ve delivered it', (t) async {
    phone(t);
    final api = _Api();
    after(api, _card({'status': 'accepted', 'stage': 'on_the_way', 'self': true, 'next': 'delivered'}));
    await t.pumpWidget(_app(api.auth(), [_card({'status': 'accepted', 'next': 'deliver_self', 'also': ['add_rider']})]));
    await settle(t);
    expect(find.text('Give to a rider'), findsNothing);
    expect(find.text('Add a rider'), findsOneWidget);
    await looks(t, 'page-order-no-riders');
    await t.tap(find.text('I’ll deliver it myself'));
    await settle(t);
    expect(api.sent('POST').single, startsWith('/v1/orders/batch {"action":"deliver_self","references":["AK-7QX4KD"]'));
    expect(find.text('You have it'), findsWidgets);
    expect(find.text('I’ve delivered it'), findsOneWidget);
    await t.pump(const Duration(seconds: 6));
    await looks(t, 'page-order-self');
    after(api, _card({'status': 'completed'}), why: 'Musa has it.');
    await t.tap(find.text('I’ve delivered it'));
    await settle(t);
    expect(find.text('Musa has it.'), findsOneWidget, reason: 'refused: said as it is');
    await t.pump(const Duration(seconds: 6));
  });

  testWidgets('To be collected: It’s ready, then They’ve collected it, never both', (t) async {
    phone(t);
    final api = _Api();
    final pickup = {'fulfilment': 'pickup', 'zone': '', 'delivery_kobo': 0, 'status': 'accepted'};
    after(api, _card({...pickup, 'stage': 'ready', 'next': 'collected'}));
    await t.pumpWidget(_app(api.auth(), [_card({...pickup, 'next': 'ready'}), _card({...pickup, 'reference': 'AK-7KQ2MD', 'stage': 'ready', 'next': 'collected'})]));
    await settle(t);
    expect(find.text('It’s ready'), findsOneWidget);
    expect(find.text('They’ve collected it'), findsOneWidget);
    expect(find.textContaining('rider'), findsNothing);
    await looks(t, 'page-order-pickup');
    await t.tap(find.text('It’s ready'));
    await settle(t);
    expect(api.sent('POST').single, startsWith('/v1/orders/batch {"action":"ready"'));
    expect(find.text('It’s ready'), findsNothing);
    expect(find.text('They’ve collected it'), findsNWidgets(2));
    await t.pump(const Duration(seconds: 6));
  });

  testWidgets('Waiting for payment, no way to pay: Cancel order, asked first, the card read again', (t) async {
    phone(t);
    final api = _Api();
    var cancelled = 0;
    api.routes['POST /v1/storefront/orders/AK-7QX4KD/cancel'] = (_) {
      cancelled++;
      return {'order': {'reference': 'AK-7QX4KD', 'status': 'cancelled'}};
    };
    api.routes['GET /v1/taskiem-chat/page-orders/m0'] = (_) => {
      'message': {'id': 'm0', 'channel': 'web', 'inbound': false, 'kind': 'page_order', 'created_at': '2026-12-10T09:00:00Z', 'text': jsonEncode(_card({'status': 'cancelled'}))},
    };
    await t.pumpWidget(_app(api.auth(), [_card({'status': 'awaiting_payment', 'paid': false, 'payment': 'after_accept'})]));
    await settle(t);
    expect(find.text('Cancel order'), findsOneWidget);
    await t.tap(find.text('Cancel order'));
    await settle(t);
    expect(find.text('Cancel order AK-7QX4KD?'), findsOneWidget);
    await t.tap(find.text('Cancel order').last);
    await settle(t);
    expect(cancelled, 1);
    expect(find.text('Cancel order'), findsNothing, reason: 'cancelled, read again');
  });

  testWidgets('a person who cannot handle orders sees no buttons', (t) async {
    phone(t);
    final api = _Api();
    await t.pumpWidget(_app(api.auth(permissions: const ['invoice.read']), [_card({'status': 'received', 'approval': _approval})]));
    await settle(t);
    expect(find.text('₦12,500'), findsOneWidget);
    expect(find.text('Accept'), findsNothing);
  });
}
