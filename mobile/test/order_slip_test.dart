// The order read from a customer's message, on paper (docs/spec/
// mobile-app-look.md): how its small slip and the whole order look, and how
// they move on. What each answer sends: customer_orders_test.dart.

import 'dart:async';
import 'dart:convert';

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:taskiem/chat/chats.dart';
import 'package:taskiem/chat/customer.dart' show CustomerData, CustomerScreen;
import 'package:taskiem/chat/customer_orders.dart';
import 'package:taskiem/chat/thread.dart' show WallpaperBox;
import 'package:taskiem/kit/paper_sheet.dart' show TkPaperSheet;
import 'package:taskiem/main.dart';
import 'package:taskiem/theme/theme.dart';

import 'looks.dart';
import 'support.dart';

typedef _M = Map<String, dynamic>;
const _chidi = '01a1caf1-bffd-7bf6-b932-a1e10d4b7bab';

const _jollof = {'id': 'L1', 'said': '2 jollof', 'item_id': 'jr', 'name': 'Jollof rice', 'quantity': 2, 'price_kobo': 450000};
const _drinkAsked = {
  'id': 'L2',
  'said': 'a drink',
  'ask': {
    'kind': 'which',
    'text': 'Which drink?',
    'choices': [
      {'item_id': 'ch', 'name': 'Chapman', 'price_kobo': 150000},
      {'item_id': 'co', 'name': 'Coke', 'price_kobo': 70000},
    ],
  },
};
const _chops = {'id': 'L3', 'said': 'small chops'};
const _moiAsked = {'id': 'L4', 'said': 'moi moi', 'ask': {'kind': 'how_many', 'text': 'How many moi moi?'}};
const _drink = {'id': 'L2', 'said': 'a drink', 'item_id': 'ch', 'name': 'Chapman', 'quantity': 1, 'price_kobo': 150000};
const _moi = {'id': 'L4', 'said': 'moi moi', 'item_id': 'mm', 'name': 'Moi moi', 'quantity': 3, 'price_kobo': 80000, 'out': true, 'left': 2};
const _suya = {'id': 'L5', 'said': 'suya', 'item_id': 'sy', 'name': 'Suya', 'quantity': 1, 'no_price': true};
const _all = [_jollof, _drink, _moi];

_M _order({String status = 'open', int questions = 2, bool ready = false, String waits = 'Answer the questions first.', List<_M> lines = const [_jollof, _drinkAsked, _chops, _moiAsked], int items = 900000, _M more = const {}}) => {
  'id': 'OD1',
  'chat_id': _chidi,
  'status': status,
  'by_reader': true,
  'version': 3,
  'questions': questions,
  'ready': ready,
  'waits': ready ? null : waits,
  'fulfilment': 'delivery',
  'address': '12 Herbert Macaulay Way',
  'zone': 'Yaba',
  'delivery_kobo': 100000,
  'items_kobo': items,
  'total_kobo': items + (more['fulfilment'] == 'pickup' ? 0 : 100000),
  'when': 'Tomorrow, 1 pm',
  'note': '',
  'pay': 'on_delivery',
  'created_at': '2026-11-11T14:10:00Z',
  'updated_at': '2026-11-11T14:10:00Z',
  'lines': lines,
  ...more,
};

Future<void> _settle(WidgetTester t) async {
  for (var i = 0; i < 4; i++) {
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 20)));
    await t.pump(const Duration(milliseconds: 250));
  }
}

