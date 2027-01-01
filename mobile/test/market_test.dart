// The market on the phone (docs/spec/taskiem-for-everyone.md §10.1;
// docs/spec/mobile-app-look.md, "The market"): Discover's first screen from
// the server's rows; See all, Sort, Filters and Show more as the requests
// they send; a product's size and its price, and Order through the chat's
// own check step; a service's day and time, and Book; Find a business's
// Connect to order; no stars without ratings; a tile with no photo.

import 'package:http/http.dart' as http;
import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:taskiem/chat/chats.dart';
import 'package:taskiem/chat/discover.dart';
import 'package:taskiem/chat/explore.dart' show ExploreScreen;
import 'package:taskiem/chat/market.dart';
import 'package:taskiem/chat/people_place.dart' show PlaceFinder, PlaceProblem, PlaceRefused;
import 'package:taskiem/kit/hours.dart' show tkHoursNow;
import 'package:taskiem/kit/market.dart';
import 'package:taskiem/main.dart';
import 'package:taskiem/theme/theme.dart';

import 'looks.dart';
import 'market_data.dart';
import 'my_chats_test.dart' show Api, answer, chat, drain, phone, press, settle;
import 'support.dart' show Fixture, loadFonts;

/// A person, served the market.
Api marketApi() {
  final api = Api();
  api.routes['GET /v1/discover/categories'] = (_) => {
    'categories': [for (final e in marketCategoryNames.entries) {'key': e.key, 'name': e.value}],
  };
  api.routes['POST /v1/discover/search'] = (_) => {'results': [openNear('b1', 'Ada’s Kitchen')], 'more': false};
  // The area asked for, or anywhere.
  api.routes['POST /v1/discover/home'] = (r) {
    final area = api.body(r)['area'] as String?;
    return area == null ? marketHome(scope: 'anywhere') : marketHome(area: area);
  };
  api.routes['POST /v1/discover/items'] = (r) {
    final b = api.body(r);
    final kind = b['kind'] as String? ?? 'product';
    final page = kind == 'service' ? bookRow : [...foodRow, ...fashionRow];
    return {'items': b['offset'] == null ? page : [product('p9', 'Fried rice & turkey', 5200)], 'more': b['offset'] == null};
  };
  api.routes['GET /v1/discover/b1/items/p1'] = (_) => productPage();
  api.routes['GET /v1/discover/b2/items/s1'] = (_) => servicePage();
  api.routes['GET /v1/discover/b2/services/s1/times'] = (r) => serviceTimes(r.url.queryParameters['day']);
  return api;
}

/// The phone's location, as a test gives it: where, or why not.
class _Places extends PlaceFinder {
  _Places([this.problem]);
  final PlaceProblem? problem;
  int asked = 0;

  /// The phone allows it, whatever it can read.
  late bool allows = problem == null;

  @override
  Future<bool> allowed() async => allows;

  @override
  Future<({double lat, double lng, double? accuracy})> here() async {
    asked++;
    if (problem != null) throw PlaceRefused(problem!);
    return (lat: 6.5244, lng: 3.3792, accuracy: 12.0);
  }

  @override
  Future<void> openSettings(PlaceProblem problem) async {}
}

/// The chats opened, by id.
final opened = <String>[];
Future<void> _open(String id, {String? notice, String draft = '', String? tool}) async => opened.add(id);

Future<void> pump(WidgetTester t, Widget home, {TkMode mode = TkMode.light}) async {
  await t.pumpWidget(TaskiemApp(mode: mode, home: home));
  await settle(t);
  await settle(t);
}

