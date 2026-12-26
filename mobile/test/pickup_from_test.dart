// "Pick up from" (docs/spec/busy-day.md, phase 7; the founder's drawing of
// 24 December 2026): a customer who chooses pickup always knows where to
// go. The checkout says the one place, or that the business tells them in
// the chat; the order's card says it with Directions until it is
// collected. A business with no address is asked once in the Taskiem chat,
// and on the card of an order whose customer does not know; the address
// starts from its shop page. Pictured light and dark.

import 'dart:convert';

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:taskiem/api/api.g.dart' show ChatAlert, Me;
import 'package:taskiem/app/auth.dart';
import 'package:taskiem/app/links.dart';
import 'package:taskiem/chat/alerts.dart' show AlertCards;
import 'package:taskiem/chat/market.dart' show marketNow;
import 'package:taskiem/chat/page_order_card.dart';
import 'package:taskiem/kit/hours.dart' show tkHoursNow;
import 'package:taskiem/kit/page.dart' show TkPageScreen;
import 'package:taskiem/main.dart';
import 'package:taskiem/theme/theme.dart';

import 'looks.dart';
import 'my_chats_test.dart' show Api, answer, chat, conversation, drain, phone, press, settle;
import 'order_card_live_test.dart' show orderApi, orderCard, steps;
import 'ratings_test.dart' show openChat;
import 'support.dart' show loadFonts;

final _week = {
  'days': [
    for (var i = 0; i < 7; i++)
      [
        {'open': '08:00', 'close': '18:00'},
      ],
  ],
};

Map<String, dynamic> _place({String address = '14 Allen Avenue, Ikeja'}) => {'id': 'p1', 'name': 'Mama’s Kitchen', if (address.isNotEmpty) 'address': address, 'hours': _week};

Auth _owner(Api api) => api.auth()
  ..me = Me.fromJson({
    'tenant_id': 't1',
    'tenant_name': 'Ada Kitchen',
    'personal': false,
    'roles': ['owner'],
    'permissions': ['storefront.manage'],
    'auth_method': 'phone',
    'user': {'id': 'u1', 'name': 'Ada Obi', 'email': 'ada@adakitchen.test', 'phone': '+2348031230000'},
    'businesses': <Object>[],
  });

