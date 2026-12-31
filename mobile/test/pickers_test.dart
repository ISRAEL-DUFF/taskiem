// Picking an order, an item, a rider or a booking (as drawn, 9 December
// 2026): the list to pick from, then the sheet that shows the thing picked
// with the one button that does it; and Forward to, as WhatsApp's.

import 'dart:async';
import 'dart:convert';

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:taskiem/api/api.g.dart' show ChatAction;
import 'package:taskiem/chat/chats.dart';
import 'package:taskiem/chat/order_pickers.dart';
import 'package:taskiem/chat/people_cards.dart' show pickPeopleChats;
import 'package:taskiem/chat/products_page.dart';
import 'package:taskiem/kit/kit.dart' show TkSmallButton;
import 'package:taskiem/main.dart';
import 'package:taskiem/theme/theme.dart';

import 'looks.dart';
import 'people_test.dart' show Api, drain, peopleChat, press, settle;
import 'support.dart';

Future<void> _settle(WidgetTester t) async {
  for (var i = 0; i < 6; i++) {
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 30)));
    await t.pump(const Duration(milliseconds: 300));
  }
}

Map<String, Object?> _order(
  String ref,
  String name,
  int kobo, {
  String status = 'refund_due',
  String kind = 'order',
  String? paidBy,
  String zone = '',
  String? starts,
  String? ends,
  String? service,
  List<Map<String, Object?>> basket = const [],
}) => {
  'id': ref,
  'reference': ref,
  'kind': kind,
  'status': status,
  'customer': {'name': name, 'phone': '•••4567'},
  'basket': basket,
  'total_kobo': kobo,
  'payment': 'at_order',
  'paid_at': '2026-12-07T11:55:00Z',
  'paid_by': ?paidBy,
  'decided_at': '2026-12-07T12:10:00Z',
  'created_at': '2026-12-07T11:55:00Z',
  'run_id': null,
  'expires_at': null,
  'paid_kobo': kobo,
  if (zone.isNotEmpty) ...{'zone': zone, 'fulfilment': 'delivery'},
  'starts_at': ?starts,
  'ends_at': ?ends,
  'service_name': ?service,
};

final _due = [
  _order('OR-7MZ0', 'Chidi Okafor', 1250000, paidBy: 'card', zone: 'Yaba', basket: [
    {'id': 'a', 'name': 'Jollof rice', 'quantity': 2, 'price_kobo': 500000, 'line_kobo': 1000000},
    {'id': 'b', 'name': 'Chapman', 'quantity': 1, 'price_kobo': 150000, 'line_kobo': 150000},
  ]),
  _order('OR-5K2Q', 'Ngozi Eze', 650000, paidBy: 'transfer'),
];

