// New order from the Orders tab (the founder's demo, 9 December 2026;
// docs/spec/mobile-app-look.md, "New order"): the round + and its arc by
// what the person may do, who it is for, the order put together on the
// chat's own order draft, sent to the customer to confirm or confirmed
// with how they pay, Waiting for the customer, and an empty order dropped
// when the person backs out.

import 'dart:convert';
import 'dart:io' as io;

import 'package:flutter/rendering.dart';
import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:taskiem/api/api.g.dart' show ListOrderDraftsResponseItemsItem, Me;
import 'package:taskiem/app/auth.dart';
import 'package:taskiem/app/openers.dart';
import 'package:taskiem/chat/chats.dart' show ChatAvatar;
import 'package:taskiem/chat/new_order.dart';
import 'package:taskiem/chat/orders_tab.dart';
import 'package:taskiem/kit/forms.dart' show TkStepper;
import 'package:taskiem/kit/list.dart' show TkSearchBox;
import 'package:taskiem/kit/sheet.dart' show TkCta, TkKitField;
import 'package:taskiem/theme/look.dart';
import 'package:taskiem/main.dart';
import 'package:taskiem/theme/theme.dart';

import 'looks.dart';
import 'site_orders.dart' show OrdServer;
import 'support.dart';

/// A stand-in for the order draft API: one customer's thread, its order
/// kept as the server would (lines with ids of their own, one-off lines,
/// prices given, versions and 409s, orders sent waiting).
class _Shop {
  final sent = <String>[];
  int version = 1;
  String status = 'open';
  final lines = <Map<String, dynamic>>[];
  int _ids = 0;
  String? fulfilment;
  String address = '';
  int fee = 0;
  String note = '';
  String? pay;
  bool started = false;
  bool taken = false;

  /// The business's pickup places (two or more: chosen on the order).
  List<Map<String, dynamic>> shops = const [];
  String? pickupPlace;

  /// How long a change takes to be answered (Add, −, Back at once).
  Duration? slow;

  /// The searches asked, by what was typed; [search] answers one (its
  /// delay and the chats found) in place of the stand-in's own.
  final searches = <String, int>{};
  (Duration, List<Map<String, dynamic>>)? Function(String q, int call)? search;

  /// The start answered 409 with these words (erased details).
  String? refuse;

  /// The list after the start fails (once).
  bool listFails = false;

  /// Someone else, before the next change: drops or confirms it, or
  /// changes it (a 409 either way).
  String? other;

  /// A line the customer's message puts on it before the next change.
  Map<String, dynamic>? read;
  List<Map<String, dynamic>> asked = const [];

  /// More items, for a test of its own (a dish with choices).
  List<Map<String, dynamic>> extra = [];
  List<Map<String, dynamic>> get all => [...items, ...extra];

  static const items = [
    {'id': 'eggs', 'name': 'Eggs, crate of 30', 'price_kobo': 420000},
    {'id': 'rice', 'name': 'Rice 50kg bag', 'price_kobo': 7200000},
    {'id': 'shirt-s', 'name': 'Ankara shirt, S', 'price_kobo': 1500000, 'product': 'shirt', 'product_name': 'Ankara shirt'},
    {'id': 'shirt-m', 'name': 'Ankara shirt, M', 'price_kobo': 1600000, 'product': 'shirt', 'product_name': 'Ankara shirt'},
    {'id': 'zobo', 'name': 'Zobo', 'price_kobo': 80000, 'left': 3},
    {'id': 'honey', 'name': 'Honey jar'},
    {'id': 'gone', 'name': 'Palm oil', 'price_kobo': 500000, 'left': 0},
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

  /// Past the latest chats: found only by the server's search.
  final older = [chat('C9', 'Ngozi Bakery', '2025-01-01T10:00:00Z')];

  int get itemsKobo => lines.fold(0, (n, l) => n + ((l['price_kobo'] as int?) ?? 0) * (l['quantity'] as int));
  int get feeShown => fulfilment == 'delivery' ? fee : 0;
  bool get ready => lines.isNotEmpty && lines.every((l) => l['price_kobo'] != null) && fulfilment != null && (fulfilment != 'delivery' || address.isNotEmpty);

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
    'pickup_place_id': ?pickupPlace,
    'delivery_kobo': feeShown,
    'items_kobo': itemsKobo,
    'total_kobo': itemsKobo + feeShown,
    'created_at': '2026-11-12T10:00:00Z',
    'updated_at': '2026-11-12T10:00:00Z',
    'lines': [for (final l in lines) {...l, if (l['price_kobo'] == null && l['own'] != true) 'no_price': true}],
  };

  Map<String, dynamic> line(Map<String, dynamic> l) => {'id': 'L${_ids++}', ...l};

  http.Response ok(Object b, [int code = 200]) => http.Response(jsonEncode(b), code, headers: {'content-type': 'application/json'});

