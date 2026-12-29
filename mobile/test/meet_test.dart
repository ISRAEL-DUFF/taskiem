// Buying from a business without being connected with it (lib/chat/meet.dart;
// docs/spec/business-links.md §16.12): the slips of its chat on both sides,
// asking to connect and answering, blocking and what is said before it, and
// what a chat not connected leaves out; ordering from Find a business; the
// shop and the review at the shop's prices; the seller's order page.

import 'dart:convert';

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:taskiem/api/api.g.dart' show ExploreCard, Me;
import 'package:taskiem/chat/business_shop.dart';
import 'package:taskiem/chat/chats.dart';
import 'package:taskiem/chat/contact.dart' show ContactInfoScreen;
import 'package:taskiem/chat/conversation.dart';
import 'package:taskiem/chat/explore.dart';
import 'package:taskiem/chat/market.dart' show BusinessMarket, MarketItemScreen;
import 'package:taskiem/chat/meet.dart';
import 'package:taskiem/chat/shop.dart';
import 'package:taskiem/chat/trade_orders_page.dart' show TradeOrderPage;
import 'package:taskiem/kit/hours.dart' show tkHoursNow;
import 'package:taskiem/main.dart';
import 'package:taskiem/theme/theme.dart';

import 'guidelines.dart';
import 'looks.dart';
import 'market_data.dart' show productPage;
import 'support.dart';
import 'treat_fixture.dart';

http.Response _ok(Object body, [int status = 200]) => http.Response(jsonEncode(body), status, headers: {'content-type': 'application/json'});

const _day = '2026-11-11T';

/// The server as one side of two that trade, not connected: ours buys
/// ([buying]) from Bayo Rice Mills, or sells to Rivers Foods.
class World {
  World({this.buying = false, this.connect = '', this.state = 'active', this.trades = true});
  final bool buying;
  String connect, state;
  bool connected = false, trades, blocked = false, takes = true, aboutFails = false;
  Map<String, Object> block = {'declined': ['PO-0001'], 'cancelled': <String>[], 'ours': <String>[], 'refund_kobo': 0};
  final sent = <String>[];
  final f = Fixture('chat-bayo');

  String get name => buying ? 'Bayo Rice Mills' : 'Rivers Foods';

  Map<String, Object?> get _ask => {
    'id': 'L1', 'business': 'B1', 'name': name, 'state': connect, 'role': buying ? 'supplier' : 'customer', 'asked_by_us': connect == 'requested',
    'requested_at': '${_day}12:20:00Z', 'expires_at': '2026-12-11T12:20:00Z',
  };

  List<Map<String, Object?>> get messages => [
    {
      'id': 'm1', 'link': 'L1', 'mine': buying, 'kind': 'card', 'created_at': '${_day}12:05:00Z',
      'card': {
        'doc': buying ? 'purchase' : 'order', 'event': 'ordered', 'reference': 'PO-0001', 'id': buying ? 'P1' : 'T1', 'amount_kobo': 5600000,
        'lines': [{'item': 'Ofada rice', 'unit': 'bag', 'quantity': 1, 'price_kobo': 5600000}],
        'pay': {'how': 'now'},
      },
    },
    {'id': 'm2', 'link': 'L1', 'mine': buying, 'kind': 'text', 'body': 'Can it come before noon tomorrow?', 'sender_name': buying ? 'Ada' : 'Chinedu', 'created_at': '${_day}12:06:00Z'},
    if (connected) {'id': 'm3', 'link': 'L1', 'mine': true, 'kind': 'diary', 'body': 'You are connected with $name', 'created_at': '${_day}12:30:00Z'},
  ];

