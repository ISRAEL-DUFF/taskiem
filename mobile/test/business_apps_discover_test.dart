// Companies' apps in Discover (docs/spec/business-apps.md §6.10): the strip
// and Apps in Farm's place on the first screen, the Apps page with its kinds
// and sections, one app's page with its examples, a search that finds apps,
// services and products, and the line on a business's page.

import 'dart:async';

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:taskiem/chat/biz_apps.dart' show AddAppSheet;
import 'package:taskiem/chat/discover.dart';
import 'package:taskiem/chat/discover_apps.dart';
import 'package:taskiem/chat/market.dart';
import 'package:taskiem/chat/people_place.dart' show PlaceFinder, PlaceProblem, PlaceRefused;
import 'package:taskiem/chat/you_taskiem.dart';
import 'package:taskiem/main.dart';
import 'package:taskiem/theme/theme.dart';

import 'guidelines.dart' show expectLargeText, expectPressable;
import 'looks.dart';
import 'market_data.dart';
import 'my_chats_test.dart' show Api, drain, phone, press, settle;
import 'support.dart' show loadFonts;

Map<String, dynamic> found(String handle, String name, String colour, String line, {bool added = false, bool known = false, String kind = 'money'}) => {
  'handle': handle, 'name': name, 'colour': colour, 'line': line, 'company': '$name Ltd', 'kind': kind, 'added': added, 'known': known,
};

final gorro = found('gorro', 'Gorro', 'purple', 'Savings, loans and Ajo', added: true);
final swift = found('swiftgo', 'SwiftGo', 'teal', 'Rides, and parcels you can follow', kind: 'transport');
final care = found('carewell', 'CareWell', 'blue', 'Book a doctor', kind: 'health');
final ada = found('adasalon', 'Ada Salon', 'orange', 'Book your hair', known: true, kind: 'other');

final swiftApp = {
  'handle': 'swiftgo', 'name': 'SwiftGo', 'about': 'Rides and parcels', 'colour': 'teal', 'company': 'SwiftGo Logistics Ltd', 'checked_at': '2026-12-20T09:00:00Z',
  'status': 'live', 'added': false, 'asks': ['name', 'phone'], 'sees': <String>[], 'help': <String, dynamic>{},
  'commands': [
    {'name': 'ride', 'title': 'Ask for a ride', 'about': 'From where you are, to where you say'},
    {'name': 'parcel', 'title': 'Send a parcel', 'about': ''},
    {'name': 'track', 'title': 'See where it is', 'about': ''},
  ],
};

final examples = [
  {'command': 'ride', 'title': 'Ask for a ride', 'answer': {'type': 'card', 'title': 'Bodija to Ring Road', 'sub': 'Musa is 4 minutes away', 'pairs': [{'label': 'Bike', 'value': 'Red Bajaj'}, {'label': 'To pay', 'value': '₦1,200'}]}},
  {'command': 'track', 'title': 'See where it is', 'answer': {'type': 'progress', 'title': 'Your parcel', 'sub': 'Out for delivery', 'progress': {'value': '3', 'target': '4', 'percent': 78}, 'pairs': [{'label': 'Arrives', 'value': 'Today, by 4 pm'}]}},
];

Map<String, dynamic> business({bool added = false}) => {
  'business': 'b1', 'name': 'Ada Salon', 'tagline': 'Hair that stays', 'category': 'beauty', 'category_name': 'Beauty', 'area': 'Bodija', 'checked': true,
  'photo': null, 'photos': <Object>[], 'hours': {'days': List.filled(7, [{'open': '09:00', 'close': '18:00'}])}, 'open_now': true, 'line': 'Open now, closes at 18:00',
  'address': '14 Awolowo Avenue, Bodija', 'can_chat': true, 'has_shop': true, 'has_book': true, 'chat': null,
  'app': {'handle': 'adasalon', 'name': 'Ada Salon', 'about': 'Book and change times by asking', 'added': added},
};