void main() {
  setUpAll(loadFonts);

  http.Response json(Object body) => http.Response.bytes(utf8.encode(jsonEncode(body)), 200, headers: {'content-type': 'application/json'});

  /// [orders] as the server has them: read again after every change.
  ChatsData chats(List<_M> orders, {bool shops = false, String? told, Future<void> Function(http.Request req)? change}) {
    final f = Fixture('customer-chidi');
    return ChatsData(
      f.auth(also: (req) async {
        final p = req.url.path;
        if (p.endsWith('/orders') && req.method == 'GET') {
          return json({
            'orders': orders,
            'pay_page': true,
            'zones': [
              {'name': 'Yaba', 'fee_kobo': 100000},
              {'name': 'Lekki', 'fee_kobo': 250000},
            ],
            'items': [
              {'id': 'jr', 'name': 'Jollof rice', 'price_kobo': 450000},
              {'id': 'ch', 'name': 'Chapman', 'price_kobo': 150000},
            ],
            if (shops)
              'pickup_places': [
                {'id': 'p1', 'name': 'Lekki shop', 'address': '4 Admiralty Way'},
                {'id': 'p2', 'name': 'Ikeja branch', 'address': '12 Allen Avenue'},
              ],
          });
        }
        if (p.startsWith('/v1/order-drafts/')) {
          await change?.call(req);
          return json({if (told != null) ...{'told': false, 'told_error': told}});
        }
        return null;
      }),
      now: () => f.at,
    );
  }

  /// The slip on the chat's wallpaper, the picture as tall as it is.
  Future<void> slip(WidgetTester t, List<_M> orders, {bool shops = false, String? told, Future<void> Function(http.Request req)? change}) async {
    t.view.devicePixelRatio = 1;
    t.view.physicalSize = const Size(390, 1500);
    addTearDown(t.view.reset);
    final auth = chats(orders, shops: shops, told: told, change: change).auth;
    final key = GlobalKey();
    await t.pumpWidget(const SizedBox());
    await t.pumpWidget(
      TaskiemApp(
        mode: TkMode.light,
        home: Builder(
          builder: (context) {
            final k = TkTheme.tokens(context);
            return WallpaperBox(
              ground: k.chatWallpaper,
              doodle: k.chatDoodle,
              child: Align(
                alignment: Alignment.topCenter,
                child: Padding(key: key, padding: const EdgeInsets.only(top: 12, bottom: 8), child: CustomerOrders(auth: auth, chatId: _chidi, canSend: true, name: 'Chidi', follow: false)),
              ),
            );
          },
        ),
      ),
    );
    await _settle(t);
    t.view.physicalSize = Size(390, t.getSize(find.byKey(key)).height.ceilToDouble());
    await _settle(t);
  }

  Future<void> see(WidgetTester t, double tall) async {
    t.view.physicalSize = Size(390, tall);
    await t.pump();
    await t.tap(find.bySemanticsLabel('See the order'));
    await _settle(t);
  }

  testWidgets('in the conversation: the message, and the order read from it', (t) async {
    t.view.devicePixelRatio = 1;
    t.view.physicalSize = const Size(390, 844);
    addTearDown(t.view.reset);
    final data = chats([_order(more: {'note': 'Call when you reach the gate'})]);
    unawaited(data.load());
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: CustomerScreen(data: CustomerData(data, _chidi, follow: false))));
    await _settle(t);
    await looks(t, 'order-slip-chat');
    await t.tap(find.bySemanticsLabel('See the order'));
    await _settle(t);
    await looks(t, 'order-whole-chat');
  });

  testWidgets('one question at a time', (t) async {
    await slip(t, [_order()]);
    await looks(t, 'order-slip-which');
    await t.tap(find.bySemanticsLabel('Next question'));
    await _settle(t);
    await looks(t, 'order-slip-not-in-products');
    t.view.physicalSize = const Size(390, 420);
    await t.pump();
    await t.tap(find.bySemanticsLabel('Add “small chops” to your products'));
    await _settle(t);
    await looks(t, 'order-slip-add-product');
  });

  testWidgets('just started, nothing on it: what to do, no warning; the first item picked, then the whole order', (t) async {
    final sent = <Object?>[];
    _M empty() => _order(questions: 0, waits: 'The order has no items.', lines: const [], items: 0, more: {'by_reader': false, 'delivery_kobo': 0, 'total_kobo': 0, 'address': '', 'when': '', 'pay': ''});
    final orders = [empty()];
    await slip(t, orders, change: (req) async {
      final b = jsonDecode(req.body) as Map;
      sent.add(b['op']);
      if (b['op'] == 'add') orders[0] = _order(questions: 0, waits: 'Say where to deliver it.', lines: const [{'id': 'L1', 'item_id': 'jr', 'name': 'Jollof rice', 'quantity': 1, 'price_kobo': 450000}], items: 450000, more: {'by_reader': false, 'delivery_kobo': 0, 'total_kobo': 450000, 'address': '', 'when': '', 'pay': ''});
    });
    expect(find.text('Add items to the order'), findsOneWidget);
    expect(find.text('New'), findsOneWidget, reason: 'its stamp');
    expect(find.text('Needs you'), findsNothing);
    expect(find.textContaining('has no items'), findsNothing);
    expect(find.bySemanticsLabel('See the order'), findsNothing);
    await looks(t, 'order-slip-empty');
    t.view.physicalSize = const Size(390, 844);
    await t.pump();

    // Put away with nothing picked: as it was.
    await t.tap(find.bySemanticsLabel('Add items'));
    await _settle(t);
    expect(find.bySemanticsLabel('Chapman, ₦1,500'), findsOneWidget);
    Navigator.of(t.element(find.byType(TkPaperSheet))).pop();
    await _settle(t);
    expect(find.byType(TkPaperSheet), findsNothing);
    expect(sent, isEmpty);
    expect(find.bySemanticsLabel('Add items'), findsOneWidget);

    await t.tap(find.bySemanticsLabel('Add items'));
    await _settle(t);
    await t.tap(find.bySemanticsLabel('Jollof rice, ₦4,500'));
    await _settle(t);
    expect(sent, ['add']);
    expect(find.byType(TkPaperSheet), findsOneWidget, reason: 'the whole order, to say how many or add more');
    expect(find.bySemanticsLabel('Add an item'), findsOneWidget);
    await looks(t, 'order-whole-first-item');
    Navigator.of(t.element(find.byType(TkPaperSheet))).pop();
    await _settle(t);
    expect(find.bySemanticsLabel('Add items'), findsNothing);
    expect(find.bySemanticsLabel('See the order'), findsOneWidget, reason: 'as any other order from its first item on');
    expect(find.text('Needs you'), findsOneWidget);
  });

  testWidgets('a price to give', (t) async {
    await slip(t, [_order(questions: 0, waits: 'Give Suya a price.', lines: [_jollof, _suya])]);
    expect(find.bySemanticsLabel('Next question'), findsNothing, reason: 'the only one');
    await t.enterText(find.byType(EditableText), 'lots');
    await _settle(t);
    expect(find.text('Type the price in naira, like 1500, 1,500 or 1.5k.'), findsOneWidget);
  });

  testWidgets('where the order stands', (t) async {
    await slip(t, [_order(questions: 0, ready: true, lines: _all, items: 1290000)]);
    await looks(t, 'order-slip-ready');
    await slip(t, [_order(questions: 0, lines: _all, items: 1290000, waits: 'Say where to deliver it.', more: {'address': ''})]);
    await looks(t, 'order-slip-needs-you');
    await slip(t, [_order(status: 'asked', questions: 0, ready: true, lines: _all, items: 1290000, more: {'to_confirm': true})]);
    await looks(t, 'order-slip-sent');
    await slip(t, [_order(status: 'asked', questions: 0, ready: true, lines: _all, items: 1290000, more: {'changed_since_sent': true})]);
    await looks(t, 'order-slip-changed');
  });

  testWidgets('confirmed but it did not reach them: why, and Send it again', (t) async {
    final orders = [_order(questions: 0, ready: true, lines: _all, items: 1290000)];
    await slip(
      t,
      orders,
      told: 'Outside the 24 hours',
      change: (req) async {
        if (req.url.path.endsWith('/confirm')) orders[0] = _order(status: 'confirmed', questions: 0, ready: true, lines: _all, items: 1290000, more: {'reference': 'OR-5K2Q', 'order_status': 'accepted', 'pay': 'cash'});
      },
    );
    await t.tap(find.bySemanticsLabel('Confirm'));
    await _settle(t);
    // Asked first, as they are told of it: a phone's whole height for that.
    t.view.physicalSize = const Size(390, 844);
    await _settle(t);
    await t.tap(find.text('Confirm it'));
    await _settle(t);
    expect(find.text('Not sent to them: Outside the 24 hours'), findsOneWidget);
    await t.pump(const Duration(seconds: 5));
    await _settle(t);
    // Taller now: Start an order is back under it.
    t.view.physicalSize = const Size(390, 276);
    await _settle(t);
    await looks(t, 'order-slip-not-sent');
  });

  testWidgets('the whole order', (t) async {
    await slip(t, [_order(more: {'note': 'Call when you reach the gate', 'not_sold': ['2 bottles of zobo']})]);
    await see(t, 1400);
    await looks(t, 'order-whole');
    await slip(t, [_order(questions: 0, ready: true, lines: _all, items: 1290000, more: {'fulfilment': 'pickup', 'pickup_place': 'Ikeja branch', 'pickup_place_id': 'p2', 'pay': 'transfer'})], shops: true);
    await see(t, 900);
    await looks(t, 'order-whole-pickup');
  });

  testWidgets('a question answered: ticked at once, then the next takes its place', (t) async {
    final orders = [_order()];
    final saved = Completer<void>();
    await slip(t, orders, change: (req) async {
      await saved.future;
      orders[0] = {...orders[0], 'version': 4, 'questions': 1, 'lines': const [_jollof, _drink, _chops, _moiAsked]};
    });
    await t.tap(find.bySemanticsLabel('Chapman  ₦1,500'));
    await t.pump();
    expect(t.getSemantics(find.bySemanticsLabel('Chapman  ₦1,500')).getSemanticsData().flagsCollection.isSelected.toString(), 'Tristate.isTrue');
    saved.complete();
    await _settle(t);
    expect(find.text('Which drink?'), findsNothing);
    expect(find.text('They wrote “small chops”'), findsOneWidget);
  });

  testWidgets('confirmed by someone else while it is up, a list open over it: both go', (t) async {
    final orders = [_order(questions: 0, ready: true, lines: _all)];
    final reload = ValueNotifier(0);
    addTearDown(reload.dispose);
    t.view.devicePixelRatio = 1;
    t.view.physicalSize = const Size(390, 1500);
    addTearDown(t.view.reset);
    final auth = chats(orders).auth;
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: Align(child: CustomerOrders(auth: auth, chatId: _chidi, canSend: true, follow: false, reload: reload))));
    await _settle(t);
    await t.tap(find.bySemanticsLabel('See the order'));
    await _settle(t);
    await t.tap(find.bySemanticsLabel('Add an item'));
    await _settle(t);
    expect(find.byType(TkPaperSheet), findsNWidgets(2));
    orders[0] = _order(status: 'confirmed', questions: 0, ready: true, lines: _all, more: {'reference': 'OR-5K2Q', 'order_status': 'accepted'});
    reload.value++;
    await _settle(t);
    await _settle(t);
    expect(find.byType(TkPaperSheet), findsNothing);
    expect(find.text('Order OR-5K2Q'), findsNothing, reason: 'it is in Orders and their Sales');
    expect(find.bySemanticsLabel('Start an order'), findsOneWidget);
  });
}