  Map<String, Object?> get _list => {
    'link': 'L1', 'business': 'Bayo Rice Mills', 'name': 'Storefront prices', 'updated_at': '2020-01-01T00:00:00Z',
    'items': [
      {'item_id': 'rice', 'name': 'Ofada rice', 'unit': 'bag', 'category': 'Grains', 'description': 'Stone-free local rice, 50kg.', 'price_kobo': 5600000, 'min_quantity': 1, 'available': true},
      {'item_id': 'beans', 'name': 'Oloyin beans', 'unit': 'bag', 'category': 'Grains', 'price_kobo': 3000000, 'min_quantity': 1, 'available': true},
    ],
  };

  late final chats = ChatsData(f.auth(also: _answer), now: () => f.at);

  Future<http.Response?> _answer(http.Request req) async {
    final p = req.url.path;
    if (req.method != 'GET' && p != '/v1/link-chats/L1/read' && p != '/v1/suggest-item') sent.add('$p ${req.body}');
    final treat = treatAnswers(req);
    if (treat != null && !p.startsWith('/v1/link')) return treat;
    switch ('${req.method} $p') {
      case 'GET /v1/link-chats':
        return _ok({
          'conversations': [
            if (trades && !blocked)
              {
                'link': 'L1', 'business': 'B1', 'name': name, 'logo': false, 'state': state, 'unread': 0, 'muted': false, 'archived': false, 'pinned': false, 'typing': false,
                'connected': connected, if (connect.isNotEmpty) 'connect': connect,
              },
          ],
        });
      case 'GET /v1/links':
        return _ok({
          'links': [
            if (connected)
              {..._ask, 'state': 'active', 'answered_at': '${_day}12:30:00Z'}
            else if (connect.isNotEmpty)
              _ask,
          ],
          'sent': <Object>[],
        });
      case 'GET /v1/link-chats/L1/messages':
        return _ok({'messages': messages, 'typing': false});
      case 'GET /v1/link-chats/L1/items':
        return _ok({'items': _list['items']!, 'whose': buying ? 'theirs' : 'ours', 'list': 'Storefront prices'});
      case 'GET /v1/link-chats/L1/refs':
        return _ok({'refs': <Object>[]});
      case 'GET /v1/links/L1/about':
        if (aboutFails) return http.Response('{}', 500);
        return _ok({
          'business': 'B1', 'name': name, 'category': buying ? 'Food supplies' : 'Restaurant', 'area': 'Surulere, Lagos', 'since': '2026-03-04T10:00:00Z', 'connected': connected,
          if (connect.isNotEmpty) 'connect': connect,
          'first': {'reference': 'PO-0001', 'at': '${_day}12:05:00Z', 'bought': buying}, 'orders': 1, 'block': block,
        });
      case 'POST /v1/links':
        connect = 'requested';
        return _ok({'link': _ask}, 201);
      case 'POST /v1/links/L1/cancel' || 'POST /v1/links/L1/decline':
        connect = '';
        return http.Response('', 204);
      case 'POST /v1/links/L1/accept':
        connect = '';
        connected = true;
        return _ok({..._ask, 'state': 'active'});
      case 'POST /v1/links/L1/block':
        blocked = true;
        return _ok({..._ask, 'state': 'blocked'});
      // Its shop, from Find a business and by its link.
      case 'GET /v1/explore/B1':
        return _ok({
          'card': card('none'),
          'listed': true, 'has_shop': true, 'has_book': false, 'shop': 'https://bayo.shops.taskiem.test', 'open_now': true, 'line': 'Open now, closes at 18:00', 'address': '4 Mile 12 Road, Ketu',
          'map_link': 'https://maps.example/bayo',
        });
      case 'GET /v1/explore/B1/items/rice':
        final page = productPage(connect: connected ? 'active' : (connect.isEmpty ? 'none' : connect));
        return _ok({
          ...page,
          'business': {...page['business'] as Map, 'id': 'B1', 'name': 'Bayo Rice Mills', 'area': 'Mile 12, Lagos'},
          'item': {'id': 'rice', 'kind': 'product', 'name': 'Ofada rice, 50kg', 'description': 'Stone-free local rice.', 'price_kobo': 5600000, 'photos': <Object>[], 'available': true, 'comes_to_you': false, 'open': true},
          'more': <Object>[],
          'takes_orders': takes, 'connected': connected,
        });
      case 'POST /v1/explore/B1/shop':
        return takes ? _ok({'link': 'L1', 'connected': connected}) : _ok({'error': 'They are not taking orders right now'}, 409);
      case 'GET /v1/supplier-prices':
        return _ok({'suppliers': [_list], 'connected': connected, 'closed': !takes});
      case 'GET /v1/supplier-prices/L1/checkout':
        return _ok({'pickup': false, 'delivery': false, 'zones': <Object>[], 'pickup_places': <Object>[], 'deliver_to': {'address': '', 'phone': ''}, 'pay': {'now': true}});
      case 'GET /v1/item-links/L1':
        return _ok({'item_links': <Object>[]});
      case 'GET /v1/stock/suppliers':
        return _ok({'suppliers': <Object>[]});
      case 'POST /v1/stock/suppliers':
        return _ok({'supplier': {'id': 'S1', 'name': 'Bayo Rice Mills', 'link_id': 'L1'}});
      case 'GET /v1/stock/purchases':
        return _ok({'purchases': <Object>[]});
      case 'GET /v1/stock':
        return _ok({'keeps_stock': true, 'items': <Object>[]});
      case 'POST /v1/supplier-prices/L1/order':
        return _ok({'purchase': {'id': 'P1', 'reference': 'PO-0001'}});
      case 'POST /v1/stock/purchases/P1/send':
        trades = true;
        return _ok(<String, Object>{});
      case 'GET /v1/trade-orders/T1':
        return _ok({
          'order': {
            'id': 'T1', 'order_reference': 'AD-7Q4K2P', 'reference': 'PO-0001', 'buyer_name': name, 'link': 'L1', 'status': blocked ? 'declined' : 'received', 'total_kobo': 5600000, 'invoice_at': 'accepted',
            'auto_accept': false, 'placed_by_seller': false, 'connected': connected, 'created_at': '${_day}12:05:00Z', 'updated_at': '${_day}12:05:00Z', 'pay': {'how': 'now'},
            'lines': [{'item': 'Ofada rice', 'unit': 'bag', 'quantity': 1, 'price_kobo': 5600000, 'item_id': 'rice', 'matched': 'name'}],
          },
        });
      case 'GET /v1/links/L1/trade':
        return _ok({'pay_later': false, 'terms_days': 30});
    }
    return null;
  }

