// Orders from customers and deliveries (M7 parts S and D; web
// StorefrontOrders.tsx, Dispatch.tsx, lib/orders.ts, lib/dispatch.ts): the
// words, what each button sends, and what the screens say.

import 'dart:async';
import 'dart:convert';

import 'package:flutter/rendering.dart';
import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:taskiem/api/api.g.dart' show Me;
import 'package:taskiem/app/links.dart';
import 'package:taskiem/chat/bookings_page.dart' show orderStatus;
import 'package:taskiem/chat/chats.dart';
import 'package:taskiem/chat/order_pickers.dart' show refundKoboOf;
import 'package:taskiem/chat/trade_orders_page.dart' show TradeOrdersPage;
import 'package:taskiem/chat/storefront_orders_page.dart';
import 'package:taskiem/chat/words.dart' show CardTone, Tone;
import 'package:taskiem/kit/modal.dart' show TkModal;
import 'package:taskiem/kit/mobile.dart' show TkListRow;
import 'package:taskiem/main.dart';
import 'package:taskiem/theme/theme.dart';

import 'guidelines.dart';
import 'looks.dart';
import 'sales_fixture.dart';
import 'saved_stub.dart' show savedThing;
import 'support.dart';

final _now = DateTime.utc(2026, 11, 12, 12);

Map<String, dynamic> _order({String status = 'accepted', String kind = 'order', Map<String, dynamic> more = const {}}) => {
  'id': 'S1',
  'reference': 'OR-5K2Q',
  'kind': kind,
  'status': status,
  'customer': {'name': 'Ngozi', 'phone': '•••4567'},
  'basket': [
    {'name': 'Jollof rice', 'quantity': 2, 'line_kobo': 500000},
    {'name': 'Chapman', 'quantity': 1, 'line_kobo': 150000},
  ],
  'total_kobo': 650000,
  'fulfilment': 'delivery',
  'zone': 'Yaba',
  'delivery_kobo': 100000,
  'payment': 'at_order',
  'paid_at': '2026-11-12T10:00:00Z',
  'created_at': '2026-11-12T11:55:00Z',
  ...more,
};

