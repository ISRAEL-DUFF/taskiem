// Orders from customers' messages (M7 part C; web CustomerOrders.tsx,
// lib/customerorders.ts): the card's words, and what each answer sends.

import 'dart:convert';

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:taskiem/chat/chats.dart';
import 'package:taskiem/chat/customer.dart' show CustomerData, CustomerScreen;
import 'package:taskiem/chat/customer_orders.dart';
import 'package:taskiem/chat/words.dart' show CardTone;
import 'package:taskiem/kit/paper_sheet.dart' show TkPaperSheet;
import 'package:taskiem/main.dart';
import 'package:taskiem/theme/look.dart';
import 'package:taskiem/theme/theme.dart';

import 'guidelines.dart';
import 'looks.dart';
import 'support.dart';

Map<String, dynamic> _draft({String status = 'open', int questions = 1, bool ready = false, Map<String, dynamic> more = const {}}) => {
  'id': 'OD1',
  'chat_id': 'C1',
  'status': status,
  'by_reader': true,
  'version': 3,
  'questions': questions,
  'ready': ready,
  'waits': ready ? null : 'Answer the questions first.',
  'fulfilment': 'delivery',
  'address': '4 Herbert Macaulay',
  'delivery_kobo': 100000,
  'items_kobo': 1000000,
  'total_kobo': 1100000,
  'when': 'tomorrow',
  'created_at': '2026-11-12T10:00:00Z',
  'updated_at': '2026-11-12T10:00:00Z',
  'lines': [
    {'id': 'L1', 'said': 'jollof x2', 'item_id': 'jr', 'name': 'Jollof rice', 'quantity': 2, 'price_kobo': 500000},
    {'id': 'L2', 'said': 'drink', 'ask': {'kind': 'which', 'text': 'Which drink?', 'choices': [{'item_id': 'ch', 'name': 'Chapman', 'price_kobo': 150000}, {'item_id': 'co', 'name': 'Coke'}]}},
    {'id': 'L3', 'said': 'small chops'},
    {'id': 'L4', 'said': 'moi moi', 'ask': {'kind': 'how_many', 'text': 'How many moi moi?'}},
  ],
  ...more,
};

/// Nothing left to answer.
const _all = [
  {'id': 'L1', 'said': 'jollof x2', 'item_id': 'jr', 'name': 'Jollof rice', 'quantity': 2, 'price_kobo': 500000},
];