  Map<String, Object?> card(String state) => {
    'business': 'B1', 'name': 'Bayo Rice Mills', 'area': 'Mile 12, Lagos', 'tagline': 'Rice, beans and gari by the bag', 'logo': false, 'photos': 0, 'captions': <Object>[], 'state': state, 'v': '1',
    'categories': ['food'], 'takes_orders': takes,
  };
}

Future<void> settle(WidgetTester t) async {
  for (var i = 0; i < 6; i++) {
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 40)));
    await t.pump();
  }
  await t.pump(const Duration(milliseconds: 500));
}

Future<void> press(WidgetTester t, Finder f) async {
  await t.ensureVisible(f.last);
  await t.pump(const Duration(milliseconds: 300));
  await t.tap(f.last);
  await settle(t);
}

/// The notice gone.
Future<void> quiet(WidgetTester t) => t.pump(const Duration(seconds: 5));

void main() {
  setUpAll(loadFonts);
  setUp(() => ShopBag.of('link:L1').clear());

  Future<void> show(WidgetTester t, Widget home, {double height = 844}) async {
    await t.pumpWidget(const SizedBox());
    t.view.physicalSize = Size(390, height);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: home));
    await settle(t);
  }

  Future<ConversationData> chat(WidgetTester t, World w, {VoidCallback? onBack, List<String>? perms}) async {
    if (perms != null) w.chats.auth.me = Me.fromJson({...w.f.json('/v1/me'), 'permissions': perms});
    await t.runAsync(w.chats.load);
    final d = ConversationData(w.chats, w.chats.conversations.single, follow: false);
    await show(t, ConversationScreen(data: d, onBack: onBack));
    return d;
  }

  test('what they are known by, and what blocking does, in words', () {
    LinkFacts facts(Map<String, dynamic> more) => LinkFacts({'name': 'Rivers Foods', 'category': 'Restaurant', 'area': 'Surulere, Lagos', 'since': '2026-03-04T10:00:00Z', ...more});
    expect(facts({}).line, 'Restaurant · Surulere, Lagos · on Taskiem since March 2026');
    expect(facts({'category': '', 'area': ''}).line, 'On Taskiem since March 2026');
    expect(facts({}).blockWords, 'They can’t order from you or message you, and they are not told.');
    expect(
      facts({'block': {'declined': ['PO-1'], 'cancelled': ['PO-2', 'PO-3'], 'ours': ['PO-9'], 'refund_kobo': 5600000}}).blockWords,
      'They can’t order from you or message you, and they are not told. Order PO-1 is declined. Orders PO-2 and PO-3 are cancelled and ₦56,000 goes back to them. Your order PO-9 is called off.',
    );
    expect(facts({'block': {'declined': ['a', 'b', 'c']}}).blockWords, endsWith('3 orders are declined.'));
    final now = DateTime.parse('2026-11-11T13:00:00Z');
    expect(facts({'first': {'reference': 'PO-1', 'at': '2026-11-11T12:00:00Z', 'bought': false}}).firstWords(now), 'first ordered today');
    expect(facts({'first': {'reference': 'PO-1', 'at': '2026-10-02T12:00:00Z', 'bought': false}}).firstWords(now), 'first ordered on 2 Oct');
  });

  testWidgets('a seller’s chat: who they are, Connect asked first, taken back, then blocked and the chat gone', (t) async {
    final w = World();
    var back = 0;
    await chat(t, w, onBack: () => back++);
    expect(find.text('Not connected'), findsOneWidget, reason: 'the head');
    expect(find.text('First order from them'), findsOneWidget);
    expect(find.text('Restaurant · Surulere, Lagos'), findsOneWidget);
    expect(find.text('On Taskiem since March 2026'), findsOneWidget);
    await expectPressable(t);
    await looks(t, 'meet-seller');

    await press(t, find.text('Connect'));
    expect(find.text('Connect with Rivers Foods?'), findsOneWidget);
    await looks(t, 'meet-connect-sheet');
    expect(w.sent, isEmpty, reason: 'asked first');
    await press(t, find.text('Ask to connect'));
    expect(w.sent.single, '/v1/links {"business":"B1","role":"customer"}');
    await quiet(t);
    expect(find.text('You asked to connect'), findsOneWidget);
    expect(find.text('Connect'), findsNothing);
    expect(find.text('First order from them'), findsOneWidget, reason: 'who they are stays, with Block');
    expect(find.text('Block'), findsOneWidget);
    await looks(t, 'meet-seller-asked');
    await press(t, find.text('Withdraw'));
    expect(w.sent.last, startsWith('/v1/links/L1/cancel'));
    await quiet(t);
    expect(find.text('You asked to connect'), findsNothing);
    expect(find.text('Connect'), findsOneWidget);

    // Paid since the chat was read: said as it is now.
    w.block = {'declined': <String>[], 'cancelled': ['PO-0001'], 'ours': <String>[], 'refund_kobo': 5600000};
    await press(t, find.text('Block'));
    expect(find.text('Block Rivers Foods?'), findsOneWidget);
    expect(find.textContaining('Order PO-0001 is cancelled and ₦56,000 goes back to them.', findRichText: true), findsOneWidget);
    await looks(t, 'meet-block-sheet');
    await press(t, find.text('Block'));
    expect(w.sent.last, startsWith('/v1/links/L1/block'));
    expect(back, 1, reason: 'the chat closes');
    await quiet(t);
  });

  testWidgets('a buyer’s chat: no offer, no statement; they ask, Accept connects', (t) async {
    final w = World(buying: true);
    await chat(t, w);
    expect(find.text('You are not connected yet'), findsOneWidget);
    expect(find.text('Block'), findsNothing);
    await looks(t, 'meet-buyer');
    await t.tap(find.bySemanticsLabel('Open tools'));
    await settle(t);
    expect(find.bySemanticsLabel(RegExp('^Their shop')), findsWidgets);
    expect(find.bySemanticsLabel(RegExp('^Make an offer')), findsNothing);
    expect(find.bySemanticsLabel(RegExp('^Statement')), findsNothing);
    await looks(t, 'meet-tools');

    w.connect = 'asked_us';
    final d = await chat(t, w);
    expect(find.text('They asked to connect'), findsOneWidget);
    expect(find.text('Then they can give you special prices and let you pay later'), findsOneWidget);
    expect(find.text('You are not connected yet'), findsNothing);
    await looks(t, 'meet-asks');
    await press(t, find.text('Accept'));
    expect(w.sent.last, startsWith('/v1/links/L1/accept'));
    await quiet(t);
    expect(d.unconnected, isFalse);
    expect(find.text('They asked to connect'), findsNothing);
    expect(find.text('Your supplier · linked'), findsOneWidget);
  });

  testWidgets('one who may not link sees the slip with nothing to press; closed to us, the chat only reads', (t) async {
    await chat(t, World(), perms: ['chat.trade', 'table.read']);
    expect(find.text('First order from them'), findsOneWidget);
    expect(find.text('Connect'), findsNothing);
    expect(find.text('Block'), findsNothing);
    final w = World(buying: true, state: 'ended');
    await chat(t, w);
    expect(find.text('You are not connected yet'), findsNothing);
    await show(t, ContactInfoScreen(data: ConversationData(w.chats, w.chats.conversations.single, follow: false), onSearch: () {}, onJump: (_) {}));
    expect(find.text('They are not taking orders right now.'), findsOneWidget, reason: 'never that we are blocked');
    expect(find.textContaining('Block'), findsNothing);
  });

  testWidgets('the chats: theirs is listed with no other link, found by its name; blocked from Asks to link, its orders are said', (t) async {
    final w = World();
    await t.runAsync(w.chats.load);
    w.chats.sent = const [];
    await show(t, ChatsScreen(data: w.chats, onOpen: (_) {}));
    expect(find.text('Rivers Foods'), findsOneWidget, reason: 'not the page of one with no links');
    await t.enterText(find.byType(EditableText).first, 'rivers');
    await t.pump(const Duration(milliseconds: 400));
    await settle(t);
    expect(find.text('Not connected'), findsOneWidget);
    w.connect = 'asked_us';
    await t.runAsync(w.chats.load);
    await show(t, ChatsScreen(data: w.chats, onOpen: (_) {}));
    await press(t, find.text('Asks to link'));
    await press(t, find.bySemanticsLabel(RegExp('^More.*Rivers Foods')));
    await press(t, find.text('Block Rivers Foods'));
    expect(find.textContaining('Order PO-0001 is declined.', findRichText: true), findsOneWidget);
    await press(t, find.text('Block'));
    expect(w.sent.last, startsWith('/v1/links/L1/block'));
    await quiet(t);
  });

  testWidgets('contact info: since when they order, Connect and Block', (t) async {
    final w = World();
    await t.runAsync(w.chats.load);
    w.chats.linkFacts['L1'] = (await t.runAsync(() => LinkFacts.read(w.chats.auth.transport, 'L1')))!;
    var blocked = 0;
    await show(
      t,
      Builder(
        builder: (context) => GestureDetector(
          onTap: () => Navigator.of(context).push(
            PageRouteBuilder<void>(
              pageBuilder: (_, _, _) => ContactInfoScreen(data: ConversationData(w.chats, w.chats.conversations.single, follow: false), onSearch: () {}, onJump: (_) {}, onBlocked: () => blocked++),
            ),
          ),
          child: const Center(child: Text('open')),
        ),
      ),
    );
    await press(t, find.text('open'));
    expect(find.text('Not connected · first ordered today'), findsOneWidget);
    expect(find.text('Connect with Rivers Foods'), findsOneWidget);
    expect(find.textContaining('End link'), findsNothing);
    await looks(t, 'meet-contact');
    await press(t, find.text('Block Rivers Foods'));
    await press(t, find.text('Block'));
    expect(blocked, 1);
    await quiet(t);
  });

  testWidgets('a business’s page: Order opens their shop; sent, its chat; Connect beside Share', (t) async {
    tkHoursNow = () => DateTime.utc(2026, 11, 11, 13);
    final w = World(buying: true, trades: false);
    await t.runAsync(w.chats.load);
    final out = <ExploreOpen?>[];
    await show(
      t,
      Builder(
        builder: (context) => GestureDetector(
          onTap: () async => out.add(await Navigator.of(context).push<ExploreOpen>(PageRouteBuilder(pageBuilder: (_, _, _) => ExploreBizScreen(chats: w.chats, card: ExploreCard.fromJson(w.card('none')))))),
          child: const Center(child: Text('open')),
        ),
      ),
    );
    await press(t, find.text('open'));
    expect(find.bySemanticsLabel('Order from Bayo Rice Mills'), findsOneWidget);
    expect(find.text('Visit their page'), findsOneWidget);
    await expectPressable(t);
    await looks(t, 'business-page-order');
    await press(t, find.bySemanticsLabel('Connect with Bayo Rice Mills'));
    expect(find.textContaining('they can give you special prices', findRichText: true), findsOneWidget);
    await press(t, find.text('Ask to connect'));
    expect(w.sent.single, '/v1/links {"business":"B1","role":"supplier"}');
    await quiet(t);
    expect(find.text('You can still order while you wait'), findsOneWidget);
    await looks(t, 'business-page-order-asked');

    await press(t, find.bySemanticsLabel('Order from Bayo Rice Mills'));
    expect(find.byType(ShopScreen), findsOneWidget);
    expect(find.text('Shop prices'), findsOneWidget);
    expect(find.text('You asked to connect'), findsWidgets);
    await press(t, find.bySemanticsLabel('Add Ofada rice to the bag'));
    await quiet(t);
    await press(t, find.bySemanticsLabel(RegExp('^View bag')));
    await press(t, find.bySemanticsLabel(RegExp('^Review order, ')));
    expect(find.text('Make an offer'), findsNothing);
    expect(find.text('Ask for a quote'), findsNothing);
    expect(find.text('Bayo Rice Mills sees your business’s name and this order. A chat with them opens.'), findsOneWidget);
    await looks(t, 'meet-review');
    await press(t, find.text('Place order'));
    await t.pump(const Duration(seconds: 2));
    await settle(t);
    await settle(t);
    expect(w.sent, contains(startsWith('/v1/stock/purchases/P1/send')));
    expect(out.single?.conv.link, 'L1', reason: 'the chat the order opened');
    await quiet(t);
  });

  testWidgets('the shop: Shop prices, Connect for special prices; closed, nothing to order', (t) async {
    final w = World(buying: true);
    BusinessShop shop() => BusinessShop(chats: w.chats, link: 'L1', business: 'B1', name: 'Bayo Rice Mills', face: () => const ChatAvatar(name: 'Bayo Rice Mills', size: 40, letterSize: 15), supplies: true);
    await t.runAsync(w.chats.load);
    await show(t, ShopScreen(source: shop()));
    expect(find.text('Shop prices'), findsOneWidget);
    await looks(t, 'meet-shop');
    await press(t, find.text('Connect for special prices'));
    await press(t, find.text('Ask to connect'));
    await quiet(t);
    expect(find.text('Connect for special prices'), findsNothing);
    expect(find.text('You asked to connect'), findsOneWidget);
    w.takes = false;
    await show(t, ShopScreen(source: shop()));
    expect(find.text('They are not taking orders right now.'), findsOneWidget);
    expect(find.bySemanticsLabel('Add Ofada rice to the bag'), findsNothing);
  });

  testWidgets('a product in Find a business: Order from them, Connect under who sells it; closed; connected', (t) async {
    final w = World(buying: true, trades: false);
    await t.runAsync(w.chats.load);
    final opened = <ExploreOpen>[];
    Widget page() => MarketItemScreen(reader: BusinessMarket(w.chats, opened.add), business: 'B1', item: 'rice', kind: 'product');
    await show(t, page());
    expect(find.text('Shop price. You pay once they accept'), findsOneWidget);
    await looks(t, 'market-order');
    await press(t, find.text('Connect'));
    await press(t, find.text('Ask to connect'));
    await quiet(t);
    expect(find.text('You can still order while you wait'), findsOneWidget);
    await looks(t, 'market-order-asked');
    await press(t, find.bySemanticsLabel(RegExp('^Withdraw: ')));
    expect(w.sent.last, startsWith('/v1/links/L1/cancel'));
    await quiet(t);
    await press(t, find.bySemanticsLabel('Order from Bayo Rice Mills'));
    expect(find.byType(ShopItemScreen), findsOneWidget, reason: 'their shop, at this item');

    w.takes = false;
    await show(t, page());
    expect(find.text('They are not taking orders right now'), findsOneWidget);
    await looks(t, 'market-order-closed');
    w
      ..takes = true
      ..connected = true;
    await show(t, page());
    expect(find.text('Your price from them'), findsOneWidget);
    expect(find.text('Connect'), findsNothing);
  });

  testWidgets('the seller’s order page: who they are, Connect, Block', (t) async {
    final w = World();
    await t.runAsync(w.chats.load);
    await show(t, TradeOrderPage(auth: w.chats.auth, id: 'T1'), height: 1300);
    expect(find.text('First order from them'), findsOneWidget);
    expect(find.text('Restaurant · Surulere, Lagos · on Taskiem since March 2026'), findsOneWidget);
    expect(find.text('To give them special prices or let them pay later'), findsOneWidget);
    expect(find.text('Rivers Foods’s orders'), findsNothing, reason: 'terms need a connection');
    await expectPressable(t);
    await looks(t, 'trade-order-first');
    await press(t, find.text('Connect'));
    await press(t, find.text('Ask to connect'));
    await quiet(t);
    expect(find.text('You asked to connect'), findsOneWidget);
    await press(t, find.text('Block Rivers Foods'));
    await press(t, find.text('Block'));
    expect(w.sent.last, startsWith('/v1/links/L1/block'));
    await quiet(t);
  });

  testWidgets('who they are not read: no Connect until it is', (t) async {
    final w = World()..aboutFails = true;
    await t.runAsync(w.chats.load);
    await show(t, TradeOrderPage(auth: w.chats.auth, id: 'T1'), height: 1300);
    expect(find.text('Messages about it'), findsOneWidget);
    expect(find.text('Connect'), findsNothing);
    expect(find.text('Block Rivers Foods'), findsOneWidget);
    w.aboutFails = false;
    await show(t, TradeOrderPage(auth: w.chats.auth, id: 'T1'), height: 1300);
    expect(find.text('Connect'), findsOneWidget);
  });

  testWidgets('large text cuts nothing off: the slips and the order page', (t) async {
    final w = World();
    await t.runAsync(w.chats.load);
    await expectLargeText(t, TaskiemApp(mode: TkMode.light, home: ConversationScreen(data: ConversationData(w.chats, w.chats.conversations.single, follow: false))), drive: settle);
    await expectLargeText(t, TaskiemApp(mode: TkMode.dark, home: TradeOrderPage(auth: w.chats.auth, id: 'T1')), drive: settle);
  });
}