/// A person's Discover, with apps in it or (as it is until ten are) none.
Api discoverApi({bool shown = true}) {
  final api = Api();
  api.routes['GET /v1/discover/categories'] = (_) => {'categories': [for (final e in marketCategoryNames.entries) {'key': e.key, 'name': e.value}]};
  api.routes['POST /v1/discover/home'] = (_) => {...marketHome(scope: 'anywhere'), if (shown) 'apps': [gorro, swift, care]};
  api.routes['POST /v1/discover/search'] = (_) => {'results': [openNear('b1', 'Ada’s Kitchen')], 'more': false};
  api.routes['POST /v1/discover/items'] = (_) => {
    'items': [service('s7', 'Bike hire, one day', 6000, 480, bizName: 'Ola Bikes', km: 1.4), product('p7', 'Helmet, adult', 9500, bizName: 'Kola Motors', km: 0.8)],
    'more': false,
  };
  api.routes['POST /v1/discover/apps'] = (r) {
    final b = api.body(r);
    final all = [gorro, ada, swift, care];
    return {
      'shown': shown,
      'kinds': [for (final k in ['Money', 'Transport', 'Health', 'School', 'Fitness', 'Food', 'Other']) {'key': k.toLowerCase(), 'name': k}],
      'apps': !shown ? <Object>[] : b['q'] != null ? [swift] : [for (final a in all) if (b['kind'] == null || a['kind'] == b['kind']) a],
      'more': false,
    };
  };
  api.routes['GET /v1/discover/apps/swiftgo'] = (_) => {'app': swiftApp, 'kind': 'transport', 'line': 'Rides, and parcels you can follow', 'examples': examples};
  api.routes['GET /v1/discover/b1'] = (_) => business();
  api.routes['GET /v1/me/apps/find'] = (_) => {'app': swiftApp};
  api.routes['POST /v1/me/apps'] = (_) => {'messages': <Object>[]};
  return api;
}

Future<void> nowhere(String id, {String? notice, String draft = '', String? tool}) async {}

class NoPlace extends PlaceFinder {
  @override
  Future<({double lat, double lng, double? accuracy})> here() async => throw const PlaceRefused(PlaceProblem.refused);
  @override
  Future<void> openSettings(PlaceProblem problem) async {}
}

void calmPlaces() {
  marketPlaceFinder = NoPlace();
  MarketPlace.forget();
  marketNow = () => marketAt;
}

Future<void> _pump(WidgetTester t, Widget home, {TkMode mode = TkMode.light}) async {
  await t.pumpWidget(TaskiemApp(mode: mode, home: home));
  await settle(t);
  await settle(t);
}

