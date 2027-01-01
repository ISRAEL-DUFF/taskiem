// Ordering from a linked business (M5 part O; web ChatBuyer.tsx
// OrderSheet): − and + fill the bag, the review asks what it must, Place
// order drafts and sends each step once (a retry after a failure part way
// does not make a second supplier or order), an offer is under their price.

import 'dart:convert';

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:taskiem/chat/buyer.dart';
import 'package:taskiem/chat/chats.dart';
import 'package:taskiem/chat/order_sheet.dart';
import 'package:taskiem/kit/kit.dart' show TkAppLook;
import 'package:taskiem/kit/open.dart' show TkOpen;
import 'package:taskiem/main.dart';
import 'package:taskiem/theme/theme.dart';

import 'looks.dart';
import 'support.dart';
import 'treat_fixture.dart';

final _list = {
  'link': 'L1',
  'business': 'Bayo Rice Mills',
  'name': 'Wholesale',
  'updated_at': '2020-01-01T00:00:00Z',
  'items': [
    {
      'item_id': 'rice',
      'name': 'Ofada rice',
      'unit': 'bag',
      'category': 'Grains',
      'price_kobo': 4500000,
      'min_quantity': 2,
      'available': true,
      'breaks': [
        {'min_quantity': 10, 'price_kobo': 4000000},
      ],
    },
    {'item_id': 'beans', 'name': 'Oloyin beans', 'unit': 'bag', 'category': 'Grains', 'price_kobo': 3000000, 'min_quantity': 1, 'available': true},
    {'item_id': 'gari', 'name': 'Ijebu gari', 'unit': 'bag', 'category': 'Flour', 'price_kobo': 2000000, 'min_quantity': 1, 'available': false},
    {
      'item_id': 'sack',
      'name': 'Jute sack',
      'unit': 'sack',
      'category': 'Flour',
      'price_kobo': 50000,
      'min_quantity': 1,
      'available': true,
      'choices': [
        {'name': 'Size', 'values': ['S', 'L']},
      ],
      'sizes': [
        {'item_id': 'sackS', 'name': 'Jute sack – S', 'variant': {'Size': 'S'}, 'available': true},
        {'item_id': 'sackL', 'name': 'Jute sack – L', 'variant': {'Size': 'L'}, 'available': true},
      ],
    },
  ],
};