void main() {
  setUpAll(loadFonts);
  setUp(() {
    marketNow = () => DateTime.utc(2026, 11, 16, 10, 30);
    tkHoursNow = () => DateTime.utc(2026, 11, 16, 10, 30);
  });
  tearDown(() => tkHoursNow = DateTime.now);

  Future<Api> checkout(WidgetTester t, {required String address, bool delivery = true}) async {
    phone(t);
    final api = conversation(c: chat(offers: 'no', ask: false));
    api.routes['GET /v1/me/chats/c1/shop'] = (_) => {
      'open': true,
      'payment': 'after_accept',
      'pickup': true,
      'delivery': delivery,
      'zones': <Object>[],
      'pickup_places': [_place(address: address)],
      'items': [
        {'id': 'i1', 'name': 'Jollof rice', 'price_kobo': 250000, 'available': true},
      ],
    };
    api.routes['POST /v1/me/chats/c1/orders'] = (r) => answer({
      'order': {'reference': 'MK-1052', 'kind': 'app', 'status': 'sent', 'summary': '1 × Jollof rice', 'total_kobo': 250000, 'due_kobo': 0, 'pay': false, 'created_at': '2026-11-16T10:30:00Z'},
    }, 201);
    await openChat(t, api);
    await press(t, find.bySemanticsLabel('Chat tools'));
    await press(t, find.text('Their shop'));
    await press(t, find.bySemanticsLabel('Add Jollof rice to the bag'));
    await press(t, find.bySemanticsLabel('View bag: 1 item · ₦2,500'));
    await press(t, find.bySemanticsLabel('Check out, ₦2,500'));
    await t.pump(const Duration(seconds: 4));
    await t.pumpAndSettle();
    return api;
  }

  testWidgets('checkout, one place: where it is, nothing to choose', (t) async {
    final api = await checkout(t, address: '14 Allen Avenue, Ikeja');
    expect(find.text('Pick up from'), findsOneWidget);
    expect(find.text('14 Allen Avenue, Ikeja · Open until 18:00'), findsOneWidget);
    await looks(t, 'pickup-from-one-place');
    await press(t, find.text('Delivery'));
    expect(find.text('Pick up from'), findsNothing);
    await press(t, find.text('Pickup'));
    await press(t, find.textContaining('Place order'));
    expect(api.body(api.sent('POST', '/v1/me/chats/c1/orders').single), isNot(contains('pickup_place_id')));
    await t.pump(const Duration(seconds: 3));
    await drain(t);
  });

  testWidgets('checkout, no address: they say it in the chat, and it can be ordered', (t) async {
    final api = await checkout(t, address: '', delivery: false);
    expect(find.text('Pick up from'), findsOneWidget);
    expect(find.textContaining('will tell you here in the chat where to collect it.'), findsOneWidget);
    await looks(t, 'pickup-from-no-address');
    await press(t, find.textContaining('Place order'));
    expect(api.sent('POST', '/v1/me/chats/c1/orders'), hasLength(1));
    await t.pump(const Duration(seconds: 3));
    await drain(t);
  });

  testWidgets('the order’s card: where to collect it, with Directions', (t) async {
    phone(t, 1100);
    final opened = <Uri>[];
    final was = openOutside;
    openOutside = (u) async {
      opened.add(u);
      return true;
    };
    addTearDown(() => openOutside = was);
    const pickup = ['Accepted', 'Preparing', 'Ready', 'Collected'];
    const stages = ['awaiting', 'working', 'ready', 'done'];
    await openChat(t, orderApi([
      orderCard('P-NT5A5Y', {'stage': 'working', 'name': 'Preparing', 'steps': steps(1, names: pickup, stages: stages), 'pickup_from': _place()}),
      orderCard('P-K3M8Q1', {'stage': 'ready', 'name': 'Ready', 'line': 'Ready for pickup', 'steps': steps(2, names: pickup, stages: stages), 'pickup_from': _place()}),
    ]));
    expect(find.text('Pick up from Mama’s Kitchen'), findsNWidgets(2));
    expect(find.text('14 Allen Avenue, Ikeja'), findsNWidgets(2));
    expect(find.text('Open until 18:00'), findsNWidgets(2));
    await looks(t, 'pickup-from-order-card');
    await press(t, find.text('Directions').first);
    expect(opened.single.toString(), 'https://www.google.com/maps/dir/?api=1&destination=14+Allen+Avenue%2C+Ikeja');
    await drain(t);
  });

  testWidgets('Taskiem asks where customers collect: the shop page’s address, saved; closed, it is put off for good', (t) async {
    phone(t);
    final api = Api();
    api.routes['GET /v1/order-pickup-address'] = (_) => {'address': '14 Allen Avenue, Ikeja', 'from_shop_page': true, 'waiting': 1, 'places': 1};
    api.routes['PUT /v1/order-pickup-address'] = (_) => {'told': 1, 'places': <Object>[]};
    api.routes['POST /v1/chat-alerts/later'] = (_) => answer({}, 204);
    ChatAlert alert() => ChatAlert.fromJson({
      'key': 'pickup_address',
      'kind': 'pickup_address',
      'at': '2026-11-16T10:00:00Z',
      'title': 'Where do customers collect?',
      'line': 'You offer pickup, but customers can’t see an address.',
    });
    final auth = _owner(api);
    Widget app(Key k) => TaskiemApp(
      mode: TkMode.light,
      home: TkPageScreen(title: 'Taskiem', children: [AlertCards(key: k, alerts: [alert()], auth: auth, now: DateTime.utc(2026, 11, 16, 10, 30))]),
    );
    await t.pumpWidget(app(const ValueKey(1)));
    await settle(t);
    expect(find.text('Pickup'), findsOneWidget);
    await looks(t, 'pickup-from-ask');
    await press(t, find.text('Add the address'));
    expect(find.text('Where customers collect'), findsOneWidget);
    expect(find.text('From your shop page. Change it if they collect somewhere else.'), findsOneWidget);
    expect(find.text('I have more than one place'), findsOneWidget);
    await looks(t, 'pickup-from-sheet');
    await press(t, find.text('Save and tell 1 customer'));
    expect(api.body(api.sent('PUT', '/v1/order-pickup-address').single), {'address': '14 Allen Avenue, Ikeja'});
    expect(find.text('Address saved. 1 customer told where to collect'), findsOneWidget);
    expect(find.text('Where do customers collect?'), findsNothing);
    await t.pump(const Duration(seconds: 6));

    await t.pumpWidget(app(const ValueKey(2)));
    await settle(t);
    await press(t, find.bySemanticsLabel('Close: Where do customers collect?'));
    expect(api.body(api.sent('POST', '/v1/chat-alerts/later').single), {'key': 'pickup_address'});
    expect(find.text('Where do customers collect?'), findsNothing);
    await drain(t);
  });

  testWidgets('the business’s order card: the customer doesn’t know where; Add address for that place', (t) async {
    phone(t);
    final api = Api();
    final order = {
      'reference': 'GI-8KD2PM', 'customer': 'Tolu', 'items': '1 Roasted Peanuts', 'fulfilment': 'pickup', 'total_kobo': 450000, //
      'payment': 'after_accept', 'paid': true, 'status': 'accepted', 'stage': 'working', 'next': 'ready',
    };
    api.routes['GET /v1/order-pickup-address'] = (_) => {'address': '', 'from_shop_page': false, 'waiting': 1, 'places': 1};
    api.routes['PUT /v1/order-pickup-address'] = (_) => {'told': 1, 'places': <Object>[]};
    api.routes['GET /v1/taskiem-chat/page-orders/m0'] = (_) => {
      'message': {'id': 'm0', 'channel': 'web', 'inbound': false, 'kind': 'page_order', 'created_at': '2026-12-10T09:00:00Z', 'text': jsonEncode(order)},
    };
    await t.pumpWidget(TaskiemApp(
      mode: TkMode.light,
      home: TkPageScreen(
        title: 'Taskiem',
        children: [PageOrderChatCard(auth: _owner(api), id: 'm0', card: PageOrderCardData.parse(jsonEncode({...order, 'address_missing': 'p1'}))!)],
      ),
    ));
    await settle(t);
    expect(find.text('Tolu doesn’t know where to collect it'), findsOneWidget);
    expect(find.text('It’s ready'), findsOneWidget);
    await looks(t, 'pickup-from-business-card');
    await press(t, find.text('Add address'));
    await t.enterText(find.byType(EditableText), '14 Allen Avenue, Ikeja');
    await t.pump();
    await press(t, find.text('Save and tell 1 customer'));
    expect(api.body(api.sent('PUT', '/v1/order-pickup-address').single), {'address': '14 Allen Avenue, Ikeja', 'place_id': 'p1'});
    expect(find.text('Tolu doesn’t know where to collect it'), findsNothing);
    await t.pump(const Duration(seconds: 6));
    await drain(t);
  });
}