/// The app over a stand-in server; [sent] the changes asked for.
Future<(ChatsData, List<String>)> _app(WidgetTester t, Widget Function(ChatsData) home, {double height = 844}) async {
  t.view.physicalSize = Size(390, height);
  t.view.devicePixelRatio = 1;
  addTearDown(t.view.reset);
  final f = Fixture('chats');
  final sent = <String>[];
  http.Response ok(Object body) => http.Response(jsonEncode(body), 200, headers: {'content-type': 'application/json'});
  late ChatsData chats;
  chats = ChatsData(
    f.auth(also: (req) async {
      final p = req.url.path;
      final q = req.url.queryParameters;
      if (req.method == 'GET') {
        return switch (p) {
          '/v1/storefront/orders' => ok({
            'orders': switch (q['status']) {
              'refund_due' => _due,
              'refunded' => [_order('OR-9TQ1', 'Tunde Bakare', 400000, status: 'refunded', paidBy: 'card')],
              'open' => [
                _order('OR-9TQ1', 'Tunde Bakare', 650000, status: 'accepted', zone: 'Yaba', basket: [
                  {'id': 'a', 'name': 'Jollof rice', 'quantity': 2, 'price_kobo': 250000, 'line_kobo': 500000},
                ]),
                // Made in the app by a person: given to a rider as any other.
                {..._order('OR-3HF8', 'Amaka Obi', 1450000, status: 'paid', zone: 'Lekki'), 'kind': 'app'},
              ],
              _ => <Object>[],
            },
          }),
          '/v1/deliveries' => ok({
            'deliveries': [
              {'id': 'd1', 'reference': 'OR-5K2Q', 'rider': 'Bayo', 'status': 'picked_up', 'zone': 'Yaba', 'fee_kobo': 150000},
            ],
          }),
          '/v1/riders' => ok({
            'riders': [
              {'id': 'r2', 'name': 'Emeka', 'active': true, 'zones': ['Ikeja'], 'presence': {'state': 'busy', 'until': '2026-12-09T10:40:00Z'}, 'today': 1},
              {'id': 'r1', 'name': 'Bayo', 'active': true, 'zones': ['Yaba'], 'presence': {'state': 'free'}, 'today': 3, 'fee_kobo': 150000, 'rating': 4.8, 'ratings': 21},
              {'id': 'r3', 'name': 'Kemi', 'active': true, 'zones': <String>[], 'presence': {'state': 'off'}},
            ],
            'zones': <Object>[],
          }),
          '/v1/storefront/bookings' => ok({
            'bookings': [
              _order('BK-22', 'Halima Bello', 1500000, status: 'paid', kind: 'booking', service: 'Braids', starts: '2026-12-10T09:00:00Z', ends: '2026-12-10T10:30:00Z'),
              _order('BK-23', 'Joy Uche', 800000, status: 'accepted', kind: 'booking', service: 'Nails', starts: '2026-12-11T13:00:00Z', ends: '2026-12-11T14:00:00Z'),
            ],
          }),
          '/v1/stock' => ok({
            'keeps_stock': true,
            'items': [
              {'id': 'indomie', 'name': 'Indomie', 'price_kobo': 850000, 'available': true, 'category': 'Provisions', 'stock': 46, 'unit': 'carton', 'low': false, 'counted_at': '2026-12-07T15:00:00Z', 'counted_by': 'Ada Obi'},
              {'id': 'peanuts', 'name': 'Peanuts', 'price_kobo': 575000, 'available': true, 'category': 'Provisions', 'stock': 4, 'unit': 'carton', 'low': true},
              {'id': 'thread', 'name': 'Thread', 'available': false, 'material': true, 'category': 'Tailoring', 'stock': 12, 'unit': 'reel', 'low': false},
            ],
          }),
          '/v1/storefront/catalogue' => ok({'items': <Object>[], 'synced_at': null, 'error': null}),
          _ => null,
        };
      }
      sent.add('${req.method} $p ${req.body}');
      return switch (p) {
        final x when x.endsWith('/offer') => ok({'status': 'offered', 'rider': 'Bayo'}),
        final x when x.endsWith('/cancel') => ok({'booking': {..._order('BK-22', 'Halima Bello', 1500000, kind: 'booking'), 'status': 'refund_due'}}),
        _ => ok({'order': _due.first}),
      };
    }),
    now: () => DateTime.utc(2026, 12, 9, 9),
  );
  await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: home(chats)));
  await _settle(t);
  return (chats, sent);
}

