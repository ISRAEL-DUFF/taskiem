// New order from the Orders tab (the founder's demo, 9 December 2026;
// docs/spec/mobile-app-look.md, "New order"): the round + and its arc by
// what the person may do, who it is for, the order put together on the
// chat's own order draft, sent to the customer to confirm or confirmed
// with how they pay, Waiting for the customer, and an empty order dropped
// when the person backs out.

import 'dart:convert';

import 'package:flutter/rendering.dart';
import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:taskiem/api/api.g.dart' show ListOrderDraftsResponseItemsItem, Me;
import 'package:taskiem/app/auth.dart';
import 'package:taskiem/app/openers.dart';
import 'package:taskiem/chat/new_order.dart';
import 'package:taskiem/chat/orders_tab.dart';
import 'package:taskiem/kit/list.dart' show TkSearchBox;
import 'package:taskiem/kit/sheet.dart' show TkKitField;
import 'package:taskiem/main.dart';
import 'package:taskiem/theme/theme.dart';

import 'looks.dart';
import 'support.dart';

/// A stand-in for the order draft API: one customer's thread, its order
/// kept as the server would.
class _Shop {
  final sent = <String>[];
  int version = 1;
  String status = 'open';
  final lines = <Map<String, dynamic>>[];
  String? fulfilment;
  String address = '';
  int fee = 0;
  String note = '';
  String? pay;
  bool started = false;
  bool taken = false;
  List<Map<String, dynamic>> asked = const [];

  static const items = [
    {'id': 'eggs', 'name': 'Eggs, crate of 30', 'price_kobo': 420000},
    {'id': 'rice', 'name': 'Rice 50kg bag', 'price_kobo': 7200000},
    {'id': 'shirt-s', 'name': 'Ankara shirt, S', 'price_kobo': 1500000, 'product': 'shirt', 'product_name': 'Ankara shirt'},
    {'id': 'shirt-m', 'name': 'Ankara shirt, M', 'price_kobo': 1600000, 'product': 'shirt', 'product_name': 'Ankara shirt'},
  ];

  static Map<String, dynamic> chat(String id, String name, String at, {bool stopped = false}) => {
    'id': id,
    'name': name,
    'phone': '+234803111$id',
    'last': 'Hello',
    'last_at': at,
    'last_mine': false,
    'unread': 0,
    'window_open': true,
    'stopped': stopped,
    'archived': false,
  };

  final chats = [
    chat('C2', 'Zuri Atelier', '2026-11-05T10:00:00Z'),
    chat('C1', 'Mama Tunde', '2026-11-09T10:00:00Z'),
    chat('C3', 'Chidi Okafor', '2026-11-12T09:30:00Z'),
    chat('C4', 'Stopped Sam', '2026-11-12T11:00:00Z', stopped: true),
  ];

  int get itemsKobo => lines.fold(0, (n, l) => n + (l['price_kobo'] as int) * (l['quantity'] as int));
  int get feeShown => fulfilment == 'delivery' ? fee : 0;
  bool get ready => lines.isNotEmpty && fulfilment != null && (fulfilment != 'delivery' || address.isNotEmpty);

  Map<String, dynamic> draft({String chatId = 'C1'}) => {
    'id': 'OD1',
    'chat_id': chatId,
    'status': status,
    'by_reader': false,
    'version': version,
    'questions': 0,
    'ready': ready,
    if (!ready) 'waits': 'Say whether it is delivered or picked up.',
    'fulfilment': ?fulfilment,
    if (address.isNotEmpty) 'address': address,
    if (note.isNotEmpty) 'note': note,
    'pay': ?pay,
    'delivery_kobo': feeShown,
    'items_kobo': itemsKobo,
    'total_kobo': itemsKobo + feeShown,
    'created_at': '2026-11-12T10:00:00Z',
    'updated_at': '2026-11-12T10:00:00Z',
    'lines': [for (final l in lines) {'id': 'L${lines.indexOf(l)}', ...l}],
  };

  http.Response ok(Object b, [int code = 200]) => http.Response(jsonEncode(b), code, headers: {'content-type': 'application/json'});