  Future<http.Response?> answer(http.Request req) async {
    final p = req.url.path;
    if (req.method != 'GET') sent.add('${req.method} $p ${req.body}');
    switch ((req.method, p)) {
      case ('GET', '/v1/customer-chats'):
        final q = req.url.queryParameters['q']?.toLowerCase();
        if (q == null) return ok({'chats': chats});
        final call = searches[q] = (searches[q] ?? 0) + 1;
        final own = search?.call(q, call);
        if (own != null) {
          await Future<void>.delayed(own.$1);
          return ok({'chats': own.$2});
        }
        return ok({
          'chats': [for (final c in [...chats, ...older]) if ((c['name'] as String).toLowerCase().contains(q)) c],
        });
      case ('POST', '/v1/customer-chats/C1/orders'):
        if (taken) return ok({'error': 'this customer already has an order being worked on; finish or drop it first'}, 409);
        if (refuse != null) return ok({'error': refuse}, 409);
        started = true;
        return ok(draft(), 201);
      case ('GET', '/v1/customer-chats/C1/orders'):
        if (listFails) {
          listFails = false;
          return ok({'error': 'the server is busy; try again'}, 503);
        }
        return ok({
          'orders': [
            {...draft(), 'id': 'OD0', 'status': 'confirmed', 'address': 'Shop 14, Bodija market, Ibadan', 'lines': []},
            if (started) draft(),
          ],
          'zones': [],
          'pay_page': true,
          'items': all,
          if (shops.isNotEmpty) 'pickup_places': shops,
        });
      case ('PUT', '/v1/order-drafts/OD1'):
        if (slow != null) await Future<void>.delayed(slow!);
        final b = jsonDecode(req.body) as Map<String, dynamic>;
        if (other != null) {
          if (other == 'changed') {
            version++;
          } else {
            status = other!;
          }
          other = null;
        }
        if (status != 'open' && status != 'asked') return ok({'error': 'this order is $status; it cannot be changed'}, 409);
        if (b['version'] != version) return ok({'error': 'someone changed this order since you opened it; look at it again'}, 409);
        if (read != null) {
          lines.add(line(read!));
          read = null;
        }
        switch (b['op']) {
          case 'add':
            final it = all.firstWhere((x) => x['id'] == b['item_id']);
            // Its choices priced in, as the server does (read.Pick).
            final groups = (it['options'] as List?) ?? const [];
            final picks = (b['options'] as List?)?.map((g) => (g as List).cast<int>()).toList();
            var add = 0;
            final opts = <Map<String, dynamic>>[];
            for (final (gi, g) in groups.indexed) {
              final m = g as Map;
              final p = picks != null && gi < picks.length ? picks[gi] : (m['any'] == true ? <int>[] : [0]);
              for (final i in p) {
                final c = (m['choices'] as List)[i] as Map;
                add += (c['price_kobo'] as int?) ?? 0;
                opts.add({'name': m['name'], 'choice': c['name'], 'price_kobo': (c['price_kobo'] as int?) ?? 0});
              }
            }
            lines.add(line({
              'item_id': it['id'],
              'name': it['name'],
              'price_kobo': it['price_kobo'] == null ? null : (it['price_kobo'] as int) + add,
              'quantity': b['quantity'],
              'picks': ?picks,
              if (opts.isNotEmpty) 'options': opts,
            }));
          case 'own':
            lines.add(line({'name': b['name'], 'price_kobo': b['price_kobo'], 'quantity': b['quantity'] ?? 1, 'own': true}));
          case 'quantity':
            lines[b['line'] as int]['quantity'] = b['quantity'];
          case 'price':
            lines[b['line'] as int]['price_kobo'] = b['price_kobo'];
          case 'remove':
            lines.removeAt(b['line'] as int);
          case 'details':
            if (b.containsKey('fulfilment')) fulfilment = b['fulfilment'] as String;
            if (b.containsKey('address')) address = b['address'] as String;
            if (b.containsKey('delivery_kobo')) fee = b['delivery_kobo'] as int;
            if (b.containsKey('note')) note = b['note'] as String;
            if (b.containsKey('pay')) pay = b['pay'] as String;
            if (b.containsKey('pickup_place_id')) pickupPlace = b['pickup_place_id'] as String;
        }
        version++;
        return ok(draft());
      case ('POST', '/v1/order-drafts/OD1/ask'):
        status = 'asked';
        return ok({...draft(), 'to_confirm': true});
      case ('POST', '/v1/order-drafts/OD1/confirm'):
        final c = jsonDecode(req.body) as Map<String, dynamic>;
        if (fulfilment == 'pickup' && shops.length > 1 && c['pickup_place_id'] == null && pickupPlace == null) {
          return ok({'error': 'choose the shop they pick it up from'}, 400);
        }
        status = 'confirmed';
        return ok({
          'order': {...draft(), if (pay == 'cash') 'cash_payment_id': 'P1'},
          'told': true,
        });
      case ('POST', '/v1/order-drafts/OD1/cash/undo'):
        pay = 'later';
        return ok(draft());
      case ('POST', '/v1/order-drafts/OD1/drop'):
        status = 'dropped';
        return ok(draft());
      case ('GET', '/v1/order-drafts'):
        if (req.url.queryParameters['status'] != 'asked') return ok({'error': 'status is asked: the orders sent to customers'}, 400);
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

/// Words cut short anywhere on the screen ("…", or lines past their most):
/// none may be (mobile/CLAUDE.md).
List<String> cutWords(WidgetTester t) {
  final out = <String>[];
  void look(RenderObject r) {
    if (r is RenderParagraph && r.didExceedMaxLines) out.add(r.text.toPlainText());
    r.visitChildren(look);
  }

  look(t.binding.renderViews.first);
  return out;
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

  /// A sheet over its page, as tall as a phone.
  Future<void> sheet(WidgetTester t, String name) async {
    final was = t.view.physicalSize;
    t.view.physicalSize = Size(was.width, 860 * t.view.devicePixelRatio);
    await settle(t);
    await looks(t, name);
    t.view.physicalSize = was;
    await settle(t);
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
    expect(ps.map((p) => p.name), ['Eggs, crate of 30', 'Rice 50kg bag', 'Ankara shirt', 'Zobo', 'Honey jar', 'Palm oil']);
    expect(ps[2].sizes.map((z) => z.id), ['shirt-s', 'shirt-m']);
    expect(sizesPrice(ps[2]), 'From ₦15,000');
    expect(itemLine(80000, 3), '₦800 · 3 left');
    expect(itemLine(null, null), 'No price yet');
    expect(itemLine(500000, 0), '₦5,000 · None left');
    expect(confirmedWords('Ada', null), 'Order confirmed');
    expect(confirmedWords('Ada', ''), 'Order confirmed, but not sent to Ada');
    expect(confirmedWords('Ada', 'WhatsApp did not take it'), 'Order confirmed, but not sent to Ada: WhatsApp did not take it');
    expect(startRefused('Ada', 'this customer\'s details were erased').title, 'Ada’s details were erased');
    expect(itemsWords(1, delivery: false), '1 item');
    expect(itemsWords(3, delivery: true), '3 items + delivery');
    expect(agreedPayChoices(payPage: false, delivery: false).map((c) => c.$1), ['cash', 'bank_transfer', 'later']);
    expect(agreedPayChoices(payPage: true, delivery: true).map((c) => c.$1), ['transfer', 'cash', 'bank_transfer', 'on_delivery', 'later']);
    // Each in plain words with one short line.
    expect(agreedPayChoices(payPage: true, delivery: true).map((c) => '${c.$2} · ${c.$3}'), [
      'Send them a pay link · They pay on its page',
      'Paid in cash · Counted in Money now',
      'Paying by transfer · Matched when it comes in',
      'They pay on delivery · At the door',
      'I’ll arrange it with them · As you agree',
    ]);
    expect(confirmedWords('Ada', null, pay: 'cash'), 'Order confirmed, paid in cash');
    expect(confirmedWords('Ada', null, pay: 'bank_transfer'), 'Order confirmed. Their transfer is matched when it comes');
  });

  testWidgets('pictures: the round +\'s arc open, light and dark, 360 and 390 wide; its words apart', (t) async {
    final shop = _Shop();
    for (final mode in TkMode.values) {
      for (final width in [360.0, 390.0]) {
        await show(t, OrdersTab(auth: authFor(shop), now: () => now), width: width, height: 800, mode: mode);
        await tap(t, find.bySemanticsLabel('New: order, sale, stock, booking'));
        final words = [for (final w in ['New order', 'Record a sale', 'Stock in', 'Booking']) t.getRect(find.text(w))];
        for (var i = 0; i < words.length; i++) {
          expect(words[i].left, greaterThanOrEqualTo(0));
          expect(words[i].right, lessThanOrEqualTo(width));
          for (var j = i + 1; j < words.length; j++) {
            expect(words[i].overlaps(words[j]), isFalse);
          }
        }
        await snap(t, 'orders-plus-arc-${mode.name}-${width.toInt()}');
      }
    }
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

    // Stock and the page (who looks after the page handles its orders
    // too): all four.
    await show(t, OrdersTab(auth: authFor(shop, permissions: const ['table.edit', 'table.read', 'storefront.manage']), now: () => now));
    await tap(t, find.bySemanticsLabel('New: order, sale, stock, booking'));
    expect(find.text('New order'), findsOneWidget);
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
    await looks(t, 'new-order-who');
    await t.enterText(find.descendant(of: find.byType(TkSearchBox), matching: find.byType(EditableText)), 'tun');
    await settle(t);
    expect(find.text('Mama Tunde'), findsOneWidget);
    expect(find.text('Chidi Okafor'), findsNothing);
    expect(find.text('Zuri Atelier'), findsNothing);
  });

  Future<_Shop> openOrder(WidgetTester t, {double width = 390, TkMode mode = TkMode.light, List<String>? opened, _Shop? with_}) async {
    final shop = with_ ?? _Shop();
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
    // Delivery first (the founder's demo), to where their last order went,
    // the fee empty (free) until typed.
    expect(find.text('Shop 14, Bodija market, Ibadan'), findsOneWidget);
    expect(find.text('Delivery fee'), findsOneWidget);
    expect(shop.fulfilment, 'delivery');
    expect(shop.fee, 0);
    expect(find.text('Change'), findsOneWidget);
    expect(find.text('Send to Mama Tunde to confirm'), findsOneWidget);
    await tap(t, find.bySemanticsLabel('Add Eggs, crate of 30'));
    await tap(t, find.bySemanticsLabel('One more Eggs, crate of 30'));
    await tap(t, find.bySemanticsLabel('One more Eggs, crate of 30'));
    await tap(t, find.bySemanticsLabel('Add Rice 50kg bag'));
    expect(find.text('2 items + delivery'), findsOneWidget);
    expect(find.text('₦84,600'), findsOneWidget, reason: '3 × ₦4,200 + ₦72,000');
    // A product in sizes: its sizes to pick.
    await tap(t, find.bySemanticsLabel('Add Ankara shirt: pick the size'));
    await sheet(t, 'new-order-sizes');
    await tap(t, find.text('Ankara shirt, M'));
    expect(find.text('₦100,600'), findsOneWidget);
    await tap(t, find.bySemanticsLabel('One fewer Ankara shirt, M'));
    await tap(t, find.bySemanticsLabel('One fewer Rice 50kg bag'));
    expect(find.text('1 item + delivery'), findsOneWidget);
    // Its fee, typed.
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
      'PUT /v1/order-drafts/OD1 {"address":"Shop 14, Bodija market, Ibadan","delivery_kobo":0,"fulfilment":"delivery","op":"details"}',
      'PUT /v1/order-drafts/OD1 {"item_id":"eggs","op":"add","quantity":1}',
      'PUT /v1/order-drafts/OD1 {"line":0,"op":"quantity","quantity":2}',
      'PUT /v1/order-drafts/OD1 {"item_id":"shirt-m","op":"add","quantity":1}',
      'PUT /v1/order-drafts/OD1 {"line":2,"op":"remove"}',
      'PUT /v1/order-drafts/OD1 {"delivery_kobo":250000,"op":"details"}',
    ]));
    expect(shop.changes.where((s) => s.startsWith('POST')).toList(), ['POST /v1/customer-chats/C1/orders ']);
  });

  testWidgets('a dish with choices (PR 307): Add opens its choices; each set its own line, priced with them', (t) async {
    final shop = _Shop()
      ..extra = [
        {
          'id': 'jollof',
          'name': 'Party jollof',
          'price_kobo': 450000,
          'options': [
            {
              'name': 'Size',
              'choices': [
                {'name': 'Regular'},
                {'name': 'Large', 'price_kobo': 100000},
              ],
            },
            {
              'name': 'Extras',
              'any': true,
              'most': 2,
              'choices': [
                {'name': 'Plantain', 'price_kobo': 30000},
                {'name': 'Egg', 'price_kobo': 20000},
              ],
            },
          ],
        },
      ];
    await openOrder(t, with_: shop);
    await tap(t, find.bySemanticsLabel('Add Party jollof: pick its choices'));
    expect(find.text('Add · ₦4,500'), findsOneWidget, reason: 'its first size, no extras');
    await tap(t, find.text('Large'));
    await tap(t, find.text('Plantain'));
    expect(find.text('Add · ₦5,800'), findsOneWidget);
    await sheet(t, 'new-order-choices');
    await tap(t, find.text('Add · ₦5,800'));
    expect(find.text('Party jollof (Large, Plantain)'), findsOneWidget);
    expect(shop.changes.last, 'PUT /v1/order-drafts/OD1 {"item_id":"jollof","op":"add","options":[[1],[0]],"quantity":1}');
    // The same choices again: one more of that line.
    await tap(t, find.bySemanticsLabel('Add Party jollof: pick its choices'));
    await tap(t, find.text('Large'));
    await tap(t, find.text('Plantain'));
    await tap(t, find.text('Add · ₦5,800'));
    expect(shop.changes.last, 'PUT /v1/order-drafts/OD1 {"line":0,"op":"quantity","quantity":2}');
    // Others: another line.
    await tap(t, find.bySemanticsLabel('Add Party jollof: pick its choices'));
    await tap(t, find.text('Add · ₦4,500'));
    expect(find.text('Party jollof (Regular)'), findsOneWidget);
    expect(shop.changes.last, 'PUT /v1/order-drafts/OD1 {"item_id":"jollof","op":"add","options":[[0],[]],"quantity":1}');
    expect(find.text('₦16,100'), findsOneWidget, reason: '2 × ₦5,800 + ₦4,500');
  });

  testWidgets('a line of their own: its name and price, put on the order', (t) async {
    final shop = await openOrder(t);
    await tap(t, find.bySemanticsLabel('Add something not in the list'));
    expect(find.text('Something not in the list'), findsOneWidget);
    final boxes = find.descendant(of: find.byType(TkKitField), matching: find.byType(EditableText));
    await t.enterText(boxes.at(boxes.evaluate().length - 2), 'Crate packaging');
    await t.enterText(boxes.last, '1,500');
    await settle(t);
    expect(find.textContaining('joins your products'), findsNothing);
    await sheet(t, 'new-order-own');
    await tap(t, find.text('Add to the order'));
    expect(shop.changes.last, 'PUT /v1/order-drafts/OD1 {"name":"Crate packaging","op":"own","price_kobo":150000,"quantity":1}');
    expect(find.text('Crate packaging'), findsOneWidget);
    expect(find.text('₦1,500 · on this order only'), findsOneWidget);
    expect(find.text('1 item + delivery'), findsOneWidget);
    expect(find.text('₦1,500'), findsOneWidget, reason: 'the total');
    // Stepped as any line, by its own line.
    await tap(t, find.bySemanticsLabel('One more Crate packaging'));
    expect(shop.changes.last, 'PUT /v1/order-drafts/OD1 {"line":0,"op":"quantity","quantity":2}');
    expect(find.text('₦3,000'), findsOneWidget);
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
    await tap(t, find.text('They’ve already agreed'));
    expect(find.text('How are they paying?'), findsOneWidget);
    for (final w in ['Send them a pay link', 'Paid in cash', 'Paying by transfer', 'They pay on delivery', 'I’ll arrange it with them']) {
      expect(find.text(w), findsOneWidget, reason: w);
    }
    expect(find.text('Matched when it comes in'), findsOneWidget);
    await sheet(t, 'new-order-agreed');
    await tap(t, find.text('They pay on delivery'));
    expect(shop.changes.sublist(shop.changes.length - 2), [
      'PUT /v1/order-drafts/OD1 {"op":"details","pay":"on_delivery"}',
      'POST /v1/order-drafts/OD1/confirm {}',
    ]);
    expect(shop.status, 'confirmed');
    expect(find.text('Order confirmed'), findsOneWidget);
    expect(find.text('New order'), findsNothing);
  });

  for (final mode in [TkMode.light, TkMode.dark]) {
    testWidgets('picked up, with two pickup places: Pick up from saved; They’ve already agreed waits for it, then sends it (${mode.name})', (t) async {
      final shop = _Shop()
        ..shops = [
          {'id': 'p1', 'name': 'Lekki shop', 'address': '4 Admiralty Way'},
          {'id': 'p2', 'name': 'Ikeja branch', 'address': '12 Allen Avenue'},
        ];
      await openOrder(t, with_: shop, mode: mode);
      await tap(t, find.bySemanticsLabel('Add Rice 50kg bag'));
      expect(find.text('Lekki shop'), findsNothing, reason: 'a delivery has no shop');
      await tap(t, find.text('They pick it up'));
      expect(find.text('Lekki shop'), findsOneWidget);
      // Not chosen yet: asked for first, nothing confirmed.
      await tap(t, find.text('They’ve already agreed'));
      expect(find.text('Choose where they’ll pick it up'), findsOneWidget);
      expect(find.text('How are they paying?'), findsNothing);
      expect(shop.changes.where((x) => x.contains('/confirm')), isEmpty);
      await t.pump(const Duration(seconds: 7));
      await tap(t, find.text('Ikeja branch'));
      expect(shop.changes.last, 'PUT /v1/order-drafts/OD1 {"op":"details","pickup_place_id":"p2"}');
      if (mode == TkMode.light) await looks(t, 'new-order-pickup');
      await tap(t, find.text('They’ve already agreed'));
      await tap(t, find.text('Paid in cash'));
      expect(shop.changes.last, 'POST /v1/order-drafts/OD1/confirm {"pickup_place_id":"p2"}');
      expect(shop.status, 'confirmed');
    });
  }

  testWidgets('They’ve already agreed, paid in cash: confirmed paid, and Undo takes the cash back', (t) async {
    final shop = await openOrder(t);
    await tap(t, find.bySemanticsLabel('Add Rice 50kg bag'));
    await tap(t, find.text('They’ve already agreed'));
    await tap(t, find.text('Paid in cash'));
    expect(shop.changes.sublist(shop.changes.length - 2), [
      'PUT /v1/order-drafts/OD1 {"op":"details","pay":"cash"}',
      'POST /v1/order-drafts/OD1/confirm {}',
    ]);
    expect(find.text('Order confirmed, paid in cash'), findsOneWidget);
    await tap(t, find.text('Undo'));
    expect(shop.changes.last, 'POST /v1/order-drafts/OD1/cash/undo ');
    expect(shop.pay, 'later');
    expect(find.text('Cash payment undone. The order is waiting for its money'), findsOneWidget);
  });

  testWidgets('They’ve already agreed, paying by transfer: confirmed, matched when it comes; no Undo', (t) async {
    final shop = await openOrder(t);
    await tap(t, find.bySemanticsLabel('Add Rice 50kg bag'));
    await tap(t, find.text('They’ve already agreed'));
    await tap(t, find.text('Paying by transfer'));
    expect(shop.changes.sublist(shop.changes.length - 2), [
      'PUT /v1/order-drafts/OD1 {"op":"details","pay":"bank_transfer"}',
      'POST /v1/order-drafts/OD1/confirm {}',
    ]);
    expect(find.text('Order confirmed. Their transfer is matched when it comes'), findsOneWidget);
    expect(find.text('Undo'), findsNothing);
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
    await tap(t, find.text('Change'));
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
    await looks(t, 'new-order-taken');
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
    // Waiting is grey words: nothing to do but wait.
    expect(t.widget<Text>(find.text('Waiting')).style?.color, TkTheme.tokens(t.element(find.text('Waiting'))).muted);
    expect(t.getTopLeft(find.text('Waiting for the customer')).dy, lessThan(t.getTopLeft(find.text('From customers')).dy));
    await looks(t, 'orders-waiting');
    await tap(t, find.text('Mama Tunde'));
    expect(opened, ['C1']);
  });

  testWidgets('the start answered but the list failed: the order is dropped, and Try again starts afresh', (t) async {
    final shop = _Shop()..listFails = true;
    await show(t, NewOrderWhoPage(auth: authFor(shop), now: () => now));
    await tap(t, find.text('Mama Tunde'));
    expect(find.text('The order could not be started'), findsOneWidget);
    expect(shop.changes, ['POST /v1/customer-chats/C1/orders ', 'POST /v1/order-drafts/OD1/drop {}']);
    shop.status = 'open';
    await tap(t, find.text('Try again'));
    expect(find.text('Send to Mama Tunde to confirm'), findsOneWidget);
    expect(shop.changes.last, startsWith('PUT /v1/order-drafts/OD1'));
  });

  testWidgets('closed with nothing on it (not backed out): dropped too', (t) async {
    final shop = _Shop();
    await show(t, NewOrderWhoPage(auth: authFor(shop), now: () => now));
    await tap(t, find.text('Mama Tunde'));
    expect(find.text('New order'), findsOneWidget);
    await t.pumpWidget(const SizedBox());
    await settle(t);
    expect(shop.changes.last, 'POST /v1/order-drafts/OD1/drop {}');
  });

  testWidgets('their details erased: said in its own words, not as an order being worked on', (t) async {
    final shop = _Shop()..refuse = 'this customer\'s details were erased';
    await show(t, NewOrderWhoPage(auth: authFor(shop), now: () => now));
    await tap(t, find.text('Mama Tunde'));
    expect(find.text('Mama Tunde’s details were erased'), findsOneWidget);
    expect(find.text('Mama Tunde has an order being worked on'), findsNothing);
  });

  testWidgets('someone else drops it, or changes it, while the page is open', (t) async {
    final opened = <String>[];
    Openers.customer = (_, id) => opened.add(id);
    addTearDown(() => Openers.customer = null);
    var shop = await openOrder(t);
    await tap(t, find.bySemanticsLabel('Add Eggs, crate of 30'));
    // Changed by someone else: said, and the page goes on from the order
    // as it is now.
    shop.other = 'changed';
    await tap(t, find.bySemanticsLabel('One more Eggs, crate of 30'));
    expect(find.text('Someone else changed this order. Here it is as it is now.'), findsOneWidget);
    expect(find.text('Send to Mama Tunde to confirm'), findsOneWidget);
    await tap(t, find.bySemanticsLabel('One more Eggs, crate of 30'));
    expect(shop.lines.single['quantity'], 2);
    // Dropped by someone else: said plainly, with their chat or Close.
    shop.other = 'dropped';
    await tap(t, find.bySemanticsLabel('One more Eggs, crate of 30'));
    expect(find.text('Someone else dropped this order'), findsOneWidget);
    expect(find.text('Close'), findsOneWidget);
    await tap(t, find.text('Open their chat'));
    expect(opened, ['C1']);
    expect(shop.changes.where((s) => s.contains('/drop')), isEmpty);
    // Confirmed by someone else.
    shop = await openOrder(t);
    await tap(t, find.bySemanticsLabel('Add Eggs, crate of 30'));
    shop.other = 'confirmed';
    await tap(t, find.bySemanticsLabel('One more Eggs, crate of 30'));
    expect(find.text('Someone else confirmed this order'), findsOneWidget);
    await tap(t, find.text('Close'));
    expect(find.text('Who is it for?'), findsOneWidget, reason: 'back to choose');
    expect(shop.changes.where((s) => s.contains('/drop')), isEmpty);
  });

  testWidgets('the stepper: cleared is not yet typed (the line kept); a number is how many', (t) async {
    final shop = await openOrder(t);
    await tap(t, find.bySemanticsLabel('Add Rice 50kg bag'));
    final box = find.descendant(of: find.byType(TkStepper), matching: find.byType(EditableText));
    final before = shop.changes.length;
    await t.enterText(box, '');
    await settle(t);
    expect(shop.changes.length, before, reason: 'nothing sent');
    expect(find.byType(TkStepper), findsOneWidget, reason: 'the line kept');
    expect(shop.lines.single['quantity'], 1);
    await t.enterText(box, '4');
    await settle(t);
    expect(shop.lines.single['quantity'], 4);
    expect(find.text('₦288,000'), findsOneWidget);
    // Left empty: its number comes back.
    await t.enterText(box, '');
    FocusManager.instance.primaryFocus?.unfocus();
    await settle(t);
    expect(t.widget<EditableText>(box).controller.text, '4');
    expect(shop.lines.single['quantity'], 4);
  });

  testWidgets('Add, −, Back at once: once the changes are answered, the empty order is dropped', (t) async {
    final shop = await openOrder(t);
    shop.slow = const Duration(milliseconds: 300);
    await t.tap(find.bySemanticsLabel('Add Eggs, crate of 30'));
    await t.pump();
    await t.tap(find.bySemanticsLabel('One fewer Eggs, crate of 30'));
    await t.pump();
    await t.tap(find.bySemanticsLabel('Back to Who is it for?'));
    for (var i = 0; i < 4; i++) {
      await settle(t);
    }
    expect(find.text('Who is it for?'), findsOneWidget);
    expect(shop.changes.last, 'POST /v1/order-drafts/OD1/drop {}');
    expect(shop.status, 'dropped');
    expect(find.text('The order is kept in Mama Tunde’s chat'), findsNothing);
  });

  testWidgets('a note being typed stays the note’s when Delivery is chosen', (t) async {
    await openOrder(t);
    await tap(t, find.text('They pick it up'));
    Finder box(String label) => find.descendant(of: find.widgetWithText(TkKitField, label), matching: find.byType(EditableText));
    await t.scrollUntilVisible(find.text('Note to them'), 200, scrollable: find.byType(Scrollable).first);
    await t.showKeyboard(box('Note to them'));
    await settle(t);
    expect(t.widget<EditableText>(box('Note to them')).focusNode.hasFocus, isTrue);
    final note = t.state(box('Note to them'));
    await tap(t, find.text('Delivery'));
    expect(find.text('Deliver to'), findsOneWidget);
    expect(t.state(box('Note to them')), same(note), reason: 'the same box, with its keyboard and its voice');
    expect(t.widget<EditableText>(box('Deliver to')).focusNode.hasFocus, isFalse);
  });

  testWidgets('the note goes to them: labelled so', (t) async {
    await openOrder(t);
    await t.scrollUntilVisible(find.text('Note to them'), 200, scrollable: find.byType(Scrollable).first);
    expect(find.text('Note to them'), findsOneWidget);
    expect(find.text('Sent to them with the order'), findsOneWidget);
    await looks(t, 'new-order-note');
  });

  testWidgets('who: an answer to a search a newer one replaced is let go; none found says only recent chats were searched', (t) async {
    final shop = _Shop();
    final ada = _Shop.chat('C7', 'Ada Okoro', '2026-11-01T10:00:00Z');
    final old = _Shop.chat('C8', 'Ada Stale', '2026-11-01T10:00:00Z');
    // The first "ada" is slow and answers with what no longer is.
    shop.search = (q, call) => q == 'ada' ? (call == 1 ? (const Duration(milliseconds: 800), [old]) : (Duration.zero, [ada])) : (Duration.zero, const []);
    await show(t, NewOrderWhoPage(auth: authFor(shop), now: () => now));
    final box = find.descendant(of: find.byType(TkSearchBox), matching: find.byType(EditableText));
    await t.enterText(box, 'ada');
    await t.pump(const Duration(milliseconds: 350));
    await t.enterText(box, 'adaz');
    await t.pump(const Duration(milliseconds: 350));
    await t.enterText(box, 'ada');
    for (var i = 0; i < 3; i++) {
      await settle(t);
    }
    expect(shop.searches['ada'], 2);
    expect(find.text('Ada Okoro'), findsOneWidget);
    expect(find.text('Ada Stale'), findsNothing);
    // Nothing found.
    await t.enterText(box, 'zzzz');
    await settle(t);
    expect(find.text('No customer found'), findsOneWidget);
    expect(find.text('Only your recent chats were searched.'), findsOneWidget);
    await looks(t, 'new-order-none-found');
  });

  testWidgets('stock: what is left shown, the stepper stops at it, none left cannot be added', (t) async {
    final shop = await openOrder(t);
    expect(find.text('₦800 · 3 left'), findsOneWidget);
    expect(find.text('₦5,000 · None left'), findsOneWidget);
    await t.scrollUntilVisible(find.bySemanticsLabel('Add Palm oil'), 120, scrollable: find.byType(Scrollable).first);
    await tap(t, find.bySemanticsLabel('Add Palm oil'));
    expect(shop.lines, isEmpty, reason: 'none left');
    await tap(t, find.bySemanticsLabel('Add Zobo'));
    for (var i = 0; i < 4; i++) {
      await tap(t, find.bySemanticsLabel('One more Zobo'));
    }
    expect(shop.lines.single['quantity'], 3);
    final box = find.descendant(of: find.byType(TkStepper), matching: find.byType(EditableText));
    await t.enterText(box, '9');
    await settle(t);
    expect(t.widget<EditableText>(box).controller.text, '3');
    expect(shop.lines.single['quantity'], 3);
  });

  testWidgets('no price yet: given on the order before it can be sent', (t) async {
    final shop = await openOrder(t);
    expect(find.text('No price yet'), findsOneWidget);
    await tap(t, find.bySemanticsLabel('Add Honey jar'));
    expect(find.text('No price yet · Give a price'), findsOneWidget);
    expect(t.widget<TkCta>(find.byType(TkCta)).onTap, isNull, reason: 'not ready with no price');
    await tap(t, find.text('No price yet · Give a price'));
    expect(find.text('Price of Honey jar'), findsOneWidget);
    await t.enterText(find.descendant(of: find.byType(TkKitField).last, matching: find.byType(EditableText)), '2,000');
    await settle(t);
    await sheet(t, 'new-order-price');
    await tap(t, find.text('Set the price'));
    expect(shop.changes.last, 'PUT /v1/order-drafts/OD1 {"line":0,"op":"price","price_kobo":200000}');
    expect(find.text('₦2,000'), findsWidgets);
    expect(t.widget<TkCta>(find.byType(TkCta)).onTap, isNotNull);
  });

  testWidgets('two lines of one item stay two lines, each with its own count, and one total', (t) async {
    final shop = await openOrder(t);
    await tap(t, find.bySemanticsLabel('Add Eggs, crate of 30'));
    // Their message puts another line of eggs on it meanwhile.
    shop.read = {'item_id': 'eggs', 'name': 'Eggs, crate of 30', 'price_kobo': 420000, 'quantity': 5};
    await tap(t, find.bySemanticsLabel('One more Eggs, crate of 30').first);
    expect(shop.lines.map((l) => l['quantity']), [2, 5]);
    expect(find.text('2 items + delivery'), findsOneWidget);
    expect(find.text('₦29,400'), findsOneWidget, reason: '7 × ₦4,200, as the server has it');
    await tap(t, find.bySemanticsLabel('One fewer Eggs, crate of 30').last);
    expect(shop.lines.map((l) => l['quantity']), [2, 4]);
  });

  testWidgets('who: a customer past the latest found by the server’s search; each with their face', (t) async {
    final shop = _Shop();
    await show(t, NewOrderWhoPage(auth: authFor(shop), now: () => now));
    expect(find.byType(ChatAvatar), findsNWidgets(3));
    await t.enterText(find.descendant(of: find.byType(TkSearchBox), matching: find.byType(EditableText)), 'ngozi');
    await settle(t);
    expect(find.text('Ngozi Bakery'), findsOneWidget);
    expect(find.text('Mama Tunde'), findsNothing);
  });

  testWidgets('Waiting: the customer’s yes takes it off; one changed since sent is amber, and sent again', (t) async {
    final shop = _Shop()
      ..lines.add({'id': 'L0', 'item_id': 'eggs', 'name': 'Eggs, crate of 30', 'price_kobo': 420000, 'quantity': 2})
      ..fulfilment = 'pickup'
      ..status = 'asked';
    shop.asked = [
      {...shop.draft(), 'customer_name': 'Mama Tunde', 'asked_at': '2026-11-12T11:00:00Z', 'to_confirm': true, 'changed_since_sent': true},
    ];
    await show(t, OrdersTab(auth: authFor(shop), now: () => now));
    expect(find.text('Changed since you sent it'), findsOneWidget);
    expect(t.widget<Text>(find.text('Changed since you sent it')).style?.color, TkLook.of(t.element(find.text('Changed since you sent it'))).orangeInk);
    expect(find.text('Send again'), findsOneWidget);
    expect(find.text('Waiting'), findsNothing);
    await looks(t, 'orders-waiting-changed');
    // A tap on the row opens their chat at the order: nothing is sent.
    final opened = <String>[];
    Openers.customer = (_, id) => opened.add(id);
    addTearDown(() => Openers.customer = null);
    await tap(t, find.text('Mama Tunde'));
    expect(opened, ['C1']);
    expect(shop.changes, isEmpty);
    // Send again asks first, saying what goes; Not now sends nothing.
await tap(t, find.text('Send again'));
    expect(find.text('Send the order to Mama Tunde again?'), findsOneWidget);
    expect(find.text('They get it as it is now, 1 item in all. Their yes confirms it.'), findsOneWidget);
    await tap(t, find.text('Not now'));
    expect(shop.changes, isEmpty);
    shop.asked = [
      {...shop.draft(), 'customer_name': 'Mama Tunde', 'asked_at': '2026-11-12T12:00:00Z', 'to_confirm': true},
    ];
    await tap(t, find.text('Send again'));
    await tap(t, find.descendant(of: find.byType(TkCta), matching: find.text('Send again')));
    expect(shop.changes.last, 'POST /v1/order-drafts/OD1/ask {}');
    expect(find.text('Sent again to Mama Tunde'), findsOneWidget);
    expect(find.text('Waiting'), findsOneWidget);
    // Their yes: confirmed by itself, and off Waiting when Orders is read
    // again.
    shop.asked = const [];
    await t.pump(const Duration(seconds: 31));
    await settle(t);
    expect(find.text('Waiting for the customer'), findsNothing);
  });

  testWidgets('areas turned off: the + leaves them out', (t) async {
    final shop = _Shop();
    final a = authFor(shop);
    final f = Fixture('chats');
    a.me = Me.fromJson({...f.json('/v1/me'), 'areas': {'orders': true, 'stock': false, 'storefront': false, 'links': true, 'money': true}});
    await show(t, OrdersTab(auth: a, now: () => now));
    await tap(t, find.bySemanticsLabel('New: order, sale, stock, booking'));
    expect(find.text('Who is it for?'), findsOneWidget, reason: 'New order alone opens at once');
    a.me = Me.fromJson({...f.json('/v1/me'), 'areas': {'orders': false, 'stock': true, 'storefront': true, 'links': true, 'money': true}});
    await show(t, OrdersTab(auth: a, now: () => now));
    await tap(t, find.bySemanticsLabel('New: order, sale, stock, booking'));
    expect(find.text('New order'), findsNothing);
    expect(find.text('Stock in'), findsOneWidget);
  });

  for (final mode in TkMode.values) {
    testWidgets('large text, 360 wide, ${mode.name}: who, the customer beside Change and Waiting cut nothing; a billions total fits', (t) async {
      t.platformDispatcher.textScaleFactorTestValue = 2;
      addTearDown(t.platformDispatcher.clearTextScaleFactorTestValue);
      final shop = _Shop();
      shop.chats[1]['name'] = 'Mama Tunde Adebayo-Okonkwo Provisions';
      await show(t, NewOrderWhoPage(auth: authFor(shop), now: () => now), width: 360, mode: mode);
      expect(cutWords(t), isEmpty);
      await tap(t, find.text('Mama Tunde Adebayo-Okonkwo Provisions'));
      expect(find.text('Change'), findsOneWidget);
      // ₦7.2bn on the foot.
      await tap(t, find.bySemanticsLabel('Add Rice 50kg bag'));
      final box = find.descendant(of: find.byType(TkStepper), matching: find.byType(EditableText));
      await t.enterText(box, '100000');
      await settle(t);
      FocusManager.instance.primaryFocus?.unfocus();
      await settle(t);
      expect(find.text('₦7,200,000,000'), findsOneWidget);
      expect(cutWords(t), isEmpty);
      final foot = t.getRect(find.text('₦7,200,000,000'));
      expect(foot.right, lessThanOrEqualTo(360));
      // Waiting, both kinds.
      final waiting = _Shop()
        ..lines.add({'id': 'L0', 'item_id': 'rice', 'name': 'Rice 50kg bag', 'price_kobo': 7200000, 'quantity': 100000})
        ..fulfilment = 'pickup'
        ..status = 'asked';
      waiting.asked = [
        {...waiting.draft(), 'id': 'OD2', 'customer_name': 'Mama Tunde Adebayo-Okonkwo Provisions', 'asked_at': '2026-11-12T11:00:00Z', 'changed_since_sent': true},
        {...waiting.draft(), 'customer_name': 'Chidi Okafor and Sons Wholesale', 'asked_at': '2026-11-12T11:00:00Z'},
      ];
      await show(t, OrdersTab(auth: authFor(waiting), now: () => now), width: 360, mode: mode);
      expect(find.text('Changed since you sent it'), findsOneWidget);
      expect(find.text('Send again'), findsOneWidget);
      final mine = {'Waiting for the customer', 'Mama Tunde Adebayo-Okonkwo Provisions', 'Chidi Okafor and Sons Wholesale', 'Changed since you sent it', 'Send again', 'Waiting', '1 item · sent 1 hour ago', '₦7,200,000,000'};
      expect(cutWords(t).where(mine.contains), isEmpty);
    });
  }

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

  testWidgets('SITE', (t) async {
    final opened = <String>[];
    Openers.customer = (_, id) => opened.add(id);
    addTearDown(() => Openers.customer = null);
    final shop = _Shop();
    final srv = OrdServer();
    final f = Fixture('chats');
    final mine = f.auth(also: (r) async {
      if (!r.url.path.contains('order-drafts') && !r.url.path.contains('customer-chats')) {
        final a = await srv.answer(r);
        if (a != null) return a;
      }
      return shop.answer(r);
    });
    await show(t, OrdersTab(auth: mine, now: () => now), height: 844);
    phoneView(t);
    await settle(t);
    final taps = <String, List<double>>{};
    void at(String k, Finder x) { final c = t.getRect(x.hitTestable().first); taps[k] = [c.left, c.top, c.width, c.height]; }
    Future<void> go(String k, Finder x) async { at(k, x); await t.tap(x.hitTestable().first); await settle(t); }
    final plus = find.bySemanticsLabel('New: order, sale, stock, booking');
    await shot(t, 's0', dark: false);
    await go('plus', plus);
    await shot(t, 's1', dark: false);
    await go('new', find.text('New order'));
    await shot(t, 's2', dark: false);
    await go('who', find.text('Mama Tunde'));
    await shot(t, 's3', dark: false);
    await go('add', find.bySemanticsLabel('Add Rice 50kg bag'));
    await shot(t, 's4', dark: false);
    await t.ensureVisible(find.text('Delivery fee'));
    await t.drag(find.byType(Scrollable).last, const Offset(0, -330));
    await settle(t);
    at('delivery', find.text('Delivery'));
    at('fee', find.text('Delivery fee'));
    await t.enterText(find.descendant(of: find.byType(TkKitField).at(1), matching: find.byType(EditableText)), '2,500');
    await settle(t);
    FocusManager.instance.primaryFocus?.unfocus();
    await settle(t);
    await shot(t, 's5', dark: false);
    shop.asked = [{...shop.draft(), 'customer_name': 'Mama Tunde', 'asked_at': '2026-11-12T12:00:00Z'}];
    await go('send', find.text('Send to Mama Tunde to confirm'));
    await shot(t, 's6', dark: false);
    io.File('$siteDir/taps.json').writeAsStringSync(jsonEncode(taps));
  });
}