void main() {
  setUpAll(loadFonts);
  holdWords();

  testWidgets('Refund an order: the ones due, then the sheet; by card, through Paystack', (t) async {
    final (_, sent) = await _app(t, (c) => OrdersPickPage(auth: c.auth, does: OrdersDo.refund, now: () => DateTime.utc(2026, 12, 9, 9)));
    expect(find.text('Refund due · 2'), findsOneWidget);
    expect(find.text('Chidi Okafor'), findsOneWidget);
    expect(find.text('Refunded lately'), findsOneWidget);
    await looks(t, 'pick-refund');

    await t.tap(find.text('Chidi Okafor'));
    await _settle(t);
    expect(find.text('₦12,500'), findsWidgets);
    expect(find.text('Jollof rice × 2'), findsOneWidget);
    expect(find.text('Back to their card through Paystack. Chidi is told.'), findsOneWidget);
    await looks(t, 'pick-refund-card');
    await t.tap(find.text('Refund ₦12,500 to Chidi'));
    await _settle(t);
    expect(sent.single, 'POST /v1/storefront/orders/OR-7MZ0/refund {}');
    expect(find.text('₦12,500 is on its way back to Chidi'), findsOneWidget);
    await t.pump(const Duration(seconds: 6));
  });

  testWidgets('Refund an order paid by transfer: sent from the bank, then marked with how', (t) async {
    final (_, sent) = await _app(t, (c) => OrdersPickPage(auth: c.auth, does: OrdersDo.refund, ref: 'or-5k2q'));
    expect(find.text('Send it from your bank'), findsOneWidget, reason: 'the reference in the words opens its sheet');
    await looks(t, 'pick-refund-transfer');
    await t.tap(find.text('Cash'));
    await t.pump();
    await t.tap(find.text('Mark ₦6,500 refunded'));
    await _settle(t);
    expect(sent.single, 'POST /v1/storefront/orders/OR-5K2Q/refunded {"note":"Cash"}');
    await t.pump(const Duration(seconds: 6));
  });

  testWidgets('Correct a count: the items with their counts, then the count with −/+ and why', (t) async {
    countClock = () => DateTime.utc(2026, 12, 9, 9);
    addTearDown(() => countClock = DateTime.now);
    final (_, sent) = await _app(t, (c) => ProductsPage(auth: c.auth, does: ProductsDo.count));
    expect(find.text('46 cartons'), findsOneWidget);
    expect(find.text('₦8,500 · Counted Mon'), findsOneWidget, reason: 'when it was last counted');
    expect(find.text('Thread'), findsOneWidget, reason: 'what is used, not sold, is counted too');
    await looks(t, 'pick-count');
    await t.tap(find.text('Indomie'));
    await _settle(t);
    expect(find.text('Change the count'), findsOneWidget);
    expect(find.text('Counted Mon by Ada'), findsOneWidget);
    await t.tap(find.bySemanticsLabel('One fewer'));
    await t.pump();
    await t.tap(find.bySemanticsLabel('One fewer'));
    await t.pump();
    expect(find.text('2 fewer than now'), findsOneWidget);
    await t.tap(find.text('Spoilt'));
    await t.pump();
    await looks(t, 'pick-count-sheet');
    await t.tap(find.text('Change to 44 cartons'));
    await _settle(t);
    expect(sent.single, 'POST /v1/stock/movements {"item_id":"indomie","reason":"adjustment","note":"spoilt","change":-2}');
    await t.pump(const Duration(seconds: 6));
  });

  testWidgets('Give to a rider: the orders ready to go, then the riders with a tick', (t) async {
    final (_, sent) = await _app(t, (c) => OrdersPickPage(auth: c.auth, does: OrdersDo.give, now: () => DateTime.utc(2026, 12, 9, 9)));
    expect(find.text('Ready · 2'), findsOneWidget);
    expect(find.text('With a rider · 1'), findsOneWidget);
    await looks(t, 'pick-give');
    await t.tap(find.text('Tunde Bakare'));
    await _settle(t);
    // The rating by the name, the fee at the end, the rest on the line under.
    expect(find.text('Free · 3 today · Yaba'), findsOneWidget);
    expect(find.text('4.8'), findsOneWidget);
    expect(find.text('₦1,500'), findsOneWidget);
    expect(find.text('Add a rider'), findsOneWidget);
    expect(find.text('Busy till 11:40 · 1 today · Ikeja'), findsOneWidget);
    expect(find.text('Off now · Any area'), findsOneWidget);
    // Bayo covers Yaba and is free: first, with his fee and rating; Emeka
    // (Ikeja only) and Kemi (off) after him.
    final ys = [for (final n in ['Bayo', 'Emeka', 'Kemi']) t.getTopLeft(find.text(n)).dy];
    expect(ys[0] < ys[1] && ys[1] < ys[2], isTrue);
    expect(find.text('Give to the next free rider'), findsOneWidget);
    await t.tap(find.text('Bayo'));
    await t.pump();
    await looks(t, 'pick-rider');
    await t.tap(find.text('Give to Bayo'));
    await _settle(t);
    expect(sent.single, 'POST /v1/storefront/orders/OR-9TQ1/offer {"rider_id":"r1"}');
    await t.pump(const Duration(seconds: 6));
  });

  testWidgets('Mark ready or delivered: one for delivery nobody took goes out with the business first', (t) async {
    final (_, sent) = await _app(t, (c) => OrdersPickPage(auth: c.auth, does: OrdersDo.move, to: 'delivered'));
    await t.tap(find.text('Tunde Bakare'));
    await _settle(t);
    expect(find.text('Delivered'), findsNothing);
    await looks(t, 'pick-mark');
    await t.tap(find.text('Going out with me'));
    await t.pump();
    await t.tap(find.text('I’ll deliver it myself'));
    await _settle(t);
    expect(sent.single, startsWith('POST /v1/orders/batch {"action":"deliver_self","references":["OR-9TQ1"]'));
    await t.pump(const Duration(seconds: 6));
  });

  testWidgets('Take an order back: the deliveries under way, asked first', (t) async {
    final (_, sent) = await _app(t, (c) => OrdersPickPage(auth: c.auth, does: OrdersDo.back));
    await looks(t, 'pick-back');
    await t.tap(find.text('OR-5K2Q'));
    await _settle(t);
    await t.tap(find.text('Take it back'));
    await _settle(t);
    expect(sent.single, 'POST /v1/storefront/orders/OR-5K2Q/release {}');
    await t.pump(const Duration(seconds: 6));
  });

  testWidgets('Cancel a booking: by day, then who and when, red; Move it instead', (t) async {
    final (_, sent) = await _app(t, (c) => BookingsPickPage(auth: c.auth, does: BookingsDo.cancel, now: () => DateTime.utc(2026, 12, 9, 9)));
    expect(find.text('Halima Bello'), findsOneWidget);
    expect(find.text('Braids'), findsWidgets);
    expect(find.text('10:00'), findsWidgets);
    await looks(t, 'pick-bookings');
    await t.tap(find.text('Halima Bello'));
    await _settle(t);
    expect(find.text('Cancel and tell Halima'), findsOneWidget);
    expect(find.text('Move it instead'), findsOneWidget);
    await t.tap(find.text('We are closed'));
    await t.pump();
    await looks(t, 'pick-booking-cancel');
    await t.tap(find.text('Cancel and tell Halima'));
    await _settle(t);
    expect(sent.single, 'POST /v1/storefront/bookings/BK-22/cancel {"reason":"We are closed that day"}');
    await t.pump(const Duration(seconds: 6));
  });

  testWidgets('the menus’ rows about orders, riders, bookings and counts open their pickers', (t) async {
    ChatAction act(String id) => ChatAction(id: id, title: id, line: '', icon: 'orders', does: 'changes', opens: 'questions');
    final (chats, _) = await _app(t, (c) => const SizedBox());
    final titles = {
      'orders.refund': 'Refund an order',
      'orders.move': 'Mark ready or delivered',
      'riders.give': 'Give to a rider',
      'riders.back': 'Take an order back',
      'bookings.cancel': 'Cancel a booking',
      'bookings.move': 'Move a booking',
      'stock.adjust': 'Correct a count',
      'stock.one': 'How many of an item',
    };
    for (final e in titles.entries) {
      await t.pumpWidget(
        TaskiemApp(
          key: ValueKey(e.key),
          mode: TkMode.light,
          home: Builder(builder: (context) => GestureDetector(onTap: () => openActionInApp(context, chats.auth, act(e.key)), child: const Text('go'))),
        ),
      );
      await t.tap(find.text('go'));
      await _settle(t);
      expect(find.text(e.value), findsOneWidget, reason: e.key);
    }
  });

  testWidgets('Forward to: recent chats, round ticks, the chosen names over Send', (t) async {
    await _app(t, (c) => const SizedBox());
    final api = Api();
    api.routes['GET /v1/me/people'] = (r) => r.url.queryParameters['archived'] == '1'
        ? {'chats': <Object>[], 'unread': 0, 'requests': 0, 'invites': 0, 'more': false}
        : {
            'chats': [for (final (i, n) in ['Ada Nwosu', 'Bayo', 'Mum', 'Kitchen Ada', 'Chidi Okafor', 'Emeka', 'Grace'].indexed) peopleChat(id: 'f$i', name: n)],
            'unread': 0,
            'requests': 0,
            'invites': 0,
            'more': false,
          };
    final auth = api.auth();
    List<String>? picked;
    await t.pumpWidget(
      TaskiemApp(
        mode: TkMode.light,
        home: Builder(
          builder: (context) => Center(
            child: TkSmallButton(label: 'Pick', onPressed: () => unawaited(pickPeopleChats(context, auth, title: 'Forward to', what: 'Hi').then((v) => picked = v))),
          ),
        ),
      ),
    );
    await press(t, find.text('Pick'));
    await settle(t);
    expect(find.text('Recent chats'), findsOneWidget);
    expect(find.text('Other chats'), findsOneWidget);
    await press(t, find.text('Ada Nwosu'));
    await press(t, find.text('Bayo'));
    expect(find.text('Ada Nwosu, Bayo'), findsOneWidget);
    await looks(t, 'forward-to');
    await t.enterText(find.byType(EditableText).first, 'emek');
    await t.pump();
    expect(find.text('Mum'), findsNothing);
    expect(find.text('Emeka'), findsOneWidget);
    await press(t, find.bySemanticsLabel('Send').last);
    expect(picked, ['f0', 'f1']);
    await drain(t);
  });
}