void main() {
  setUpAll(loadFonts);

  test('an order’s words, as the web’s', () {
    expect(ordersQuery('open'), {'status': 'open'});
    expect(ordersQuery('all', 'F2'), {'front': 'F2'});
    expect(ordersQuery('all', '', ordersMost), {'limit': '200'});
    expect(relativeAge('2026-11-12T11:59:30Z', _now), 'just now');
    expect(relativeAge('2026-11-12T11:55:00Z', _now), '5 min ago');
    expect(relativeAge('2026-11-11T11:00:00Z', _now), 'yesterday');
    expect(relativeAge('2026-10-01T11:00:00Z', _now), '1 Oct 2026');
    expect(timeLeft('2026-11-12T12:20:00Z', _now), 'in 20 min');
    expect(timeLeft('2026-11-12T11:00:00Z', _now), 'now');
    expect(orderTotal({'kind': 'booking', 'total_kobo': 0}), 'Price on the day');
    expect(orderTotal({'kind': 'enquiry', 'total_kobo': 0}), '—');
    expect(orderTotal({'kind': 'trade', 'total_kobo': 1200000}), '₦12,000');
    expect(paymentSummary({'kind': 'trade', 'payment': 'none'}), 'Not paid yet');
    expect(paymentSummary(_order()), 'Pays when ordering · paid');
    expect(paymentSummary({'kind': 'order', 'payment': 'at_order', 'paid_at': '2026-12-20T12:00:00Z', 'deposit_kobo': 300000, 'paid_kobo': 300000, 'total_kobo': 1000000}),
        contains('₦3,000 paid, ₦7,000 still to pay'));
    expect(paymentSummary({'kind': 'order', 'payment': 'on_delivery'}), 'Pays at the door · not paid');
    expect(paymentSummary({'kind': 'booking', 'payment': 'after_accept', 'deposit_kobo': 200000}), 'Pays after you confirm · deposit ₦2,000 · not paid');
    expect(orderWhat(_order()), '2 × Jollof rice, 1 × Chapman');
    expect(paymentSummary({'kind': 'order', 'payment': 'none'}), 'No online payment');
    expect(paymentSummary({'kind': 'order', 'payment': 'none', 'paid_at': '2026-12-20T12:00:00Z', 'paid_by': 'cash'}), 'Paid in cash');
    expect(refundLine(650000, 'cash'), startsWith('₦6,500 is due back to the customer. They paid in cash'));
    expect(refundLine(650000, 'transfer'), startsWith('₦6,500 is due back to the customer. They paid by bank transfer'));
    expect(whatsappLink('0803 123 4567'), 'https://wa.me/2348031234567');
    expect(whatsappLink('•••4567'), isNull);
    expect(deliveryStatus('picked_up'), (label: 'On the way', tone: Tone.info));
    final list = [
      {'id': 'a', 'status': 'declined', 'rider': 'Tunde'},
      {'id': 'b', 'status': 'offered', 'rider': 'Bayo'},
    ];
    expect(currentDelivery(list)?['id'], 'b');
    expect(deliveryStepsOf({'rider': 'Bayo', 'offered_at': '2026-11-12T10:00:00Z', 'delivered_at': '2026-11-12T11:00:00Z', 'paid_how': 'cash'}).map((s) => s.label), [
      'Offered to Bayo',
      'Delivered, paid in cash',
      'Confirmed, fee not paid yet',
    ].take(2));
    expect(offerOutcome({'status': 'offered', 'rider': 'Bayo'}), 'Offered to Bayo. They have a few minutes to accept.');
    expect(offerOutcome({'status': 'no_rider'}), 'No free rider covers this area now. You were told in chat.');
  });

  Future<({List<String> sent, ChatsData chats})> serve(
    WidgetTester t,
    Widget Function(ChatsData chats) home, {
    Map<String, dynamic>? order,
    List<Map<String, dynamic>> deliveries = const [],
    Map<String, Object?>? needs,
    Map<String, Object?>? offer,
    bool replaces = false,
    Size size = const Size(390, 2000),
    List<String>? perms,
    Future<http.Response?> Function(http.Request req)? also,
    TkMode mode = TkMode.light,
  }) async {
    // Each its own screen, not the last one's kept.
    await t.pumpWidget(const SizedBox());
    t.view.physicalSize = size;
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
    final f = Fixture('chats');
    final sent = <String>[];
    var asked = false;
    http.Response ok(Object body) => http.Response(jsonEncode(body), 200, headers: {'content-type': 'application/json'});
    final o = order ?? _order();
    final chats = ChatsData(
      f.auth(also: (req) async {
        final p = req.url.path;
        final q = req.url.query;
        final own = await also?.call(req);
        if (own != null) {
          if (req.method != 'GET') sent.add('${req.method} $p ${req.body}');
          return own;
        }
        if (req.method == 'GET') {
          if (p == '/v1/storefront/orders') sent.add('GET $p $q');
          return switch (p) {
            '/v1/storefront/orders' => ok({
              'orders': [o],
            }),
            '/v1/storefront/orders/OR-5K2Q' => ok({
              'order': q.contains('reveal') ? {...o, 'customer': {'name': 'Ngozi Eze', 'phone': '08031234567'}} : o,
              'revealed': q.contains('reveal'),
              'needs': ?needs,
              'payments': [
                {'id': 'P1', 'entry_id': 'E1', 'amount_kobo': 650000, 'how': 'suggested', 'by': 'u-ada', 'by_name': 'Ada', 'reasons': ['Same amount'], 'undoable': true, 'created_at': '2026-11-12T10:00:00Z'},
              ],
            }),
            '/v1/storefront/orders/OR-5K2Q/deliveries' => ok({'deliveries': deliveries, 'not_ready': ''}),
            '/v1/storefront/fronts' => ok({'fronts': []}),
            '/v1/storefront' => ok({'published_version': 1, 'preview_url': 'https://ada.taskiem.com'}),
            '/v1/trade-orders' => ok({'orders': []}),
            '/v1/riders' => ok({
              'riders': [
                {'id': 'R2', 'name': 'Tunde', 'active': true, 'zones': [], 'presence': {'state': 'busy'}},
                {'id': 'R1', 'name': 'Bayo', 'active': true, 'zones': ['Yaba'], 'presence': {'state': 'free'}},
                {'id': 'R3', 'name': 'Gone', 'active': false, 'zones': [], 'presence': {'state': 'free'}},
              ],
            }),
            '/v1/deliveries' => ok({
              'deliveries': [
                {'id': 'D1', 'reference': 'OR-5K2Q', 'rider': 'Bayo', 'status': 'picked_up', 'fee_kobo': 150000, 'zone': 'Yaba', 'offered_at': '2026-11-12T10:00:00Z', 'late': 'arrival'},
              ],
            }),
            '/v1/dispatch/workflow' => ok({'on': false, 'workflow_id': null}),
            '/v1/dispatch/settings' => ok({
              'mode': 'rotation',
              'offer_minutes': 5,
              'pickup_minutes': 30,
              'arrive_minutes': 60,
              'proof': false,
              'owe_limit_kobo': 2000000,
              'rating_mark': 3,
            }),
            _ => null,
          };
        }
        sent.add('${req.method} $p ${req.body}');
        if (p == '/v1/dispatch/workflow' && replaces && !asked) {
          asked = true;
          return http.Response(jsonEncode({'error': 'It replaces a workflow', 'code': 'replaces_workflow', 'workflow': 'My orders'}), 409, headers: {'content-type': 'application/json'});
        }
        if (p.endsWith('/offer')) return ok(offer ?? {'status': 'offered', 'rider': 'Bayo'});
        return ok({});
      }),
      now: () => f.at,
    );
    if (perms != null) chats.auth.me = Me.fromJson({...f.json('/v1/me'), 'permissions': perms});
    await t.pumpWidget(TaskiemApp(mode: mode, home: home(chats)));
    await settle(t);
    return (sent: sent, chats: chats);
  }

  testWidgets('the list: each order in words; filtered by status; one opened', (t) async {
    final r = await serve(t, (c) => StorefrontOrdersPage(auth: c.auth, now: () => _now));
    expect(find.text('Ngozi'), findsOneWidget);
    expect(find.text('2 × Jollof rice, 1 × Chapman\nPaid · 5 min ago'), findsOneWidget);
    expect(find.text('₦6,500'), findsOneWidget, reason: 'the amount at the row’s end');
    expect(r.sent.last, 'GET /v1/storefront/orders status=open');
    expect(find.bySemanticsLabel('Open'), findsWidgets);
    await t.ensureVisible(find.bySemanticsLabel('Refund due'));
    await t.tap(find.bySemanticsLabel('Refund due'));
    await settle(t);
    expect(r.sent.last, 'GET /v1/storefront/orders status=refund_due');
    await t.tap(find.text('Ngozi'));
    await settle(t);
    expect(find.text('Order OR-5K2Q'), findsOneWidget);
  });

  testWidgets('an order whole on a narrow phone: the name, each line’s money, the rider’s fee and rating', (t) async {
    bool whole(String words) {
      final p = t.renderObject<RenderParagraph>(find.descendant(of: find.text(words).first, matching: find.byType(RichText)));
      return !p.didExceedMaxLines && p.getMinIntrinsicWidth(double.infinity) <= p.size.width + 0.5;
    }

    addTearDown(t.platformDispatcher.clearTextScaleFactorTestValue);
    for (final (w, k) in [(340.0, 1.0), (360.0, 1.4), (340.0, 2.0)]) {
      t.platformDispatcher.textScaleFactorTestValue = k;
      for (final name in ['Adebayo Okonkwo', 'Oluwaseunfunmi Adebayo-Ogunleye Catering']) {
        await serve(
          t,
          (c) => StorefrontOrderPage(auth: c.auth, reference: 'OR-5K2Q', now: () => _now),
          size: Size(w, 4000),
          order: _order(status: 'completed', more: {
            'customer': {'name': name, 'phone': '08031234567'},
            'total_kobo': 4250000,
            'basket': [
              {'name': 'Generator', 'quantity': 1, 'line_kobo': 250000000000},
              {'name': 'Chapman', 'quantity': 1, 'line_kobo': 150000},
            ],
          }),
          deliveries: [
            {'id': 'D1', 'rider': 'Bayo', 'rider_phone': '•••4567', 'status': 'delivered', 'fee_kobo': 150000, 'zone': 'Victoria Island and Ikoyi', 'rating': 5, 'offered_at': '2026-11-12T10:00:00Z', 'delivered_at': '2026-11-12T10:44:00Z', 'confirmed_at': '2026-11-12T10:50:00Z', 'fee_paid': 'bank'},
          ],
        );
        final about = '$name, $w wide, text $k';
        expect(whole(name), isTrue, reason: about);
        expect(find.text('₦2,500,000,000'), findsOneWidget, reason: about);
        expect(whole('Generator'), isTrue, reason: about);
        expect(whole('Chapman'), isTrue, reason: about);
        final rider = t.renderObject<RenderParagraph>(find.descendant(of: find.textContaining('rated 5 of 5'), matching: find.byType(RichText)));
        expect(rider.didExceedMaxLines, isFalse, reason: about);
      }
    }
  });

  testWidgets('a delivery fee with no area picked is still a line, so the lines add up', (t) async {
    await serve(t, (c) => StorefrontOrderPage(auth: c.auth, reference: 'OR-5K2Q', now: () => _now), order: _order(more: {'zone': '', 'delivery_kobo': 150000}));
    expect(find.text('Delivery'), findsWidgets);
    expect(find.text('₦1,500'), findsWidgets);
  });

  testWidgets('no total or steps: how it was paid and when it was ordered are in About; a masked email is said', (t) async {
    await serve(
      t,
      (c) => StorefrontOrderPage(auth: c.auth, reference: 'OR-5K2Q', now: () => _now),
      order: _order(kind: 'tickets', more: {'paid_by': 'transfer', 'fulfilment': null, 'basket': const <Object>[]}),
    );
    expect(find.text('Paid by transfer'), findsOneWidget);
    expect(find.text('Ordered'), findsOneWidget);
    await serve(
      t,
      (c) => StorefrontOrderPage(auth: c.auth, reference: 'OR-5K2Q', now: () => _now),
      order: _order(status: 'price_changed', more: {'customer': {'name': 'N•••', 'phone': '•••4567', 'email': 'n•••@x'}, 'paid_at': null, 'created_at': '2026-11-09T09:15:00Z'}),
    );
    expect(find.textContaining('10:15'), findsOneWidget);
    expect(find.text('Email: n•••@x'), findsOneWidget);
  });

  testWidgets('an order: its details; offered to a free rider; the match undone; the customer shown', (t) async {
    final r = await serve(t, (c) => StorefrontOrderPage(auth: c.auth, reference: 'OR-5K2Q', now: () => _now));
    await looks(t, 'storefront-order');
    expect(find.text('Accepted'), findsWidgets, reason: 'the figure\'s label, and its step');
    expect(find.text('Jollof rice × 2'), findsOneWidget);
    expect(find.text('₦5,000'), findsOneWidget);
    expect(find.text('Delivery to Yaba'), findsOneWidget);
    expect(find.text('No rider has it yet.'), findsOneWidget);
    expect(find.text('Suggested, confirmed by Ada'), findsOneWidget);
    await t.tap(find.bySemanticsLabel('Offer to a free rider'));
    await settle(t);
    expect(r.sent.single, 'POST /v1/storefront/orders/OR-5K2Q/offer {}');
    expect(find.text('Offered to Bayo. They have a few minutes to accept.'), findsOneWidget);
    r.sent.clear();
    await t.tap(find.bySemanticsLabel('Choose the rider'));
    await settle(t);
    // Free first; those not working now left out.
    expect(t.getTopLeft(find.text('Bayo').last).dy, lessThan(t.getTopLeft(find.text('Tunde')).dy));
    expect(find.text('Gone'), findsNothing);
    await looks(t, 'choose-rider');
    await t.tap(find.bySemanticsLabel(RegExp('^Offer to Tunde, ')));
    await settle(t);
    expect(r.sent.single, 'POST /v1/storefront/orders/OR-5K2Q/offer {"rider_id":"R2"}');
    r.sent.clear();
    await t.tap(find.bySemanticsLabel('Undo the match'));
    await t.pumpAndSettle();
    await t.tap(find.bySemanticsLabel('Undo the match').last);
    await settle(t);
    expect(r.sent.single, 'POST /v1/money/order-payments/P1/undo {}');
    await t.pump(const Duration(seconds: 5));
    await t.tap(find.bySemanticsLabel(RegExp('^Show customer’s details')));
    await settle(t);
    expect(find.text('Ngozi Eze'), findsOneWidget);
    expect(find.bySemanticsLabel('Call 08031234567'), findsOneWidget);
  });

  for (final mode in [TkMode.light, TkMode.dark]) {
    testWidgets('an open order at a business with two places: Move to another place posts the place picked (${mode.name})', (t) async {
      const main = '00000000-0000-0000-0000-000000000001', ikeja = '00000000-0000-0000-0000-000000000002';
      http.Response ok(Object body) => http.Response(jsonEncode(body), 200, headers: {'content-type': 'application/json'});
      final r = await serve(
        t,
        // The order's own place, as the server reads it (opened from a chat: no place given).
        (c) => StorefrontOrderPage(auth: c.auth, reference: 'OR-5K2Q', now: () => _now),
        order: _order(more: {'stage': 'working', 'place_id': main}),
        mode: mode,
        also: (req) async => switch ((req.method, req.url.path)) {
          ('GET', '/v1/order-settings') => ok({
            'places': [
              {'id': main, 'name': 'Main', 'main': true},
              {'id': ikeja, 'name': 'Ikeja branch', 'address': '12 Allen Avenue', 'main': false},
            ],
          }),
          ('POST', '/v1/orders/OR-5K2Q/place') => ok({'reference': 'OR-5K2Q', 'place_id': ikeja}),
          _ => null,
        },
      );
      expect(find.text('Now at Main'), findsOneWidget);
      await snap(t, 'order-move-place-${mode.name}');
      expect(find.bySemanticsLabel(RegExp('^Move order OR-5K2Q to another place')), findsOneWidget);
      await t.tap(find.text('Move to another place'));
      await settle(t);
      expect(find.text('Main'), findsNothing, reason: 'the place it is at is not a choice');
      expect(find.text('12 Allen Avenue'), findsOneWidget);
      expect(find.text('Now at Main'), findsNWidgets(2), reason: 'the row under it, and over the sheet’s title');
      if (mode == TkMode.light) await looks(t, 'order-move-place');
      await t.tap(find.text('Ikeja branch'));
      await settle(t);
      expect(r.sent, contains('POST /v1/orders/OR-5K2Q/place {"place_id":"$ikeja"}'));
      expect(find.text('Moved OR-5K2Q to Ikeja branch'), findsOneWidget);
      expect(find.text('Now at Ikeja branch'), findsOneWidget);
      await t.pump(const Duration(seconds: 4));
    });
  }

  testWidgets('one place, or an order done: no Move to another place', (t) async {
    http.Response ok(Object body) => http.Response(jsonEncode(body), 200, headers: {'content-type': 'application/json'});
    await serve(
      t,
      (c) => StorefrontOrderPage(auth: c.auth, reference: 'OR-5K2Q', now: () => _now),
      order: _order(more: {'stage': 'working'}),
      also: (req) async => req.url.path == '/v1/order-settings'
          ? ok({
              'places': [
                {'id': 'p1', 'name': 'Main', 'main': true},
              ],
            })
          : null,
    );
    expect(find.text('Move to another place'), findsNothing);
    await serve(t, (c) => StorefrontOrderPage(auth: c.auth, reference: 'OR-5K2Q', now: () => _now), order: _order(status: 'completed', more: {'stage': 'done'}));
    expect(find.text('Move to another place'), findsNothing);
  });

  testWidgets('a rider’s steps said by voice: said by voice on the row, the lines the rider said, no Play while not playable (V6)', (t) async {
    await serve(
      t,
      (c) => StorefrontOrderPage(auth: c.auth, reference: 'OR-5K2Q', now: () => _now),
      order: _order(status: 'delivered'),
      deliveries: [
        {
          'id': 'D1',
          'rider': 'Bayo',
          'rider_phone': '08030000000',
          'status': 'delivered',
          'fee_kobo': 150000,
          'offered_at': '2026-11-12T10:00:00Z',
          'accepted_at': '2026-11-12T10:02:00Z',
          'picked_up_at': '2026-11-12T10:20:00Z',
          'arrived_at': '2026-11-12T10:40:00Z',
          'delivered_at': '2026-11-12T10:44:00Z',
          'said': [
            // As the server has them: no recording for the business to play
            // (it is in the rider's business), no told.
            {'id': 's1', 'words': 'picked up', 'at': '2026-11-12T10:20:00Z', 'step': 'picked_up', 'by': 'Bayo', 'channel': 'app', 'playable': false},
            {'id': 's2', 'words': 'I’m at the door', 'at': '2026-11-12T10:40:00Z', 'step': 'arrived', 'by': 'Bayo', 'channel': 'app', 'playable': false},
            {'id': 's3', 'words': 'I don deliver am', 'at': '2026-11-12T10:44:00Z', 'step': 'delivered', 'by': 'Bayo', 'channel': 'whatsapp', 'playable': false},
          ],
        },
      ],
    );
    expect(find.text('Bayo'), findsOneWidget);
    expect(find.text('Delivered 11:44 · said by voice · fee ₦1,500'), findsOneWidget);
    expect(find.text('The rider said'), findsOneWidget);
    expect(find.text('“I’m at the door”'), findsOneWidget);
    expect(find.text('11:40 · by voice'), findsOneWidget);
    expect(find.text('11:44 · voice note on WhatsApp'), findsOneWidget);
    expect(find.bySemanticsLabel(RegExp('^What was said')), findsNothing, reason: 'not playable by the business');
    expect(find.textContaining('Their voice is kept'), findsNothing);
    await looks(t, 'storefront-order-said');
    await expectPressable(t);
  });

  // V6-10 and V6-12: "delivered" said with the cash is a line of step
  // cash: the delivery is said by voice; who was told is the server's
  // `told`; a rider's recording is never played here.
  testWidgets('delivered said with the cash counts as said by voice; told shown; no Play of the rider’s recording', (t) async {
    await serve(
      t,
      (c) => StorefrontOrderPage(auth: c.auth, reference: 'OR-5K2Q', now: () => _now),
      order: _order(status: 'delivered'),
      deliveries: [
        {
          'id': 'D1',
          'rider': 'Bayo',
          'status': 'delivered',
          'fee_kobo': 150000,
          'offered_at': '2026-11-12T10:00:00Z',
          'accepted_at': '2026-11-12T10:02:00Z',
          'picked_up_at': '2026-11-12T10:20:00Z',
          'arrived_at': '2026-11-12T10:40:00Z',
          'delivered_at': '2026-11-12T10:44:00Z',
          'said': [
            // An old server's command_id and seconds: never read.
            {'id': 's1', 'words': 'delivered, collected eighteen five cash', 'at': '2026-11-12T10:44:00Z', 'step': 'cash', 'by': 'Bayo', 'channel': 'app', 'told': 'Ngozi', 'playable': true, 'command_id': 'v9', 'seconds': 4},
          ],
        },
      ],
    );
    expect(find.text('Delivered 11:44 · said by voice · fee ₦1,500'), findsOneWidget);
    expect(find.text('11:44 · by voice · Ngozi told'), findsOneWidget);
    expect(find.textContaining('Their voice is kept'), findsNothing);
    expect(find.bySemanticsLabel(RegExp('^What was said')), findsNothing);
  });

  // Forms that sell L1 (docs/spec/forms-that-sell.md §5.6): an order from a
  // form selling one product in packages, paid at the door: the package
  // is one line at its own price, said as a package, with the area's fee.
  testWidgets('an order of a package: one line at the package’s price, said as a package', (t) async {
    expect(packageLine({'name': 'Ear cleaner', 'quantity': 2, 'line_kobo': 4500000, 'package_qty': 2, 'package_kobo': 4500000}), 'Package of 2 for ₦45,000');
    expect(packageLine({'name': 'Jollof rice', 'quantity': 2, 'line_kobo': 500000}), '');
    for (final dark in [false, true]) {
      await serve(
        t,
        (c) => StorefrontOrderPage(auth: c.auth, reference: 'OR-5K2Q', now: () => _now),
        mode: dark ? TkMode.dark : TkMode.light,
        order: _order(
          status: 'received',
          more: {
            'basket': [
              {'name': 'Smart Ear Cleaner', 'quantity': 2, 'price_kobo': 2250000, 'line_kobo': 4500000, 'package_qty': 2, 'package_kobo': 4500000},
            ],
            'total_kobo': 4650000,
            'zone': 'Lekki',
            'delivery_kobo': 150000,
            'payment': 'on_delivery',
            'paid_at': null,
          },
        ),
      );
      expect(find.text('Smart Ear Cleaner × 2'), findsOneWidget);
      expect(find.text('Package of 2 for ₦45,000'), findsOneWidget);
      expect(find.text('₦45,000'), findsOneWidget);
      expect(find.text('Delivery to Lekki'), findsOneWidget);
      expect(find.text('₦46,500'), findsWidgets);
      await snap(t, 'order-package-${dark ? 'dark' : 'light'}');
    }
  });

  testWidgets('what it needs now: no riders, out with the business, to be collected', (t) async {
    Future<({List<String> sent, ChatsData chats})> open(Map<String, Object?> needs, [Map<String, dynamic>? more]) => serve(
      t,
      (c) => StorefrontOrderPage(auth: c.auth, reference: 'OR-5K2Q', now: () => _now),
      order: _order(more: more ?? const {}),
      needs: needs,
      also: (req) async => req.url.path == '/v1/orders/batch'
          ? http.Response(jsonEncode({'action': 'x', 'moved': ['OR-5K2Q'], 'not_moved': <Object>[]}), 200, headers: {'content-type': 'application/json'})
          : null,
    );
    // No riders: no offer that leads nowhere.
    var r = await open({'next': 'deliver_self', 'also': ['add_rider'], 'self': false});
    expect(find.bySemanticsLabel('Offer to a free rider'), findsNothing);
    expect(find.text('Add a rider'), findsOneWidget);
    await snap(t, 'order-no-riders');
    await t.ensureVisible(find.text('I’ll deliver it myself'));
    await t.tap(find.text('I’ll deliver it myself'));
    await settle(t);
    expect(r.sent.single, startsWith('POST /v1/orders/batch {"action":"deliver_self"'));
    await t.pump(const Duration(seconds: 6));
    // Out with the business: delivered by it, or given to a rider instead.
    r = await open({'next': 'delivered', 'also': ['give_rider'], 'self': true});
    expect(find.text('You are delivering it yourself.'), findsOneWidget);
    expect(find.bySemanticsLabel('Offer to a free rider'), findsOneWidget);
    await snap(t, 'order-self');
    await t.ensureVisible(find.text('I’ve delivered it'));
    await t.tap(find.text('I’ve delivered it'));
    await settle(t);
    expect(r.sent.single, startsWith('POST /v1/orders/batch {"action":"done"'));
    await t.pump(const Duration(seconds: 6));
    // A pickup never sees a rider.
    r = await open({'next': 'ready', 'also': <String>[], 'self': false}, {'fulfilment': 'pickup', 'zone': null});
    expect(find.textContaining('rider'), findsNothing);
    await t.ensureVisible(find.text('It’s ready'));
    await t.tap(find.text('It’s ready'));
    await settle(t);
    expect(r.sent.single, startsWith('POST /v1/orders/batch {"action":"ready"'));
    await t.pump(const Duration(seconds: 6));
  });

  for (final kind in ['app', 'chat']) {
    testWidgets('an order made in $kind, paid: its money and steps as any order’s, and given to a rider', (t) async {
      final r = await serve(
        t,
        (c) => StorefrontOrderPage(auth: c.auth, reference: 'OR-5K2Q', now: () => _now),
        order: _order(more: {'kind': kind, 'status': 'paid', 'payment': 'after_accept', 'paid_at': '2026-11-12T10:00:00Z'}),
      );
      if (kind == 'app') await looks(t, 'storefront-order-app');
      expect(find.text('Order OR-5K2Q'), findsOneWidget);
      expect(find.text('₦6,500'), findsWidgets);
      expect(find.text('With rider'), findsOneWidget);
      expect(find.bySemanticsLabel('Choose the rider'), findsOneWidget);
      await t.ensureVisible(find.bySemanticsLabel('Offer to a free rider'));
      await t.tap(find.bySemanticsLabel('Offer to a free rider'));
      await settle(t);
      expect(r.sent.any((x) => x.startsWith('POST /v1/storefront/orders/OR-5K2Q/offer')), isTrue, reason: '${r.sent}');
      await t.pump(const Duration(seconds: 6));
    });
  }

  testWidgets('a rider on the way: their steps; taken back after yes; a delivered one confirmed', (t) async {
    final r = await serve(
      t,
      (c) => StorefrontOrderPage(auth: c.auth, reference: 'OR-5K2Q', now: () => _now),
      deliveries: [
        {
          'id': 'D1',
          'rider': 'Bayo',
          'rider_phone': '08030000000',
          'status': 'picked_up',
          'fee_kobo': 150000,
          'offered_at': '2026-11-12T10:00:00Z',
          'accepted_at': '2026-11-12T10:02:00Z',
          'picked_up_at': '2026-11-12T10:20:00Z',
        },
        {'id': 'D0', 'rider': 'Tunde', 'status': 'declined', 'offered_at': '2026-11-12T09:55:00Z'},
      ],
    );
    await looks(t, 'storefront-order-rider');
    expect(find.text('Bayo'), findsOneWidget);
    expect(find.text('Picked up 11:20 · fee ₦1,500'), findsOneWidget);
    expect(find.bySemanticsLabel('Offer to a free rider'), findsNothing);
    await t.tap(find.bySemanticsLabel('Show earlier offers (1)'));
    await t.pump();
    expect(find.text('Said they can’t'), findsOneWidget);
    // Taken back from the head's ⋯, after yes.
    await t.tap(find.bySemanticsLabel('More'));
    await t.pumpAndSettle();
    await t.tap(find.text('Take it back from Bayo'));
    await t.pumpAndSettle();
    await t.tap(find.bySemanticsLabel('Take it back'));
    await settle(t);
    expect(r.sent.single, 'POST /v1/storefront/orders/OR-5K2Q/release {}');
    await t.pump(const Duration(seconds: 5));
  });

  testWidgets('a refund due says what was paid, not the order’s total', (t) async {
    await serve(
      t,
      (c) => StorefrontOrderPage(auth: c.auth, reference: 'OR-5K2Q', now: () => _now),
      order: _order(status: 'refund_due', more: {'paid_by': 'transfer', 'total_kobo': 1050000, 'refund_due_kobo': 300000}),
    );
    expect(find.text('The customer is owed ₦3,000 back.'), findsOneWidget);
    expect(refundKoboOf({'total_kobo': 1050000, 'refund_due_kobo': 300000}), 300000);
  });

  testWidgets('a refund due by transfer: marked refunded after yes', (t) async {
    final r = await serve(
      t,
      (c) => StorefrontOrderPage(auth: c.auth, reference: 'OR-5K2Q', now: () => _now),
      order: _order(status: 'refund_due', more: {'paid_by': 'transfer'}),
    );
    await looks(t, 'storefront-order-refund');
    expect(find.bySemanticsLabel('Refund through Paystack'), findsNothing);
    await t.tap(find.bySemanticsLabel('Mark refunded'));
    await t.pumpAndSettle();
    await t.tap(find.bySemanticsLabel('Not yet'));
    await t.pumpAndSettle();
    expect(r.sent, isEmpty);
    await t.tap(find.bySemanticsLabel('Mark refunded'));
    await t.pumpAndSettle();
    await t.tap(find.bySemanticsLabel('Mark refunded').last);
    await settle(t);
    expect(r.sent.single, 'POST /v1/storefront/orders/OR-5K2Q/refunded {}');
    await t.pump(const Duration(seconds: 5));
  });

  testWidgets('a linked business’s order it paid for: where its refund stands, never Paystack', (t) async {
    for (final (pay, words) in [
      ('refund_due', 'is on its way back to them from your wallet.'),
      ('refund_short', 'goes back to them by itself once your wallet has enough.'),
      ('refund_by_hand', 'then mark it sent on the order’s own page.'),
    ]) {
      final o = {..._order(status: 'refund_due', more: {'trade_pay': pay}), 'kind': 'trade'}..remove('paid_at');
      await serve(t, (c) => StorefrontOrderPage(auth: c.auth, reference: 'OR-5K2Q', now: () => _now), order: o);
      expect(find.textContaining(words), findsOneWidget);
      expect(find.bySemanticsLabel('Refund through Paystack'), findsNothing);
      expect(find.bySemanticsLabel('Mark refunded'), findsNothing);
      expect(find.bySemanticsLabel('Open the order'), findsOneWidget);
      expect(refundWaits(o), pay != 'refund_due');
    }
  });

  testWidgets('a booking: its time, Move and Cancel', (t) async {
    await serve(
      t,
      (c) => StorefrontOrderPage(auth: c.auth, reference: 'OR-5K2Q', now: () => _now),
      order: _order(
        kind: 'booking',
        status: 'accepted',
        more: {'service_name': 'Braids', 'starts_at': '2099-11-14T09:00:00Z', 'ends_at': '2099-11-14T10:30:00Z', 'fulfilment': null, 'basket': null},
      ),
    );
    await looks(t, 'storefront-order-booking');
    expect(find.textContaining('Braids'), findsWidgets);
    expect(find.bySemanticsLabel('Move Braids OR-5K2Q'), findsOneWidget);
    expect(find.bySemanticsLabel('Cancel Braids OR-5K2Q'), findsOneWidget);
    expect(find.text('Delivery'), findsNothing);
  });

  testWidgets('deliveries: the day’s; under way; how orders are offered saved; turned on, replacing their workflow after yes', (t) async {
    final r = await serve(t, (c) => DeliveriesPage(auth: c.auth, now: () => _now), replaces: true);
    await looks(t, 'deliveries');
    expect(find.text('Bayo · to Yaba'), findsOneWidget, reason: 'who and where as the title');
    expect(find.textContaining('OR-5K2Q · ₦1,500 · not arrived in time'), findsOneWidget);
    await t.tap(find.bySemanticsLabel('How orders are offered'));
    await settle(t);
    final boxes = find.descendant(of: find.byType(TkModal), matching: find.byType(EditableText));
    await t.enterText(boxes.at(0), '90');
    await t.pump();
    expect(find.text('Riders have 1 to 60 minutes to accept an offer.'), findsOneWidget);
    await t.enterText(boxes.at(0), '10');
    await t.pump();
    await t.tap(find.text('Ask me in chat who takes it'));
    await t.pump();
    await t.tap(find.descendant(of: find.byType(TkModal), matching: find.bySemanticsLabel('Save')));
    await settle(t);
    expect(
      r.sent.single,
      'PUT /v1/dispatch/settings {"mode":"ask","offer_minutes":10,"pickup_minutes":30,"arrive_minutes":60,"proof":false,"owe_limit_kobo":2000000,"rating_mark":3}',
    );
    await t.pump(const Duration(seconds: 5));
    r.sent.clear();
    await t.tap(find.bySemanticsLabel('Turn on deliveries'));
    await settle(t);
    expect(find.textContaining('“My orders”'), findsOneWidget);
    await t.tap(find.bySemanticsLabel('Go ahead'));
    await settle(t);
    expect(r.sent, ['POST /v1/dispatch/workflow {}', 'POST /v1/dispatch/workflow {"replace":true}']);
    expect(find.bySemanticsLabel('Turn on deliveries'), findsNothing);
    await t.pump(const Duration(seconds: 5));
  });

  testWidgets('Assign rider: the next in turn; why not when none could take it', (t) async {
    final r = await serve(
      t,
      (c) => RiderSheet(auth: c.auth, reference: 'OR-5K2Q', line: 'OR-5K2Q needs a rider'),
      offer: {'status': 'no_rider'},
    );
    expect(find.text('A rider for OR-5K2Q'), findsOneWidget);
    await t.tap(find.text('Next in turn'));
    await settle(t);
    expect(r.sent.single, 'POST /v1/storefront/orders/OR-5K2Q/offer {}');
    expect(find.text('No rider could take it. You are told when one is free'), findsOneWidget);
  });

  test('a phone number grouped to read', () {
    expect(groupedPhone('08034127821'), '0803 412 7821');
    expect(groupedPhone('+2348034127821'), '+234 803 412 7821');
    expect(groupedPhone('•••4567'), '•••4567');
  });

  test('a rider’s statuses in words; the offer’s other outcomes', () {
    expect(orderStatus('dispatched').label, 'With a rider');
    expect(orderStatus('on_the_way').label, 'On the way');
    expect(orderStatus('arrived').label, 'At the door');
    expect(orderStatus('proposed').label, 'Waiting for the business to confirm');
    expect(orderStatus('changed').label, 'Waiting for the business to accept your change');
    expect(offerOutcome({'status': 'held', 'rider': 'Bayo'}), 'Bayo has it already.');
    expect(offerOutcome({'status': 'asked_owner'}), 'You were asked in chat who takes it.');
  });

  http.Response json(Object body, [int status = 200]) => http.Response(jsonEncode(body), status, headers: {'content-type': 'application/json'});

  testWidgets('the list as a busy day shows it', (t) async {
    await serve(
      t,
      (c) => StorefrontOrdersPage(auth: c.auth, now: () => _now),
      also: (req) async => req.url.path == '/v1/storefront/orders'
          ? json({
              'orders': [
                _order(status: 'received', more: {'id': 'S4', 'reference': 'OR-9TQ1', 'customer': {'name': 'Tunde Bakare', 'phone': '•••2210'}, 'created_at': '2026-11-12T11:58:00Z', 'payment': 'on_delivery', 'paid_at': null}),
                _order(more: {'customer': {'name': 'Ngozi Eze', 'phone': '•••4567'}}),
                _order(
                  status: 'dispatched',
                  more: {
                    'id': 'S2',
                    'reference': 'OR-3HF8',
                    'customer': {'name': 'Amaka Obi', 'phone': '•••0912'},
                    'basket': [
                      {'name': 'Fried rice and chicken', 'quantity': 3, 'line_kobo': 1350000},
                    ],
                    'total_kobo': 1450000,
                    'created_at': '2026-11-12T10:40:00Z',
                  },
                ),
                _order(
                  status: 'refund_due',
                  more: {'id': 'S3', 'reference': 'OR-7MZ0', 'customer': {'name': 'Chidi Okafor', 'phone': '•••7781'}, 'total_kobo': 125000000, 'created_at': '2026-11-11T18:20:00Z'},
                ),
                _order(
                  kind: 'booking',
                  status: 'accepted',
                  more: {
                    'id': 'S5',
                    'reference': 'BK-22',
                    'customer': {'name': 'Halima Bello', 'phone': '•••3345'},
                    'service_name': 'Braids',
                    'starts_at': '2026-11-14T09:00:00Z',
                    'ends_at': '2026-11-14T10:30:00Z',
                    'fulfilment': null,
                    'basket': null,
                    'total_kobo': 1500000,
                  },
                ),
              ],
            })
          : null,
    );
    expect(find.text('Chidi Okafor'), findsOneWidget);
    await looks(t, 'storefront-orders');
  });

  testWidgets('the delivery reads again with the order: a rider’s Delivered, and Confirm the fee, show', (t) async {
    var status = 'picked_up';
    final r = await serve(
      t,
      (c) => StorefrontOrderPage(auth: c.auth, reference: 'OR-5K2Q', now: () => _now),
      also: (req) async => req.method == 'GET' && req.url.path == '/v1/storefront/orders/OR-5K2Q/deliveries'
          ? json({
              'deliveries': [
                {'id': 'D1', 'rider': 'Bayo', 'status': status, 'fee_kobo': 150000, 'offered_at': '2026-11-12T10:00:00Z', 'delivered_at': status == 'delivered' ? '2026-11-12T11:00:00Z' : null},
              ],
              'not_ready': '',
            })
          : null,
    );
    expect(find.textContaining('Offered'), findsOneWidget);
    status = 'delivered';
    await t.pump(const Duration(seconds: 30));
    await settle(t);
    expect(find.text('Delivered'), findsWidgets);
    await t.tap(find.bySemanticsLabel('Paid in cash'));
    await settle(t);
    // Asked first: it is recorded as money out.
    expect(find.text('Did you pay Bayo in cash?'), findsOneWidget);
    expect(r.sent, isEmpty);
    await t.tap(find.text('Yes, paid in cash'));
    await settle(t);
    expect(r.sent.single, 'POST /v1/storefront/orders/OR-5K2Q/confirm {"how":"cash"}');
    await t.pump(const Duration(seconds: 5));
  });

  testWidgets('the customer’s Call and WhatsApp are each pressed; a masked rider phone is words, not a call', (t) async {
    final called = <String>[];
    final was = callPhone;
    callPhone = (p) async {
      called.add(p);
      return false;
    };
    addTearDown(() => callPhone = was);
    await serve(
      t,
      (c) => StorefrontOrderPage(auth: c.auth, reference: 'OR-5K2Q', now: () => _now),
      order: _order(more: {'customer': {'name': 'Ngozi', 'phone': '08031234567', 'email': 'ngozi@example.com'}}),
      deliveries: [
        {'id': 'D1', 'rider': 'Bayo', 'rider_phone': '•••0000', 'status': 'picked_up', 'fee_kobo': 0, 'offered_at': '2026-11-12T10:00:00Z'},
      ],
    );
    await looks(t, 'storefront-order-shown');
    final call = t.getSemantics(find.bySemanticsLabel('Call 08031234567'));
    final wa = t.getSemantics(find.bySemanticsLabel('WhatsApp'));
    expect(call.isMergedIntoParent, isFalse);
    expect(wa.isMergedIntoParent, isFalse);
    expect(identical(call, wa), isFalse);
    expect(find.bySemanticsLabel('ngozi@example.com'), findsOneWidget);
    expect(find.textContaining('· •••0000'), findsOneWidget);
    expect(find.bySemanticsLabel(RegExp(r'^Call •••')), findsNothing);
    await t.tap(find.bySemanticsLabel('Call 08031234567'));
    await t.pump();
    expect(called.single, '08031234567');
    expect(find.text('That number could not be called.'), findsOneWidget);
    await t.pump(const Duration(seconds: 5));
    await expectPressable(t);
  });

  testWidgets('the order’s details: whether its workflow started; where it is decided', (t) async {
    await serve(t, (c) => StorefrontOrderPage(auth: c.auth, reference: 'OR-5K2Q', now: () => _now), order: _order(more: {'run_id': 'R1'}));
    expect(find.text('Workflow'), findsOneWidget);
    expect(find.text('Started'), findsOneWidget);
    expect(find.text(decideWhere), findsNothing, reason: 'under the head\'s About, not at the page\'s foot');
    await serve(t, (c) => StorefrontOrderPage(auth: c.auth, reference: 'OR-5K2Q', now: () => _now));
    expect(find.text('Not started yet'), findsOneWidget);
  });

  testWidgets('without storefront.manage: no refund, no fee to confirm, no delivery settings, no turning on', (t) async {
    await serve(
      t,
      (c) => StorefrontOrderPage(auth: c.auth, reference: 'OR-5K2Q', now: () => _now),
      order: _order(status: 'refund_due'),
      perms: ['order.handle'],
      deliveries: [
        {'id': 'D1', 'rider': 'Bayo', 'status': 'delivered', 'fee_kobo': 150000, 'offered_at': '2026-11-12T10:00:00Z', 'delivered_at': '2026-11-12T11:00:00Z'},
      ],
    );
    expect(find.textContaining('is due back to the customer'), findsOneWidget);
    expect(find.bySemanticsLabel('Mark refunded'), findsNothing);
    expect(find.bySemanticsLabel('Refund through Paystack'), findsNothing);
    expect(find.bySemanticsLabel('Confirm, pay the fee'), findsNothing);
    expect(find.bySemanticsLabel('Paid in cash'), findsNothing);
    // Not shown without pii.reveal: the words why; no Undo without invoice.manage.
    expect(find.text('The customer’s details are hidden. Someone who may see personal data can show them.'), findsOneWidget);
    expect(find.bySemanticsLabel('Undo the match'), findsNothing);
    await serve(t, (c) => DeliveriesPage(auth: c.auth, now: () => _now), perms: ['order.handle']);
    expect(find.bySemanticsLabel('How orders are offered'), findsNothing);
    expect(find.bySemanticsLabel('Turn on deliveries'), findsNothing);
  });

  testWidgets('riders off on this Taskiem (409): no Delivery card; Deliveries says why', (t) async {
    http.Response? off(http.Request req) =>
        req.url.path.endsWith('/deliveries') ? json({'error': 'deliveries are not configured'}, 409) : null;
    await serve(t, (c) => StorefrontOrderPage(auth: c.auth, reference: 'OR-5K2Q', now: () => _now), also: (req) async => off(req));
    expect(find.text('No rider has it yet.'), findsNothing);
    expect(find.bySemanticsLabel('Offer to a free rider'), findsNothing);
    await serve(t, (c) => DeliveriesPage(auth: c.auth, now: () => _now), also: (req) async => off(req));
    expect(find.text('Deliveries need text messages, which are not set up on this Taskiem yet.'), findsOneWidget);
  });

  testWidgets('turning on refused: the words stay in the card after the page reads again', (t) async {
    await serve(
      t,
      (c) => DeliveriesPage(auth: c.auth, now: () => _now),
      also: (req) async => req.method == 'POST' && req.url.path == '/v1/dispatch/workflow' ? json({'error': 'Connect WhatsApp first.'}, 422) : null,
    );
    await t.tap(find.bySemanticsLabel('Turn on deliveries'));
    await settle(t);
    expect(find.text('Connect WhatsApp first.'), findsOneWidget);
    await t.pump(const Duration(seconds: 30));
    await settle(t);
    expect(find.text('Connect WhatsApp first.'), findsOneWidget);
  });

  testWidgets('under way now, then off: today’s list again, no day kept', (t) async {
    final asked = <String>[];
    await serve(
      t,
      (c) => DeliveriesPage(auth: c.auth, now: () => _now),
      also: (req) async {
        if (req.url.path == '/v1/deliveries') asked.add(req.url.query);
        return null;
      },
    );
    final was = pickDeliveryDay;
    pickDeliveryDay = (_, _) async => '2026-11-10';
    addTearDown(() => pickDeliveryDay = was);
    await t.tap(find.text('Another day'));
    await settle(t);
    expect(asked.last, 'day=2026-11-10');
    await t.tap(find.bySemanticsLabel('Under way now'));
    await settle(t);
    expect(asked.last, 'open=true');
    await t.tap(find.bySemanticsLabel('Under way now'));
    await settle(t);
    expect(asked.last, '');
  });

  testWidgets('the list: an error then “takes no orders” shows only the latter; waiting orders amber, a refund red', (t) async {
    var n = 0;
    await serve(
      t,
      (c) => StorefrontOrdersPage(auth: c.auth, now: () => _now),
      also: (req) async {
        if (req.url.path != '/v1/storefront/orders') return null;
        n++;
        return n == 1 ? json({'error': 'Try again.'}, 500) : json({'error': 'no storefront'}, 404);
      },
    );
    expect(find.text('Try again.'), findsOneWidget);
    await t.fling(find.byType(Scrollable).last, const Offset(0, 400), 1000);
    await settle(t);
    expect(find.text('Try again.'), findsNothing);
    expect(find.text('This Taskiem does not take storefront orders yet'), findsOneWidget);
    await serve(t, (c) => StorefrontOrdersPage(auth: c.auth, now: () => _now), order: _order(status: 'received'));
    expect(t.widget<TkListRow>(find.byType(TkListRow).last).waiting, isTrue);
    await serve(t, (c) => StorefrontOrdersPage(auth: c.auth, now: () => _now), order: _order(status: 'refund_due'));
    expect(t.widget<TkListRow>(find.byType(TkListRow).last).statusTone, CardTone.danger);
  });

  testWidgets('from more than one front: the From filter asks for that front', (t) async {
    final r = await serve(
      t,
      (c) => StorefrontOrdersPage(auth: c.auth, now: () => _now),
      also: (req) async => req.url.path == '/v1/storefront/fronts'
          ? json({
              'fronts': [
                {'id': 'F1', 'name': 'Main'},
                {'id': 'F2', 'name': 'Lekki branch'},
              ],
            })
          : null,
    );
    await t.tap(find.bySemanticsLabel('From: Every front'));
    await t.pumpAndSettle();
    await t.tap(find.text('Lekki branch'));
    await settle(t);
    expect(r.sent.last, 'GET /v1/storefront/orders status=open&front=F2');
  });

  testWidgets('a slow read does not undo a newer one', (t) async {
    var n = 0;
    final slow = Completer<http.Response?>();
    await serve(
      t,
      (c) => StorefrontOrderPage(auth: c.auth, reference: 'OR-5K2Q', now: () => _now),
      also: (req) async {
        if (req.method != 'GET' || req.url.path != '/v1/storefront/orders/OR-5K2Q') return null;
        n++;
        if (n == 2) return slow.future;
        return n == 1 ? json({'order': _order()}) : json({'order': _order(status: 'completed')});
      },
    );
    // A poll (2nd, slow) then a pull to refresh (3rd, fast).
    await t.pump(const Duration(seconds: 30));
    await t.fling(find.byType(Scrollable).first, const Offset(0, 400), 1000);
    await settle(t);
    expect(find.text('Completed'), findsWidgets);
    slow.complete(json({'order': _order()}));
    await settle(t);
    expect(find.text('Completed'), findsWidgets);
  });

  testWidgets('Orders from linked businesses leads to all your orders; one opened from it says Back to Orders', (t) async {
    await serve(t, (c) => TradeOrdersPage(auth: c.auth));
    await t.tap(find.text('All your orders'));
    await settle(t);
    expect(find.text('Orders'), findsWidgets);
    await t.tap(find.text('Ngozi'));
    await settle(t);
    expect(find.bySemanticsLabel('Back to Orders'), findsOneWidget);
    await serve(t, (c) => StorefrontOrderPage(auth: c.auth, reference: 'OR-5K2Q', now: () => _now));
    expect(find.bySemanticsLabel('Back'), findsOneWidget);
  });

  testWidgets('a booking cancelled says so', (t) async {
    await serve(
      t,
      (c) => StorefrontOrderPage(auth: c.auth, reference: 'OR-5K2Q', now: () => _now),
      order: _order(kind: 'booking', more: {'service_name': 'Braids', 'starts_at': '2099-11-14T09:00:00Z', 'ends_at': '2099-11-14T10:30:00Z', 'fulfilment': null, 'basket': null}),
      also: (req) async => req.method == 'POST' && req.url.path.endsWith('/cancel') ? json({'booking': {'reference': 'OR-5K2Q', 'status': 'cancelled'}}) : null,
    );
    await t.tap(find.bySemanticsLabel('Cancel Braids OR-5K2Q'));
    await t.pumpAndSettle();
    await t.tap(find.bySemanticsLabel('Cancel the booking'));
    await settle(t);
    expect(find.text('Booking cancelled'), findsOneWidget);
    expect(find.text('OR-5K2Q is cancelled; the customer is told.'), findsOneWidget);
    await t.pump(const Duration(seconds: 5));
  });

  testWidgets('the rider sheet at large text', (t) async {
    final f = Fixture('chats');
    final chats = ChatsData(
      f.auth(also: (req) async => req.url.path == '/v1/riders' ? json({'riders': [{'id': 'R1', 'name': 'Bayo', 'active': true, 'zones': ['Yaba', 'Surulere'], 'presence': {'state': 'free'}}]}) : null),
      now: () => f.at,
    );
    await expectLargeText(t, TaskiemApp(mode: TkMode.light, home: RiderSheet(auth: chats.auth, reference: 'OR-5K2Q', line: 'OR-5K2Q needs a rider')), drive: settle);
  });

  testWidgets('orders from linked businesses among these: said, with the way to them', (t) async {
    await serve(
      t,
      (c) => StorefrontOrdersPage(auth: c.auth, now: () => _now),
      also: (req) async => req.url.path == '/v1/trade-orders' ? json({'orders': [{'id': 'T1'}]}) : null,
    );
    expect(find.text('Orders from linked businesses'), findsOneWidget);
    expect(find.text('What is theirs alone'), findsOneWidget);
  });

  testWidgets('a booking being cancelled: Move waits', (t) async {
    final hold = Completer<http.Response?>();
    await serve(
      t,
      (c) => StorefrontOrderPage(auth: c.auth, reference: 'OR-5K2Q', now: () => _now),
      order: _order(kind: 'booking', more: {'service_name': 'Braids', 'starts_at': '2099-11-14T09:00:00Z', 'ends_at': '2099-11-14T10:30:00Z', 'fulfilment': null, 'basket': null}),
      also: (req) async => req.method == 'POST' && req.url.path.endsWith('/cancel') ? hold.future : null,
    );
    await t.tap(find.bySemanticsLabel('Cancel Braids OR-5K2Q'));
    await t.pumpAndSettle();
    await t.tap(find.bySemanticsLabel('Cancel the booking'));
    await t.pump();
    await t.pump();
    final h = t.ensureSemantics();
    expect(t.getSemantics(find.bySemanticsLabel('Move Braids OR-5K2Q')).flagsCollection.isEnabled.toString(), 'Tristate.isFalse');
    h.dispose();
    hold.complete(json({'booking': {'reference': 'OR-5K2Q', 'status': 'cancelled'}}));
    await settle(t);
    await t.pump(const Duration(seconds: 5));
  });

  testWidgets('at large text on a small phone: nothing cut off, all pressable', (t) async {
    final f = Fixture('chats');
    http.Response ok(Object body) => http.Response(jsonEncode(body), 200, headers: {'content-type': 'application/json'});
    final chats = ChatsData(
      f.auth(also: (req) async => switch (req.url.path) {
        '/v1/storefront/orders/OR-5K2Q' => ok({'order': _order(status: 'refund_due'), 'revealed': false}),
        '/v1/storefront/orders/OR-5K2Q/deliveries' => ok({
          'deliveries': [
            {'id': 'D1', 'rider': 'Bayo', 'status': 'delivered', 'fee_kobo': 150000, 'offered_at': '2026-11-12T10:00:00Z', 'delivered_at': '2026-11-12T11:00:00Z'},
          ],
          'not_ready': '',
        }),
        '/v1/storefront/orders' => ok({'orders': [_order()]}),
        '/v1/deliveries' => ok({'deliveries': []}),
        '/v1/dispatch/workflow' => ok({'on': false}),
        _ => null,
      }),
      now: () => f.at,
    );
    await expectLargeText(t, TaskiemApp(mode: TkMode.dark, home: StorefrontOrderPage(auth: chats.auth, reference: 'OR-5K2Q', now: () => _now)), drive: settle);
    await expectLargeText(t, TaskiemApp(mode: TkMode.light, home: StorefrontOrdersPage(auth: chats.auth, now: () => _now)), drive: settle);
    await expectLargeText(t, TaskiemApp(mode: TkMode.light, home: DeliveriesPage(auth: chats.auth, now: () => _now)), drive: settle);
  });

  // A new customer's first order (saved objects S3): saved for next time.
  Future<({List<String> sent, ChatsData chats})> firstOrder(WidgetTester t, {int orders = 1, String saved = '', String customer = 'Ngozi', List<String> perms = const ['storefront.manage', 'order.handle', 'saved.manage', 'pii.reveal'], List<Object> answers = const [201]}) {
    var asked = 0;
    http.Response json(Object b, int status) => http.Response(jsonEncode(b), status, headers: {'content-type': 'application/json'});
    return serve(
      t,
      (c) => StorefrontOrderPage(auth: c.auth, reference: 'OR-5K2Q', now: () => _now),
      perms: perms,
      also: (req) async {
        final p = req.url.path;
        if (req.method == 'GET' && p == '/v1/storefront/orders/OR-5K2Q') {
          return json({'order': {..._order(), 'customer': {'name': customer, 'phone': '•••4567'}}, 'revealed': false, 'payments': [], 'customer_orders': orders, 'customer_saved': saved}, 200);
        }
        if (req.method == 'POST' && p == '/v1/storefront/orders/OR-5K2Q/save-customer') {
          final status = answers[asked < answers.length ? asked : answers.length - 1];
          asked++;
          if (status == 409) return json({'error': 'That name is taken: choose another.', 'name_taken': true}, 409);
          if (status is Map) return json(status, 409);
          final name = ((jsonDecode(req.body.isEmpty ? '{}' : req.body) as Map)['name'] as String?) ?? 'ngozi';
          return json({'saved': savedThing('B9', 'business', 'person', name, 'Ngozi', '••4567', {'phone': '+2348031234567'})}, 201);
        }
        return null;
      },
    );
  }

  testWidgets('a new customer’s first order: saved with one tap, then said; not offered again on reopening', (t) async {
    final r = await firstOrder(t);
    expect(find.text('Save Ngozi for next time'), findsOneWidget);
    expect(find.text('As @ngozi, with their phone, email and address'), findsOneWidget);
    await t.tap(find.text('Save Ngozi for next time'));
    await settle(t);
    expect(r.sent.single, 'POST /v1/storefront/orders/OR-5K2Q/save-customer {"name":"ngozi"}');
    expect(find.text('Saved as @ngozi'), findsWidgets, reason: 'the row, and the toast');
    expect(find.text('Save Ngozi for next time'), findsNothing);
    await t.pump(const Duration(seconds: 5));
    // Opened again by the same person: saved already, so not offered.
    await t.pumpWidget(const SizedBox());
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: StorefrontOrderPage(auth: r.chats.auth, reference: 'OR-5K2Q', now: () => _now)));
    await settle(t);
    expect(find.text('Save Ngozi for next time'), findsNothing);
    expect(find.text('Saved as @ngozi'), findsNothing);
  });

  testWidgets('a repeat customer, or someone who may not manage saved things: not offered', (t) async {
    await firstOrder(t, orders: 2);
    expect(find.text('Jollof rice × 2'), findsOneWidget);
    expect(find.textContaining('for next time'), findsNothing);
    await firstOrder(t, perms: ['storefront.manage', 'order.handle', 'pii.reveal']);
    expect(find.text('Jollof rice × 2'), findsOneWidget);
    expect(find.textContaining('for next time'), findsNothing);
    // May manage saved things but not see a customer's details: not offered.
    await firstOrder(t, perms: ['storefront.manage', 'order.handle', 'saved.manage']);
    expect(find.text('Jollof rice × 2'), findsOneWidget);
    expect(find.textContaining('for next time'), findsNothing);
    // Saved already (by phone or email, as the server says): not offered.
    await firstOrder(t, saved: 'ngozi');
    expect(find.text('Jollof rice × 2'), findsOneWidget);
    expect(find.textContaining('for next time'), findsNothing);
  });

  testWidgets('a new customer whose name is hidden: saved with the name the server makes from theirs', (t) async {
    final r = await firstOrder(t, customer: 'N•••');
    expect(find.text('Save this customer for next time'), findsOneWidget);
    expect(find.text('Among your saved people, with their phone, email and address'), findsOneWidget);
    await t.tap(find.text('Save this customer for next time'));
    await settle(t);
    expect(r.sent.single, 'POST /v1/storefront/orders/OR-5K2Q/save-customer {}');
    expect(find.text('Saved as @ngozi'), findsWidgets);
    await t.pump(const Duration(seconds: 5));
  });

  testWidgets('a new customer’s name taken: another asked for, and saved with it', (t) async {
    final r = await firstOrder(t, answers: [409, 409, 201]);
    await t.tap(find.text('Save Ngozi for next time'));
    await settle(t);
    await t.pumpAndSettle();
    expect(find.text('Another name'), findsOneWidget);
    expect(find.text('@ngozi is taken'), findsOneWidget);
    final field = find.descendant(of: find.bySemanticsLabel(RegExp('^Name to call it up by')), matching: find.byType(EditableText));
    expect(t.widget<EditableText>(field).controller.text, 'ngozi', reason: 'the field, filled in to change');
    await looks(t, 'save-another-name');
    await t.enterText(field, '@ngozi eze');
    await t.pump();
    await t.tap(find.bySemanticsLabel('Save').last);
    await settle(t);
    expect(find.text('That name is taken too: choose another.'), findsOneWidget);
    await t.enterText(field, '@ngozi-yaba');
    await t.pump();
    await t.tap(find.bySemanticsLabel('Save').last);
    await settle(t);
    await t.pumpAndSettle();
    expect(r.sent, [
      'POST /v1/storefront/orders/OR-5K2Q/save-customer {"name":"ngozi"}',
      'POST /v1/storefront/orders/OR-5K2Q/save-customer {"name":"ngozi-eze"}',
      'POST /v1/storefront/orders/OR-5K2Q/save-customer {"name":"ngozi-yaba"}',
    ]);
    expect(find.text('Another name'), findsNothing);
    expect(find.text('Saved as @ngozi-yaba'), findsWidgets);
    await t.pump(const Duration(seconds: 5));
  });

  testWidgets('a new customer no name can be made for: one asked for, the sheet empty', (t) async {
    final r = await firstOrder(
      t,
      customer: 'N•••',
      answers: [
        {'error': 'Give them a name to call them up by.', 'code': 'name_needed', 'name_needed': true},
        201,
      ],
    );
    await t.tap(find.text('Save this customer for next time'));
    await settle(t);
    await t.pumpAndSettle();
    expect(find.text('Give it a name to call\u00A0it\u00A0up\u00A0by'), findsOneWidget);
    expect(find.text('Another name'), findsNothing);
    expect(find.textContaining('is taken'), findsNothing);
    final field = find.descendant(of: find.bySemanticsLabel(RegExp('^Name to call it up by')), matching: find.byType(EditableText));
    expect(t.widget<EditableText>(field).controller.text, '');
    await t.enterText(field, 'ngozi lekki');
    await t.pump();
    await t.tap(find.bySemanticsLabel('Save').last);
    await settle(t);
    await t.pumpAndSettle();
    expect(r.sent, ['POST /v1/storefront/orders/OR-5K2Q/save-customer {}', 'POST /v1/storefront/orders/OR-5K2Q/save-customer {"name":"ngozi-lekki"}']);
    expect(find.text('Saved as @ngozi-lekki'), findsWidgets);
    await t.pump(const Duration(seconds: 5));
  });

  testWidgets('a customer the server will not save: not a customer, or nothing to save: the offer goes, with its words', (t) async {
    for (final code in ['not_a_customer', 'nothing_to_save']) {
      await firstOrder(
        t,
        answers: [
          {'error': 'Words for $code.', 'code': code},
        ],
      );
      await t.tap(find.text('Save Ngozi for next time'));
      await settle(t);
      expect(find.text('Save Ngozi for next time'), findsNothing);
      expect(find.text('Words for $code.'), findsOneWidget, reason: 'the toast');
      await t.pump(const Duration(seconds: 5));
    }
  });

  testWidgets('a customer saved already: said as saved; another failure keeps the offer', (t) async {
    await firstOrder(
      t,
      answers: [
        {'error': 'They are saved already, as @ngozi-o.', 'code': 'saved_already', 'saved_as': 'ngozi-o'},
      ],
    );
    await t.tap(find.text('Save Ngozi for next time'));
    await settle(t);
    expect(find.text('Saved as @ngozi-o'), findsWidgets);
    expect(find.text('Save Ngozi for next time'), findsNothing);
    await t.pump(const Duration(seconds: 5));

    await firstOrder(
      t,
      answers: [
        {'error': 'Something else went wrong here.', 'code': 'other'},
      ],
    );
    await t.tap(find.text('Save Ngozi for next time'));
    await settle(t);
    expect(find.text('Something else went wrong here.'), findsOneWidget);
    expect(find.text('Save Ngozi for next time'), findsOneWidget);
    await t.pump(const Duration(seconds: 5));
  });

  testWidgets('an order of no invoice: the customer\'s sales from it, and Invoice this order in ⋯', (t) async {
    final asked = <String>[];
    http.Response ok(Object body, [int status = 200]) => http.Response(jsonEncode(body), status, headers: {'content-type': 'application/json'});
    final r = await serve(
      t,
      (c) => StorefrontOrderPage(auth: c.auth, reference: 'OR-5K2Q', now: () => _now),
      also: (req) async {
        // order:OR-5K2Q, its colon sent as %3A.
        final p = Uri.decodeComponent(req.url.path);
        if (p == '/v1/customer-sales/order:OR-5K2Q/sales') {
          asked.add('list ${req.url.query}');
          return ok(salesList(title: 'Sales to Ngozi', party: 'Ngozi', rows: [saleRow('o5', 'order', ['OR-5K2Q'], '2 × Jollof rice', '2026-11-12T10:00:00Z', 650000, 'to_pay')]));
        }
        if (p == '/v1/customer-sales/order:OR-5K2Q/sales/o5') {
          asked.add('sale');
          return ok({...saleToInvoice(), 'id': 'o5'});
        }
        if (req.method == 'POST' && p == '/v1/storefront/orders/OR-5K2Q/invoice') return ok({'error': 'OR-5K2Q is paid in full: there is nothing to invoice'}, 409);
        return null;
      },
    );
    expect(asked, ['list q=OR-5K2Q', 'sale']);
    expect(find.text('Sales to Ngozi'), findsOneWidget);
    expect(find.text('14 sales · ₦486,500'), findsOneWidget);
    await t.tap(find.bySemanticsLabel('More'));
    await t.pumpAndSettle();
    await t.tap(find.text('Invoice this order'));
    await t.pumpAndSettle();
    await t.tap(find.text('Send the invoice'));
    await t.pumpAndSettle();
    await settle(t);
    expect(r.sent.where((x) => x.startsWith('POST /v1/storefront/orders/OR-5K2Q/invoice')), hasLength(1));
    expect(find.text('OR-5K2Q is paid in full: there is nothing to invoice'), findsOneWidget);
    await t.pump(const Duration(seconds: 7));
  });

  testWidgets('Invoice this order, the send failed: its words; ⋯ then offers Send invoice, which sends the same invoice', (t) async {
    var made = false;
    http.Response ok(Object body, [int status = 200]) => http.Response(jsonEncode(body), status, headers: {'content-type': 'application/json'});
    Map<String, Object?> invoiced({required bool sent}) => {
      'invoice': {
        'id': 'i12', 'number': 'INV-0012', 'status': sent ? 'sent' : 'draft', 'total_kobo': 650000, 'paid_kobo': 0, 'due_kobo': 650000,
        'allow_part_payments': false, 'connection': 'paystack/main', 'created_at': '2026-11-12T10:00:00Z', 'created_by': 'u1', 'currency': 'NGN',
        'customer': {'name': 'Ngozi'}, 'fee_paid_by': 'business', 'lines': <Object>[],
      },
      'order_reference': 'OR-5K2Q',
      'sent': sent,
      if (!sent) 'problem': 'Ngozi has no phone number we can reach',
    };
    final r = await serve(
      t,
      (c) => StorefrontOrderPage(auth: c.auth, reference: 'OR-5K2Q', now: () => _now),
      also: (req) async {
        final p = Uri.decodeComponent(req.url.path);
        if (p == '/v1/customer-sales/order:OR-5K2Q/sales') {
          return ok(salesList(title: 'Sales to Ngozi', party: 'Ngozi', rows: [saleRow('o5', 'order', ['OR-5K2Q'], '2 × Jollof rice', '2026-11-12T10:00:00Z', 650000, 'to_pay')]));
        }
        if (p == '/v1/customer-sales/order:OR-5K2Q/sales/o5') return ok({...(made ? saleNotSent() : saleToInvoice()), 'id': 'o5'});
        if (req.method == 'POST' && p == '/v1/storefront/orders/OR-5K2Q/invoice') {
          final first = !made;
          made = true;
          return ok(invoiced(sent: !first), first ? 201 : 200);
        }
        return null;
      },
    );
    await t.tap(find.bySemanticsLabel('More'));
    await t.pumpAndSettle();
    await t.tap(find.text('Invoice this order'));
    await t.pumpAndSettle();
    await t.tap(find.text('Send the invoice'));
    await t.pumpAndSettle();
    await settle(t);
    expect(find.text('Invoice INV-0012 made but not sent: Ngozi has no phone number we can reach. Send it from the sale.'), findsOneWidget);
    await t.pump(const Duration(seconds: 7));
    await t.tap(find.bySemanticsLabel('More'));
    await t.pumpAndSettle();
    expect(find.text('Invoice this order'), findsNothing);
    await t.tap(find.text('Send invoice'));
    await t.pumpAndSettle();
    expect(find.text('Send the invoice of order OR-5K2Q?'), findsOneWidget);
    await t.tap(find.text('Send invoice').last);
    await t.pumpAndSettle();
    await settle(t);
    expect(r.sent.where((x) => x.startsWith('POST /v1/storefront/orders/OR-5K2Q/invoice')), hasLength(2));
    expect(find.text('Invoice INV-0012 sent'), findsOneWidget);
    await t.pump(const Duration(seconds: 7));
  });

  testWidgets('an order with nothing to invoice: no ⋯ for it, no sales row without sales', (t) async {
    await serve(t, (c) => StorefrontOrderPage(auth: c.auth, reference: 'OR-5K2Q', now: () => _now));
    await t.tap(find.bySemanticsLabel('More'));
    await t.pumpAndSettle();
    expect(find.text('About this page'), findsOneWidget);
    expect(find.text('Invoice this order'), findsNothing);
    expect(find.text('Sales to Ngozi'), findsNothing);
    await t.tap(find.text('About this page'));
    await t.pumpAndSettle();
    expect(find.textContaining('Accept or decline on Orders'), findsOneWidget);
    await looks(t, 'about-page');
    await t.tap(find.bySemanticsLabel('Close').last);
    await t.pumpAndSettle();
    expect(find.textContaining('Accept or decline on Orders'), findsNothing);
  });
}

Future<void> settle(WidgetTester t) async {
  for (var i = 0; i < 6; i++) {
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 30)));
    await t.pump();
  }
  await t.pump(const Duration(milliseconds: 400));
}
