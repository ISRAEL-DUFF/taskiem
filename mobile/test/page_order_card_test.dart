// The Taskiem chat's page order card (page_order_card.dart; web
// ChatPageOrderCard.tsx): an order from the business's page, followed from
// New to Delivered. Accept opens the approval sheet; once accepted, Assign
// rider opens Give to a rider; then the rider's steps and the customer's
// rating. Pictured light and dark: new, accepted, with the rider at the
// door, and delivered with a rating.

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
    expect(pageOrderWhat(c), 'Chiamaka · 2 Jollof rice, 1 Chicken · delivery to Yaba');
    expect(pageOrderPaid(c), 'Paid by transfer · ₦1,500 delivery inside');
    expect(pageOrderState(c), (word: 'Paid', tone: CardTone.lime, step: 0));
    expect(PageOrderCardData.parse('nope'), isNull);
    expect(PageOrderCardData.parse(jsonEncode({'total_kobo': 1})), isNull);
    PageOrderCardData read(Map<String, Object?> v) => PageOrderCardData.parse(jsonEncode(_card(v)))!;
    expect(pageOrderState(read({'status': 'received', 'paid': false, 'payment': 'on_delivery'})).word, 'New');
    expect(pageOrderPaid(read({'paid': false, 'payment': 'on_delivery', 'delivery_kobo': 0})), 'Pays at the door');
    expect(pageOrderState(read({'status': 'accepted'})), (word: 'Accepted', tone: CardTone.lime, step: 1));
    expect(pageOrderState(read({'status': 'dispatched', 'rider': {'name': 'Musa', 'status': 'picked_up'}})).word, 'On the way');
    expect(pageOrderState(read({'status': 'declined'})), (word: 'Declined', tone: CardTone.danger, step: null));
    final pickup = read({'status': 'completed', 'fulfilment': 'pickup'});
    expect(pageOrderState(pickup), (word: 'Collected', tone: CardTone.lime, step: 2));
    expect(pageOrderSteps(pickup), ['Placed', 'Accepted', 'Collected']);
    final rated = read({'status': 'completed', 'rider': {'name': 'Musa', 'status': 'delivered', 'rating': 5}});
    expect(ratingLine(rated), 'Chiamaka rated the delivery 5 of 5');
    expect(ratingLine(read({'customer': 'C•••', 'rider': {'name': 'Musa', 'status': 'delivered', 'rating': 4}})), 'The customer rated the delivery 4 of 5');
    expect(riderStep(rated.rider!), 4);
    expect(riderWords['arrived'], 'At the door');
  });

  testWidgets('New: Accept opens the approval sheet, then the card reads Accepted', (t) async {
    phone(t);
    final api = _Api();
    api.routes['POST /v1/approvals/run1/decide'] = (_) => {'status': 'approved'};
    api.routes['GET /v1/taskiem-chat/page-orders/m0'] = (_) => {
      'message': {'id': 'm0', 'channel': 'web', 'inbound': false, 'kind': 'page_order', 'created_at': '2026-12-10T09:00:00Z', 'text': jsonEncode(_card({'status': 'accepted', 'assign': true}))},
    };
    await t.pumpWidget(_app(api.auth(), [_card({'status': 'received', 'approval': _approval})]));
    await settle(t);
    expect(find.text('Order · AK-7QX4KD'), findsOneWidget);
    expect(find.text('Paid'), findsOneWidget);
    expect(find.text('₦12,500'), findsOneWidget);
    expect(find.text('Chiamaka · 2 Jollof rice, 1 Chicken · delivery to Yaba'), findsOneWidget);
    expect(find.text('Paid by transfer · ₦1,500 delivery inside'), findsOneWidget);
    expect(find.text('Decline'), findsOneWidget);
    expect(find.text('Accept'), findsOneWidget);
    expect(find.text('Assign rider'), findsNothing);
    await looks(t, 'page-order-new');

    await t.tap(find.text('Accept'));
    await settle(t);
    expect(find.text('Approve it?'), findsWidgets);
  });

  testWidgets('Accepted: Assign rider opens Give to a rider', (t) async {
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
    await t.pumpWidget(_app(api.auth(), [_card({'status': 'accepted', 'assign': true})]));
    await settle(t);
    expect(find.text('Accepted'), findsWidgets);
    expect(find.text('Accept'), findsNothing);
    await looks(t, 'page-order-accepted');

    await t.tap(find.text('Assign rider'));
    await settle(t);
    expect(find.text('Give to a rider'), findsOneWidget);
    expect(find.text('Free · 3 deliveries today · covers Yaba, Ikeja'), findsOneWidget);
    final ys = [for (final n in ['Musa', 'Sade', 'Tunde', 'Ibrahim']) t.getTopLeft(find.text(n)).dy];
    expect(ys[0] < ys[1] && ys[1] < ys[2] && ys[2] < ys[3], isTrue);
    expect(find.text('Rated 4.8'), findsOneWidget);
    await t.tap(find.text('Musa'));
    await t.pump();
    await looks(t, 'page-order-riders');
    await t.tap(find.text('Give to Musa'));
    await settle(t);
    expect(api.sent('POST'), ['/v1/storefront/orders/AK-7QX4KD/offer {"rider_id":"r2"}']);
    expect(find.text('Offered'), findsWidgets);
    expect(find.text('Assign rider'), findsNothing);
    await t.pump(const Duration(seconds: 6));
  });

  testWidgets('With a rider, then delivered and rated', (t) async {
    phone(t, 900);
    final api = _Api();
    await t.pumpWidget(_app(api.auth(), [
      _card({'reference': 'AK-9TRW2C', 'customer': 'Emeka', 'status': 'dispatched', 'rider': {'name': 'Musa', 'status': 'arrived'}}),
      _card({'reference': 'AK-5HJK8D', 'status': 'completed', 'rider': {'name': 'Musa', 'status': 'delivered', 'rating': 5}}),
    ]));
    await settle(t);
    expect(find.text('On the way'), findsWidgets);
    expect(find.text('At the door'), findsOneWidget);
    expect(find.text('Chiamaka rated the delivery 5 of 5'), findsOneWidget);
    expect(find.text('Decline'), findsNothing);
    await looks(t, 'page-order-rider');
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
