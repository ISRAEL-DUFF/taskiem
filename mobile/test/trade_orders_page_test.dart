// Orders from linked businesses, the seller's side (M7 part T; web
// TradeOrders.tsx, lib/tradeorders.ts): what each step sends, and what the
// screen says.

import 'dart:convert';

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:taskiem/api/api.g.dart' show Me;
import 'package:taskiem/app/openers.dart';
import 'package:taskiem/chat/chats.dart';
import 'package:taskiem/chat/deliveries_tab.dart' show DeliveryPage;
import 'package:taskiem/chat/statement_page.dart' show StatementPage;
import 'package:taskiem/chat/trade_orders_page.dart';
import 'package:taskiem/chat/words.dart' show CardTone;
import 'package:taskiem/kit/sheet.dart' show TkPickBox, TkSheet;
import 'package:taskiem/main.dart';
import 'package:taskiem/theme/theme.dart';

import 'guidelines.dart';
import 'looks.dart';
import 'support.dart';

Map<String, dynamic> _order(String status, {Map<String, dynamic> more = const {}}) => {
  'id': 'T1',
  'order_reference': 'AD-7Q4K2P',
  'reference': 'PO-12',
  'buyer_name': 'Rivers Foods',
  'link': 'L1',
  'status': status,
  'total_kobo': 1500000,
  'invoice_at': 'delivered',
  'auto_accept': false,
  'placed_by_seller': false,
  'created_at': '2026-11-12T09:00:00Z',
  'updated_at': '2026-11-12T09:00:00Z',
  'note': 'By Friday',
  'lines': [
    {'item': 'Rice 50kg', 'unit': 'bag', 'quantity': 2, 'price_kobo': 500000, 'item_id': 'rice', 'matched': 'name'},
    {'item': 'Beans', 'quantity': 5, 'price_kobo': 100000, 'proposed_kobo': 90000},
  ],
  ...more,
};