void main() {
  setUpAll(loadFonts);
  setUp(calmPlaces);

  testWidgets('Discover: Apps in Farm’s place, the strip, and none of it until apps are there', (t) async {
    phone(t, 2000);
    final api = discoverApi();
    await _pump(t, DiscoverTab(auth: api.auth(), onOpenChat: nowhere));
    expect(find.text('Apps for your chat'), findsOneWidget);
    expect(find.text('Farm'), findsNothing);
    expect(find.bySemanticsLabel('Gorro, checked by Taskiem. Savings, loans and Ajo. Added'), findsOneWidget);
    expect(find.bySemanticsLabel('Add Gorro'), findsNothing);
    await looks(t, 'discover-apps-strip');
    await drain(t);

    await _pump(t, const SizedBox());
    final none = discoverApi(shown: false);
    await _pump(t, DiscoverTab(auth: none.auth(), onOpenChat: nowhere));
    expect(find.text('Apps for your chat'), findsNothing);
    expect(find.text('Farm'), findsOneWidget);
    await drain(t);
  });

  for (final mode in TkMode.values) {
    testWidgets('Apps: yours, businesses you know, the others; one kind at a time (${mode.name})', (t) async {
      phone(t, 1000);
      final api = discoverApi();
      await _pump(t, DiscoverAppsPage(auth: api.auth()), mode: mode);
      for (final s in ['Yours', 'From businesses you know', 'More apps']) {
        expect(find.text(s), findsOneWidget);
      }
      expect(find.bySemanticsLabel('Open Gorro'), findsOneWidget);
      if (mode == TkMode.light) await looks(t, 'discover-apps');
      await expectPressable(t);
      await press(t, find.bySemanticsLabel('Transport'));
      expect(api.body(api.sent('POST', '/v1/discover/apps').last), {'kind': 'transport'});
      expect(find.text('Yours'), findsNothing);
      expect(find.text('Apps for your chat'), findsOneWidget, reason: 'no others over them, so not “More”');
      await press(t, find.bySemanticsLabel('Transport'));
      expect(api.body(api.sent('POST', '/v1/discover/apps').last), <String, dynamic>{});
      await drain(t);
    });

    testWidgets('one app: its examples, what it can be asked, who runs it, and Add (${mode.name})', (t) async {
      phone(t, 1000);
      final api = discoverApi();
      await _pump(t, DiscoverAppPage(auth: api.auth(), handle: 'swiftgo', name: 'SwiftGo', colour: 'teal'), mode: mode);
      for (final s in ['Bodija to Ring Road', 'Musa is 4 minutes away', 'Your parcel', 'Examples from SwiftGo', 'Ask for a ride', 'SwiftGo Logistics Ltd', 'It asks for your name and phone number']) {
        expect(find.text(s), findsOneWidget, reason: s);
      }
      if (mode == TkMode.light) await looks(t, 'discover-app');
      await expectPressable(t);
      await press(t, find.text('Add SwiftGo'));
      expect(find.byType(AddAppSheet), findsOneWidget);
      await press(t, find.descendant(of: find.byType(AddAppSheet), matching: find.text('Add SwiftGo')).last);
      expect(api.body(api.sent('POST', '/v1/me/apps').single), {'handle': 'swiftgo', 'sees': ['name', 'phone'], 'reminders': true});
      expect(find.byType(YouTaskiemScreen), findsOneWidget);
      await drain(t);
    });
  }

  testWidgets('Add pressed twice asks once', (t) async {
    phone(t, 2000);
    final api = discoverApi();
    final held = Completer<void>();
    api.routes['GET /v1/me/apps/find'] = (_) => held.future.then((_) => {'app': swiftApp});
    await _pump(t, DiscoverTab(auth: api.auth(), onOpenChat: nowhere));
    final add = find.bySemanticsLabel('Add SwiftGo');
    await t.tap(add);
    await t.pump();
    await t.tap(add);
    await t.pump();
    held.complete();
    await settle(t);
    expect(api.sent('GET', '/v1/me/apps/find'), hasLength(1));
    expect(find.bySemanticsLabel('Close'), findsOneWidget);
    await drain(t);
  });

  testWidgets('all of it at large text', (t) async {
    phone(t, 1000);
    final auth = discoverApi().auth();
    for (final page in [
      DiscoverTab(auth: auth, onOpenChat: nowhere),
      DiscoverAppsPage(auth: auth),
      DiscoverAppPage(auth: auth, handle: 'swiftgo', name: 'SwiftGo', colour: 'teal'),
      DiscoverProfileScreen(auth: auth, business: 'b1', onOpenChat: nowhere),
    ]) {
      await expectLargeText(t, TaskiemApp(mode: TkMode.light, home: page));
    }
    await drain(t);
  });

  testWidgets('a search finds apps, services and products over the businesses', (t) async {
    phone(t, 1400);
    final api = discoverApi();
    await _pump(t, DiscoverTab(auth: api.auth(), onOpenChat: nowhere));
    await t.enterText(find.byType(EditableText).first, 'bike ride');
    await t.pump(const Duration(milliseconds: 450));
    await settle(t);
    await settle(t);
    expect(api.body(api.sent('POST', '/v1/discover/apps').last), {'q': 'bike ride'});
    final tops = [for (final s in ['Apps', 'Services', 'Products']) t.getTopLeft(find.text(s).first).dy];
    expect(tops, [...tops]..sort());
    expect(find.text('Ola Bikes · 1.4 km'), findsOneWidget);
    await looks(t, 'discover-search-all');
    await press(t, find.bySemanticsLabel('Add SwiftGo'));
    expect(find.byType(AddAppSheet), findsOneWidget);
    await drain(t);
  });

  testWidgets('a business’s page: its app for the Taskiem chat, a row under the buttons', (t) async {
    phone(t, 1000);
    final api = discoverApi();
    await _pump(t, DiscoverProfileScreen(auth: api.auth(), business: 'b1', onOpenChat: nowhere));
    expect(find.text('Ada Salon in your Taskiem chat'), findsOneWidget);
    await looks(t, 'discover-business-app');
    await press(t, find.bySemanticsLabel('Add Ada Salon'));
    expect(api.sent('GET', '/v1/me/apps/find'), hasLength(1));
    await drain(t);
  });
}