void main() {
  setUpAll(loadFonts);
  setUp(() {
    opened.clear();
    // Most tests: the phone says no, so no near is sent.
    marketPlaceFinder = _Places(PlaceProblem.refused);
    MarketPlace.forget();
    marketNow = () => marketAt;
    tkHoursNow = () => marketAt;
  });

  test('a free time and the Book button in Lagos time', () {
    expect(marketFreeWords(DateTime.utc(2026, 12, 12, 14, 30), marketAt), 'today 15:30');
    expect(marketFreeWords(DateTime.utc(2026, 12, 13, 8), marketAt), 'tomorrow 09:00');
    expect(marketFreeWords(DateTime.utc(2026, 12, 14, 8), marketAt), 'Mon 09:00');
    expect(marketFreeWords(DateTime.utc(2026, 12, 21, 8), marketAt), 'Mon 21 Dec, 09:00');
    expect(bookWords(DateTime.utc(2026, 12, 12, 14, 30), marketAt), 'Book today, 15:30');
    expect(bookWords(DateTime.utc(2026, 12, 14, 8), marketAt), 'Book Mon 14 Dec, 09:00');
    expect(tkLengthWords(240), '4 h');
    expect(tkLengthWords(45), '45 min');
    expect(tkLengthWords(90), '1 h 30 min');
    expect(tkLengthWords(1440), '1 day');
  });

  testWidgets('Discover leads with the market: tiles, rows from the server, Book, open near you, then every business', (t) async {
    phone(t, 2400);
    final api = marketApi();
    await pump(t, DiscoverTab(auth: api.auth(), onOpenChat: _open));
    expect(api.sent('POST', '/v1/discover/home'), hasLength(1));
    expect(find.bySemanticsLabel('Food and drinks'), findsWidgets, reason: 'the tiles');
    expect(find.text('Food across Nigeria'), findsOneWidget, reason: 'no area: anywhere, said honestly');
    expect(find.text('Fashion across Nigeria'), findsOneWidget);
    expect(find.text('Book across Nigeria'), findsOneWidget);
    expect(find.text('Open near you'), findsOneWidget);
    expect(find.text('All businesses'), findsOneWidget);
    // One label per card: name, price, business, how far, Few left.
    expect(find.bySemanticsLabel('Goat meat pepper soup. ₦3,500. Ada’s Kitchen. 1.2 km. Few left'), findsOneWidget);
    expect(find.bySemanticsLabel('Knotless braids, mid-back. ₦25,000. 4 hours. 4.8 stars from 64 ratings. Glow Beauty Lounge. 900 m. Free today 15:30'), findsOneWidget);
    expect(find.text('Free today 15:30'), findsOneWidget);
    expect(find.text('4.7 (128)'), findsOneWidget, reason: 'stars from 3 ratings');
    expect(find.text('4.0 (2)'), findsNothing, reason: 'under 3 ratings: no stars');
    expect(find.bySemanticsLabel(RegExp('^Small chops platter. ₦3,500. Kola’s Bakery')), findsOneWidget, reason: 'and none said');
    expect(find.text('G'), findsWidgets, reason: 'no photo and no drawing: the first letter on a tint');
    expect(find.text('J'), findsNothing, reason: 'food it knows is drawn');
    expect(find.text('Comes to you'), findsOneWidget, reason: 'a service that comes to you says so in place of how far, on a line of its own: whole');
    expect(find.text(' · Comes to you'), findsNothing);

    // See all: the category's page, asking for its products.
    await press(t, find.bySemanticsLabel('See all: Food across Nigeria'));
    expect(find.byType(MarketCategoryScreen), findsOneWidget);
    expect(api.body(api.sent('POST', '/v1/discover/items').last), {'kind': 'product', 'category': 'food'});
    await drain(t);
  });

  testWidgets('not allowed yet: opening Discover does not ask the phone; Nearest does', (t) async {
    phone(t, 2400);
    final places = _Places()..allows = false;
    marketPlaceFinder = places;
    final api = marketApi();
    await pump(t, DiscoverTab(auth: api.auth(), onOpenChat: _open));
    expect(api.body(api.sent('POST', '/v1/discover/home').single), <String, dynamic>{});
    expect(places.asked, 0);
    await press(t, find.bySemanticsLabel('See all: Food across Nigeria'));
    await press(t, find.bySemanticsLabel(RegExp('^Sort: ')));
    await press(t, find.text('Nearest').last);
    expect(places.asked, 1, reason: 'they picked Nearest: now the phone asks');
    expect(api.body(api.sent('POST', '/v1/discover/items').last)['near'], {'lat': 6.5244, 'lng': 3.3792});
    await drain(t);
  });

  testWidgets('where the phone is: read on opening with no area where it is allowed, sent as near, Nearest sorts with it; km to Sold by', (t) async {
    phone(t, 2400);
    final places = _Places();
    marketPlaceFinder = places;
    final api = marketApi();
    await pump(t, DiscoverTab(auth: api.auth(), onOpenChat: _open));
    const near = {'lat': 6.5244, 'lng': 3.3792};
    expect(api.body(api.sent('POST', '/v1/discover/home').single), {'near': near});
    expect(places.asked, 1);

    await press(t, find.bySemanticsLabel('See all: Food across Nigeria'));
    Map<String, dynamic> last() => api.body(api.sent('POST', '/v1/discover/items').last);
    expect(last(), {'kind': 'product', 'category': 'food', 'near': near});
    await press(t, find.bySemanticsLabel('Sort: Nearest. Change it'));
    await press(t, find.text('Nearest').last);
    expect(last(), {'kind': 'product', 'category': 'food', 'near': near, 'sort': 'nearest'});
    expect(places.asked, 1, reason: 'read once, kept while the app runs');

    // The tile's km goes with it to the item page's Sold by.
    expect(find.bySemanticsLabel(RegExp('^Jollof rice & chicken. ₦4,500.*1.2 km')), findsOneWidget);
    await press(t, find.bySemanticsLabel(RegExp('^Jollof rice & chicken. ₦4,500')));
    expect(find.byType(MarketItemScreen), findsOneWidget);
    expect(find.bySemanticsLabel(RegExp('^Ada’s Kitchen.*1.2 km. Open their page'), skipOffstage: false), findsOneWidget);
    await drain(t);
  });

  testWidgets('the phone says no: no near, no words about it, best matches; only Nearest asks', (t) async {
    phone(t, 2400);
    final places = _Places(PlaceProblem.refusedForever);
    marketPlaceFinder = places;
    final api = marketApi();
    await pump(t, DiscoverTab(auth: api.auth(), onOpenChat: _open));
    expect(api.body(api.sent('POST', '/v1/discover/home').single), <String, dynamic>{});
    expect(find.text('Food across Nigeria'), findsOneWidget, reason: 'the market shows as before');
    expect(find.textContaining('location'), findsNothing, reason: 'nothing said');
    await press(t, find.bySemanticsLabel('See all: Food across Nigeria'));
    await press(t, find.bySemanticsLabel('Sort: Nearest. Change it'));
    await press(t, find.text('Nearest').last);
    expect(api.body(api.sent('POST', '/v1/discover/items').last), {'kind': 'product', 'category': 'food', 'sort': 'nearest'});
    expect(find.byType(TkProductGrid), findsOneWidget);
    expect(places.asked, 1, reason: 'only as Nearest was picked');
    await drain(t);
  });

  testWidgets('an area: the rows say where, and See all looks there', (t) async {
    phone(t, 2400);
    final api = marketApi();
    await pump(t, DiscoverTab(auth: api.auth(), onOpenChat: _open));
    await press(t, find.bySemanticsLabel(RegExp('^Area: ')));
    await t.enterText(find.descendant(of: find.bySemanticsLabel('Area (Yaba, Lekki…)'), matching: find.byType(EditableText)).first, 'Yaba');
    await t.pump();
    await press(t, find.text('Show businesses'));
    await settle(t);
    expect(api.body(api.sent('POST', '/v1/discover/home').last), {'area': 'Yaba'});
    expect(find.text('Food in Yaba'), findsOneWidget);
    expect(find.text('Book in Yaba'), findsOneWidget);
    await press(t, find.bySemanticsLabel('See all: Book in Yaba'));
    expect(api.body(api.sent('POST', '/v1/discover/items').last), {'kind': 'service', 'area': 'Yaba'});
    expect(find.text('Book'), findsWidgets, reason: 'the page named for the row');
    await drain(t);
  });

  testWidgets('a category: Sort, Filters and Open now change the request; Show more pages; Services and Businesses tabs', (t) async {
    phone(t, 2400);
    final api = marketApi();
    final auth = api.auth();
    await pump(t, MarketCategoryScreen(reader: PersonMarket(auth, _open), category: 'food', area: 'Yaba', onArea: discoverAreaPicker));
    Map<String, dynamic> last() => api.body(api.sent('POST', '/v1/discover/items').last);
    expect(last(), {'kind': 'product', 'category': 'food', 'area': 'Yaba'});
    expect(find.byType(TkProductGrid), findsOneWidget);
    expect(find.text('Food'), findsOneWidget, reason: 'the head names the category');

    await press(t, find.bySemanticsLabel('Sort: Nearest. Change it'));
    await press(t, find.text('Price low to high'));
    expect(last()['sort'], 'price_up');

    await press(t, find.bySemanticsLabel('Open now'));
    expect(last()['open_now'], true);

    await press(t, find.bySemanticsLabel('Filters, 1 on'));
    await press(t, find.text('Delivers to Yaba'));
    await t.enterText(find.byType(EditableText).at(1), '1000');
    await t.enterText(find.byType(EditableText).at(2), '6000');
    await press(t, find.text('Show results'));
    expect(last(), {'kind': 'product', 'category': 'food', 'area': 'Yaba', 'open_now': true, 'delivers_to': 'Yaba', 'min_kobo': 100000, 'max_kobo': 600000, 'sort': 'price_up'});
    expect(find.bySemanticsLabel('Filters, 3 on'), findsOneWidget);

    await press(t, find.text('Show more'));
    expect(last()['offset'], 7, reason: 'after the items shown');
    expect(find.bySemanticsLabel(RegExp('^Fried rice & turkey')), findsOneWidget);
    expect(find.text('Show more'), findsNothing);

    await press(t, find.bySemanticsLabel('Services'));
    expect(last()['kind'], 'service');
    expect(find.byType(TkServiceCard), findsWidgets);
    await press(t, find.bySemanticsLabel('Businesses'));
    expect(api.body(api.sent('POST', '/v1/discover/search').last), {'area': 'Yaba', 'categories': ['food']});
    expect(find.text('Ada’s Kitchen'), findsOneWidget);
    await drain(t);
  });

  testWidgets('a product: a size changes the price; Order starts the chat and sends the size through its check step', (t) async {
    phone(t, 1600);
    final api = marketApi();
    api.routes['POST /v1/me/chats'] = (_) => chat(id: 'c1', name: 'Ada’s Kitchen', offers: 'no', ask: false);
    api.routes['GET /v1/me/addresses'] = (_) => {'addresses': <Object>[]};
    api.routes['GET /v1/me/chats/c1/shop'] = (_) => {
      'open': true,
      'payment': 'after_accept',
      'pickup': true,
      'delivery': true,
      'zones': [
        {'name': 'Yaba', 'fee_kobo': 100000},
      ],
      'items': [
        {
          'id': 'p1',
          'name': 'Jollof rice & chicken',
          'price_kobo': 450000,
          'available': true,
          'sizes': [
            {'id': 'p1-s', 'variant': {'Size': 'Small'}, 'price_kobo': 300000, 'available': true},
            {'id': 'p1-b', 'variant': {'Size': 'Big'}, 'price_kobo': 600000, 'available': true},
          ],
        },
      ],
    };
    api.routes['POST /v1/me/chats/c1/orders'] = (_) => answer({
      'order': {'reference': 'AK-1001', 'kind': 'app', 'status': 'sent', 'summary': '1 × Jollof rice & chicken (Big)', 'total_kobo': 600000, 'due_kobo': 0, 'pay': false, 'created_at': '2026-12-12T10:00:00Z'},
    }, 201);
    await pump(t, MarketItemScreen(reader: PersonMarket(api.auth(), _open), business: 'b1', item: 'p1', kind: 'product'));
    expect(find.text('Jollof rice & chicken'), findsOneWidget);
    expect(find.text('₦3,000'), findsOneWidget, reason: 'the first size there is');
    expect(find.text('Only 3 left'), findsOneWidget);
    expect(find.text('Sold by'), findsOneWidget);
    expect(find.text('Pick it up'), findsOneWidget);
    expect(find.text('More from Ada’s Kitchen'), findsOneWidget);
    // Its ratings: the stars under the name, the Ratings section with the
    // newest words, and the business's own stars on Sold by.
    expect(find.text('4.7 · 128 ratings'), findsOneWidget);
    expect(find.text('Ratings'), findsOneWidget);
    expect(find.text('128 ratings from people who ordered it', skipOffstage: false), findsOneWidget);
    expect(find.text('Chidi O.', skipOffstage: false), findsOneWidget);
    expect(find.text('Tasty, a little too much pepper for me.', skipOffstage: false), findsOneWidget);
    expect(find.bySemanticsLabel(RegExp('^Ada’s Kitchen. 4.6 stars from 212 ratings. Open now'), skipOffstage: false), findsOneWidget);
    await press(t, find.text('Big · ₦6,000'));
    expect(find.text('₦6,000'), findsOneWidget, reason: 'the price follows the size');
    await t.tap(find.text('Family · ₦9,000'));
    await t.pump();
    expect(find.text('₦6,000'), findsOneWidget, reason: 'a size sold out cannot be chosen');

    await press(t, find.bySemanticsLabel('Order from Ada’s Kitchen'));
    await press(t, find.text('Start the chat'));
    expect(api.body(api.sent('POST', '/v1/me/chats').single), {'business_id': 'b1', 'from': 'discover'});
    expect(find.text('Check your order'), findsOneWidget, reason: 'the chat shop’s own check step');
    await press(t, find.textContaining('Place order'));
    final placed = api.sent('POST', '/v1/me/chats/c1/orders').single;
    expect(api.body(placed)['lines'], [
      {'item_id': 'p1-b', 'quantity': 1, 'seen_price_kobo': 600000},
    ]);
    expect(api.body(placed)['fulfilment'], 'pickup');
    expect(placed.headers['Idempotency-Key'], isNotNull);
    await t.pump(const Duration(seconds: 3));
    await settle(t);
    expect(opened, ['c1'], reason: 'placed: the chat opens');
    await drain(t);
  });

  testWidgets('a shop that offers neither pickup nor delivery: the order goes, saying nothing of it', (t) async {
    phone(t, 1600);
    final api = marketApi();
    api.routes['POST /v1/me/chats'] = (_) => chat(name: 'Ada’s Kitchen', offers: 'no', ask: false);
    api.routes['POST /v1/me/chats/c1/orders'] = (_) => answer({
      'order': {'reference': 'AK-1001', 'kind': 'app', 'status': 'sent', 'summary': '1 × Jollof rice & chicken', 'total_kobo': 300000, 'due_kobo': 0, 'pay': false, 'created_at': '2026-12-12T10:00:00Z'},
    }, 201);
    api.routes['GET /v1/discover/b1/items/p1'] = (_) {
      final p = productPage();
      (p['item'] as Map).remove('sizes');
      return p;
    };
    api.routes['GET /v1/me/chats/c1/shop'] = (_) => {
      'open': true,
      'payment': 'after_accept',
      'pickup': false,
      'delivery': false,
      'zones': <Object>[],
      'items': [
        {'id': 'p1', 'name': 'Jollof rice & chicken', 'price_kobo': 300000, 'available': true},
      ],
    };
    await pump(t, MarketItemScreen(reader: PersonMarket(api.auth(), _open), business: 'b1', item: 'p1', kind: 'product'));
    await press(t, find.bySemanticsLabel('Order from Ada’s Kitchen'));
    await press(t, find.text('Start the chat'));
    expect(find.text('Ada’s Kitchen will tell you here how you get it.'), findsOneWidget);
    await press(t, find.textContaining('Place order'));
    expect(api.body(api.sent('POST', '/v1/me/chats/c1/orders').single).containsKey('fulfilment'), isFalse);
    await t.pump(const Duration(seconds: 3));
    await drain(t);
  });

  testWidgets('an item that did not load says so and is tried again; one taken out says it is gone', (t) async {
    phone(t, 1600);
    final api = marketApi();
    final page = api.routes['GET /v1/discover/b1/items/p1']!;
    api.routes['GET /v1/discover/b1/items/p1'] = (_) => throw http.ClientException('no connection');
    await pump(t, MarketItemScreen(reader: PersonMarket(api.auth(), _open), business: 'b1', item: 'p1', kind: 'product'));
    expect(find.text('Not here any more'), findsNothing);
    expect(find.text('This did not load'), findsOneWidget);
    api.routes['GET /v1/discover/b1/items/p1'] = page;
    await press(t, find.text('Try again'));
    expect(find.text('Sold by'), findsOneWidget);
    await drain(t);
    api.routes.remove('GET /v1/discover/b1/items/p1');
    await pump(t, const SizedBox());
    await pump(t, MarketItemScreen(reader: PersonMarket(api.auth(), _open), business: 'b1', item: 'p1', kind: 'product'));
    expect(find.text('Not here any more'), findsOneWidget);
    await drain(t);
  });

  testWidgets('free times that did not load are not “no free times”: tried again', (t) async {
    phone(t, 1600);
    final api = marketApi();
    const path = 'GET /v1/discover/b2/services/s1/times';
    final times = api.routes[path]!;
    api.routes[path] = (_) => answer({'error': 'Not now'}, 503);
    await pump(t, MarketItemScreen(reader: PersonMarket(api.auth(), _open), business: 'b2', item: 's1', kind: 'service'));
    expect(find.textContaining('No free times'), findsNothing);
    expect(find.text('The free times did not load.'), findsOneWidget);
    api.routes[path] = times;
    await press(t, find.text('Try again'));
    expect(find.text('Book today, 15:30'), findsOneWidget);
    await drain(t);
  });

  testWidgets('a category’s Businesses: the rest on Show more', (t) async {
    phone(t, 1600);
    final api = marketApi();
    api.routes['POST /v1/discover/search'] = (r) => api.body(r)['offset'] == null
        ? {'results': [openNear('b1', 'Ada’s Kitchen'), openNear('b3', 'FreshPress Juices')], 'more': true}
        : {'results': [openNear('b3', 'FreshPress Juices'), openNear('b4', 'Kola’s Bakery')], 'more': false};
    await pump(t, MarketCategoryScreen(reader: PersonMarket(api.auth(), _open), category: 'food', area: 'Yaba'));
    await press(t, find.bySemanticsLabel('Businesses'));
    await press(t, find.text('Show more businesses'));
    expect(api.body(api.sent('POST', '/v1/discover/search').last), {'area': 'Yaba', 'categories': ['food'], 'offset': 2});
    expect(find.text('Kola’s Bakery'), findsOneWidget);
    expect(find.text('FreshPress Juices'), findsOneWidget);
    expect(find.text('Show more businesses'), findsNothing);
    await drain(t);
  });

  testWidgets('a product whose business we chat with: its chat, no new one', (t) async {
    phone(t, 1600);
    final api = marketApi();
    api.routes['GET /v1/discover/b1/items/p1'] = (_) => productPage(chat: 'c7');
    api.routes['GET /v1/me/chats/c7'] = (_) => chat(id: 'c7', name: 'Ada’s Kitchen', offers: 'no', ask: false);
    await pump(t, MarketItemScreen(reader: PersonMarket(api.auth(), _open), business: 'b1', item: 'p1', kind: 'product'));
    await press(t, find.bySemanticsLabel('Chat with Ada’s Kitchen'));
    expect(api.sent('POST', '/v1/me/chats'), isEmpty);
    expect(opened, ['c7']);
    await drain(t);
  });

  testWidgets('a service: the next free time chosen, another day and time, Book sends the start with a key and opens the chat', (t) async {
    phone(t, 1600);
    final api = marketApi();
    api.routes['POST /v1/me/chats'] = (_) => chat(id: 'c2', name: 'Glow Beauty Lounge', offers: 'no', ask: false);
    api.routes['POST /v1/me/chats/c2/bookings'] = (_) => answer({
      'booking': {'reference': 'BK-1', 'service_id': 's1', 'service_name': 'Knotless braids, mid-back', 'starts_at': '2026-12-14T09:00:00Z', 'ends_at': '2026-12-14T13:00:00Z'},
    }, 201);
    await pump(t, MarketItemScreen(reader: PersonMarket(api.auth(), _open), business: 'b2', item: 's1', kind: 'service'));
    expect(find.text('About 4 hours'), findsOneWidget);
    expect(find.text('Book today, 15:30'), findsOneWidget, reason: 'the next free time, chosen');
    expect(find.bySemanticsLabel('Sunday 13 December'), findsOneWidget);
    final sunday = t.getSemantics(find.bySemanticsLabel('Sunday 13 December'));
    expect(sunday.flagsCollection.isEnabled, isNot(true), reason: 'no free time on Sunday');
    await press(t, find.bySemanticsLabel('Monday 14 December'));
    expect(api.sent('GET', '/v1/discover/b2/services/s1/times').last.url.queryParameters['day'], '2026-12-14');
    expect(find.text('Pick a time'), findsWidgets, reason: 'another day: no time chosen');
    await press(t, find.text('10:00'));
    expect(find.text('Book Mon 14 Dec, 10:00'), findsOneWidget);
    await press(t, find.text('Book Mon 14 Dec, 10:00'));
    await press(t, find.text('Start the chat'));
    final booked = api.sent('POST', '/v1/me/chats/c2/bookings').single;
    expect(api.body(booked)['service_id'], 's1');
    expect(DateTime.parse(api.body(booked)['start'] as String), DateTime.utc(2026, 12, 14, 9));
    expect(booked.headers['Idempotency-Key'], startsWith('book-'));
    expect(opened, ['c2']);
    await drain(t);
  });

  testWidgets('drawn, light and dark', (t) async {
    phone(t, 844);
    final api = marketApi();
    await pump(t, DiscoverTab(auth: api.auth(), onOpenChat: _open));
    await looks(t, 'discover-market');
    await drain(t);
    await pump(t, MarketCategoryScreen(reader: PersonMarket(api.auth(), _open), category: 'food', area: 'Yaba', onArea: discoverAreaPicker));
    await looks(t, 'market-category');
    await drain(t);
    await pump(t, MarketItemScreen(reader: PersonMarket(api.auth(), _open), business: 'b1', item: 'p1', kind: 'product'));
    await looks(t, 'market-product');
    await drain(t);
    await pump(t, MarketItemScreen(reader: PersonMarket(api.auth(), _open), business: 'b2', item: 's1', kind: 'service'));
    await looks(t, 'market-service');
    await drain(t);
  });

  group('Find a business', () {
    Future<(ChatsData, Fixture)> business(WidgetTester t, {String connect = 'none'}) async {
      final f = Fixture('explore');
      final sent = <String>[];
      final chats = ChatsData(
        f.auth(
          also: (req) async {
            final path = '${req.method} ${req.url.path}';
            if (path == 'GET /v1/explore/w/items/w1') {
              return answer({...productPage(connect: connect), 'business': {...productPage()['business'] as Map, 'id': 'w', 'name': 'Bayo Rice Mills'}});
            }
            if (path == 'POST /v1/links') {
              sent.add(req.body);
              return answer({'link': {'id': 'l1', 'business': 'w', 'name': 'Bayo Rice Mills', 'state': 'requested', 'role': 'supplier', 'asked_by_us': true, 'requested_at': '2026-11-11T12:20:00Z', 'expires_at': '2026-12-11T12:20:00Z'}}, 201);
            }
            if (path == 'POST /v1/explore/home') {
              return answer({'scope': 'anywhere', 'rows': [{'key': 'supplies', 'name': 'Supplies', 'items': [product('w1', 'Rice, 50kg bag', 78000, business: 'w', bizName: 'Bayo Rice Mills', km: null)]}], 'book': <Object>[], 'open_near': <Object>[]});
            }
            return null;
          },
        ),
        now: () => f.at,
      );
      linksSent = sent;
      return (chats, f);
    }

    testWidgets('a product from Find: shop prices, then Connect sends the link request; with no orders taken, Order is off', (t) async {
      phone(t, 1600);
      final (chats, _) = await business(t);
      await pump(t, MarketItemScreen(reader: BusinessMarket(chats, (_) {}), business: 'w', item: 'w1', kind: 'product'));
      expect(find.text('Shop price'), findsOneWidget);
      expect(find.bySemanticsLabel('Chat with Bayo Rice Mills'), findsNothing, reason: 'a business orders in the link’s chat');
      expect(find.text('They are not taking orders right now'), findsOneWidget);
      await press(t, find.text('Connect'));
      await press(t, find.text('Ask to connect'));
      expect(linksSent, hasLength(1));
      expect(linksSent.single, contains('"business":"w"'));
      expect(find.text('You asked to connect'), findsOneWidget);
      await drain(t);
    });

    testWidgets('the start: Supplies over the sections, drawn light and dark', (t) async {
      phone(t, 844);
      final (chats, _) = await business(t);
      await pump(t, ExploreScreen(chats: chats, onOpen: (_) {}));
      expect(find.text('Supplies'), findsOneWidget);
      expect(find.bySemanticsLabel(RegExp('^Rice, 50kg bag. ₦78,000. Bayo Rice Mills')), findsOneWidget);
      await looks(t, 'find-market');
      await drain(t);
    });

    testWidgets('linked: Order, at your price from them', (t) async {
      phone(t, 1600);
      final (chats, _) = await business(t, connect: 'active');
      await pump(t, MarketItemScreen(reader: BusinessMarket(chats, (_) {}), business: 'w', item: 'w1', kind: 'product'));
      expect(find.text('Order from Bayo Rice Mills'), findsOneWidget);
      expect(find.text('Your price from them'), findsOneWidget);
      expect(find.textContaining('Shop price'), findsNothing);
      await drain(t);
    });
  });
}

/// The link requests Find's page sent.
List<String> linksSent = [];