  Future<http.Response?> answer(http.Request req) async {
    final p = req.url.path;
    if (req.method != 'GET') sent.add('${req.method} $p ${req.body}');
    switch ((req.method, p)) {
      case ('GET', '/v1/customer-chats'):
        return ok({'chats': chats});
      case ('POST', '/v1/customer-chats/C1/orders'):
        if (taken) return ok({'error': 'this customer already has an order being worked on; finish or drop it first'}, 409);
        started = true;
        return ok(draft(), 201);
      case ('GET', '/v1/customer-chats/C1/orders'):
        return ok({
          'orders': [
            {...draft(), 'id': 'OD0', 'status': 'confirmed', 'address': 'Shop 14, Bodija market, Ibadan'},
            if (started) draft(),
          ],
          'zones': [],
          'pay_page': true,
          'items': items,
        });
      case ('PUT', '/v1/order-drafts/OD1'):
        final b = jsonDecode(req.body) as Map<String, dynamic>;
        if (b['version'] != version) return ok({'error': 'someone changed this order since you opened it; look at it again'}, 409);
        switch (b['op']) {
          case 'add':
            final it = items.firstWhere((x) => x['id'] == b['item_id']);
            lines.add({'item_id': it['id'], 'name': it['name'], 'price_kobo': it['price_kobo'], 'quantity': b['quantity']});
          case 'quantity':
            lines[b['line'] as int]['quantity'] = b['quantity'];
          case 'remove':
            lines.removeAt(b['line'] as int);
          case 'new_product':
            lines.add({'item_id': 'own-${lines.length}', 'name': b['name'], 'price_kobo': b['price_kobo'], 'quantity': 1});
          case 'details':
            if (b.containsKey('fulfilment')) fulfilment = b['fulfilment'] as String;
            if (b.containsKey('address')) address = b['address'] as String;
            if (b.containsKey('delivery_kobo')) fee = b['delivery_kobo'] as int;
            if (b.containsKey('note')) note = b['note'] as String;
            if (b.containsKey('pay')) pay = b['pay'] as String;
        }
        version++;
        return ok(draft());
      case ('POST', '/v1/order-drafts/OD1/ask'):
        status = 'asked';
        return ok(draft());
      case ('POST', '/v1/order-drafts/OD1/confirm'):
        status = 'confirmed';
        return ok({'order': draft(), 'told': true});
      case ('POST', '/v1/order-drafts/OD1/drop'):
        status = 'dropped';
        return ok(draft());
      case ('GET', '/v1/order-drafts'):
        return ok({'orders': asked});
      case ('GET', '/v1/storefront/orders'):
        return ok({'orders': []});
      case ('GET', '/v1/trade-orders'):
        return ok({'orders': []});
      case ('GET', '/v1/stock/purchases'):
        return ok({'purchases': []});
    }
    return null;
  }

  /// The PUTs, POSTs sent, without the version (it moves with each).
  List<String> get changes => [
    for (final s in sent)
      () {
        final at = s.indexOf(' {');
        if (at < 0) return s;
        final b = (jsonDecode(s.substring(at + 1)) as Map<String, dynamic>)..remove('version');
        return '${s.substring(0, at)} ${jsonEncode(b)}';
      }(),
  ];
}