void main() {
  setUpAll(loadFonts);
  holdWords();

  group('the bag', () {
    final items = [for (final j in _list['items'] as List) PriceItem.fromJson(j as Map<String, dynamic>)];
    test('+ from nothing goes to the minimum; − under it takes it off', () {
      expect(stepQty(0, 2, 1), 2);
      expect(stepQty(2, 2, 1), 3);
      expect(stepQty(2, 2, -1), 0);
      expect(stepQty(3, 2, -1), 2);
    });
    test('a quantity price from its break; the count of items', () {
      final b = Bag(items, {'rice': 10, 'beans': 1});
      expect(b.total, 10 * 4000000 + 3000000);
      expect(b.count, '2 items in your order');
      expect(Bag(items, {}).count, 'Nothing yet');
      expect(breakWords(items[0]), 'from 10 bags ₦40,000');
      expect(rowLine(items[2]), 'Not available now');
    });
    test('sections by category, Other last; search by name first', () {
      final s = orderSections([...items, const PriceItem(id: 'x', name: 'Salt', price: 1)]);
      expect(s.map((x) => x.label), ['Grains', 'Flour', 'Other']);
      expect(orderShown(items, null, 'grain').map((x) => x.id), ['rice', 'beans']);
      expect(priceChips(items).map((c) => c.label), ['Flour', 'Grains']);
    });
    test('sizes as lines of their own, at the product\'s price unless their own', () {
      final shoe = PriceItem.fromJson({
        'item_id': 'shoe',
        'name': 'Sneaker',
        'unit': 'pair',
        'price_kobo': 1000,
        'min_quantity': 3,
        'available': true,
        'choices': [
          {'name': 'Size', 'values': ['42', '43']},
        ],
        'sizes': [
          {'item_id': 's42', 'name': 'Sneaker – 42', 'variant': {'Size': '42'}, 'available': true},
          {'item_id': 's43', 'name': 'Sneaker – 43', 'variant': {'Size': '43'}, 'price_kobo': 1200, 'available': true},
        ],
      });
      expect(soldInSizes(shoe), isTrue);
      expect(shoe.sizes.first.label, '42');
      final b = Bag([shoe], {'s42': 1, 's43': 1});
      expect(b.total, 2200);
      expect(shortOf([shoe], {'s42': 1, 's43': 1})?.id, 'shoe');
      expect(sizesTaken(shoe, {'s42': 2, 's43': 1}), '3 pairs in 2 sizes and colours');
    });
    test('a quote asked as a message', () {
      expect(quoteText(Bag(items, {'rice': 2}).lines), 'Could you quote me for:\n• 2 × Ofada rice');
    });
  });

  final bodies = <String>[];

  Future<void> settle(WidgetTester t) async {
    for (var i = 0; i < 8; i++) {
      await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 60)));
      await t.pump();
    }
    await t.pumpAndSettle();
  }

  Future<List<String>> open(
    WidgetTester t, {
    bool failSend = false,
    Map<String, String>? refused,
    bool browse = false,
    OrderStart? start,
    List<Object> purchases = const [],
    void Function(String)? onSent,
    Duration sendTakes = Duration.zero,
  }) async {
    t.view.physicalSize = const Size(390, 1400);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
    final f = Fixture('chats');
    final sent = <String>[];
    var failing = failSend;
    bodies.clear();
    http.Response ok(Object body) => http.Response(jsonEncode(body), 200, headers: {'content-type': 'application/json'});
    final chats = ChatsData(
      f.auth(also: (req) async {
        final p = req.url.path;
        final treat = treatAnswers(req);
        if (treat != null) return treat;
        if (req.method == 'GET') {
          return switch (p) {
            '/v1/supplier-prices' => ok({'suppliers': [_list]}),
            // A seller offering neither pickup nor delivery: placed as before.
            '/v1/supplier-prices/L1/checkout' => ok({
              'pickup': false,
              'delivery': false,
              'zones': <Object>[],
              'pickup_places': <Object>[],
              'deliver_to': {'address': '', 'phone': ''},
            }),
            '/v1/item-links/L1' => ok({
              'item_links': [memory('Oloyin beans', 'stock', sellerItem: 'beans', stockItemId: 'si-rice', stockItem: 'Rice', labelId: 'lb-pack', label: 'Packaging')],
            }),
            '/v1/stock/suppliers' => ok({'suppliers': <Object>[]}),
            '/v1/stock/purchases' => ok({'purchases': purchases}),
            '/v1/stock' => ok({'keeps_stock': true, 'items': <Object>[]}),
            _ => null,
          };
        }
        final key = req.headers['Idempotency-Key'] ?? req.headers['idempotency-key'];
        sent.add('${req.method} $p${key != null ? ' (once)' : ''}');
        if (p == '/v1/supplier-prices/L1/order') bodies.add(req.body);
        if (p == '/v1/stock/suppliers') {
          // Made from the link alone: no number.
          expect(jsonDecode(req.body), {'name': 'Bayo Rice Mills', 'link_id': 'L1'});
          return ok({'supplier': {'id': 'S1'}});
        }
        if (p == '/v1/stock/items') return ok({'item': {'id': 'I1'}});
        if (p == '/v1/item-links/L1') return ok({'item_links': <Object>[]});
        if (p == '/v1/supplier-prices/L1/order') return ok({'purchase': {'id': 'P1', 'reference': 'PO-1'}});
        if (p == '/v1/stock/purchases/P1/send') await Future<void>.delayed(sendTakes);
        if (p == '/v1/stock/purchases/P1/send' && failing) {
          failing = false;
          return http.Response(jsonEncode({'error': 'Something went wrong'}), 500, headers: {'content-type': 'application/json'});
        }
        if (p == '/v1/stock/purchases/P1/send' && refused != null) return http.Response(jsonEncode(refused), 409, headers: {'content-type': 'application/json'});
        return ok({});
      }),
      now: () => f.at,
    )..load();
    await t.pumpWidget(
      TaskiemApp(
        mode: TkMode.light,
        home: TkAppLook(child: TkOpen(child: OrderSheet(chats: chats, link: 'L1', business: 'Bayo Rice Mills', browse: browse, start: start, onSent: onSent))),
      ),
    );
    await settle(t);
    return sent;
  }

  testWidgets('above the limit it waits for someone else; refused, it says why', (t) async {
    Future<void> place(Map<String, String> refused) async {
      await t.pumpWidget(const SizedBox());
      await open(t, refused: refused, start: const OrderStart(qty: {'beans': 3}, review: true));
      await t.tap(find.bySemanticsLabel('Place order'));
      await settle(t);
    }

    await place({'error': 'P-1 is above your limit of ₦50,000, and you drafted it', 'code': 'second_approval'});
    expect(find.text('PO-1 is drafted: it is above your limit, so someone else sends it'), findsOneWidget);
    await t.pump(const Duration(seconds: 2));
    await t.pumpAndSettle();
    await place({'error': 'They are not taking orders right now.'});
    expect(find.textContaining('They are not taking orders right now'), findsOneWidget);
    expect(find.textContaining('is drafted'), findsNothing);
    await t.pump(const Duration(seconds: 2));
    await t.pumpAndSettle();
  });

  testWidgets('pick, review, place: each step once though tried twice', (t) async {
    final sent = await open(t, failSend: true);
    expect(find.text('Order from Bayo Rice Mills'), findsOneWidget);
    expect(find.text('Your prices · as they share them'), findsOneWidget);
    expect(find.text('Nothing yet'), findsOneWidget);
    // + goes to the minimum, 2 bags.
    await t.tap(find.bySemanticsLabel('One more Ofada rice'));
    await t.pump();
    expect(find.text('1 item in your order'), findsOneWidget);
    expect(find.text('₦90,000'), findsOneWidget);
    // Not available: no +.
    expect(find.bySemanticsLabel('One more Ijebu gari'), findsNothing);

    await t.tap(find.bySemanticsLabel('Review order'));
    await settle(t);
    expect(find.text('Review your order'), findsOneWidget);
    expect(find.text('Bayo Rice Mills becomes one of your suppliers with this order. Orders and bills from them are kept with your other suppliers.'), findsOneWidget);
    expect(find.textContaining('phone number'), findsNothing, reason: 'a linked business needs no number');
    // The question (§6): never ordered before, asked; Ofada rice is a
    // stock item's name? No: just recorded, labelled by hand.
    expect(find.text('How should we treat it?'), findsOneWidget);
    // The server's first suggestion for the name is pre-selected (H2
    // g-label-pre): Packaging, the business's own.
    expect(find.text('Packaging'), findsOneWidget);
    await looks(t, 'order-from-review');
    await t.tap(find.bySemanticsLabel(RegExp('^Keep track of it: Ofada rice')));
    await t.pump();
    await t.tap(find.bySemanticsLabel(RegExp('^Label for Ofada rice')));
    await settle(t);
    await t.tap(find.text('Packaging').last);
    await settle(t);
    await t.tap(find.bySemanticsLabel('Place order'));
    await settle(t);
    // The send failed: tried again, the supplier, item and order are not made twice.
    expect(find.text('Something went wrong'), findsOneWidget);
    await t.tap(find.bySemanticsLabel('Place order'));
    await settle(t);
    expect(sent, [
      'POST /v1/stock/suppliers (once)',
      'POST /v1/supplier-prices/L1/order (once)',
      'POST /v1/stock/purchases/P1/send',
      'POST /v1/stock/purchases/P1/send',
    ]);
    expect(bodies.single, '{"lines":[{"seller_item_id":"rice","quantity":2,"treatment":"track","label_id":"lb-pack"}],"note":""}');
    expect(find.text('Order sent to Bayo Rice Mills: ₦90,000'), findsOneWidget);
    await t.pump(const Duration(seconds: 2));
    await t.pumpAndSettle();
  });

  testWidgets('an alert’s Reorder: the low item in the bag at its number', (t) async {
    await open(t, start: const OrderStart(qty: {'rice': 4}));
    expect(find.text('1 item in your order'), findsOneWidget);
    expect(find.text('₦180,000'), findsOneWidget);
  });

  testWidgets('an offer: under their price, said how far; a quote asked in the chat', (t) async {
    final sent = await open(t, start: const OrderStart(itemId: 'beans', offer: true));
    // Opened on its item: in the bag already.
    expect(find.text('1 item in your order'), findsOneWidget);
    await t.tap(find.bySemanticsLabel('Review order'));
    await settle(t);
    await t.enterText(find.bySemanticsLabel(RegExp('Your price for all of it')), '40k');
    await t.pump();
    expect(find.text('An offer is under their price, ₦30,000.'), findsOneWidget);
    await t.enterText(find.bySemanticsLabel(RegExp('Your price for all of it')), '27k');
    await t.pump();
    expect(find.text('10% off their price'), findsOneWidget);
    expect(find.bySemanticsLabel('Send offer'), findsOneWidget);
    // Or so much under it, in one tap.
    await t.tap(find.bySemanticsLabel('15% off'));
    await t.pump();
    expect(find.text('15% off their price'), findsOneWidget);
    await looks(t, 'order-from-offer');
    // Their price instead; then a quote.
    await t.tap(find.bySemanticsLabel('Pay their price instead'));
    await t.pump();
    await t.tap(find.bySemanticsLabel('Ask for a quote'));
    await settle(t);
    expect(sent, ['POST /v1/link-chats/L1/messages']);
    await t.pump(const Duration(seconds: 2));
    await t.pumpAndSettle();
  });

  testWidgets('looking around: their shop, no bag and no steppers', (t) async {
    await open(t, browse: true);
    expect(find.text("Bayo Rice Mills's shop"), findsOneWidget);
    expect(find.bySemanticsLabel('One more Ofada rice'), findsNothing);
    expect(find.bySemanticsLabel('Review order'), findsNothing);
    // A chip narrows it.
    await t.tap(find.bySemanticsLabel('Grains').first);
    await t.pump();
    expect(find.text('Ijebu gari'), findsNothing);
  });

  testWidgets('sizes: typed, the keyboard stays for the next digit; Same as last time fills the boxes', (t) async {
    await open(
      t,
      purchases: [
        {
          'id': 'P0',
          'reference': 'PO-0001',
          'link_id': 'L1',
          'status': 'received',
          'seller_status': 'delivered',
          'created_at': '2026-11-01T00:00:00Z',
          'lines': [
            {'item': 'Jute sack – L', 'quantity': 4},
          ],
        },
      ],
    );
    await t.tap(find.bySemanticsLabel('Choose sizes of Jute sack'));
    await t.pumpAndSettle();
    final s = find.bySemanticsLabel(RegExp(r'^S: how many'));
    await t.tap(s, warnIfMissed: false);
    await t.pump();
    t.testTextInput.enterText('1');
    await t.pump();
    // Still the box being typed in, after the bag changed with it.
    final focused = FocusManager.instance.primaryFocus;
    t.testTextInput.enterText('12');
    await t.pump();
    expect(FocusManager.instance.primaryFocus, same(focused));
    await looks(t, 'order-from-sizes');
    // On a sheet of their own: in the order once added.
    await t.tap(find.bySemanticsLabel(RegExp('^Add 12 sacks')));
    await t.pumpAndSettle();
    expect(find.text('12 sacks in 1 size or colour'), findsOneWidget);
    // Taken off again, and filled from the last order: L's box says 4.
    await t.tap(find.bySemanticsLabel('Choose sizes of Jute sack'));
    await t.pumpAndSettle();
    await t.tap(s, warnIfMissed: false);
    await t.pump();
    t.testTextInput.enterText('');
    await t.pump();
    await t.tap(find.bySemanticsLabel('Take it off the order'));
    await t.pumpAndSettle();
    expect(find.text('Nothing yet'), findsOneWidget);
    await looks(t, 'order-from');
    await t.tap(find.bySemanticsLabel('Add the same as last time'));
    await t.pump();
    expect(find.text('4 sacks in 1 size or colour'), findsOneWidget);
    await t.tap(find.bySemanticsLabel('Choose sizes of Jute sack'));
    await t.pumpAndSettle();
    expect(find.text('4'), findsWidgets);
  });

  testWidgets('a remembered item asks nothing', (t) async {
    await open(t, start: const OrderStart(itemId: 'beans'));
    await t.tap(find.bySemanticsLabel('Review order'));
    await settle(t);
    expect(find.text('How should we treat it?'), findsNothing);
    expect(find.text('Add to stock, into Rice · Packaging'), findsOneWidget);
    await t.tap(find.bySemanticsLabel('Place order'));
    await settle(t);
    expect(bodies.single, '{"lines":[{"seller_item_id":"beans","quantity":1}],"note":""}', reason: 'as remembered: nothing said');
    await t.pump(const Duration(seconds: 2));
    await t.pumpAndSettle();
  });

  testWidgets('a remembered item changed for this order, and remembered for next time', (t) async {
    final sent = await open(t, start: const OrderStart(itemId: 'beans'));
    await t.tap(find.bySemanticsLabel('Review order'));
    await settle(t);
    await t.tap(find.bySemanticsLabel('Change how Oloyin beans is treated'));
    await t.pump();
    await t.tap(find.bySemanticsLabel(RegExp('^Just record it: Oloyin beans')));
    await t.pump();
    await t.tap(find.bySemanticsLabel('Remember for next time').last);
    await t.pump();
    await t.tap(find.bySemanticsLabel('Place order'));
    await settle(t);
    expect(bodies.single, '{"lines":[{"seller_item_id":"beans","quantity":1,"treatment":"record","label_id":"lb-pack"}],"note":""}');
    expect(sent, contains('PUT /v1/item-links/L1'));
    await t.pump(const Duration(seconds: 2));
    await t.pumpAndSettle();
  });

  testWidgets('closed while the order is sending: it is still said it was sent', (t) async {
    final said = <String>[];
    await open(t, start: const OrderStart(itemId: 'beans'), onSent: said.add, sendTakes: const Duration(milliseconds: 300));
    await t.tap(find.bySemanticsLabel('Review order'));
    await settle(t);
    await t.tap(find.bySemanticsLabel('Place order'));
    await t.pump();
    // The sheet goes before the answer.
    await t.pumpWidget(const SizedBox());
    for (var i = 0; i < 10; i++) {
      await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 30)));
      await t.pump(const Duration(milliseconds: 100));
    }
    expect(said, ['Order sent to Bayo Rice Mills: ₦30,000']);
    expect(t.takeException(), isNull);
  });
}
