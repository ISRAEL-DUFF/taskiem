// Find a business, as a person uses it: Connect (a request at once, then
// Requested and Withdraw), an ask answered from its card, a linked
// business messaged, a phone number offered a request, and nothing found.

import 'dart:async';
import 'dart:convert';

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:taskiem/api/api.g.dart';
import 'package:taskiem/chat/chats.dart';
import 'package:taskiem/app/openers.dart';
import 'package:taskiem/chat/explore.dart';
import 'package:taskiem/chat/find_look.dart' show FindAreaSheet, FindCard, FindEmpty;
import 'package:taskiem/kit/mobile.dart' show TkListRow, TkRoundTick;
import 'package:taskiem/chat/shop.dart' show ShopScreen;
import 'package:taskiem/app/links.dart' show openInBrowser;
import 'package:taskiem/kit/hours.dart' show tkHoursNow;
import 'package:taskiem/main.dart';
import 'package:taskiem/theme/theme.dart';

import 'guidelines.dart';
import 'looks.dart';
import 'support.dart';

http.Response _answer(Object body) => http.Response(jsonEncode(body), 200, headers: {'content-type': 'application/json'});

Future<void> _settle(WidgetTester t) async {
  for (var i = 0; i < 8; i++) {
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 40)));
    await t.pump();
  }
}

/// Explore's list (the screen on top), not a card's photos, which swipe across.
final _list = find.byWidgetPredicate((w) => w is Scrollable && w.axisDirection == AxisDirection.down).last;

