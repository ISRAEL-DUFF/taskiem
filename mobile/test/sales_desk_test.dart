// A sales person's app (docs/ecommerce.md): the orders given to them, and
// nothing else of the business.

import 'dart:async';
import 'dart:convert';

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:taskiem/app/links.dart' show callPhone;
import 'package:taskiem/app/sales_desk.dart';
import 'package:taskiem/chat/chats.dart';
import 'package:taskiem/main.dart';
import 'package:taskiem/theme/theme.dart';

import 'looks.dart';
import 'support.dart';

http.Response _ok(Object body) => http.Response(jsonEncode(body), 200, headers: {'content-type': 'application/json'});

void main() {
  setUpAll(loadFonts);

  test('where an order goes and where the buyer came from', () {
    expect(deskWhere({'fulfilment': 'delivery', 'zone': 'Lekki', 'source': 'ig-ad1'}), 'Delivery to Lekki · From ig-ad1');
    expect(deskWhere({'fulfilment': 'delivery'}), 'Delivery');
    expect(deskWhere({'fulfilment': 'pickup'}), 'Pickup');
    expect(deskWhere({}), '');
  });

  test('why an order was put aside, and the days a buyer may ask for', () {
    expect(deskAside({'attempts': 0, 'call_at': null}), '');
    expect(deskAside({'attempts': 1, 'call_at': '2026-12-07T10:00:00Z', 'call_why': 'not_reached'}), 'Not reached once');
    expect(deskAside({'attempts': 3, 'call_at': null}), 'Not reached 3 times');
    expect(deskAside({'attempts': 1, 'call_at': '2026-12-09T07:00:00Z', 'call_why': 'not_now'}), 'The buyer wants it later');
    final days = deskDays(DateTime(2026, 12, 28));
    expect(days.length, 10);
    expect(days.first, ('2026-12-29', 'Tomorrow', ''));
    expect(days.last, ('2027-01-07', 'Thursday 7 January', ''));
  });

  final order = <String, Object?>{'order_id': '1', 'reference': 'DE-1', 'state': 'new', 'attempts': 0, 'call_at': null, 'summary': '1 × Smart Ear Cleaner', 'total_kobo': 2650000, 'fulfilment': 'delivery', 'zone': 'Lekki', 'source': 'ig-ad1'};

  Future<List<String>> open(WidgetTester t, List<Map<String, Object?>> orders, {void Function()? onSignOut, List<Object?>? sent}) async {
    t.view.physicalSize = const Size(390, 1600);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
    final f = Fixture('chats');
    final asked = <String>[];
    final chats = ChatsData(
      f.auth(also: (req) async {
        if (!req.url.path.startsWith('/v1/desk/orders')) return null;
        asked.add('${req.method} ${req.url.path}${req.url.query.isEmpty ? '' : '?${req.url.query}'}');
        if (req.method == 'POST') {
          sent?.add(jsonDecode(req.body));
          return _ok({'order': order, 'lapsed': false});
        }
        if (req.url.path == '/v1/desk/orders/DE-1') {
          return _ok({'order': order, 'buyer': {'name': 'Bola Ade', 'phone': '+2348035551234', 'address': '12 Admiralty Way'}});
        }
        final failed = order['delivery'] == 'failed';
        final shown = req.url.queryParameters['only'] == 'failed' ? failed : req.url.queryParameters['waiting'] == 'false' && !failed;
        return _ok({'orders': shown ? orders : <Object>[], 'manages': false, 'reasons': <String>[]});
      }),
      now: () => f.at,
    );
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: SalesDeskScreen(auth: chats.auth, onSignOut: onSignOut ?? () {}, now: () => DateTime(2026, 12, 28))));
    await settle(t);
    return asked;
  }

  testWidgets('the orders to call, with no buyer on them, and sign out', (t) async {
    var out = 0;
    final asked = await open(t, [
      order,
      {'order_id': '2', 'reference': 'DE-2', 'state': 'new', 'attempts': 2, 'call_at': null, 'summary': '', 'total_kobo': 4500000, 'fulfilment': 'pickup'},
    ], onSignOut: () => out++);
    expect(asked, ['GET /v1/desk/orders?waiting=false']);
    expect(find.text('Desk'), findsOneWidget);
    expect(find.text('1 × Smart Ear Cleaner'), findsOneWidget);
    expect(find.text('₦26,500'), findsOneWidget);
    expect(find.text('Delivery to Lekki · From ig-ad1'), findsOneWidget);
    expect(find.text('DE-2'), findsOneWidget, reason: 'an order with no summary shows its reference');
    expect(find.text('₦45,000'), findsOneWidget);
    expect(find.text('Pickup'), findsOneWidget);
    expect(find.text('Not reached twice'), findsOneWidget);
    await looks(t, 'sales-desk');
    expect(find.textContaining('Bola'), findsNothing);
    expect(find.text('My pay'), findsOneWidget);
    await t.tap(find.text('Call back'));
    await settle(t);
    expect(asked.last, 'GET /v1/desk/orders?waiting=true');
    expect(find.text('No order is put aside'), findsOneWidget);
    await t.tap(find.text('Sign out'));
    expect(out, 1);
  });

  test('a delivery that could not be made, and an order\'s mark', () {
    expect(deskDelivery({'delivery': ''}), '');
    expect(deskDelivery({'delivery': 'failed', 'delivery_reason': 'refused', 'delivery_tries': 1}), 'The buyer refused the goods');
    expect(deskDelivery({'delivery': 'failed', 'delivery_reason': 'unreachable', 'delivery_tries': 2}), 'The buyer could not be reached (2 times)');
    expect(deskDelivery({'delivery': 'closed', 'delivery_reason': 'no_money', 'delivery_tries': 2}), 'Closed: the buyer had no money');
    expect(deskHold({}), '');
    expect(deskHold({'hold': 'not_taken', 'hold_count': 2}), '2 orders from this number were not taken before');
    expect(deskHold({'hold': 'again', 'hold_ref': 'DE-9'}), contains('see DE-9'));
    expect(deskHold({'hold': 'again', 'hold_ref': 'DE-9', 'released': true}), 'Much like DE-9. A manager said they are two orders.');
    expect(deskConfirmed({'buyer_not_told': false}), 'Confirmed. The customer is told.');
    expect(deskConfirmed({'buyer_not_told': true}), startsWith('Confirmed. The buyer was not told to pay'));
  });

  testWidgets('a delivery that failed: try again, on a day, or close', (t) async {
    final sent = <Object?>[];
    order['state'] = 'confirmed';
    order['delivery'] = 'failed';
    order['delivery_reason'] = 'refused';
    order['delivery_tries'] = 1;
    addTearDown(() => (order['state'] = 'new', order.remove('delivery'), order.remove('delivery_reason'), order.remove('delivery_tries')));
    final asked = await open(t, [order], sent: sent);
    await t.tap(find.text('Not delivered'));
    await settle(t);
    expect(asked.last, 'GET /v1/desk/orders?only=failed');
    expect(find.textContaining('The buyer refused the goods'), findsOneWidget);
    await looks(t, 'sales-desk-failed');
    Future<void> openOrder() async {
      await t.tap(find.text('1 × Smart Ear Cleaner'));
      await settle(t);
    }

    await openOrder();
    expect(find.text('Confirmed'), findsOneWidget, reason: 'its state, not the button');
    await looks(t, 'sales-desk-order-failed');
    await t.tap(find.text('Try again'));
    await settle(t);
    expect(sent.last, {'action': 'try_again'});
    await openOrder();
    await t.tap(find.text('Try on a day'));
    await settle(t);
    await t.tap(find.text('Tomorrow'));
    await settle(t);
    expect(sent.last, {'action': 'try_again', 'day': '2026-12-29'});
    await openOrder();
    await t.tap(find.text('Close it'));
    await settle(t);
    expect(sent.last, isNot({'action': 'close'}), reason: 'asked first');
    await t.tap(find.text('Close it').last);
    await settle(t);
    expect(sent.last, {'action': 'close'});
    await t.pump(const Duration(seconds: 8));
  });

  testWidgets('nothing to call', (t) async {
    await open(t, []);
    expect(find.text('No order is waiting for you'), findsOneWidget);
    await looks(t, 'sales-desk-none');
  });

  testWidgets('an order: the buyer, a call, and the four answers', (t) async {
    final sent = <Object?>[];
    final called = <String>[];
    final was = callPhone;
    callPhone = (p) async {
      called.add(p);
      return true;
    };
    addTearDown(() => callPhone = was);
    final asked = await open(t, [order], sent: sent);
    Future<void> openOrder() async {
      await t.tap(find.text('1 × Smart Ear Cleaner'));
      await settle(t);
    }

    await openOrder();
    expect(asked.last, 'GET /v1/desk/orders/DE-1');
    expect(find.text('Bola Ade'), findsOneWidget);
    expect(find.text('12 Admiralty Way'), findsOneWidget);
    await looks(t, 'sales-desk-order');
    await t.tap(find.text('+234 803 555 1234'));
    expect(called, ['+2348035551234']);

    await t.tap(find.text('Not reached'));
    await settle(t);
    expect(sent.last, {'answer': 'not_reached'});
    expect(find.text('Call back'), findsOneWidget, reason: 'back at the desk');

    await openOrder();
    await t.tap(find.text('Not now'));
    await settle(t);
    expect(find.text('Which day does the buyer want it?'), findsOneWidget);
    await looks(t, 'sales-desk-later');
    await t.tap(find.text('Tomorrow'));
    await settle(t);
    expect(sent.last, {'answer': 'not_now', 'day': '2026-12-29'});

    await openOrder();
    await t.pump(const Duration(seconds: 8));
    await t.tap(find.text('Cancelled'));
    await settle(t);
    await looks(t, 'sales-desk-why');
    await t.tap(find.text('Wrong number'));
    await settle(t);
    expect(sent.last, {'answer': 'cancelled', 'reason': 'wrong_number'});

    await openOrder();
    await t.tap(find.text('Confirmed'));
    await settle(t);
    expect(sent.last, {'answer': 'confirmed'});
    // The last toast leaves.
    await t.pump(const Duration(seconds: 8));
  });

  testWidgets('the last call not reached is asked first, and the shop’s own number shows', (t) async {
    final sent = <Object?>[];
    order['attempts'] = 3;
    order['outside_ref'] = '1045';
    addTearDown(() => (order['attempts'] = 0, order.remove('outside_ref')));
    await open(t, [order], sent: sent);
    await t.tap(find.text('1 × Smart Ear Cleaner'));
    await settle(t);
    expect(find.text('The shop’s number: 1045'), findsOneWidget);
    await t.tap(find.text('Not reached'));
    await settle(t);
    expect(sent, isEmpty);
    expect(find.text('Cancel DE-1?'), findsOneWidget);
    await looks(t, 'sales-desk-last-call');
    await t.tap(find.text('Go back'));
    await settle(t);
    expect(sent, isEmpty);
    await t.tap(find.text('Not reached'));
    await settle(t);
    await t.tap(find.text('Not reached, cancel it'));
    await settle(t);
    expect(sent.last, {'answer': 'not_reached'});
    await t.pump(const Duration(seconds: 8));
  });

  testWidgets('it reads again by itself, and their chats and morning summary are set from it', (t) async {
    t.view.physicalSize = const Size(390, 1600);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
    var reads = 0;
    final sent = <Object?>[];
    final auth = Fixture('chats').auth(
      also: (req) async {
        switch (req.url.path) {
          case '/v1/desk/orders':
            reads++;
            return reads == 2 ? http.Response('{"error":"Not read just now."}', 500) : _ok({'orders': [order]});
          case '/v1/me/whatsapp':
            return _ok({'enabled': true, 'pin': {'set': false}, 'flows': true, 'verified': false});
          case '/v1/me/telegram':
            return _ok({'enabled': false, 'linked': false});
          case '/v1/desk/briefing':
            if (req.method == 'PUT') sent.add(jsonDecode(req.body));
            return _ok({'on': true});
        }
        return null;
      },
    );
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: SalesDeskScreen(auth: auth, onSignOut: () {})));
    await settle(t);
    expect(reads, 1);
    await t.pump(const Duration(seconds: 30));
    await settle(t);
    expect(reads, 2);
    expect(find.text('Your orders could not be read'), findsNothing, reason: 'the orders shown stay');
    expect(find.text('Telegram'), findsNothing, reason: 'not on this Taskiem');
    await looks(t, 'sales-desk-chats');
    await t.tap(find.bySemanticsLabel('Morning summary').last);
    await settle(t);
    expect(sent, [{'on': false}]);
    await t.tap(find.text('WhatsApp'));
    await settle(t);
    expect(find.textContaining('Each order given to you comes to this chat'), findsOneWidget);
    expect(find.text('Set your PIN'), findsNothing);
    await looks(t, 'sales-desk-whatsapp');
  });

  testWidgets('a list answered after another tab was opened is not shown under it, nor the last tab’s problem', (t) async {
    t.view.physicalSize = const Size(390, 1600);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
    final toCall = Completer<http.Response>(), aside = Completer<http.Response>();
    final auth = Fixture('chats').auth(
      also: (req) async {
        if (req.url.path != '/v1/desk/orders') return null;
        if (req.url.queryParameters['only'] == 'failed') return http.Response('{"error":"Not read just now."}', 500);
        return req.url.queryParameters['waiting'] == 'false' ? toCall.future : aside.future;
      },
    );
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: SalesDeskScreen(auth: auth, onSignOut: () {})));
    await t.pump();
    await t.tap(find.text('Not delivered'));
    await settle(t);
    expect(find.text('Your orders could not be read'), findsOneWidget);
    await t.tap(find.text('Call back'));
    await t.pump();
    expect(find.text('Your orders could not be read'), findsNothing);
    toCall.complete(_ok({
      'orders': [
        {'reference': 'DE-7', 'summary': 'One to call', 'total_kobo': 100},
      ],
    }));
    await settle(t);
    expect(find.text('One to call'), findsNothing);
    aside.complete(_ok({'orders': <Object>[]}));
    await settle(t);
    expect(find.text('No order is put aside'), findsOneWidget);
  });
}

Future<void> settle(WidgetTester t) async {
  for (var i = 0; i < 6; i++) {
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 30)));
    await t.pump();
  }
  await t.pump(const Duration(milliseconds: 400));
}
