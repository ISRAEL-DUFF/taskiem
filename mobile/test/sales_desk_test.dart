// A sales person's app (docs/ecommerce.md): the orders given to them, and
// nothing else of the business.

import 'dart:convert';

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:taskiem/app/sales_desk.dart';
import 'package:taskiem/chat/chats.dart';
import 'package:taskiem/main.dart';
import 'package:taskiem/theme/theme.dart';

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

  Future<List<String>> open(WidgetTester t, List<Map<String, Object?>> orders, {void Function()? onSignOut}) async {
    t.view.physicalSize = const Size(390, 1600);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
    final f = Fixture('chats');
    final asked = <String>[];
    final chats = ChatsData(
      f.auth(also: (req) async {
        if (req.url.path != '/v1/desk/orders') return null;
        asked.add('${req.method} ${req.url.path}?${req.url.query}');
        return _ok({'orders': orders, 'manages': false, 'reasons': <String>[]});
      }),
      now: () => f.at,
    );
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: SalesDeskScreen(auth: chats.auth, onSignOut: onSignOut ?? () {})));
    await settle(t);
    return asked;
  }

  testWidgets('the orders to call, with no buyer on them, and sign out', (t) async {
    var out = 0;
    final asked = await open(t, [
      {'order_id': '1', 'reference': 'DE-1', 'state': 'new', 'summary': '1 × Smart Ear Cleaner', 'total_kobo': 2650000, 'fulfilment': 'delivery', 'zone': 'Lekki', 'source': 'ig-ad1'},
      {'order_id': '2', 'reference': 'DE-2', 'state': 'new', 'summary': '', 'total_kobo': 4500000, 'fulfilment': 'pickup'},
    ], onSignOut: () => out++);
    expect(asked, ['GET /v1/desk/orders?state=new']);
    expect(find.text('Desk'), findsOneWidget);
    expect(find.text('1 × Smart Ear Cleaner'), findsOneWidget);
    expect(find.text('₦26,500 · Delivery to Lekki · From ig-ad1'), findsOneWidget);
    expect(find.text('DE-2'), findsOneWidget, reason: 'an order with no summary shows its reference');
    expect(find.text('₦45,000 · Pickup'), findsOneWidget);
    expect(find.textContaining('open Taskiem in your browser'), findsOneWidget);
    await t.tap(find.text('Refresh'));
    await settle(t);
    expect(asked.length, 2);
    await t.tap(find.text('Sign out'));
    expect(out, 1);
  });

  testWidgets('nothing to call', (t) async {
    await open(t, []);
    expect(find.text('No order is waiting for you'), findsOneWidget);
    expect(find.textContaining('open Taskiem in your browser'), findsNothing);
  });
}

Future<void> settle(WidgetTester t) async {
  for (var i = 0; i < 6; i++) {
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 30)));
    await t.pump();
  }
  await t.pump(const Duration(milliseconds: 400));
}