void main() {
  test('what a card offers, and its line (explore.test.ts)', () {
    expect(cardOffer('none'), 'connect');
    expect(cardOffer('ended'), 'connect');
    expect(cardOffer('not_accepted'), 'connect');
    expect(cardOffer('requested'), 'requested');
    expect(cardOffer('active'), 'message');
    expect(cardOffer('asked_us'), 'asked');
    expect(cardOffer('blocked'), isNull);
    ExploreCard c({String? tagline, String? area, bool? delivers, String? vehicle, List<String>? areas, String? available}) => ExploreCard(
      business: 'b',
      name: 'B',
      logo: false,
      photos: 0,
      captions: const [],
      state: 'none',
      v: '1',
      tagline: tagline,
      area: area,
      delivers: delivers,
      vehicle: vehicle,
      deliveryAreas: areas,
      available: available,
    );
    expect(exploreLine(c(tagline: 'Cement and sand', area: 'Ikeja')), 'Cement and sand · Ikeja');
    expect(exploreLine(c(area: 'Ikeja')), 'Ikeja');
    expect(exploreLine(c()), '');
    expect(exploreLine(c(delivers: true, vehicle: 'bike', areas: ['Lekki', 'Ajah'], available: 'free')), 'Delivers by bike · Lekki, Ajah · Free now');
  });

  test('first picks (§2.3): Featured first, then near us or across Nigeria, each once, only those that can be asked', () {
    ExploreCard c(String b, [String state = 'none']) => ExploreCard(business: b, name: b, logo: false, photos: 0, captions: const [], state: state, v: '1');
    final r = ExploreResult(
      results: const [],
      near: [c('n1'), c('n2', 'active')],
      nearMore: false,
      fresh: [c('x1')],
      more: false,
      delivery: const [],
      deliveryMore: false,
      featured: [c('f1'), c('n1')],
      across: [c('a1')],
    );
    expect(firstPicks(r).map((x) => x.business), ['f1', 'n1', 'a1']);
  });

  testWidgets('no one near us: Across Nigeria in Near you\'s place', (t) async {
    t.view.physicalSize = const Size(390, 844);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
    await loadFonts();
    final f = Fixture('explore');
    Map<String, Object?> card(String id, String name) => {'business': id, 'name': name, 'logo': false, 'photos': 0, 'captions': <Object>[], 'state': 'none', 'v': '1'};
    final chats = ChatsData(
      f.auth(also: (req) async => req.url.path == '/v1/explore' && req.method == 'GET' && req.url.queryParameters.isEmpty
          ? _answer({'results': <Object>[], 'near': <Object>[], 'near_more': false, 'fresh': <Object>[], 'more': false, 'delivery': <Object>[], 'delivery_more': false,
              'across': [card('a1', 'Kano Leather Works')], 'across_more': false})
          : null),
      now: () => f.at,
    );
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: ChatsScreen(data: chats, onOpen: (_) {})));
    await _settle(t);
    await t.tap(find.bySemanticsLabel('Find a business to link with'));
    await t.pumpAndSettle();
    await _settle(t);
    expect(find.text('Across Nigeria'), findsOneWidget);
    expect(find.text('Kano Leather Works'), findsOneWidget);
    expect(find.textContaining('Near you', findRichText: true), findsNothing);
  });

  group('the screen', () {
    setUpAll(loadFonts);

    Future<(List<(String, String, Object?)>, List<LinkConversation>)> open(WidgetTester t, {Future<http.Response?> Function(http.Request)? also}) async {
      t.view.physicalSize = const Size(390, 844);
      t.view.devicePixelRatio = 1;
      addTearDown(t.view.reset);
      final f = Fixture('explore');
      final sent = <(String, String, Object?)>[];
      final opened = <LinkConversation>[];
      final chats = ChatsData(
        f.auth(also: (req) async {
          final own = await also?.call(req);
          if (own != null) return own;
          // Reads (the market's rows are a read too) are not what was sent.
          if (req.method == 'GET' || req.url.path == '/v1/explore/home') return null;
          sent.add((req.method, req.url.path, req.body.isEmpty ? null : jsonDecode(req.body)));
          return _answer(<String, Object>{});
        }),
        now: () => f.at,
      );
      await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: ChatsScreen(data: chats, onOpen: opened.add)));
      await _settle(t);
      await t.tap(find.bySemanticsLabel('Find a business to link with'));
      await t.pumpAndSettle();
      await _settle(t);
      return (sent, opened);
    }

    Future<void> tapIn(WidgetTester t, Finder f) async {
      // Down the list until its card is built, then into sight.
      final list = t.state<ScrollableState>(_list);
      while (f.evaluate().isEmpty && list.position.pixels < list.position.maxScrollExtent) {
        list.position.jumpTo((list.position.pixels + 300).clamp(0, list.position.maxScrollExtent));
        await t.pump();
      }
      await t.ensureVisible(f.first);
      await t.pump();
      await t.tap(f.first);
      await _settle(t);
    }

    testWidgets('Connect: asked at once, then Requested, and withdrawn', (t) async {
      final (sent, _) = await open(t);
      expect(find.textContaining('Near you', findRichText: true), findsOneWidget);
      await tapIn(t, find.bySemanticsLabel('Connect with Akoka Print Hub'));
      expect((sent.single.$1, sent.single.$2), ('POST', '/v1/links'));
      expect(sent.single.$3, {'business': '01a1cc22-8835-7982-af30-d991abf8ce92', 'role': 'both'});
      expect(find.text('Asked Akoka Print Hub to link'), findsOneWidget);
      expect(find.bySemanticsLabel('Connect with Akoka Print Hub'), findsNothing, reason: 'Requested now, in every section');
      await t.pump(const Duration(seconds: 5));
    });

    testWidgets('a request of ours withdrawn from its card', (t) async {
      final (sent, _) = await open(t);
      await tapIn(t, find.bySemanticsLabel('Withdraw request to Ifeoma Packaging'));
      expect(sent.single.$2, matches(RegExp(r'^/v1/links/[^/]+/cancel$')));
      expect(find.text('Request withdrawn'), findsOneWidget);
      await t.pump(const Duration(seconds: 5));
    });

    testWidgets('their ask accepted from its card', (t) async {
      final (sent, _) = await open(t);
      await tapIn(t, find.bySemanticsLabel("Accept Kola's Bakery's request to link"));
      expect(sent.single.$2, matches(RegExp(r'^/v1/links/[^/]+/accept$')));
      expect(find.text("Linked with Kola's Bakery"), findsOneWidget);
      await t.pump(const Duration(seconds: 5));
    });

    testWidgets('a request to link arriving while Explore is open: its card offers Accept at once', (t) async {
      final f = Fixture('explore');
      var arrived = false;
      await open(
        t,
        also: (req) async {
          if (req.method != 'GET' || req.url.path != '/v1/links') return null;
          final j = f.json('/v1/links');
          if (!arrived) (j['links'] as List).removeWhere((l) => (l as Map)['name'] == "Kola's Bakery");
          return _answer(j);
        },
      );
      final accept = find.bySemanticsLabel("Accept Kola's Bakery's request to link");
      final list = t.state<ScrollableState>(_list);
      Future<bool> seen() async {
        list.position.jumpTo(0);
        await t.pump();
        while (accept.evaluate().isEmpty && list.position.pixels < list.position.maxScrollExtent) {
          list.position.jumpTo((list.position.pixels + 300).clamp(0, list.position.maxScrollExtent));
          await t.pump();
        }
        return accept.evaluate().isNotEmpty;
      }

      expect(await seen(), isFalse, reason: 'not asked yet');
      arrived = true;
      await t.widget<ChatsScreen>(find.byType(ChatsScreen, skipOffstage: false)).data.load();
      await _settle(t);
      expect(await seen(), isTrue);
    });

    http.Response found(String q) => _answer({
      'results': [
        {'business': q, 'name': 'Found $q', 'logo': false, 'photos': 0, 'captions': <Object>[], 'state': 'none', 'v': '1'},
      ],
      'near': <Object>[],
      'near_more': false,
      'fresh': <Object>[],
      'more': false,
      'delivery': <Object>[],
      'delivery_more': false,
    });

    testWidgets('an answer to words typed before is let go', (t) async {
      final gate = Completer<void>();
      await open(
        t,
        also: (req) async {
          final q = req.url.queryParameters['q'];
          if (req.url.path != '/v1/explore' || q == null) return null;
          if (q == 'ri') await gate.future;
          return found(q);
        },
      );
      for (final q in ['ri', 'rice']) {
        await t.enterText(find.byType(EditableText), q);
        await t.pump(const Duration(milliseconds: 300));
        await _settle(t);
      }
      expect(find.text('Found rice'), findsOneWidget);
      gate.complete();
      await _settle(t);
      expect(find.text('Found rice'), findsOneWidget);
    });

    testWidgets('a search that does not go says so, and is tried again', (t) async {
      var up = false;
      await open(
        t,
        also: (req) async {
          final q = req.url.queryParameters['q'];
          if (req.url.path != '/v1/explore' || q == null) return null;
          if (!up) throw http.ClientException('no connection');
          return found(q);
        },
      );
      await t.enterText(find.byType(EditableText), 'rice');
      await t.pump(const Duration(milliseconds: 300));
      await _settle(t);
      expect(find.text('The search did not go'), findsOneWidget);
      up = true;
      await t.tap(find.text('Try again'));
      await _settle(t);
      expect(find.text('Found rice'), findsOneWidget);
      expect(find.text('The search did not go'), findsNothing);
    });

    testWidgets('searched: a linked business messaged, in Explore\'s place', (t) async {
      final (_, opened) = await open(t);
      await t.enterText(find.byType(EditableText), 'rice');
      await t.pump(const Duration(milliseconds: 300));
      await _settle(t);
      expect(find.text('1 found'), findsOneWidget);
      await looks(t, 'find-search');
      await t.tap(find.bySemanticsLabel('Message Bayo Rice Mills'));
      await _settle(t);
      await t.pumpAndSettle();
      expect(opened.single.name, 'Bayo Rice Mills');
      expect(find.bySemanticsLabel('Search businesses'), findsNothing, reason: 'Explore gone');
    });

    testWidgets('a phone number: a request sent to it; nothing found says so', (t) async {
      final (sent, _) = await open(
        t,
        also: (req) async => req.url.path == '/v1/explore' && req.url.queryParameters.containsKey('q')
            ? _answer({
                'results': <Object>[],
                'near': <Object>[],
                'near_more': false,
                'fresh': <Object>[],
                'more': false,
                'delivery': <Object>[],
                'delivery_more': false,
                if (req.url.queryParameters['q'] == '08035550101') 'blind': {'kind': 'phone', 'shown': '+234 803 555 0101'},
              })
            : null,
      );
      await t.enterText(find.byType(EditableText), 'zzz');
      await t.pump(const Duration(milliseconds: 300));
      await _settle(t);
      expect(find.text('No business found for “zzz”'), findsOneWidget);
      expect(find.bySemanticsLabel('Look anywhere in Nigeria'), findsOneWidget);
      await looks(t, 'find-nothing');
      // The cross empties the box: the start page again.
      await t.tap(find.bySemanticsLabel('Clear the search'));
      await _settle(t);
      expect(find.text('No business found for “zzz”'), findsNothing);
      expect(find.bySemanticsLabel('Clear the search'), findsNothing);
      await t.enterText(find.byType(EditableText), '08035550101');
      await t.pump(const Duration(milliseconds: 300));
      await _settle(t);
      expect(find.text('Ask +234 803 555 0101 to link?'), findsOneWidget);
      await looks(t, 'find-number');
      await t.tap(find.bySemanticsLabel('Send request'));
      await _settle(t);
      expect(sent.single.$3, {'phone': '08035550101', 'role': 'both'});
      expect(find.text('Request sent'), findsOneWidget);
      await t.pump(const Duration(seconds: 5));
    });

    // A business's page (biz_page.dart), the same page Discover opens.
    const akoka = '01a1cc22-8835-7982-af30-d991abf8ce92';
    const bayo = '01a1cc21-b81d-78dc-9ad5-44b8367cc45d';
    Map<String, Object?> page(String id, String name, String state, {bool full = true}) => {
      'card': {'business': id, 'name': name, 'area': 'Yaba, Lagos', 'tagline': 'Menus, flyers and banners', 'logo': false, 'photos': 0, 'captions': <Object>[], 'state': state, 'v': '1', 'categories': ['services']},
      if (full) ...{
        'listed': true,
        'has_shop': true,
        'has_book': true,
        'shop': 'https://akoka.shops.taskiem.test',
        'hours': {
          'days': [
            for (var i = 0; i < 5; i++)
              [
                {'open': '10:00', 'close': '18:00'},
              ],
            <Object>[],
            <Object>[],
          ],
        },
        'open_now': true,
        'line': 'Open now, closes at 18:00',
        'address': '4 Herbert Macaulay Way, Yaba',
        'map_link': 'https://maps.example/akoka',
      },
    };

    Finder inPage(Finder f) => find.descendant(of: find.byType(ExploreBizScreen), matching: f);

    testWidgets('a row opens the business\'s page, not a card: Connect, then Requested with Withdraw, on the page', (t) async {
      tkHoursNow = () => DateTime.utc(2026, 12, 10, 13);
      final posted = <String>[];
      final (sent, _) = await open(
        t,
        also: (req) async {
          if (req.method == 'GET' && req.url.path == '/v1/explore/$akoka') return _answer(page(akoka, 'Akoka Print Hub', 'none'));
          if (req.method == 'POST' && req.url.path == '/v1/links') {
            posted.add(req.body);
            return _answer({
              'link': {'id': 'L9', 'business': akoka, 'name': 'Akoka Print Hub', 'state': 'requested', 'role': 'both', 'asked_by_us': true, 'requested_at': '2026-11-11T19:43:19Z', 'expires_at': '2026-12-11T19:43:19Z'},
            });
          }
          return null;
        },
      );
      await tapIn(t, find.text('Akoka Print Hub'));
      await t.pump(const Duration(seconds: 1)); // slid in
      expect(find.byType(ExploreBizScreen), findsOneWidget, reason: 'its page, pushed as Discover\'s is');
      expect(find.bySemanticsLabel('Photos of Akoka Print Hub'), findsNothing, reason: 'not the card over the list');
      expect(inPage(find.text('Opening hours')), findsOneWidget);
      expect(inPage(find.text('Mon to Fri, 10:00–18:00')), findsOneWidget);
      expect(inPage(find.text('4 Herbert Macaulay Way, Yaba')), findsOneWidget);
      expect(inPage(find.text('For businesses')), findsOneWidget);
      expect(inPage(find.text('Book')), findsNothing, reason: 'Book books through the linked chat');
      await t.tap(inPage(find.bySemanticsLabel('Connect with Akoka Print Hub')));
      await _settle(t);
      expect(jsonDecode(posted.single), {'business': akoka, 'role': 'both'});
      expect(find.text('Asked Akoka Print Hub to link'), findsOneWidget);
      expect(inPage(find.text('You asked to link')), findsOneWidget);
      await t.pump(const Duration(seconds: 5));
      await looks(t, 'business-page-you-asked');
      await t.tap(inPage(find.bySemanticsLabel('Withdraw request to Akoka Print Hub')));
      await _settle(t);
      expect(sent.single.$2, '/v1/links/L9/cancel');
      expect(find.text('Request withdrawn'), findsOneWidget);
      expect(inPage(find.bySemanticsLabel('Connect with Akoka Print Hub')), findsOneWidget, reason: 'Connect again');
      await t.pump(const Duration(seconds: 5));
    });

    testWidgets('Their shop: their page on the web before linking; once linked, our chat with them and their shop over it', (t) async {
      final opened = <Uri>[];
      final was = openInBrowser;
      openInBrowser = (u) async {
        opened.add(u);
        return true;
      };
      addTearDown(() => openInBrowser = was);
      final (_, chats) = await open(
        t,
        also: (req) async => req.method == 'GET' && req.url.path == '/v1/explore/$akoka'
            ? _answer(page(akoka, 'Akoka Print Hub', 'none'))
            : req.method == 'GET' && req.url.path == '/v1/explore/$bayo'
            ? _answer(page(bayo, 'Bayo Rice Mills', 'active'))
            : null,
      );
      await tapIn(t, find.text('Akoka Print Hub'));
      await t.pump(const Duration(seconds: 1)); // slid in
      await t.tap(inPage(find.bySemanticsLabel('Their shop: look at Akoka Print Hub’s page')));
      await _settle(t);
      expect(opened, [Uri.parse('https://akoka.shops.taskiem.test')]);
      expect(inPage(find.text('Visit their page')), findsNothing, reason: 'Their shop says it');
      await t.tap(inPage(find.bySemanticsLabel('Back to Find a business')).first);
      await t.pumpAndSettle();

      await t.enterText(find.byType(EditableText), 'rice');
      await t.pump(const Duration(milliseconds: 300));
      await _settle(t);
      await t.tap(find.text('Bayo Rice Mills').first);
      await _settle(t);
      await t.pumpAndSettle();
      expect(inPage(find.bySemanticsLabel('Message Bayo Rice Mills')), findsOneWidget);
      expect(inPage(find.text('Book')), findsOneWidget, reason: 'linked: Book through the chat');
      await t.tap(inPage(find.bySemanticsLabel('Their shop: order from Bayo Rice Mills')));
      await _settle(t);
      await t.pumpAndSettle();
      expect(chats.single.name, 'Bayo Rice Mills', reason: 'the chat opened in Find a business\'s place');
      expect(find.bySemanticsLabel('Search businesses'), findsNothing, reason: 'Find a business gone');
      expect(find.byType(ShopScreen), findsOneWidget, reason: 'their shop over the chat');
    });

    testWidgets('a page with only its card: no hours, no Where they are, no Report, no Their shop', (t) async {
      await open(t);
      await tapIn(t, find.text('Akoka Print Hub'));
      await t.pump(const Duration(seconds: 1)); // slid in
      expect(find.byType(ExploreBizScreen), findsOneWidget);
      expect(inPage(find.text('Menus, flyers and banners')), findsOneWidget);
      for (final gone in ['Opening hours', 'Where they are', 'Open in your map', 'Their shop', 'Book', 'Share']) {
        expect(find.text(gone), findsNothing, reason: '$gone: no data, no row');
      }
      expect(find.textContaining('Report'), findsNothing);
      expect(inPage(find.bySemanticsLabel('Connect with Akoka Print Hub')), findsOneWidget);
    });

    testWidgets('the page drawn, light and dark', (t) async {
      tkHoursNow = () => DateTime.utc(2026, 12, 10, 13);
      await open(t, also: (req) async => req.method == 'GET' && req.url.path == '/v1/explore/$akoka' ? _answer(page(akoka, 'Akoka Print Hub', 'none')) : null);
      await tapIn(t, find.text('Akoka Print Hub'));
      await t.pump(const Duration(seconds: 1)); // slid in
      await looks(t, 'business-page-find');
      await expectPressable(t);
    });

    testWidgets('they asked: said over Accept, with Not now under it', (t) async {
      tkHoursNow = () => DateTime.utc(2026, 12, 10, 13);
      await open(t);
      await tapIn(t, find.text("Kola's Bakery"));
      await t.pump(const Duration(seconds: 1)); // slid in
      expect(inPage(find.text('They asked to link with you')), findsOneWidget);
      expect(inPage(find.bySemanticsLabel("Accept Kola's Bakery's request to link")), findsOneWidget);
      expect(inPage(find.bySemanticsLabel("Not now: say no to Kola's Bakery")), findsOneWidget);
      await looks(t, 'business-page-they-asked');
    });
  });

  group('the start page (X2–X4)', () {
    setUpAll(loadFonts);
    setUp(RecentlyViewed.clear);

    Map<String, Object?> card(String id, String name, {int links = 0, List<String> cats = const []}) => {
      'business': id,
      'name': name,
      'logo': false,
      'photos': 0,
      'captions': <Object>[],
      'state': 'none',
      'v': '1',
      'tagline': 'Wholesale',
      'categories': cats,
      if (links > 0) 'links': links,
    };

    testWidgets('Featured, Trusted, Popular with its count, the categories, and Recently viewed', (t) async {
      t.view.physicalSize = const Size(390, 844);
      t.view.devicePixelRatio = 1;
      addTearDown(t.view.reset);
      final f = Fixture('explore');
      final asked = <Map<String, String>>[];
      final chats = ChatsData(
        f.auth(also: (req) async {
          if (req.url.path != '/v1/explore' || req.method != 'GET') return req.method == 'GET' ? null : _answer(<String, Object>{});
          asked.add(req.url.queryParameters);
          if (req.url.queryParameters['section'] == 'category') {
            return _answer({
              'results': <Object>[], 'near': <Object>[], 'near_more': false, 'fresh': <Object>[], 'more': false, 'delivery': <Object>[], 'delivery_more': false,
              'in_category': [card('c1', 'Mama Put Foods', cats: ['food']), card('c2', 'Zobo Republic', cats: ['food'])], 'category_more': false,
            });
          }
          return _answer({
            'results': <Object>[], 'near': <Object>[], 'near_more': false, 'delivery': <Object>[], 'delivery_more': false,
            'fresh': [card('n1', 'Newcomer Ltd')], 'more': false,
            'featured': [card('f1', 'Lagos Grains', cats: ['food', 'farm']), card('f2', 'Ade Blocks', cats: ['building'])],
            'trusted': [card('t1', 'Trusty Traders')], 'trusted_more': false,
            'popular': [card('p1', 'Busy Bee Supplies', links: 20)], 'popular_more': false,
            'categories': [
              {'key': 'food', 'name': 'Food and drinks', 'n': 2},
              {'key': 'farm', 'name': 'Farm produce', 'n': 0},
            ],
          });
        }),
        now: () => f.at,
      );
      await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: ChatsScreen(data: chats, onOpen: (_) {})));
      await _settle(t);
      await t.tap(find.bySemanticsLabel('Find a business to link with'));
      await t.pumpAndSettle();
      await _settle(t);

      expect(find.bySemanticsLabel('Filters: all categories'), findsOneWidget, reason: 'Filters for several at once, beside the category chips');
      expect(find.bySemanticsLabel('Farm produce'), findsOneWidget, reason: 'the categories as chips with icons, across');
      expect(find.text('Featured'), findsOneWidget);
      expect(find.text('Lagos Grains'), findsOneWidget);
      final list = t.state<ScrollableState>(_list);
      Future<void> down(Finder f) async {
        list.position.jumpTo(0);
        await t.pump();
        while (f.evaluate().isEmpty && list.position.pixels < list.position.maxScrollExtent) {
          list.position.jumpTo((list.position.pixels + 300).clamp(0, list.position.maxScrollExtent));
          await t.pump();
        }
        expect(f, findsWidgets);
      }

      await down(find.text('Trusted on Taskiem'));
      await down(find.bySemanticsLabel(RegExp(r'Linked with 20\+ businesses')));
      await down(find.text('New on Taskiem'));
      expect(find.text('Recently viewed'), findsNothing);

      // Acted on: first in Recently viewed, kept for next time.
      await down(find.bySemanticsLabel('Connect with Trusty Traders'));
      await t.ensureVisible(find.bySemanticsLabel('Connect with Trusty Traders'));
      await t.tap(find.bySemanticsLabel('Connect with Trusty Traders'));
      await _settle(t);
      await t.pump(const Duration(seconds: 5));
      expect(RecentlyViewed.read().map((c) => c.name), ['Trusty Traders']);

      // Filters: every category in a sheet with its count, several at
      // once; their businesses in the sections' place, the chosen ones as
      // chips with ✕; Clear, back to the sections.
      list.position.jumpTo(0);
      await t.pump();
      await t.tap(find.bySemanticsLabel('Filters: all categories'));
      await t.pumpAndSettle();
      expect(find.text('2 businesses'), findsOneWidget);
      await t.tap(find.byKey(const ValueKey('filter food')));
      await t.pump();
      await t.tap(find.byKey(const ValueKey('filter farm')));
      await t.pump();
      expect(find.text('2 chosen'), findsOneWidget);
      await t.tap(find.text('Show businesses'));
      await t.pumpAndSettle();
      await _settle(t);
      expect(asked.last, {'section': 'category', 'categories': 'food,farm'});
      expect(find.bySemanticsLabel('Filters, 2 on'), findsOneWidget);
      expect(find.text('Across Nigeria'), findsOneWidget);
      await looks(t, 'find-kind');
      expect(find.text('Mama Put Foods'), findsOneWidget);
      expect(find.text('Wholesale · Food and drinks'), findsNothing, reason: 'what it sells, its line; no chips on a row');
      expect(find.text('Featured'), findsNothing);
      // A chip that is on, tapped: off.
      await t.ensureVisible(find.bySemanticsLabel('Farm produce'));
      await t.pump();
      await t.tap(find.bySemanticsLabel('Farm produce'));
      await _settle(t);
      expect(asked.last, {'section': 'category', 'categories': 'food'});
      await t.ensureVisible(find.bySemanticsLabel('Clear the search and filters'));
      await t.pump();
      await t.tap(find.bySemanticsLabel('Clear the search and filters'));
      await _settle(t);
      expect(find.bySemanticsLabel('Filters: all categories'), findsOneWidget);
      expect(find.text('Featured'), findsOneWidget);
      // Each business once: Trusty Traders, viewed, is shown under Trusted
      // on Taskiem, so Recently viewed has no one else to show.
      await down(find.text('Trusted on Taskiem'));
      expect(find.text('Trusty Traders'), findsOneWidget);
      expect(find.text('Recently viewed'), findsNothing);
    });
  });

  testWidgets('drawn as Discover: Near you as cards, each business once, category chips, the area in the search, Connect from a card', (t) async {
    t.view.physicalSize = const Size(390, 844);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
    await loadFonts();
    RecentlyViewed.clear();
    final was = Openers.businessProfile;
    var profile = 0;
    Openers.businessProfile = (_) => profile++;
    addTearDown(() => Openers.businessProfile = was);
    Map<String, Object?> card(String id, String name, {List<String> cats = const ['food'], bool delivers = false}) =>
        {'business': id, 'name': name, 'logo': false, 'photos': 0, 'captions': <Object>[], 'state': 'none', 'v': '1', 'tagline': 'Jollof and small chops', 'area': 'Yaba', 'categories': cats, 'delivers': delivers};
    final f = Fixture('explore');
    final asked = <Map<String, String>>[];
    final sent = <(String, Object?)>[];
    final chats = ChatsData(
      f.auth(also: (req) async {
        if (req.method != 'GET' && req.url.path != '/v1/explore/home') {
          sent.add((req.url.path, req.body.isEmpty ? null : jsonDecode(req.body)));
          return _answer(<String, Object>{});
        }
        if (req.url.path != '/v1/explore') return null;
        asked.add(req.url.queryParameters);
        if (req.url.queryParameters['section'] == 'category') {
          return _answer({
            'results': <Object>[], 'near': <Object>[], 'near_more': false, 'fresh': <Object>[], 'more': false, 'delivery': <Object>[], 'delivery_more': false,
            'in_category': [card('c1', 'Mama Put Foods')], 'category_more': false,
          });
        }
        return _answer({
          'results': <Object>[], 'area': 'Yaba, Lagos',
          'near': [card('n1', 'Mama’s Kitchen', delivers: true), card('n2', 'Bola Stores', cats: ['home'])], 'near_more': true,
          'trusted': [card('n1', 'Mama’s Kitchen', delivers: true), card('t1', 'Trusty Traders', cats: ['wholesale'])], 'trusted_more': false,
          'delivery': [card('n2', 'Bola Stores', cats: ['home'])], 'delivery_more': false,
          'fresh': [card('t1', 'Trusty Traders', cats: ['wholesale']), card('x1', 'Newcomer Ltd', cats: ['fashion'])], 'more': false,
          'categories': [
            {'key': 'food', 'name': 'Food and drinks', 'n': 1},
            {'key': 'home', 'name': 'Home and furniture', 'n': 1},
          ],
        });
      }),
      now: () => f.at,
    );
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: ChatsScreen(data: chats, onOpen: (_) {})));
    await _settle(t);
    await t.tap(find.bySemanticsLabel('Find a business to link with'));
    await t.pumpAndSettle();
    await _settle(t);

    // The head one row: the back arrow and the title.
    expect(find.bySemanticsLabel('Back to the chats'), findsOneWidget);
    expect(find.text('Chats'), findsNothing, reason: 'no ‹ Chats line over a big title');
    // Near you as cards, its See all growing it.
    expect(find.byType(FindCard), findsNWidgets(2));
    expect(find.bySemanticsLabel('Show more businesses near you'), findsOneWidget);
    expect(find.text('See all'), findsOneWidget);
    // Each business once: in its first section only; a section left with
    // no one is left out.
    final list = t.state<ScrollableState>(_list);
    list.position.jumpTo(list.position.maxScrollExtent);
    await t.pump();
    for (final name in ['Mama’s Kitchen', 'Bola Stores', 'Trusty Traders', 'Newcomer Ltd']) {
      expect(find.text(name), findsOneWidget, reason: '$name once on the screen');
    }
    expect(find.text('Delivery'), findsNothing, reason: 'Bola Stores, its one business, is near us');
    expect(find.text('Trusted on Taskiem'), findsOneWidget);
    expect(find.text('New on Taskiem'), findsOneWidget);
    expect(find.text('Businesses choose to be found here.'), findsOneWidget);
    await looks(t, 'find-rows');
    // The shield after a trusted business's name, said with it.
    expect(find.bySemanticsLabel(RegExp('^Trusty Traders\\. trusted on Taskiem')), findsOneWidget);
    list.position.jumpTo(0);
    await t.pump();
    await looks(t, 'find-covers');

    // The area: a chip in the search box saying where the page looks; Your
    // business in Explore is under ⋯, never the chip.
    expect(find.bySemanticsLabel('Search businesses'), findsOneWidget);
    expect(find.bySemanticsLabel('Looking in Yaba, Lagos. Change where to look'), findsOneWidget);
    await t.tap(find.bySemanticsLabel('More'));
    await t.pumpAndSettle();
    await t.tap(find.text('Your business in Explore'));
    await t.pumpAndSettle();
    expect(profile, 1);

    // Connect from a card (the second, swiped into sight).
    await t.ensureVisible(find.bySemanticsLabel('Connect with Bola Stores'));
    await t.pump();
    await t.tap(find.bySemanticsLabel('Connect with Bola Stores'));
    await _settle(t);
    expect(sent.single.$1, '/v1/links');
    expect(sent.single.$2, {'business': 'n2', 'role': 'both'});
    await t.pump(const Duration(seconds: 5));

    // A category chip: its businesses in the sections' place.
    list.position.jumpTo(0);
    await t.pump();
    await t.ensureVisible(find.bySemanticsLabel('Food and drinks'));
    await t.pump();
    await t.tap(find.bySemanticsLabel('Food and drinks'));
    await _settle(t);
    expect(asked.last, {'section': 'category', 'categories': 'food'});
    // The one where we look as a cover, under its area with how many.
    expect(find.text('Mama Put Foods'), findsOneWidget);
    expect(find.byType(FindCard), findsOneWidget);
    expect(find.textContaining('In Yaba, Lagos', findRichText: true), findsOneWidget);
    expect(find.text('Near you'), findsNothing);
    await looks(t, 'find-kind-near');
    await t.tap(find.bySemanticsLabel('All'));
    await _settle(t);
    expect(find.byType(FindCard), findsNWidgets(2));
    RecentlyViewed.clear();
  });

  testWidgets('Recently viewed checked when Explore opens: one no longer findable goes, the rest as they are now', (t) async {
    t.view.physicalSize = const Size(390, 844);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
    await loadFonts();
    RecentlyViewed.clear();
    ExploreCard kept(String id, String name, String state) =>
        ExploreCard(business: id, name: name, logo: false, photos: 0, captions: const [], state: state, v: '1');
    RecentlyViewed.add(kept('gone', 'Hidden Hardware', 'none'));
    RecentlyViewed.add(kept('here', 'Ade Blocks', 'none'));
    final f = Fixture('explore');
    String? asked;
    final chats = ChatsData(
      f.auth(also: (req) async {
        if (req.url.path != '/v1/explore' || req.method != 'GET') return null;
        if (req.url.queryParameters['section'] == 'known') {
          asked = req.url.queryParameters['ids'];
          return _answer({'results': <Object>[], 'near': <Object>[], 'near_more': false, 'fresh': <Object>[], 'more': false, 'delivery': <Object>[], 'delivery_more': false,
            'known': [{'business': 'here', 'name': 'Ade Blocks', 'logo': false, 'photos': 0, 'captions': <Object>[], 'state': 'active', 'v': '2'}]});
        }
        return null;
      }),
      now: () => f.at,
    );
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: ChatsScreen(data: chats, onOpen: (_) {})));
    await _settle(t);
    await t.tap(find.bySemanticsLabel('Find a business to link with'));
    await t.pumpAndSettle();
    await _settle(t);
    expect(asked, 'here,gone');
    expect(RecentlyViewed.read().map((c) => (c.business, c.state)), [('here', 'active')]);
    RecentlyViewed.clear();
  });

  group('the start page at large text', () {
    setUpAll(loadFonts);
    setUp(RecentlyViewed.clear);

    testWidgets('on a small phone at twice the text: the chips, Featured, Trusted and Popular, nothing cut off, all pressable', (t) async {
      final f = Fixture('explore-start');
      final chats = ChatsData(f.auth(), now: () => f.at);
      await expectLargeText(
        t,
        TaskiemApp(mode: TkMode.dark, home: ChatsScreen(data: chats, onOpen: (_) {})),
        drive: (t) async {
          await _settle(t);
          await t.tap(find.bySemanticsLabel('Find a business to link with'));
          await t.pumpAndSettle();
          await _settle(t);
          expect(find.bySemanticsLabel('Filters: all categories'), findsOneWidget);
          // Down the page: every section drawn without overflowing.
          final list = t.state<ScrollableState>(_list);
          for (final title in ['Near you', 'Featured', 'Trusted on Taskiem', 'Popular']) {
            while (find.textContaining(title, findRichText: true).evaluate().isEmpty && list.position.pixels < list.position.maxScrollExtent) {
              list.position.jumpTo((list.position.pixels + 300).clamp(0, list.position.maxScrollExtent));
              await t.pump();
            }
            expect(find.textContaining(title, findRichText: true), findsWidgets);
          }
          list.position.jumpTo(0);
          await t.pump();
        },
      );
    });
  });

  group('never empty', () {
    setUpAll(loadFonts);

    // A business with no links yet, asked once whether others may find it,
    // that said no.
    Future<List<(String, String, Object?)>> chatsWithNoLinks(WidgetTester t, {Object? explore}) async {
      t.view.physicalSize = const Size(390, 1200);
      t.view.devicePixelRatio = 1;
      addTearDown(t.view.reset);
      final f = Fixture('explore');
      final sent = <(String, String, Object?)>[];
      var findable = false;
      final chats = ChatsData(
        f.auth(also: (req) async {
          final p = req.url.path;
          if (req.method == 'GET') {
            return switch (p) {
              '/v1/link-chats' => _answer({'conversations': <Object>[]}),
              '/v1/links' => _answer({'links': <Object>[], 'sent': <Object>[]}),
              '/v1/link-settings' => _answer({'findable': findable, 'findable_now': findable, 'asked_at': '2026-11-01T09:00:00Z'}),
              '/v1/business-profile' => _answer({'name': 'Mama Nkechi', 'tagline': 'Soups', 'area': 'Yaba', 'about': '', 'delivers': false, 'vehicle': '', 'delivery_areas': <String>[], 'categories': <String>[]}),
              '/v1/explore' when explore != null && !req.url.queryParameters.containsKey('q') => _answer(explore),
              _ => null,
            };
          }
          sent.add((req.method, p, req.body.isEmpty ? null : jsonDecode(req.body)));
          if (p == '/v1/link-settings') findable = true;
          return _answer(<String, Object>{});
        }),
        now: () => f.at,
      );
      await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: ChatsScreen(data: chats)));
      await _settle(t);
      return sent;
    }

    testWidgets('no links: businesses to link with, Connect, the switch to be found, Find a business', (t) async {
      final sent = await chatsWithNoLinks(t);
      expect(find.text('Link with the businesses you trade with'), findsOneWidget);
      expect(find.bySemanticsLabel('Connect with Akoka Print Hub'), findsOneWidget, reason: 'near us first');
      expect(find.text('Other businesses cannot find you yet.'), findsOneWidget);
      await t.tap(find.bySemanticsLabel('Let them find me'));
      await _settle(t);
      expect((sent.last.$1, sent.last.$2), ('PUT', '/v1/link-settings'));
      expect(sent.last.$3, {'findable': true});
      // Found now, with no category: asked what it sells.
      expect(find.text('What do you sell?'), findsOneWidget);
      await t.pumpAndSettle();
      await looks(t, 'explore-what-you-sell');
      await t.tap(find.bySemanticsLabel('Food and drinks'));
      await t.pump();
      await t.tap(find.bySemanticsLabel('Save'));
      await _settle(t);
      expect((sent.last.$1, sent.last.$2), ('PUT', '/v1/business-profile'));
      expect((sent.last.$3 as Map)['categories'], ['food']);
      expect((sent.last.$3 as Map)['tagline'], 'Soups', reason: 'the rest of the words as they were');
      await t.pumpAndSettle();
      expect(find.text('Other businesses cannot find you yet.'), findsNothing);
      await t.tap(find.bySemanticsLabel('Connect with Akoka Print Hub'));
      await _settle(t);
      expect((sent.last.$1, sent.last.$2), ('POST', '/v1/links'));
      await t.tap(find.bySemanticsLabel('Find a business').last);
      await t.pumpAndSettle();
      expect(find.byType(ExploreScreen), findsOneWidget);
      await t.pump(const Duration(seconds: 5));
    });

    testWidgets('Explore with no one to show says why, and offers to be found', (t) async {
      final sent = await chatsWithNoLinks(t, explore: {
        'results': <Object>[], 'near': <Object>[], 'near_more': false, 'fresh': <Object>[], 'more': false, 'delivery': <Object>[], 'delivery_more': false,
      });
      expect(find.bySemanticsLabel(RegExp('^Connect with')), findsNothing);
      await t.tap(find.bySemanticsLabel('Find a business').last);
      await t.pumpAndSettle();
      await _settle(t);
      expect(find.textContaining('No other business can be found yet'), findsOneWidget);
      await looks(t, 'find-no-one');
      await t.tap(find.bySemanticsLabel('Let other businesses find me'));
      await _settle(t);
      expect((sent.last.$1, sent.last.$2), ('PUT', '/v1/link-settings'));
      expect(sent.last.$3, {'findable': true});
      await t.pump(const Duration(seconds: 5));
    });

    testWidgets('at large text on a small phone: nothing cut off, all pressable', (t) async {
      final f = Fixture('explore');
      final chats = ChatsData(
        f.auth(also: (req) async => switch (req.url.path) {
          '/v1/link-chats' when req.method == 'GET' => _answer({'conversations': <Object>[]}),
          '/v1/links' when req.method == 'GET' => _answer({'links': <Object>[], 'sent': <Object>[]}),
          '/v1/link-settings' when req.method == 'GET' => _answer({'findable': false, 'findable_now': false, 'asked_at': '2026-11-01T09:00:00Z'}),
          _ => null,
        }),
        now: () => f.at,
      );
      await expectLargeText(t, TaskiemApp(mode: TkMode.dark, home: ChatsScreen(data: chats)), drive: _settle);
    });
  });

  group('where to look (the area chip)', () {
    setUpAll(loadFonts);
    setUp(() {
      RecentlyViewed.clear();
      RecentAreas.clear();
    });

    Map<String, Object?> card(String id, String name, String area) =>
        {'business': id, 'name': name, 'logo': false, 'photos': 0, 'captions': <Object>[], 'state': 'none', 'v': '1', 'tagline': 'Wholesale', 'area': area, 'categories': ['wholesale']};

    /// Find a business opened on a server that answers each area's page,
    /// noting what each start page asked.
    Future<List<Map<String, String>>> open(WidgetTester t, {VoidCallback? onProfile}) async {
      t.view.physicalSize = const Size(390, 844);
      t.view.devicePixelRatio = 1;
      addTearDown(t.view.reset);
      final was = Openers.businessProfile;
      Openers.businessProfile = onProfile == null ? null : (_) => onProfile();
      addTearDown(() => Openers.businessProfile = was);
      final f = Fixture('explore');
      final asked = <Map<String, String>>[];
      final chats = ChatsData(
        f.auth(also: (req) async {
          if (req.method != 'GET') return _answer(<String, Object>{});
          if (req.url.path == '/v1/explore/areas') {
            return _answer({
              'areas': [
                {'area': 'Ikorodu', 'n': 12},
                {'area': 'Ikeja', 'n': 8},
                {'area': 'Lekki', 'n': 1},
              ],
            });
          }
          if (req.url.path != '/v1/explore') return null;
          final q = req.url.queryParameters;
          if (q.containsKey('section')) return null;
          asked.add(q);
          final base = {'results': <Object>[], 'near_more': false, 'fresh': [card('x1', 'Newcomer Ltd', 'Abuja')], 'more': false, 'delivery': <Object>[], 'delivery_more': false, 'own_area': 'Yaba'};
          return _answer(switch ((q['area'], q['anywhere'])) {
            (_, 'true') => {...base, 'anywhere': true, 'near': [card('a1', 'Onitsha Traders', 'Onitsha'), card('y1', 'Yaba Foods', 'Yaba')]},
            ('Ikorodu', _) => {...base, 'area': 'Ikorodu', 'near': [card('b1', 'Bayo Rice Mills', 'Ikorodu')]},
            ('Lekki', _) => {...base, 'area': 'Lekki', 'near': <Object>[]},
            _ => {...base, 'area': 'Yaba', 'near': [card('y1', 'Yaba Foods', 'Yaba')]},
          });
        }),
        now: () => f.at,
      );
      await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: ChatsScreen(data: chats, onOpen: (_) {})));
      await _settle(t);
      await t.tap(find.bySemanticsLabel('Find a business to link with'));
      await t.pumpAndSettle();
      await _settle(t);
      return asked;
    }

    Future<void> chip(WidgetTester t, String area) async {
      await t.tap(find.bySemanticsLabel('Looking in $area. Change where to look'));
      await t.pumpAndSettle();
      await _settle(t);
    }

    testWidgets('an area picked: every section asked again for it, the chip says it, and it is remembered', (t) async {
      final asked = await open(t);
      expect(asked.single, isEmpty, reason: 'our own area, as before');
      expect(find.text('Yaba Foods'), findsOneWidget);
      await chip(t, 'Yaba');
      expect(find.text('Find businesses in'), findsOneWidget);
      expect(find.text('Near my business'), findsOneWidget);
      expect(find.text('Anywhere in Nigeria'), findsOneWidget);
      expect(find.text('Busy areas'), findsOneWidget);
      expect(find.text('12 businesses'), findsOneWidget);
      expect(find.text('Recent'), findsNothing);
      expect(find.text('All of Lagos'), findsNothing, reason: 'the server knows no state of an area');
      // The search narrows the areas.
      await t.enterText(find.descendant(of: find.bySemanticsLabel('Search an area or town'), matching: find.byType(EditableText)), 'iko');
      await t.pump();
      expect(find.text('Ikeja'), findsNothing);
      await t.tap(find.text('Ikorodu'));
      await t.pumpAndSettle();
      await _settle(t);
      expect(asked.last, {'area': 'Ikorodu'});
      expect(find.text('Bayo Rice Mills'), findsOneWidget);
      expect(find.text('Yaba Foods'), findsNothing);
      expect(find.text('In Ikorodu'), findsOneWidget);
      expect(find.bySemanticsLabel('Looking in Ikorodu. Change where to look'), findsOneWidget);
      expect(RecentAreas.read(), ['Ikorodu']);

      // Opened again: Ikorodu ticked, and first under Recent (not again in
      // Busy areas); Near my business takes the page back to our own.
      await chip(t, 'Ikorodu');
      expect(find.text('Recent'), findsOneWidget);
      await looks(t, 'find-where');
      final inSheet = find.descendant(of: find.byType(FindAreaSheet), matching: find.text('Ikorodu'));
      expect(inSheet, findsOneWidget);
      expect(find.descendant(of: find.ancestor(of: inSheet, matching: find.byType(TkListRow)), matching: find.byWidgetPredicate((w) => w is TkRoundTick && w.on)), findsOneWidget);
      expect(find.descendant(of: find.ancestor(of: find.text('Near my business'), matching: find.byType(TkListRow)), matching: find.byWidgetPredicate((w) => w is TkRoundTick && w.on)), findsNothing);
      await t.tap(find.text('Near my business'));
      await t.pumpAndSettle();
      await _settle(t);
      expect(asked.last, isEmpty);
      expect(find.text('Yaba Foods'), findsOneWidget);
    });

    testWidgets('Anywhere in Nigeria: anywhere=true, the chip says Anywhere', (t) async {
      final asked = await open(t);
      await chip(t, 'Yaba');
      await t.tap(find.text('Anywhere in Nigeria'));
      await t.pumpAndSettle();
      await _settle(t);
      expect(asked.last, {'anywhere': 'true'});
      expect(find.text('Onitsha Traders'), findsOneWidget);
      expect(find.text('Across Nigeria'), findsOneWidget);
      expect(find.bySemanticsLabel('Looking in Anywhere. Change where to look'), findsOneWidget);
      expect(RecentAreas.read(), isEmpty, reason: 'only areas by name are recent');
    });

    testWidgets('an area with no one says so, and offers Anywhere', (t) async {
      final asked = await open(t);
      await chip(t, 'Yaba');
      await t.tap(find.text('Lekki'));
      await t.pumpAndSettle();
      await _settle(t);
      expect(asked.last, {'area': 'Lekki'});
      expect(find.byType(FindEmpty), findsOneWidget);
      expect(find.text('No business in Lekki can be found yet'), findsOneWidget);
      await t.tap(find.bySemanticsLabel('Look anywhere in Nigeria'));
      await t.pumpAndSettle();
      await _settle(t);
      expect(asked.last, {'anywhere': 'true'});
    });

    testWidgets('the chip never opens Your business in Explore: ⋯ does', (t) async {
      var profile = 0;
      await open(t, onProfile: () => profile++);
      await chip(t, 'Yaba');
      expect(profile, 0);
      Navigator.of(t.element(find.text('Find businesses in'))).pop(); // put away
      await t.pumpAndSettle();
      await t.tap(find.bySemanticsLabel('More'));
      await t.pumpAndSettle();
      await t.tap(find.text('Your business in Explore'));
      await t.pumpAndSettle();
      expect(profile, 1);
    });
  });
}