void main() {
  setUpAll(loadFonts);

  final now = DateTime.utc(2026, 11, 12, 12);

  Future<void> settle(WidgetTester t) async {
    for (var i = 0; i < 8; i++) {
      await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 30)));
      await t.pump();
    }
    await t.pump(const Duration(milliseconds: 900));
    for (var i = 0; i < 4; i++) {
      await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 30)));
      await t.pump();
    }
    await t.pump(const Duration(milliseconds: 400));
  }

  Auth authFor(_Shop shop, {List<String>? permissions}) {
    final f = Fixture('chats');
    final a = f.auth(also: shop.answer);
    if (permissions != null) a.me = Me.fromJson({...f.json('/v1/me'), 'permissions': permissions});
    return a;
  }

  Future<void> show(WidgetTester t, Widget home, {double width = 390, double height = 2000, TkMode mode = TkMode.light}) async {
    await t.pumpWidget(const SizedBox());
    t.view.physicalSize = Size(width, height);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
    await t.pumpWidget(TaskiemApp(mode: mode, home: home));
    await settle(t);
  }

  Future<void> tap(WidgetTester t, Finder f) async {
    await t.ensureVisible(f);
    await t.pumpAndSettle();
    await t.tap(f);
    await settle(t);
  }

  test('products grouped with their sizes, and the foot’s words', () {
    final ps = orderProducts([for (final x in _Shop.items) ListOrderDraftsResponseItemsItem.fromJson(x)]);
    expect(ps.map((p) => p.name), ['Eggs, crate of 30', 'Rice 50kg bag', 'Ankara shirt']);
    expect(ps.last.sizes.map((z) => z.id), ['shirt-s', 'shirt-m']);
    expect(sizesPrice(ps.last), 'From ₦15,000');
    expect(itemsWords(1, delivery: false), '1 item');
    expect(itemsWords(3, delivery: true), '3 items + delivery');
    expect(agreedPayChoices(payPage: false, delivery: false).map((c) => c.$1), ['later']);
    expect(agreedPayChoices(payPage: true, delivery: true).map((c) => c.$1), ['transfer', 'on_delivery', 'later']);
  });

  testWidgets('the round +: the four as the person may use them; one opens at once; none, no +', (t) async {
    final shop = _Shop();
    await show(t, OrdersTab(auth: authFor(shop), now: () => now));
    await tap(t, find.bySemanticsLabel('New: order, sale, stock, booking'));
    for (final w in ['New order', 'Record a sale', 'Stock in', 'Booking']) {
      expect(find.text(w), findsOneWidget, reason: w);
    }
    // Its items fan up and to the left of it.
    final plus = t.getCenter(find.bySemanticsLabel('New: order, sale, stock, booking'));
    expect(t.getCenter(find.text('New order')).dx, lessThan(plus.dx - 100), reason: 'to its left');
    expect(t.getCenter(find.text('Booking')).dy, lessThan(plus.dy - 100), reason: 'above it');
    await t.tapAt(const Offset(40, 300));
    await settle(t);
    expect(find.text('Record a sale'), findsNothing);

    // Orders only: New order, no arc.
    await show(t, OrdersTab(auth: authFor(shop, permissions: const ['order.handle', 'table.read']), now: () => now));
    await tap(t, find.bySemanticsLabel('New: order, sale, stock, booking'));
    expect(find.text('Who is it for?'), findsOneWidget);
    expect(find.text('Stock in'), findsNothing);

    // Stock and bookings, no orders: those two and Booking, no New order.
    await show(t, OrdersTab(auth: authFor(shop, permissions: const ['table.edit', 'table.read', 'storefront.manage']), now: () => now));
    await tap(t, find.bySemanticsLabel('New: order, sale, stock, booking'));
    expect(find.text('Record a sale'), findsOneWidget);
    expect(find.text('Booking'), findsOneWidget);
    await t.tapAt(const Offset(40, 300));
    await settle(t);
    await show(t, OrdersTab(auth: authFor(shop, permissions: const ['table.edit', 'table.read']), now: () => now));
    await tap(t, find.bySemanticsLabel('New: order, sale, stock, booking'));
    expect(find.text('New order'), findsNothing);
    expect(find.text('Booking'), findsNothing);
    await t.tapAt(const Offset(40, 300));
    await settle(t);

    // Nothing to start: no +.
    await show(t, OrdersTab(auth: authFor(shop, permissions: const ['table.read']), now: () => now));
    expect(find.bySemanticsLabel('New: order, sale, stock, booking'), findsNothing);
  });

  testWidgets('who: their customers, the most recent first, searched by name', (t) async {
    final shop = _Shop();
    await show(t, NewOrderWhoPage(auth: authFor(shop), now: () => now));
    expect(find.text('Who is it for?'), findsOneWidget);
    expect(find.text('Stopped Sam'), findsNothing, reason: 'they cannot be written to');
    final names = ['Chidi Okafor', 'Mama Tunde', 'Zuri Atelier'];
    for (var i = 1; i < names.length; i++) {
      expect(t.getTopLeft(find.text(names[i - 1])).dy, lessThan(t.getTopLeft(find.text(names[i])).dy));
    }
    expect(find.text('Chatted 3 days ago'), findsOneWidget);
    expect(find.text('Someone paying in front of you is Record a sale.'), findsOneWidget);
    await t.enterText(find.descendant(of: find.byType(TkSearchBox), matching: find.byType(EditableText)), 'tun');
    await settle(t);
    expect(find.text('Mama Tunde'), findsOneWidget);
    expect(find.text('Chidi Okafor'), findsNothing);
    expect(find.text('Zuri Atelier'), findsNothing);
  });

  Future<_Shop> openOrder(WidgetTester t, {double width = 390, TkMode mode = TkMode.light, List<String>? opened}) async {
    final shop = _Shop();
    await show(t, OrdersTab(auth: authFor(shop), now: () => now), width: width, mode: mode);
    await tap(t, find.bySemanticsLabel('New: order, sale, stock, booking'));
    await tap(t, find.text('New order'));
    await tap(t, find.text('Mama Tunde'));
    expect(shop.changes.first, 'POST /v1/customer-chats/C1/orders ');
    return shop;
  }

  testWidgets('the order: lines added and stepped, sizes, delivery and its fee, the total', (t) async {
    final shop = await openOrder(t);
    expect(find.text('New order'), findsOneWidget);
    expect(find.text('Customer'), findsOneWidget);
    expect(find.text('Send to Mama Tunde to confirm'), findsOneWidget);
    await tap(t, find.bySemanticsLabel('Add Eggs, crate of 30'));
    await tap(t, find.bySemanticsLabel('One more Eggs, crate of 30'));
    await tap(t, find.bySemanticsLabel('One more Eggs, crate of 30'));
    await tap(t, find.bySemanticsLabel('Add Rice 50kg bag'));
    expect(find.text('2 items'), findsOneWidget);
    expect(find.text('₦84,600'), findsOneWidget, reason: '3 × ₦4,200 + ₦72,000');
    // A product in sizes: its sizes to pick.
    await tap(t, find.bySemanticsLabel('Add Ankara shirt: pick the size'));
    await tap(t, find.text('Ankara shirt, M'));
    expect(find.text('₦100,600'), findsOneWidget);
    await tap(t, find.bySemanticsLabel('One fewer Ankara shirt, M'));
    await tap(t, find.bySemanticsLabel('One fewer Rice 50kg bag'));
    expect(find.text('1 item'), findsOneWidget);
    // Delivered: the address their last order went to, and a fee.
    await tap(t, find.bySemanticsLabel('Delivery'));
    expect(find.text('Shop 14, Bodija market, Ibadan'), findsOneWidget);
    await t.enterText(find.descendant(of: find.byType(TkKitField).at(1), matching: find.byType(EditableText)), '2,500');
    await settle(t);
    expect(find.text('1 item + delivery'), findsOneWidget);
    expect(find.text('₦15,100'), findsOneWidget);
    FocusManager.instance.primaryFocus?.unfocus();
    await settle(t);
    await looks(t, 'new-order');
    await settle(t);
    // Each change on the server, one at a time, on the version it answered.
    expect(shop.lines.map((l) => '${l['quantity']} × ${l['item_id']}'), ['3 × eggs']);
    expect(shop.fulfilment, 'delivery');
    expect(shop.address, 'Shop 14, Bodija market, Ibadan');
    expect(shop.fee, 250000);
    expect(shop.changes, containsAllInOrder([
      'PUT /v1/order-drafts/OD1 {"fulfilment":"pickup","op":"details"}',
      'PUT /v1/order-drafts/OD1 {"item_id":"eggs","op":"add","quantity":1}',
      'PUT /v1/order-drafts/OD1 {"line":0,"op":"quantity","quantity":2}',
      'PUT /v1/order-drafts/OD1 {"item_id":"shirt-m","op":"add","quantity":1}',
      'PUT /v1/order-drafts/OD1 {"line":2,"op":"remove"}',
      'PUT /v1/order-drafts/OD1 {"address":"Shop 14, Bodija market, Ibadan","delivery_kobo":0,"fulfilment":"delivery","op":"details"}',
      'PUT /v1/order-drafts/OD1 {"delivery_kobo":250000,"op":"details"}',
    ]));
    expect(shop.changes.where((s) => s.startsWith('POST')).toList(), ['POST /v1/customer-chats/C1/orders ']);
  });

  testWidgets('a line of their own: its name and price, put on the order', (t) async {
    final shop = await openOrder(t);
    await tap(t, find.bySemanticsLabel('Add something not in the list'));
    expect(find.text('Something not in the list'), findsOneWidget);
    final boxes = find.descendant(of: find.byType(TkKitField), matching: find.byType(EditableText));
    await t.enterText(boxes.at(boxes.evaluate().length - 2), 'Crate packaging');
    await t.enterText(boxes.last, '1,500');
    await settle(t);
    await tap(t, find.text('Add to the order'));
    expect(shop.changes.last, 'PUT /v1/order-drafts/OD1 {"line":-1,"name":"Crate packaging","op":"new_product","price_kobo":150000}');
    expect(find.text('Crate packaging'), findsOneWidget);
    expect(find.text('₦1,500 · your own'), findsOneWidget);
    expect(find.text('₦1,500'), findsWidgets);
  });

  testWidgets('Send: the order to them to confirm, and their chat opens', (t) async {
    final opened = <String>[];
    Openers.customer = (_, id) => opened.add(id);
    addTearDown(() => Openers.customer = null);
    final shop = await openOrder(t);
    await tap(t, find.bySemanticsLabel('Add Eggs, crate of 30'));
    await tap(t, find.text('Send to Mama Tunde to confirm'));
    expect(shop.changes.last, 'POST /v1/order-drafts/OD1/ask {}');
    expect(shop.status, 'asked');
    expect(opened, ['C1']);
    expect(find.text('Sent to Mama Tunde to confirm'), findsOneWidget);
    expect(find.text('Who is it for?'), findsNothing, reason: 'back on Orders');
    expect(shop.changes.where((s) => s.contains('/drop')), isEmpty);
  });

  testWidgets('They’ve already agreed: how they pay, then confirmed', (t) async {
    final shop = await openOrder(t);
    await tap(t, find.bySemanticsLabel('Add Rice 50kg bag'));
    await tap(t, find.bySemanticsLabel('Delivery'));
    await tap(t, find.text('They’ve already agreed'));
    expect(find.text('How are they paying?'), findsOneWidget);
    expect(find.text('Send them a pay link'), findsOneWidget);
    expect(find.text('I’ll arrange it with them'), findsOneWidget);
    await tap(t, find.text('They pay on delivery'));
    expect(shop.changes.sublist(shop.changes.length - 2), [
      'PUT /v1/order-drafts/OD1 {"op":"details","pay":"on_delivery"}',
      'POST /v1/order-drafts/OD1/confirm {}',
    ]);
    expect(shop.status, 'confirmed');
    expect(find.text('Order confirmed'), findsOneWidget);
    expect(find.text('New order'), findsNothing);
  });

  testWidgets('backing out of an empty order drops it; one with lines is kept', (t) async {
    final shop = await openOrder(t);
    await tap(t, find.bySemanticsLabel('Add Eggs, crate of 30'));
    await tap(t, find.bySemanticsLabel('One fewer Eggs, crate of 30'));
    await tap(t, find.bySemanticsLabel('Back to Who is it for?'));
    expect(find.text('Who is it for?'), findsOneWidget);
    expect(shop.changes.last, 'POST /v1/order-drafts/OD1/drop {}');
    expect(shop.status, 'dropped');
    // Change: back to who, the same.
    shop.status = 'open';
    shop.sent.clear();
    await tap(t, find.text('Mama Tunde'));
    await tap(t, find.bySemanticsLabel('Change the customer'));
    expect(find.text('Who is it for?'), findsOneWidget);
    expect(shop.changes.last, 'POST /v1/order-drafts/OD1/drop {}');
    // With a line on it: kept in their chat.
    shop.status = 'open';
    shop.sent.clear();
    await tap(t, find.text('Mama Tunde'));
    await tap(t, find.bySemanticsLabel('Add Eggs, crate of 30'));
    await tap(t, find.bySemanticsLabel('Back to Who is it for?'));
    expect(shop.changes.where((s) => s.contains('/drop')), isEmpty);
    expect(find.text('The order is kept in Mama Tunde’s chat'), findsOneWidget);
  });

  testWidgets('an order already being worked on: their chat to finish it', (t) async {
    final opened = <String>[];
    Openers.customer = (_, id) => opened.add(id);
    addTearDown(() => Openers.customer = null);
    final shop = _Shop()..taken = true;
    await show(t, OrdersTab(auth: authFor(shop), now: () => now));
    await tap(t, find.bySemanticsLabel('New: order, sale, stock, booking'));
    await tap(t, find.text('New order'));
    await tap(t, find.text('Mama Tunde'));
    expect(find.text('Mama Tunde has an order being worked on'), findsOneWidget);
    await tap(t, find.text('Open their chat'));
    expect(opened, ['C1']);
  });

  testWidgets('Waiting for the customer: those sent, above the rest; a tap opens their chat', (t) async {
    final opened = <String>[];
    Openers.customer = (_, id) => opened.add(id);
    addTearDown(() => Openers.customer = null);
    final shop = _Shop()
      ..lines.addAll([
        {'item_id': 'eggs', 'name': 'Eggs, crate of 30', 'price_kobo': 420000, 'quantity': 20},
        {'item_id': 'rice', 'name': 'Rice 50kg bag', 'price_kobo': 7200000, 'quantity': 1},
      ])
      ..fulfilment = 'delivery'
      ..address = 'Bodija'
      ..fee = 250000
      ..status = 'asked';
    shop.asked = [
      {...shop.draft(), 'customer_name': 'Mama Tunde', 'asked_at': '2026-11-12T11:00:00Z'},
    ];
    await show(t, OrdersTab(auth: authFor(shop), now: () => now));
    expect(find.text('Waiting for the customer'), findsOneWidget);
    expect(find.text('Mama Tunde'), findsOneWidget);
    expect(find.text('2 items · sent 1 hour ago'), findsOneWidget);
    expect(find.text('₦158,500'), findsOneWidget);
    expect(find.text('Waiting'), findsOneWidget);
    expect(t.getTopLeft(find.text('Waiting for the customer')).dy, lessThan(t.getTopLeft(find.text('From customers')).dy));
    await looks(t, 'orders-waiting');
    await tap(t, find.text('Mama Tunde'));
    expect(opened, ['C1']);
  });

  for (final width in [360.0, 390.0]) {
    for (final mode in TkMode.values) {
      testWidgets('large text, $width wide, ${mode.name}: nothing overflows on who and the order', (t) async {
        t.platformDispatcher.textScaleFactorTestValue = 2;
        addTearDown(t.platformDispatcher.clearTextScaleFactorTestValue);
        final overflows = <String>[];
        final was = FlutterError.onError;
        FlutterError.onError = (d) {
          if (d.exceptionAsString().contains('overflowed')) {
            overflows.add(d.exceptionAsString().split('\n').first);
          } else {
            was?.call(d);
          }
        };
        addTearDown(() => FlutterError.onError = was);
        await openOrder(t, width: width, mode: mode);
        await tap(t, find.bySemanticsLabel('Add Eggs, crate of 30'));
        await tap(t, find.bySemanticsLabel('Delivery'));
        FlutterError.onError = was;
        expect(overflows, isEmpty);
        final wide = <String>[];
        void look(RenderObject r) {
          if (r is RenderClipRect || r is RenderClipRRect || r is RenderClipPath || r is RenderViewportBase || r is RenderFittedBox) return;
          if (r is RenderBox && r.hasSize && r.size.width > width + 0.5 && r is! RenderView) wide.add('${r.runtimeType} ${r.size.width}');
          r.visitChildren(look);
        }
        look(t.binding.renderViews.first);
        expect(wide.take(5), isEmpty);
      });
    }
  }
}