void main() {
  setUpAll(loadFonts);

  test('an order’s words: its status, the seller’s steps and what it asks', () {
    expect(tradeStatus('received'), (label: 'New', tone: CardTone.warn));
    expect(tradeStatus('dispatched').label, 'On its way');
    final s = sellerSteps(_order('accepted', more: {'cancel_asked_at': 'x'}));
    expect([s.accept, s.ready, s.dispatched, s.delivered, s.cancel, s.keep], [false, true, true, true, true, true]);
    expect(sellerAsk(_order('received')), 'Accept it, change it, or decline it.');
    final offer = {
      'deal_until': '2020-01-01T09:00:00Z',
      'lines': [
        {'item': 'Rice 50kg', 'quantity': 2, 'price_kobo': 500000, 'priced_by': 'offer'},
      ],
    };
    expect(sellerSteps(_order('received', more: offer)).accept, isFalse, reason: 'an offer that lapsed is answered, never accepted');
    expect(sellerAsk(_order('received', more: offer)), 'Their offer has lapsed, so it cannot be accepted. Tap Change to send them your price, or decline it.');
    expect(sellerSteps(_order('received', more: {...offer, 'deal_until': '2999-01-01T09:00:00Z'})).accept, isTrue);
    expect(
      sellerAsk(_order('received', more: {'later': {'not_given': true}, 'waits': {'why': 'later'}})),
      'You have not let them pay later. Accept it and they get the goods first, then pay you.',
    );
    expect(sellerAsk(_order('accepted', more: {'cancel_asked_at': 'x'})), 'Rivers Foods asks to cancel it. Cancel it, or keep it.');
    expect(sellerAsk(_order('delivered', more: {'short_at': 'x'})), 'Rivers Foods says not all of it came. Agree their count, or talk to them.');
    expect(sellerAsk(_order('cancelled', more: {'cancel_asked_at': 'x'})), '', reason: 'cancelled: nothing left to answer');
    expect(sellerSteps(_order('delivered', more: {'short_at': 'x'})).agree, isTrue);
    expect(
      linesWords([
        {'item': 'Air Max – 42', 'quantity': 2, 'unit': 'pair', 'item_id': 'a42'},
        {'item': 'Air Max – 43', 'quantity': 3, 'unit': 'pair', 'item_id': 'a43'},
        {'item': 'Rice', 'quantity': 1, 'unit': 'bag'},
      ], {'a42': 'am', 'a43': 'am'}),
      '5 pairs Air Max in 2 sizes and colours, 1 bag Rice',
    );
    expect(daysValue(''), isNull);
    expect(daysValue('30'), 30);
    expect(daysValue('400'), -1);
    expect(daysValue('x'), -1);
  });

  Future<List<String>> open(
    WidgetTester t,
    Map<String, dynamic> order, {
    bool list = false,
    Size size = const Size(390, 2600),
    bool none = false,
    bool noBuyers = false,
    List<String>? perms,
    List<Map<String, dynamic>> others = const [],
    http.Response? Function(http.Request r)? refuse,
  }) async {
    // Each opening its own screen, not the last one's kept.
    await t.pumpWidget(const SizedBox());
    t.view.physicalSize = size;
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
    final f = Fixture('chats');
    final sent = <String>[];
    var o = order;
    http.Response ok(Object body) => http.Response(jsonEncode(body), 200, headers: {'content-type': 'application/json'});
    final chats = ChatsData(
      f.auth(also: (req) async {
        final p = req.url.path;
        final no = refuse?.call(req);
        if (no != null) return no;
        if (req.method == 'GET') {
          return switch (p) {
            '/v1/trade-orders' => ok({
              'orders': [if (!none) o, ...others],
            }),
            '/v1/trade-orders/T1' => ok({'order': o}),
            '/v1/stock' => ok({
              'keeps_stock': true,
              'items': [
                {'id': 'rice', 'name': 'Rice, 50kg bag', 'stock': 40, 'price_kobo': 7800000},
                {'id': 'beans', 'name': 'Beans, oloyin', 'stock': 8},
              ],
            }),
            '/v1/order-settings' => ok({
              'places': [
                {'id': 'p1', 'name': 'Main shop'},
                {'id': 'p2', 'name': 'Yaba'},
              ],
            }),
            '/v1/links/L1/trade' => ok({'pay_later': true, 'no_limit': true, 'terms_days': 30, 'credit_limit_kobo': null, 'owed_kobo': 0, 'invoice_at': 'delivered'}),
            '/v1/link-chats/thread' => ok({
              'messages': [
                {
                  'id': 'm1',
                  'link': 'L1',
                  'kind': 'card',
                  'mine': false,
                  'created_at': '2026-11-12T09:00:00Z',
                  'card': {'doc': 'order', 'event': 'ordered', 'reference': 'PO-12', 'id': 'T1', 'amount_kobo': 1500000},
                },
              ],
            }),
            '/v1/links' => ok({
              'links': [
                if (!noBuyers) {'id': 'L1', 'name': 'Rivers Foods', 'state': 'active', 'role': 'customer'},
                {'id': 'L2', 'name': 'Eko Supplies', 'state': 'active', 'role': 'supplier'},
              ],
              'sent': [],
            }),
            _ => null,
          };
        }
        sent.add('${req.method} $p ${req.body}');
        if (p.endsWith('/accept')) o = {...o, 'status': 'accepted'};
        if (refuse != null && p.endsWith('/change')) o = {...o, 'status': 'changed', 'change': o['lines']};
        return ok({});
      }),
      now: () => f.at,
    );
    if (perms != null) chats.auth.me = Me.fromJson({...f.json('/v1/me'), 'permissions': perms});
    await t.pumpWidget(
      TaskiemApp(
        mode: TkMode.light,
        home: list ? TradeOrdersPage(auth: chats.auth) : TradeOrderPage(auth: chats.auth, id: 'T1'),
      ),
    );
    await settle(t);
    return sent;
  }

  Future<void> openTerms(WidgetTester t) async {
    final row = find.text('Rivers Foods’s orders');
    await t.ensureVisible(row);
    await t.pumpAndSettle();
    expect(find.textContaining('days to pay'), findsOneWidget, reason: 'the row says their terms');
    await t.tap(row);
    await settle(t);
  }

  testWidgets('a new order: what it needs, its lines; an item matched; accepted', (t) async {
    final sent = await open(t, _order('received'));
    await looks(t, 'trade-order');
    expect(find.text('Order PO-12'), findsOneWidget);
    expect(find.text('₦15,000'), findsWidgets);
    expect(find.text('To answer'), findsOneWidget);
    expect(find.text('“By Friday”'), findsOneWidget);
    expect(find.text('Their note'), findsOneWidget);
    expect(find.text('Your Rice, 50kg bag, 40 left'), findsOneWidget);
    expect(find.text('Not one of yours'), findsOneWidget);
    expect(find.text('Messages about it'), findsOneWidget, reason: 'the order’s thread, under its steps');
    expect(find.text('2 bags at ₦5,000'), findsOneWidget);
    expect(find.text('5 at ₦1,000 · they proposed ₦900'), findsOneWidget);
    await t.tap(find.bySemanticsLabel('Yes, that is it for Rice 50kg'));
    await settle(t);
    expect(sent.single, 'PUT /v1/trade-orders/T1/lines/0/item {"item_id":"rice"}');
    sent.clear();
    t.view.physicalSize = const Size(390, 860);
    await t.pumpAndSettle();
    await t.tap(find.bySemanticsLabel('Choose yours for Beans'));
    await t.pumpAndSettle();
    expect(find.text('Their Beans'), findsOneWidget);
    expect(find.text('8 left'), findsOneWidget);
    await looks(t, 'trade-order-yours');
    await t.tap(find.text('Beans, oloyin'));
    t.view.physicalSize = const Size(390, 2600);
    await settle(t);
    expect(sent.single, 'PUT /v1/trade-orders/T1/lines/1/item {"item_id":"beans"}');
    sent.clear();
    // Asked first, as on the Orders tab: who, the items, the total.
    await t.tap(find.bySemanticsLabel('Accept'));
    await t.pumpAndSettle();
    expect(find.text('Accept this order?'), findsOneWidget);
    expect(find.text('2 bags'), findsOneWidget);
    expect(find.text('× 5'), findsOneWidget);
    await t.tap(find.text('Not now'));
    await t.pumpAndSettle();
    expect(sent, isEmpty);
    await t.tap(find.bySemanticsLabel('Accept'));
    await t.pumpAndSettle();
    await t.tap(find.text('Accept order'));
    await t.pumpAndSettle();
    await settle(t);
    expect(sent.single, 'POST /v1/trade-orders/T1/accept {}');
    expect(find.text('PO-12 accepted'), findsOneWidget);
    expect(find.text('Accepted'), findsWidgets);
    await t.pump(const Duration(seconds: 5));
  });

  testWidgets('delivered to an area: its fee on the bill, in the total', (t) async {
    await open(t, _order('received', more: {'fulfilment': 'delivery', 'zone': 'Yaba', 'delivery_kobo': 250000, 'total_kobo': 1750000}));
    expect(find.text('Delivery · Yaba'), findsOneWidget);
    expect(find.text('₦2,500'), findsOneWidget);
    expect(find.text('₦17,500'), findsWidgets);
    await t.pump(const Duration(seconds: 5));
  });

  testWidgets('a change at our prices, and a decline with why', (t) async {
    final sent = await open(t, _order('received'), size: const Size(390, 860));
    await t.tap(find.bySemanticsLabel('Change'));
    await t.pumpAndSettle();
    final boxes = find.descendant(of: find.byType(TkSheet), matching: find.byType(EditableText));
    await t.enterText(boxes.at(2), '0');
    await t.enterText(boxes.at(4), 'Beans are out');
    await t.pump();
    await looks(t, 'trade-order-change');
    await t.tap(find.bySemanticsLabel('Send the change'));
    await settle(t);
    expect(
      sent.single,
      'POST /v1/trade-orders/T1/change {"lines":[{"item":"Rice 50kg","unit":"bag","quantity":2,"price_kobo":500000},{"item":"Beans","quantity":0,"price_kobo":100000}],"note":"Beans are out"}',
    );
    await t.pump(const Duration(seconds: 5));
    sent.clear();
    await t.tap(find.bySemanticsLabel('Decline'));
    await t.pumpAndSettle();
    await t.enterText(find.descendant(of: find.byType(TkSheet), matching: find.byType(EditableText)), 'No stock');
    await t.pump();
    await looks(t, 'trade-order-decline');
    await t.tap(find.bySemanticsLabel('Decline the order'));
    await settle(t);
    expect(sent.single, 'POST /v1/trade-orders/T1/decline {"note":"No stock"}');
    await t.pump(const Duration(seconds: 5));
  });

  testWidgets('an accepted order: ready, delivered with what went, cancelled after yes', (t) async {
    final sent = await open(t, _order('accepted'), size: const Size(390, 860));
    await looks(t, 'trade-order-accepted');
    expect(find.bySemanticsLabel('Accept'), findsNothing);
    await t.tap(find.bySemanticsLabel('It is ready'));
    await settle(t);
    expect(sent.single, 'POST /v1/trade-orders/T1/ready {}');
    await t.pump(const Duration(seconds: 5));
    sent.clear();
    await t.tap(find.bySemanticsLabel('Delivered'));
    await t.pumpAndSettle();
    expect(find.text('ordered 2 bags'), findsOneWidget);
    await t.enterText(find.descendant(of: find.byType(TkSheet), matching: find.byType(EditableText)).at(1), '4');
    await t.pump();
    await looks(t, 'trade-order-delivered');
    await t.tap(find.bySemanticsLabel('Record the delivery'));
    await settle(t);
    expect(sent.single, 'POST /v1/trade-orders/T1/delivered {"delivered":[2,4]}');
    await t.pump(const Duration(seconds: 5));
    sent.clear();
    await t.tap(find.bySemanticsLabel('Cancel the order'));
    await t.pumpAndSettle();
    await t.tap(find.bySemanticsLabel('Keep it'));
    await t.pumpAndSettle();
    expect(sent, isEmpty);
  });

  testWidgets('their terms, from the order: saved, and the order is read again', (t) async {
    final sent = await open(t, _order('accepted'));
    await openTerms(t);
    expect(find.text('30'), findsOneWidget);
    expect(find.text('Can pay later'), findsOneWidget);
    await t.enterText(find.descendant(of: find.bySemanticsLabel(RegExp('^Days to pay')), matching: find.byType(EditableText)), '14');
    await t.pump();
    await t.tap(find.bySemanticsLabel('Save'));
    await settle(t);
    expect(sent.single, 'PUT /v1/links/L1/trade {"pay_later":true,"no_limit":true,"credit_limit_kobo":null,"terms_days":14}');
    await t.pump(const Duration(seconds: 5));
  });

  testWidgets('the list: each order, opened; an order drafted for a business that buys from us', (t) async {
    final sent = await open(t, _order('received'), list: true);
    expect(find.text('Rivers Foods'), findsOneWidget);
    expect(find.text('2 bags Rice 50kg, 5 Beans'), findsOneWidget);
    expect(find.text('PO-12'), findsOneWidget, reason: 'the reference on its own line');
    expect(find.text('₦15,000'), findsOneWidget, reason: 'the amount at the row’s end');
    await t.tap(find.bySemanticsLabel('Draft an order for them'));
    await settle(t);
    expect(find.descendant(of: find.byType(TkPickBox), matching: find.text('Rivers Foods')), findsOneWidget);
    final boxes = find.descendant(of: find.byType(TkSheet), matching: find.byType(EditableText));
    await t.enterText(boxes.at(0), 'Palm oil');
    await t.enterText(boxes.at(1), '12,000');
    await t.enterText(boxes.at(2), '3');
    await t.pump();
    t.view.physicalSize = const Size(390, 940);
    await t.pumpAndSettle();
    await looks(t, 'trade-draft');
    t.view.physicalSize = const Size(390, 2600);
    await t.pumpAndSettle();
    await t.tap(find.bySemanticsLabel('Send for them to confirm'));
    await settle(t);
    expect(sent.single, 'POST /v1/trade-orders {"link":"L1","lines":[{"item":"Palm oil","quantity":3,"price_kobo":1200000}],"note":""}');
    await t.pump(const Duration(seconds: 5));
    await t.tap(find.text('Rivers Foods'));
    await settle(t);
    expect(find.text('Order PO-12'), findsOneWidget);
  });

  testWidgets('the list as a busy week shows it', (t) async {
    Map<String, dynamic> other(String id, String ref, String buyer, String status, int kobo, String at, List<Map<String, dynamic>> lines) => {
      ..._order(status),
      'id': id,
      'order_reference': 'AD-$ref',
      'reference': ref,
      'buyer': 'B$id',
      'buyer_name': buyer,
      'order_status': status,
      'link': 'L$id',
      'total_kobo': kobo,
      'created_at': at,
      'updated_at': at,
      'lines': lines,
    };
    await open(
      t,
      {..._order('received'), 'buyer': 'B1', 'order_status': 'received'},
      list: true,
      others: [
        other('T2', 'PO-311', 'Eko Grills', 'accepted', 4820000, '2026-11-11T15:30:00Z', [
          {'item': 'Palm oil', 'unit': 'tin', 'quantity': 4, 'price_kobo': 1205000},
        ]),
        other('T3', 'LG-0042', 'Mama Put Yaba', 'dispatched', 312500000, '2026-11-10T08:15:00Z', [
          {'item': 'Rice 50kg', 'unit': 'bag', 'quantity': 50, 'price_kobo': 6250000},
        ]),
        {
          ...other('T5', 'PO-88', 'Bola Kitchen', 'accepted', 12050000, '2026-11-11T12:00:00Z', [
            {'item': 'Palm oil', 'unit': 'tin', 'quantity': 10, 'price_kobo': 1205000},
          ]),
          'cancel_asked_at': '2026-11-12T08:00:00Z',
        },
        other('T4', 'PO-298', 'Rivers Foods', 'delivered', 900000, '2026-11-08T12:00:00Z', [
          {'item': 'Beans', 'quantity': 10, 'price_kobo': 90000},
        ]),
      ],
    );
    expect(find.text('Mama Put Yaba'), findsOneWidget);
    expect(find.text('Need you'), findsOneWidget);
    expect(find.text('Asks to cancel'), findsOneWidget);
    t.view.physicalSize = const Size(390, 940);
    await t.pumpAndSettle();
    await looks(t, 'trade-orders');
    t.view.physicalSize = const Size(390, 2600);
    await t.pumpAndSettle();
  });

  testWidgets('their terms not read: said, and tried again', (t) async {
    var down = true;
    await open(
      t,
      _order('accepted'),
      refuse: (r) => down && r.method == 'GET' && r.url.path == '/v1/links/L1/trade' ? http.Response('{"error":"Not now."}', 503) : null,
    );
    final row = find.text('Rivers Foods’s orders');
    await t.ensureVisible(row);
    await t.tap(row);
    await settle(t);
    expect(find.text('Couldn’t load their terms'), findsOneWidget);
    expect(find.text('No limit'), findsNothing, reason: 'not known yet');
    down = false;
    await t.tap(find.bySemanticsLabel('Try again'));
    await settle(t);
    expect(find.text('30'), findsOneWidget);
    expect(find.text('No limit'), findsOneWidget);
  });

  testWidgets('what a step was refused for goes once it is answered', (t) async {
    await open(
      t,
      _order('received'),
      refuse: (r) => r.url.path.endsWith('/accept')
          ? http.Response('{"error":"Beans has no price; change the order."}', 400)
          : r.url.path.endsWith('/item')
          ? http.Response('{"error":"That item is gone."}', 400)
          : null,
    );
    await t.tap(find.bySemanticsLabel('Yes, that is it for Rice 50kg'));
    await settle(t);
    expect(find.text('That item is gone.'), findsOneWidget);
    await t.tap(find.bySemanticsLabel('Accept'));
    await t.pumpAndSettle();
    await t.tap(find.text('Accept order'));
    await t.pumpAndSettle();
    await settle(t);
    expect(find.text('That item is gone.'), findsNothing);
    expect(find.text('Beans has no price; change the order.'), findsOneWidget);
    await t.tap(find.bySemanticsLabel('Change'));
    await t.pumpAndSettle();
    await t.tap(find.bySemanticsLabel('Send the change'));
    await settle(t);
    await t.pumpAndSettle();
    expect(find.text('You changed it'), findsOneWidget);
    expect(find.text('Beans has no price; change the order.'), findsNothing);
    await t.pump(const Duration(seconds: 5));
  });

  testWidgets('a draft sent again after the network failed is the same request', (t) async {
    final keys = <String>[];
    await open(
      t,
      _order('received'),
      list: true,
      refuse: (r) {
        if (r.method != 'POST' || r.url.path != '/v1/trade-orders') return null;
        keys.add(r.headers['Idempotency-Key'] ?? '');
        return keys.length < 3 ? http.Response('{"error":"Not now."}', 503) : null;
      },
    );
    await t.tap(find.bySemanticsLabel('Draft an order for them'));
    await settle(t);
    final boxes = find.descendant(of: find.byType(TkSheet), matching: find.byType(EditableText));
    expect(find.text('Say what each item is.'), findsNothing, reason: 'a fresh sheet asks for nothing yet');
    await t.enterText(boxes.at(1), '12,000');
    await t.pump();
    expect(find.text('Say what each item is.'), findsOneWidget);
    await t.enterText(boxes.at(0), 'Palm oil');
    await t.pump();
    for (var i = 0; i < 2; i++) {
      await t.tap(find.bySemanticsLabel('Send for them to confirm'));
      await settle(t);
    }
    await t.enterText(boxes.at(2), '3');
    await t.pump();
    await t.tap(find.bySemanticsLabel('Send for them to confirm'));
    await settle(t);
    expect(keys, hasLength(3));
    expect(keys[0], isNotEmpty);
    expect(keys[1], keys[0], reason: 'the same order');
    expect(keys[2], isNot(keys[0]), reason: 'another order');
    await t.pump(const Duration(seconds: 5));
  });

  testWidgets('one to deliver opens on its rider’s page', (t) async {
    await open(t, _order('accepted', more: {'delivery': {'from': 'Eko Supplies', 'to': 'Yaba'}}));
    expect(find.byType(DeliveryPage), findsOneWidget);
    await t.pumpWidget(const SizedBox());
  });

  testWidgets('past their credit limit: the notice, and their statement', (t) async {
    await open(t, _order('received', more: {'over_limit_at': '2026-11-12T09:00:00Z'}));
    expect(find.text('Past their credit limit'), findsOneWidget);
    t.view.physicalSize = const Size(390, 860);
    await t.pumpAndSettle();
    await looks(t, 'trade-order-limit');
    t.view.physicalSize = const Size(390, 2600);
    await t.pumpAndSettle();
    await t.tap(find.bySemanticsLabel('Their statement').first);
    await t.pumpAndSettle();
    expect(find.text('This is coming to the app soon.'), findsNothing);
    expect(find.byType(StatementPage), findsOneWidget);
  });

  testWidgets('kept after they asked to cancel; their count agreed; cancelled after yes', (t) async {
    var sent = await open(t, _order('accepted', more: {'cancel_asked_at': '2026-11-12T10:00:00Z'}));
    expect(find.text('Rivers Foods asks to cancel it. Cancel it, or keep it.'), findsOneWidget);
    t.view.physicalSize = const Size(390, 860);
    await t.pumpAndSettle();
    await looks(t, 'trade-order-cancel');
    t.view.physicalSize = const Size(390, 2600);
    await t.pumpAndSettle();
    await t.tap(find.bySemanticsLabel('Keep the order'));
    await settle(t);
    expect(sent.single, 'POST /v1/trade-orders/T1/keep {}');
    await t.pump(const Duration(seconds: 5));
    sent.clear();
    await t.tap(find.bySemanticsLabel('Cancel the order'));
    await t.pumpAndSettle();
    await t.tap(find.bySemanticsLabel('Cancel the order').last);
    await settle(t);
    expect(sent.single, 'POST /v1/trade-orders/T1/cancel {"note":""}');
    await t.pump(const Duration(seconds: 5));
    sent = await open(t, _order('delivered', more: {'short_at': '2026-11-12T10:00:00Z', 'short': [2, 4]}));
    expect(find.text('They counted 2'), findsOneWidget);
    expect(find.text('They counted 4'), findsOneWidget);
    t.view.physicalSize = const Size(390, 860);
    await t.pumpAndSettle();
    await looks(t, 'trade-order-short');
    t.view.physicalSize = const Size(390, 2600);
    await t.pumpAndSettle();
    await t.tap(find.bySemanticsLabel('Agree their count'));
    await settle(t);
    expect(sent.single, 'POST /v1/trade-orders/T1/agree {}');
    await t.pump(const Duration(seconds: 5));
  });

  testWidgets('on its way out: who is on it, its place, its riders, its invoice', (t) async {
    Openers.conversation = (_, _) => true;
    addTearDown(() => Openers.conversation = null);
    await open(
      t,
      _order('accepted', more: {'stage': 'working', 'place_id': 'p1', 'fulfilment': 'delivery', 'zone': 'Yaba', 'delivery_kobo': 250000, 'total_kobo': 1750000, 'invoice_id': 'i1', 'taken': {'name': 'Ada Obi', 'mine': false}}),
      size: const Size(390, 1500),
    );
    expect(find.text('Ada is on it'), findsOneWidget);
    expect(find.text('Now at Main shop'), findsOneWidget);
    expect(find.text('Its delivery and riders'), findsOneWidget);
    expect(find.text('Its invoice'), findsOneWidget);
    expect(find.textContaining('invoiced already'), findsOneWidget);
    await looks(t, 'trade-order-whole');
  });

  testWidgets('changed by us: our change over what they ordered, its total on top', (t) async {
    await open(
      t,
      _order('changed', more: {
        'change': [
          {'item': 'Rice 50kg', 'unit': 'bag', 'quantity': 2, 'price_kobo': 600000},
          {'item': 'Beans', 'quantity': 0, 'price_kobo': 100000},
        ],
      }),
    );
    expect(find.text('You changed it'), findsOneWidget);
    expect(find.text('Waiting for Rivers Foods to accept your change.'), findsOneWidget);
    expect(find.text('₦12,000', findRichText: true), findsAtLeastNWidgets(2), reason: 'its line and its total');
    expect(find.text('₦15,000'), findsOneWidget, reason: 'what they ordered came to');
    expect(find.textContaining('2 bags Rice 50kg · invoiced'), findsOneWidget, reason: 'what the total on top is for');
    t.view.physicalSize = const Size(390, 860);
    await t.pumpAndSettle();
    await looks(t, 'trade-order-changed');
    t.view.physicalSize = const Size(390, 2600);
    await t.pumpAndSettle();
  });

  testWidgets('a draft of two items, one taken off again', (t) async {
    final sent = await open(t, _order('received'), list: true, size: const Size(390, 1240));
    await t.tap(find.bySemanticsLabel('Draft an order for them'));
    await settle(t);
    expect(find.bySemanticsLabel('Remove item 1'), findsNothing);
    await t.tap(find.bySemanticsLabel('Add an item'));
    await t.pumpAndSettle();
    final boxes = find.descendant(of: find.byType(TkSheet), matching: find.byType(EditableText));
    await t.enterText(boxes.at(0), 'Palm oil');
    await t.enterText(boxes.at(3), 'Beans');
    await t.pump();
    await looks(t, 'trade-draft-two');
    await t.tap(find.bySemanticsLabel('Remove item 1'));
    await t.pumpAndSettle();
    expect(find.text('Item 2'), findsNothing);
    await t.tap(find.bySemanticsLabel('Send for them to confirm'));
    await settle(t);
    expect(sent.single, 'POST /v1/trade-orders {"link":"L1","lines":[{"item":"Beans","quantity":1,"price_kobo":0}],"note":""}');
    await t.pump(const Duration(seconds: 5));
  });

  testWidgets('Message opens the business’s conversation; none without one', (t) async {
    final opened = <String>[];
    Openers.conversation = (context, link) {
      opened.add(link);
      return true;
    };
    addTearDown(() => Openers.conversation = null);
    await open(t, _order('received'));
    await t.tap(find.bySemanticsLabel('Message Rivers Foods'));
    await t.pump();
    expect(opened.single, 'L1');
    Openers.conversation = null;
    await open(t, _order('received'));
    expect(find.bySemanticsLabel('Message Rivers Foods'), findsNothing);
  });

  testWidgets('without storefront.manage no answers; without link.manage no terms', (t) async {
    await open(t, _order('received'), perms: ['link.manage']);
    expect(find.bySemanticsLabel('Accept'), findsNothing);
    expect(find.text('Choose yours'), findsNothing);
    expect(find.text('Rivers Foods’s orders'), findsOneWidget);
    await open(t, _order('received'), perms: ['storefront.manage']);
    expect(find.bySemanticsLabel('Accept'), findsOneWidget);
    expect(find.text('Rivers Foods’s orders'), findsNothing);
  });

  testWidgets('a cashier answers an order at our own prices, and sets none', (t) async {
    const cashier = ['order.handle'];
    final ours = {
      'lines': [
        {'item': 'Rice 50kg', 'unit': 'bag', 'quantity': 2, 'price_kobo': 500000, 'priced_by': 'list'},
      ],
    };
    final sent = await open(t, _order('received', more: ours), perms: cashier);
    expect(find.bySemanticsLabel('Change'), findsNothing);
    expect(find.bySemanticsLabel('Decline'), findsOneWidget);
    await t.tap(find.bySemanticsLabel('Accept'));
    await t.pumpAndSettle();
    await t.tap(find.text('Accept order'));
    await t.pumpAndSettle();
    await settle(t);
    expect(sent.any((s) => s.contains('/accept')), isTrue, reason: '$sent');
    await t.pump(const Duration(seconds: 5));
    // A price they proposed is an owner's to accept.
    await open(t, _order('received'), perms: cashier);
    expect(find.bySemanticsLabel('Accept'), findsNothing);
    expect(find.bySemanticsLabel('Decline'), findsOneWidget);
    expect(find.text('Rivers Foods proposed a price on it, so an owner or admin accepts it. You can decline it.'), findsOneWidget);
    // Under way: sent out and delivered, never cancelled.
    await open(t, _order('ready', more: ours), perms: cashier);
    expect(find.bySemanticsLabel('Sent on its way'), findsOneWidget);
    expect(find.bySemanticsLabel('Delivered'), findsOneWidget);
    expect(find.text('Cancel the order'), findsNothing);
  });

  testWidgets('Record the delivery waits for every count', (t) async {
    final sent = await open(t, _order('accepted'));
    await t.tap(find.bySemanticsLabel('Delivered'));
    await t.pumpAndSettle();
    await t.enterText(find.descendant(of: find.byType(TkSheet), matching: find.byType(EditableText)).at(0), '');
    await t.pump();
    expect(find.text('How many is a whole number.'), findsOneWidget);
    await t.tap(find.bySemanticsLabel('Record the delivery'));
    await settle(t);
    expect(sent, isEmpty);
  });

  testWidgets('no orders yet: Linked businesses; a draft with no buyers: Find them', (t) async {
    final opened = <String>[];
    Openers.linkedBusinesses = (_) => opened.add('links');
    Openers.findBusiness = (_) => opened.add('explore');
    addTearDown(() => (Openers.linkedBusinesses = null, Openers.findBusiness = null));
    await open(t, _order('received'), list: true, none: true, noBuyers: true, size: const Size(390, 860));
    expect(find.text('No orders yet'), findsOneWidget);
    await looks(t, 'trade-orders-none');
    await t.tap(find.bySemanticsLabel('Linked businesses'));
    expect(opened, ['links']);
    await t.tap(find.bySemanticsLabel('Draft an order for them'));
    await settle(t);
    expect(find.text('You are not linked with a business that buys from you yet.'), findsOneWidget);
    await looks(t, 'trade-draft-none');
    await t.tap(find.bySemanticsLabel('Find them'));
    await t.pumpAndSettle();
    expect(opened, ['links', 'explore']);
    expect(find.byType(TkSheet), findsNothing);
  });

  testWidgets('an order drafted from our own item: the item and how many, no price', (t) async {
    final sent = await open(t, _order('received'), list: true);
    await t.tap(find.bySemanticsLabel('Draft an order for them'));
    await settle(t);
    await t.tap(find.bySemanticsLabel('Item 1, your item'));
    await t.pumpAndSettle();
    await t.tap(find.text('Rice, 50kg bag'));
    await t.pumpAndSettle();
    final boxes = find.descendant(of: find.byType(TkSheet), matching: find.byType(EditableText));
    await t.enterText(boxes.at(0), '4');
    await t.pump();
    await t.tap(find.bySemanticsLabel('Send for them to confirm'));
    await settle(t);
    expect(sent.single, 'POST /v1/trade-orders {"link":"L1","lines":[{"item_id":"rice","quantity":4}],"note":""}');
    await t.pump(const Duration(seconds: 5));
  });

  testWidgets('our own item with no price is given one in the draft', (t) async {
    final sent = await open(t, _order('received'), list: true);
    await t.tap(find.bySemanticsLabel('Draft an order for them'));
    await settle(t);
    await t.tap(find.bySemanticsLabel('Item 1, your item'));
    await t.pumpAndSettle();
    await t.tap(find.text('Beans, oloyin'));
    await t.pumpAndSettle();
    expect(find.text('Price each'), findsOneWidget);
    final boxes = find.descendant(of: find.byType(TkSheet), matching: find.byType(EditableText));
    await t.enterText(boxes.at(0), '1200');
    await t.enterText(boxes.at(1), '4');
    await t.pump();
    await t.tap(find.bySemanticsLabel('Send for them to confirm'));
    await settle(t);
    expect(sent.single, 'POST /v1/trade-orders {"link":"L1","lines":[{"item_id":"beans","quantity":4,"price_kobo":120000}],"note":""}');
    await t.pump(const Duration(seconds: 5));
  });

  testWidgets('at large text on a small phone: nothing cut off, all pressable', (t) async {
    final f = Fixture('chats');
    http.Response ok(Object body) => http.Response(jsonEncode(body), 200, headers: {'content-type': 'application/json'});
    final chats = ChatsData(
      f.auth(also: (req) async => switch (req.url.path) {
        '/v1/trade-orders/T1' => ok({'order': _order('received', more: {'over_limit_at': 'x'})}),
        '/v1/stock' => ok({'keeps_stock': true, 'items': [{'id': 'rice', 'name': 'Rice, 50kg bag'}]}),
        '/v1/links/L1/trade' => ok({'terms_days': 30}),
        _ => null,
      }),
      now: () => f.at,
    );
    await expectLargeText(t, TaskiemApp(mode: TkMode.dark, home: TradeOrderPage(auth: chats.auth, id: 'T1')), drive: settle);
  });
}

Future<void> settle(WidgetTester t) async {
  for (var i = 0; i < 6; i++) {
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 30)));
    await t.pump();
  }
  await t.pump(const Duration(milliseconds: 400));
}