void main() {
  setUpAll(loadFonts);

  test('the card’s words, as customerorders.ts says them', () {
    expect(orderPill(_draft()), (word: '1 question', tone: CardTone.warn));
    expect(orderPill(_draft(questions: 0, ready: true)).word, 'Ready to confirm');
    expect(orderPill(_draft(questions: 0)).word, 'Needs you');
    expect(orderPill(_draft(status: 'confirmed', more: {'order_status': 'expired'})), (word: 'Not paid in time', tone: CardTone.danger));
    expect(payChoices({'fulfilment': 'pickup'}, true), ['transfer', 'later']);
    expect(payChoices({'fulfilment': 'delivery'}, false), ['on_delivery', 'later']);
    expect(payNow({'fulfilment': 'pickup', 'pay': 'on_delivery'}, false), 'later');
    expect(lineWords({'item_id': 'x', 'name': 'Jollof', 'quantity': 2}), '2 × Jollof');
    expect(lineWords({'said': 'small chops'}), '“small chops”');
    expect(lineKobo({'item_id': 'x', 'quantity': 2, 'price_kobo': 500}), 1000);
    expect(lineNote({'said': 'x'}), 'Not in your products yet.');
    expect(lineNote({'item_id': 'x', 'out': true, 'left': 2}), 'Only 2 left.');
    expect(workingOn([_draft(status: 'confirmed'), _draft(status: 'asked')])?['status'], 'asked');
    expect(newProductName('3 crates of malt'), 'Malt');
    expect(newProductName('a pack of puff puff'), 'Puff puff');
    expect(newProductName('Malt'), 'Malt');
    expect(newProductName(null), '');
    // How many is said once: a number after it is the name's.
    expect(newProductName('3 crates of 33 export'), '33 export');
    // A price as the server reads money, or why not.
    expect(priceKobo('1,500'), 150000);
    expect(priceKobo('1.5k'), 150000);
    expect(priceKobo('₦1,500.50'), 150050);
    expect(priceKobo(''), null);
    expect(priceKobo('abc'), -1);
    expect(priceProblem('abc'), 'Type the price in naira, like 1500, 1,500 or 1.5k.');
    expect(priceProblem('1,500'), '');
    // A comma before one or two digits and k or m is a decimal point.
    expect(priceKobo('1,5k'), 150000);
    expect(priceKobo('1,50'), -1);
    // More than the server takes is said here, not refused there.
    expect(priceProblem('10m'), '');
    expect(priceProblem('99999999999999m'), 'A price is at most ₦10,000,000.');
    // What they asked for in their own unit.
    expect(askedFor({'asked_for': '2 cartons'}), 'Asked for 2 cartons');
    expect(askedFor({'said_unit': 'crates', 'said_quantity': 3}), 'Asked for 3 crates');
    expect(askedFor({'quantity': 2}), '');
  });

  Future<List<String>> open(
    WidgetTester t,
    List<Map<String, dynamic>> orders, {
    bool canSend = true,
    String? name,
    Map<String, Object?> confirm = const {},
    Future<http.Response?> Function(http.Request req, List<Map<String, dynamic>> orders)? also,
    List<Map<String, dynamic>> shops = const [],
    TkMode mode = TkMode.light,
    ValueNotifier<int>? reload,
    List<Map<String, dynamic>>? items,
  }) async {
    await t.pumpWidget(const SizedBox());
    t.view.physicalSize = const Size(390, 2400);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
    final f = Fixture('chats');
    final sent = <String>[];
    http.Response ok(Object body) => http.Response(jsonEncode(body), 200, headers: {'content-type': 'application/json'});
    final chats = ChatsData(
      f.auth(also: (req) async {
        final p = req.url.path;
        final own = await also?.call(req, orders);
        if (own != null) {
          if (req.method != 'GET') sent.add('${req.method} $p ${req.body}');
          return own;
        }
        if (req.method == 'GET' && p == '/v1/customer-chats/C1/orders') {
          return ok({
            'orders': orders,
            'zones': [
              {'name': 'Yaba', 'fee_kobo': 100000},
              {'name': 'Lekki', 'fee_kobo': 250000},
            ],
            'pay_page': true,
            'items': items ?? [
              {'id': 'jr', 'name': 'Jollof rice', 'price_kobo': 500000},
              {'id': 'sc', 'name': 'Small chops', 'price_kobo': 300000},
            ],
            if (shops.isNotEmpty) 'pickup_places': shops,
          });
        }
        if (req.method == 'GET') return null;
        sent.add('${req.method} $p ${req.body}');
        return ok(p.endsWith('/confirm') ? confirm : {});
      }),
      now: () => f.at,
    );
    await t.pumpWidget(
      TaskiemApp(
        mode: mode,
        home: ColoredBox(
          color: mode == TkMode.dark ? const Color(0xFF0B0D0C) : const Color(0xFFFFFFFF),
          child: SafeArea(
            child: SingleChildScrollView(child: CustomerOrders(auth: chats.auth, chatId: 'C1', canSend: canSend, name: name, follow: false, reload: reload)),
          ),
        ),
      ),
    );
    await settle(t);
    return sent;
  }

  testWidgets('the order read from their message: each answer sent on the version shown', (t) async {
    final sent = await open(t, [_draft()]);
    expect(find.text('Order from their message'), findsOneWidget);
    expect(find.textContaining('₦11,000 · 4 items', findRichText: true), findsOneWidget);
    // One question at a time, on the small slip; Next goes round them.
    expect(find.text('They wrote “drink”'), findsOneWidget);
    expect(find.text('Which drink?'), findsOneWidget);
    expect(find.text('Not in your products yet.'), findsNothing);
    await t.tap(find.bySemanticsLabel('Next question'));
    await settle(t);
    expect(find.text('They wrote “small chops”'), findsOneWidget);
    expect(find.text('Not in your products yet.'), findsOneWidget);
    expect(find.text('Which drink?'), findsNothing);
    await t.tap(find.bySemanticsLabel('Next question'));
    await settle(t);
    // Written here, and there in the whole order.
    await t.enterText(find.descendant(of: find.bySemanticsLabel('How many moi moi'), matching: find.byType(EditableText)), '3');
    await t.tap(find.bySemanticsLabel('Next question'));
    await settle(t);
    // Answered: a choice, an item picked, how many, one more.
    await t.tap(find.bySemanticsLabel('Chapman  ₦1,500'));
    await settle(t);
    expect(sent.last, 'PUT /v1/order-drafts/OD1 {"version":3,"op":"choose","line":1,"item_id":"ch"}');
    await see(t);
    expect(on(find.text('4 items · ₦11,000')), findsOneWidget);
    expect(on(find.text('They wrote “jollof x2”')), findsOneWidget);
    expect(on(find.text('tomorrow')), findsOneWidget);
    await t.tap(find.bySemanticsLabel('The item for “small chops”'));
    await t.pumpAndSettle();
    expect(find.text('Which item is it?'), findsOneWidget);
    expect(find.text('They wrote “small chops”'), findsOneWidget);
    t.view.physicalSize = const Size(390, 844);
    await t.pumpAndSettle();
    await looks(t, 'order-pick-item');
    t.view.physicalSize = const Size(390, 2400);
    await t.pumpAndSettle();
    await t.tap(find.bySemanticsLabel('Small chops, ₦3,000'));
    await settle(t);
    expect(sent.last, 'PUT /v1/order-drafts/OD1 {"version":3,"op":"choose","line":2,"item_id":"sc"}');
    expect(on(find.text('3')), findsOneWidget, reason: 'as written on the small slip');
    await t.tap(on(find.bySemanticsLabel('Set how many moi moi')));
    await settle(t);
    expect(sent.last, 'PUT /v1/order-drafts/OD1 {"version":3,"op":"quantity","line":3,"quantity":3}');
    await t.tap(find.bySemanticsLabel('One more Jollof rice'));
    await settle(t);
    expect(sent.last, 'PUT /v1/order-drafts/OD1 {"version":3,"op":"quantity","line":0,"quantity":3}');
    await t.tap(find.bySemanticsLabel('Remove small chops'));
    await settle(t);
    expect(sent.last, 'PUT /v1/order-drafts/OD1 {"version":3,"op":"remove","line":2}');
    // Where it goes, and how they pay.
    await t.tap(find.bySemanticsLabel('Delivery area: none picked'));
    await t.pumpAndSettle();
    await t.tap(find.bySemanticsLabel('Lekki, ₦2,500'));
    await settle(t);
    expect(sent.last, 'PUT /v1/order-drafts/OD1 {"version":3,"op":"details","zone":"Lekki","delivery_kobo":250000}');
    await t.ensureVisible(find.text('They pay when it arrives'));
    await t.pumpAndSettle();
    await t.tap(find.text('They pay when it arrives'));
    await settle(t);
    expect(sent.last, 'PUT /v1/order-drafts/OD1 {"version":3,"op":"details","pay":"on_delivery"}');
    // Not ready: Confirm waits, and says why; Ask them sends the questions.
    expect(on(find.text('Answer the questions first.')), findsOneWidget);
    await t.tap(on(find.bySemanticsLabel('Ask them')));
    await settle(t);
    expect(sent.last, 'POST /v1/order-drafts/OD1/ask {"version":3}');
    expect(find.byType(TkPaperSheet), findsNothing, reason: 'asked: back to the chat');
    await t.pump(const Duration(seconds: 5));
  });

  testWidgets('a line not in the catalogue: added as a product, or not sold here', (t) async {
    final sent = await open(t, [
      _draft(more: {'not_sold': ['2 bottles of zobo']}),
    ]);
    await t.tap(find.bySemanticsLabel('Next question'));
    await settle(t);
    await t.tap(find.bySemanticsLabel('Add “small chops” to your products'));
    await t.pumpAndSettle();
    // The name from their words; Add waits for a price.
    expect(find.text('Small chops'), findsWidgets);
    await t.enterText(find.descendant(of: find.bySemanticsLabel(RegExp('^Price for one, ₦')), matching: find.byType(EditableText)), '3000');
    await t.pump();
    await t.pumpAndSettle();
    await t.tap(find.bySemanticsLabel('Add Small chops to your products'));
    await settle(t);
    expect(sent.last, 'PUT /v1/order-drafts/OD1 {"version":3,"op":"new_product","line":2,"name":"Small chops","price_kobo":300000}');
    await see(t);
    expect(find.text('Not sold here, they will be told: 2 bottles of zobo'), findsOneWidget);
    await t.tap(on(find.bySemanticsLabel('We don’t sell “small chops”: take it off and tell them')));
    await settle(t);
    expect(sent.last, 'PUT /v1/order-drafts/OD1 {"version":3,"op":"not_sold","line":2}');
    await t.pump(const Duration(seconds: 5));
  });

  testWidgets('sent to them to confirm: their yes confirms it; changed since, said with Send again', (t) async {
    final asked = _draft(status: 'asked', questions: 0, ready: true, more: {'to_confirm': true, 'note': 'Ring at the gate'});
    expect(sentState(asked, 'Bola'), (changed: false, words: 'Sent to Bola. Their yes confirms it'));
    expect(sentState(_draft(status: 'asked'), 'Bola'), isNull, reason: 'questions asked, not the order');
    expect(saidWords(asked), 'tomorrow · Note: Ring at the gate');
    var sent = await open(t, [asked], name: 'Bola');
    expect(find.text('Sent to Bola. Their yes confirms it'), findsOneWidget);
    expect(find.text('Waiting for them'), findsOneWidget);
    expect(find.bySemanticsLabel('Send again'), findsNothing);
    await see(t);
    expect(on(find.text('tomorrow')), findsOneWidget);
    expect(on(find.text('Note: Ring at the gate')), findsOneWidget);
    expect(on(find.text('Sent to Bola. Their yes confirms it')), findsOneWidget);

    final changed = {...asked, 'changed_since_sent': true};
    expect(orderPill(changed), (word: 'Changed', tone: CardTone.warn));
    sent = await open(t, [changed], name: 'Bola');
    final words = find.text('Changed since you sent it');
    expect(words, findsOneWidget);
    expect(t.widget<Text>(words).style?.color, TkLook.of(t.element(words)).orangeInk);
    await t.tap(find.bySemanticsLabel('Send again'));
    await settle(t);
    expect(sent.last, 'POST /v1/order-drafts/OD1/ask {"version":3}');
  });

  testWidgets('ready: confirmed; a send that failed said, and sent again', (t) async {
    final sent = await open(t, [_draft(questions: 0, ready: true)], confirm: {'told': false, 'told_error': 'Outside the 24 hours'});
    await t.tap(find.bySemanticsLabel('Confirm'));
    await settle(t);
    await t.tap(find.text('Confirm it'));
    await settle(t);
    expect(sent.last, 'POST /v1/order-drafts/OD1/confirm {"version":3}');
    await t.pump(const Duration(seconds: 5));
  });

  testWidgets('sent to them to confirm the first time; a note saved; Drop asked first', (t) async {
    final sent = await open(t, [_draft(questions: 0, ready: true, more: {'lines': _all})]);
    expect(find.text('Send to confirm'), findsNothing, reason: 'on the whole order, not the small slip');
    await see(t);
    await t.enterText(find.descendant(of: find.bySemanticsLabel(RegExp('^Note, they see it on the order')), matching: find.byType(EditableText)), 'Ring at the gate');
    await t.pumpAndSettle();
    await t.tap(find.bySemanticsLabel('Save the note'));
    await settle(t);
    expect(sent.last, 'PUT /v1/order-drafts/OD1 {"version":3,"op":"details","note":"Ring at the gate"}');
    await t.tap(on(find.bySemanticsLabel('Drop')));
    await settle(t);
    await t.tap(find.text('Keep it'));
    await settle(t);
    expect(sent.where((x) => x.contains('/drop')), isEmpty);
    await t.tap(on(find.bySemanticsLabel('Send to them to confirm')));
    await settle(t);
    expect(sent.last, 'POST /v1/order-drafts/OD1/ask {"version":3}');
    await t.pump(const Duration(seconds: 5));
  });

  testWidgets('an item with choices: those it has said, changed on their sheet', (t) async {
    final sent = await open(t, [
      _draft(questions: 0, ready: true, more: {
        'lines': [
          {'id': 'l1', 'item_id': 'sc', 'name': 'Shawarma', 'quantity': 1, 'price_kobo': 350000, 'picks': [[0], <int>[]], 'options': [{'name': 'Size', 'choice': 'Regular', 'price_kobo': 0}]},
        ],
      }),
    ], items: [
      {'id': 'sc', 'name': 'Shawarma', 'price_kobo': 350000, 'options': [
        {'name': 'Size', 'choices': [{'name': 'Regular', 'price_kobo': 0}, {'name': 'Large', 'price_kobo': 100000}]},
        {'name': 'Extras', 'any': true, 'choices': [{'name': 'Extra beef', 'price_kobo': 50000}]},
      ]},
    ]);
    await see(t);
    expect(on(find.text('Regular')), findsOneWidget);
    await t.tap(find.bySemanticsLabel('Change the choices of Shawarma'));
    await settle(t);
    await t.tap(find.text('Large').last);
    await t.pumpAndSettle();
    await t.tap(find.text('Extra beef').last);
    await t.pumpAndSettle();
    await t.tap(find.text('Save').last);
    await settle(t);
    expect(sent.last, 'PUT /v1/order-drafts/OD1 {"version":3,"op":"options","line":0,"options":[[1],[0]]}');
    await t.pump(const Duration(seconds: 5));
  });

  final shops = [
    {'id': 'p1', 'name': 'Lekki shop', 'address': '4 Admiralty Way'},
    {'id': 'p2', 'name': 'Ikeja branch', 'address': '12 Allen Avenue'},
  ];

  testWidgets('picked up, two pickup places: Pick up from saved on the order; Confirm asks for one first and sends it', (t) async {
    final sent = await open(t, [_draft(questions: 0, ready: true, more: {'lines': _all, 'fulfilment': 'pickup'})], shops: shops);
    expect(find.text('They pick it up'), findsOneWidget);
    await see(t);
    expect(find.text('Pick up from'), findsOneWidget);
    await t.tap(find.bySemanticsLabel('Pick up from: none picked'));
    await settle(t);
    await t.tap(find.bySemanticsLabel('Lekki shop, 4 Admiralty Way'));
    await settle(t);
    expect(sent.last, 'PUT /v1/order-drafts/OD1 {"version":3,"op":"details","pickup_place_id":"p1"}');
    // None on the order (the stand-in kept none): Confirm asks which first.
    await t.tap(on(find.bySemanticsLabel('Confirm')));
    await settle(t);
    expect(find.text('Where will they pick it up?'), findsOneWidget);
    expect(sent.where((x) => x.contains('/confirm')), isEmpty);
    t.view.physicalSize = const Size(390, 844);
    await t.pumpAndSettle();
    await looks(t, 'order-pick-shop');
    t.view.physicalSize = const Size(390, 2400);
    await t.pumpAndSettle();
    await t.tap(find.bySemanticsLabel('Ikeja branch, 12 Allen Avenue'));
    await settle(t);
    await t.tap(find.text('Confirm it'));
    await settle(t);
    expect(sent.last, 'POST /v1/order-drafts/OD1/confirm {"version":3,"pickup_place_id":"p2"}');
    await t.pump(const Duration(seconds: 5));
  });

  for (final mode in [TkMode.light, TkMode.dark]) {
    testWidgets('the pickup shop on the order card (${mode.name})', (t) async {
      await open(t, [_draft(questions: 0, ready: true, more: {'lines': _all, 'fulfilment': 'pickup', 'pickup_place_id': 'p2', 'pickup_place': 'Ikeja branch'})], shops: shops, mode: mode);
      await see(t);
      await snap(t, 'chat-order-pickup-${mode.name}');
      expect(find.bySemanticsLabel('Pick up from: Ikeja branch'), findsOneWidget);
    });
  }

  testWidgets('picked up, the shop on the order already: Confirm sends it without asking; one pickup place: nothing asked', (t) async {
    final sent = await open(t, [_draft(questions: 0, ready: true, more: {'lines': _all, 'fulfilment': 'pickup', 'pickup_place_id': 'p2', 'pickup_place': 'Ikeja branch'})], shops: shops);
    expect(find.text('They pick it up · Ikeja branch'), findsOneWidget);
    await t.tap(find.bySemanticsLabel('Confirm'));
    await settle(t);
    await t.tap(find.text('Confirm it'));
    await settle(t);
    expect(sent.last, 'POST /v1/order-drafts/OD1/confirm {"version":3,"pickup_place_id":"p2"}');
    await t.pump(const Duration(seconds: 5));
    final one = await open(t, [_draft(questions: 0, ready: true, more: {'lines': _all, 'fulfilment': 'pickup'})], shops: shops.take(1).toList());
    await see(t);
    expect(find.text('Pick up from'), findsNothing);
    await t.tap(on(find.bySemanticsLabel('Confirm')));
    await settle(t);
    await t.tap(find.text('Confirm it'));
    await settle(t);
    expect(one.last, 'POST /v1/order-drafts/OD1/confirm {"version":3}');
    await t.pump(const Duration(seconds: 5));
  });

  testWidgets('nothing being worked on: Start an order, a confirmed order not kept over the box', (t) async {
    final sent = await open(t, [_draft(status: 'confirmed', more: {'reference': 'OR-1', 'order_status': 'paid'})]);
    expect(find.text('Order OR-1'), findsNothing);
    expect(find.text('Paid'), findsNothing);
    await t.tap(find.bySemanticsLabel('Start an order'));
    await settle(t);
    expect(sent.single, 'POST /v1/customer-chats/C1/orders {}');
  });

  testWidgets('a customer who sent STOP: no Start an order', (t) async {
    await open(t, const [], canSend: false);
    expect(find.bySemanticsLabel('Start an order'), findsNothing);
  });

  http.Response json(Object body, [int status = 200]) => http.Response(jsonEncode(body), status, headers: {'content-type': 'application/json'});

  testWidgets('an address typed and not saved stays when an area is picked', (t) async {
    final orders = [_draft()];
    await open(
      t,
      orders,
      also: (req, list) async {
        if (req.method == 'PUT') {
          final b = jsonDecode(req.body) as Map;
          list[0] = {...list[0], if (b['zone'] != null) 'zone': b['zone'], if (b['delivery_kobo'] != null) 'delivery_kobo': b['delivery_kobo']};
          return json({});
        }
        return null;
      },
    );
    await see(t);
    await t.enterText(find.descendant(of: find.bySemanticsLabel(RegExp('^Deliver to')), matching: find.byType(EditableText)), '9 Broad Street');
    await t.pump();
    await t.tap(find.bySemanticsLabel('Delivery area: none picked'));
    await t.pumpAndSettle();
    await t.tap(find.bySemanticsLabel('Lekki, ₦2,500'));
    await settle(t);
    expect(find.text('9 Broad Street'), findsOneWidget, reason: 'typed, not saved: kept');
    expect(find.text('2,500'), findsOneWidget, reason: 'the fee saved: shown');
  });

  testWidgets('the address and a fee typed “1,500” saved; not money said', (t) async {
    final sent = await open(t, [_draft()]);
    await see(t);
    final fee = find.descendant(of: find.bySemanticsLabel(RegExp('^Delivery fee')), matching: find.byType(EditableText));
    await t.enterText(fee, 'abc');
    await t.pump();
    expect(find.text('Enter an amount, like 1500.'), findsOneWidget);
    await t.enterText(fee, '1,500');
    await t.enterText(find.descendant(of: find.bySemanticsLabel(RegExp('^Deliver to')), matching: find.byType(EditableText)), '9 Broad Street');
    await t.pump();
    await t.tap(find.bySemanticsLabel('Save the address and fee'));
    await settle(t);
    expect(sent.last, 'PUT /v1/order-drafts/OD1 {"version":3,"op":"details","address":"9 Broad Street","delivery_kobo":150000}');
  });

  testWidgets('an item picked after the order changed goes with the version it was asked on', (t) async {
    final orders = [_draft()];
    final reload = ValueNotifier(0);
    addTearDown(reload.dispose);
    final sent = await open(t, orders, reload: reload);
    await see(t);
    await t.tap(find.bySemanticsLabel('The item for “small chops”'));
    await t.pumpAndSettle();
    // Read again under the list, a line added above it.
    orders[0] = {..._draft(), 'version': 4};
    reload.value++;
    await settle(t);
    await t.tap(find.bySemanticsLabel('Small chops, ₦3,000'));
    await settle(t);
    expect(sent.last, 'PUT /v1/order-drafts/OD1 {"version":3,"op":"choose","line":2,"item_id":"sc"}');
  });

  testWidgets('a fee typed and not saved is saved before the order is confirmed; one that is not money stops it', (t) async {
    final sent = await open(t, [_draft(questions: 0, ready: true, more: {'lines': _all})]);
    await see(t);
    final fee = find.descendant(of: find.bySemanticsLabel(RegExp('^Delivery fee')), matching: find.byType(EditableText));
    await t.enterText(fee, 'abc');
    await t.pump();
    await t.tap(on(find.bySemanticsLabel('Confirm')));
    await settle(t);
    await t.tap(find.text('Confirm it'));
    await settle(t);
    expect(sent, isEmpty);
    await t.enterText(fee, '1,500');
    await t.pump();
    await t.tap(on(find.bySemanticsLabel('Confirm')));
    await settle(t);
    await t.tap(find.text('Confirm it'));
    await settle(t);
    expect(sent.first, allOf(startsWith('PUT /v1/order-drafts/OD1 '), contains('"op":"details"'), contains('"delivery_kobo":150000')));
    expect(sent.last, startsWith('POST /v1/order-drafts/OD1/confirm '));
    await t.pump(const Duration(seconds: 5));
  });

  testWidgets('paid at the door, then picked up: the choice it still offers shows chosen', (t) async {
    final orders = [_draft(more: {'pay': 'on_delivery'})];
    await open(
      t,
      orders,
      also: (req, list) async {
        if (req.method == 'PUT') {
          final b = jsonDecode(req.body) as Map;
          if (b['fulfilment'] != null) list[0] = {...list[0], 'fulfilment': b['fulfilment']};
          return json({});
        }
        return null;
      },
    );
    await see(t);
    await t.tap(on(find.text('They pick it up')));
    await settle(t);
    final h = t.ensureSemantics();
    // With a pay page, the first it offers (customerorders.ts payNow).
    final now = t.getSemantics(on(find.bySemanticsLabel('They pay now, by bank transfer (we send them the page)')));
    expect(now.getSemanticsData().flagsCollection.isSelected.toString(), 'Tristate.isTrue');
    expect(find.text('They pay when it arrives'), findsNothing);
    h.dispose();
  });

  testWidgets('a change someone made since (409): the error, the choices back, read again', (t) async {
    var reads = 0;
    await open(
      t,
      [_draft()],
      also: (req, list) async {
        if (req.method == 'GET' && req.url.path.endsWith('/orders')) reads++;
        return req.method == 'PUT' ? json({'error': 'Someone changed this order. Look again.'}, 409) : null;
      },
    );
    final before = reads;
    await see(t);
    await t.tap(find.text('They pick it up'));
    await settle(t);
    expect(on(find.text('Someone changed this order. Look again.')), findsOneWidget);
    expect(reads, greaterThan(before));
    final h = t.ensureSemantics();
    // Put back as it was: Delivered still the one chosen.
    expect(t.getSemantics(on(find.bySemanticsLabel('Delivered'))).getSemanticsData().flagsCollection.isSelected.toString(), 'Tristate.isTrue');
    h.dispose();
  });

  testWidgets('Delivery area: the one on the order ticked', (t) async {
    await open(t, [_draft(more: {'zone': 'Yaba'})]);
    await see(t);
    await t.tap(find.bySemanticsLabel('Delivery area: Yaba'));
    await t.pumpAndSettle();
    expect(t.getSemantics(find.bySemanticsLabel('Yaba, ₦1,000')).flagsCollection.isSelected.toString(), 'Tristate.isTrue');
    expect(t.getSemantics(find.bySemanticsLabel('Lekki, ₦2,500')).flagsCollection.isSelected.toString(), 'Tristate.isFalse');
    t.view.physicalSize = const Size(390, 844);
    await t.pumpAndSettle();
    await looks(t, 'order-pick-area');
  });

  testWidgets('a price given, an item added, dropped', (t) async {
    final sent = await open(t, [
      _draft(more: {
        'lines': [
          {'id': 'L1', 'said': 'suya', 'item_id': 'sy', 'name': 'Suya', 'quantity': 1, 'no_price': true},
        ],
      }),
    ]);
    expect(find.text('No price in your catalogue: give one.'), findsOneWidget);
    await t.enterText(find.descendant(of: find.bySemanticsLabel('Price of Suya, in naira'), matching: find.byType(EditableText)), '2500');
    await t.pump();
    await t.tap(find.bySemanticsLabel('Set the price of Suya'));
    await settle(t);
    expect(sent.last, 'PUT /v1/order-drafts/OD1 {"version":3,"op":"price","line":0,"price_kobo":250000}');
    await see(t);
    await t.tap(find.bySemanticsLabel('Add an item'));
    await t.pumpAndSettle();
    await t.tap(find.bySemanticsLabel('Small chops, ₦3,000'));
    await settle(t);
    expect(sent.last, 'PUT /v1/order-drafts/OD1 {"version":3,"op":"add","item_id":"sc","quantity":1}');
    await t.tap(on(find.bySemanticsLabel('Drop')));
    await settle(t);
    await t.tap(find.text('Drop it'));
    await settle(t);
    expect(sent.last, 'POST /v1/order-drafts/OD1/drop {"version":3}');
    await t.pump(const Duration(seconds: 5));
  });

  testWidgets('confirmed but not sent to them: said, and sent again', (t) async {
    final orders = [_draft(questions: 0, ready: true)];
    final sent = await open(
      t,
      orders,
      confirm: {'told': false, 'told_error': 'Outside the 24 hours'},
      also: (req, list) async {
        if (req.method == 'POST' && req.url.path.endsWith('/confirm')) {
          list[0] = {...list[0], 'status': 'confirmed', 'reference': 'OR-9', 'order_status': 'accepted'};
          return json({'told': false, 'told_error': 'Outside the 24 hours'});
        }
        return null;
      },
    );
    await t.tap(find.bySemanticsLabel('Confirm'));
    await settle(t);
    await t.tap(find.text('Confirm it'));
    await settle(t);
    expect(find.text('Not sent to them: Outside the 24 hours'), findsOneWidget);
    await t.tap(find.bySemanticsLabel('Send it again'));
    await settle(t);
    expect(sent.last, 'POST /v1/order-drafts/OD1/tell {}');
    expect(find.text('Not sent to them: Outside the 24 hours'), findsNothing);
    expect(find.text('Order OR-9'), findsNothing, reason: 'it reached them: the slip goes');
    await t.pump(const Duration(seconds: 5));
  });

  testWidgets('Start an order refused: the server’s words', (t) async {
    await open(t, const [], also: (req, list) async => req.method == 'POST' ? json({'error': 'This customer asked not to get messages.'}, 409) : null);
    await t.tap(find.bySemanticsLabel('Start an order'));
    await settle(t);
    expect(find.text('This customer asked not to get messages.'), findsOneWidget);
  });

  testWidgets('the card has a name for a screen reader', (t) async {
    await open(t, [_draft()]);
    expect(find.bySemanticsLabel(RegExp(r'^Order from their message, 1 question')), findsOneWidget);
  });

  testWidgets('in the conversation on a small phone, large text, the keyboard up: nothing cut off', (t) async {
    final f = Fixture('customer-chidi');
    const chidi = '01a1caf1-bffd-7bf6-b932-a1e10d4b7bab';
    final chats = ChatsData(
      f.auth(also: (req) async => req.url.path == '/v1/customer-chats/$chidi/orders'
          ? json({'orders': [_draft()], 'zones': [{'name': 'Yaba', 'fee_kobo': 100000}], 'pay_page': true, 'items': [{'id': 'jr', 'name': 'Jollof rice'}]})
          : null),
      now: () => f.at,
    )..load();
    Widget screen() => TaskiemApp(mode: TkMode.light, home: CustomerScreen(data: CustomerData(chats, chidi, follow: false)));
    await expectLargeText(t, screen(), drive: settle);
    // The keyboard up: 280 px of the 640 taken.
    t.view.viewInsets = const FakeViewPadding(bottom: 280);
    addTearDown(t.view.resetViewInsets);
    await t.pumpAndSettle();
    await settle(t);
    await expectPressable(t);
  });

  testWidgets('at large text on a small phone: nothing cut off, all pressable', (t) async {
    final f = Fixture('chats');
    http.Response ok(Object body) => http.Response(jsonEncode(body), 200, headers: {'content-type': 'application/json'});
    final chats = ChatsData(
      f.auth(also: (req) async => req.url.path == '/v1/customer-chats/C1/orders'
          ? ok({'orders': [_draft()], 'zones': [{'name': 'Yaba', 'fee_kobo': 100000}], 'pay_page': true, 'items': [{'id': 'jr', 'name': 'Jollof rice'}]})
          : null),
      now: () => f.at,
    );
    await expectLargeText(
      t,
      TaskiemApp(
        mode: TkMode.dark,
        home: ColoredBox(color: const Color(0xFF000000), child: SafeArea(child: SingleChildScrollView(child: CustomerOrders(auth: chats.auth, chatId: 'C1', canSend: true, follow: false)))),
      ),
      drive: settle,
    );
  });
}

/// See the order: the whole of it, up over the chat.
Future<void> see(WidgetTester t) async {
  await t.tap(find.bySemanticsLabel('See the order'));
  await settle(t);
  await settle(t);
}

/// On the whole order, not on the small slip under it.
Finder on(Finder f) => find.descendant(of: find.byType(TkPaperSheet), matching: f);

Future<void> settle(WidgetTester t) async {
  for (var i = 0; i < 6; i++) {
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 30)));
    await t.pump();
  }
  await t.pump(const Duration(milliseconds: 400));
}
