// Orders settings (a busy day, phase 3; docs/spec/busy-day.md, the
// drawing's "7 · Orders settings"): auto-accept per place, the stages used
// and their names, the day's end and the idle time, each saved at once;
// opened from the Orders tab's head by those who run the shop, and To
// accept's empty line saying when auto-accept is on; whether customers see
// how long orders usually take (phase 6), per place; Places, a place's
// page and Staff by place (phase 7).

import 'dart:async';
import 'dart:convert';

import 'package:flutter/rendering.dart';
import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:taskiem/api/api.g.dart' show Me;
import 'package:taskiem/app/auth.dart';
import 'package:taskiem/chat/order_places.dart';
import 'package:taskiem/chat/orders_settings.dart';
import 'package:taskiem/chat/orders_tab.dart';
import 'package:taskiem/kit/forms.dart' show TkSwitch;
import 'package:taskiem/main.dart';
import 'package:taskiem/theme/theme.dart';

import 'guidelines.dart';
import 'looks.dart';
import 'support.dart';

const _main = '00000000-0000-0000-0000-000000000001';
const _ikeja = '00000000-0000-0000-0000-000000000002';
const _lekki = '00000000-0000-0000-0000-000000000003';
const _ada = '00000000-0000-0000-0000-0000000000a1';

/// The stand-in server: the settings, the places, and what is sent.
class _Server {
  _Server({bool two = false, bool auto = false})
    : places = [
        {'id': _main, 'name': 'Main', 'pickup': true, 'zones': <String>[], 'main': true, 'auto_accept': auto},
        if (two) {'id': _ikeja, 'name': 'Ikeja branch', 'address': '12 Allen Avenue', 'pickup': true, 'zones': <String>['Ikeja', 'Ogba'], 'main': false, 'auto_accept': false},
      ];

  final List<Map<String, dynamic>> places;
  final zones = <String>['Ikeja', 'Ogba', 'Lekki', 'Yaba'];
  final staff = <Map<String, dynamic>>[
    {'user_id': '00000000-0000-0000-0000-0000000000b1', 'name': 'Bola Ade', 'role': 'owner', 'places': <String>[], 'every_place': true},
    {'user_id': _ada, 'name': 'Ada Obi', 'role': 'staff', 'places': <String>[], 'every_place': false},
  ];
  Map<String, dynamic> settings = {
    'working_on': true,
    'working_name': 'Preparing',
    'ready_on': true,
    'ready_name': 'Ready',
    'on_the_way_on': true,
    'on_the_way_name': 'On the way',
    'day_end': '22:00',
    'take_idle_minutes': 30,
  };

  /// Sent: 'PUT /path {body}'.
  final sent = <String>[];

  /// The next place change is refused.
  bool refusePlace = false;

  http.Response ok(Object? b, [int code = 200]) => http.Response(b == null ? '' : jsonEncode(b), code, headers: {'content-type': 'application/json'});

  List<Map<String, dynamic>> get stages => [
    if (settings['working_on'] == true) {'stage': 'working', 'name': settings['working_name']},
    if (settings['ready_on'] == true) {'stage': 'ready', 'name': settings['ready_name']},
    if (settings['on_the_way_on'] == true) {'stage': 'on_the_way', 'name': settings['on_the_way_name']},
  ];

  Future<http.Response?> answer(http.Request req) async {
    final p = req.url.path;
    if (req.method != 'GET') sent.add('${req.method} $p ${req.body}');
    switch ((req.method, p)) {
      case ('GET', '/v1/order-settings'):
        return ok({'settings': settings, 'stages': stages, 'places': places, 'zones': zones});
      case ('GET', '/v1/order-staff'):
        return ok({'staff': staff});
      case ('PUT', '/v1/order-places'):
        final ids = ((jsonDecode(req.body) as Map)['order'] as List).cast<String>();
        places.sort((a, b) => ids.indexOf(a['id'] as String).compareTo(ids.indexOf(b['id'] as String)));
        return ok({'places': places});
      case ('POST', '/v1/order-places'):
        final b = (jsonDecode(req.body) as Map).cast<String, dynamic>();
        places.add({'id': _lekki, 'main': false, 'auto_accept': false, ...b});
        return ok({'places': places}, 201);
      case ('PUT', '/v1/order-settings'):
        final b = (jsonDecode(req.body) as Map).cast<String, dynamic>();
        final next = {...settings, ...b};
        if (next['working_on'] != true && next['ready_on'] != true && next['on_the_way_on'] != true) {
          return ok({'error': 'Use at least one stage between accepting and done.'}, 400);
        }
        settings = next;
        return ok({'settings': settings, 'stages': stages});
      case ('GET', '/v1/orders/today'):
        return ok({'day': '2026-11-12', 'orders': 0, 'total_kobo': 0, 'need_you': 0, 'stages': []});
      case ('GET', '/v1/orders/queue'):
        return ok({
          'stage': req.url.queryParameters['stage'] ?? 'to_accept',
          'orders': [],
          'tabs': [
            {'stage': 'to_accept', 'name': 'To accept', 'orders': 0, 'total_kobo': 0},
            {'stage': 'working', 'name': 'Preparing', 'orders': 0, 'total_kobo': 0},
            {'stage': 'done', 'name': 'Done', 'orders': 0, 'total_kobo': 0},
          ],
        });
      case ('GET', '/v1/stock/purchases'):
        return ok({'purchases': []});
      case ('GET', '/v1/order-drafts'):
        return ok({'orders': []});
    }
    if (req.method == 'PUT' && p.startsWith('/v1/order-staff/')) {
      final b = (jsonDecode(req.body) as Map).cast<String, dynamic>();
      final row = staff.firstWhere((x) => x['user_id'] == p.split('/').last);
      row['places'] = b['place_ids'];
      return ok(row);
    }
    if (req.method == 'DELETE' && p.startsWith('/v1/order-places/')) {
      places.removeWhere((x) => x['id'] == p.split('/').last);
      return ok({'places': places});
    }
    if (req.method == 'PUT' && p.startsWith('/v1/order-places/')) {
      if (refusePlace) {
        refusePlace = false;
        return ok({'error': 'You can’t change this place.'}, 403);
      }
      final id = p.split('/').last;
      final b = (jsonDecode(req.body) as Map).cast<String, dynamic>();
      for (final pl in places) {
        if (pl['id'] == id) pl.addAll(b);
      }
      return ok({'places': places});
    }
    return null;
  }
}

void main() {
  setUpAll(loadFonts);
  final now = DateTime.utc(2026, 11, 12, 12);

  test('the words of a day end and an idle time', () {
    expect(dayEndWords('22:00'), '10:00 pm');
    expect(dayEndWords('00:00'), '12:00 am');
    expect(dayEndWords('03:00'), '3:00 am');
    expect(dayEndWords('18:00'), '6:00 pm');
    expect(idleWords(15), '15 minutes');
    expect(idleWords(60), '1 hour');
    expect(idleWords(90), '90 minutes');
    expect(idleWords(120), '2 hours');
  });

  Auth auth(_Server s, {List<String>? permissions}) {
    final f = Fixture('chats');
    final a = f.auth(also: s.answer);
    if (permissions != null) a.me = Me.fromJson({...f.json('/v1/me'), 'permissions': permissions});
    return a;
  }

  Future<void> show(WidgetTester t, Widget home, {double height = 900, TkMode mode = TkMode.light}) async {
    await t.pumpWidget(const SizedBox());
    t.view.physicalSize = Size(390, height);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
    await t.pumpWidget(TaskiemApp(mode: mode, home: home));
    await settle(t);
  }

  Future<void> tap(WidgetTester t, Finder f) async {
    await t.ensureVisible(f.first);
    await t.pumpAndSettle();
    await t.tap(f.first);
    await settle(t);
  }

  testWidgets('one place: one row, never its name; the stages and the day', (t) async {
    final s = _Server();
    await show(t, OrdersSettingsPage(auth: auth(s)));
    expect(find.text('Orders settings'), findsOneWidget);
    for (final w in ['Accepting', 'Customers', 'Stages you use', 'Your day', 'How an order moves here']) {
      expect(find.text(w), findsOneWidget, reason: w);
    }
    expect(find.text('Accept every order by itself'), findsOneWidget);
    expect(find.text('Every order waits for someone'), findsOneWidget);
    expect(find.text('Main'), findsNothing, reason: 'a one-place business never sees places');
    // On the green, and its own row.
    expect(find.text('Preparing'), findsNWidgets(2));
    expect(find.text('Add a second step'), findsOneWidget);
    expect(find.text('After Preparing, such as Sewing'), findsOneWidget);
    expect(find.text('Ready'), findsNWidgets(2));
    expect(find.text('On the way'), findsNWidgets(2));
    expect(find.bySemanticsLabel('To accept, then Preparing, then Ready, then On the way, then Done'), findsOneWidget);
    expect(find.text('Every order waits for someone to accept it.'), findsOneWidget);
    expect(find.text('After accepting · Rename', findRichText: true), findsOneWidget);
    expect(find.text('The day ends at'), findsOneWidget);
    expect(find.text('10:00 pm'), findsOneWidget);
    expect(find.text('Let go of an order after'), findsOneWidget);
    expect(find.text('30 minutes'), findsOneWidget);
    await looks(t, 'orders-settings');
  });

  testWidgets('one place, accepting by itself: whose orders, and which of businesses still wait', (t) async {
    await show(t, OrdersSettingsPage(auth: auth(_Server(auto: true))));
    expect(find.text('Customers and businesses'), findsOneWidget);
    expect(find.text(businessWaitsWords), findsOneWidget);
    expect(find.text('Orders are accepted the moment they come in.'), findsOneWidget);
    await looks(t, 'orders-settings-on');
  });

  testWidgets('two places: the switches on each place’s page, saved at once with a toast', (t) async {
    final s = _Server(two: true, auto: true);
    await show(t, OrdersSettingsPage(auth: auth(s)));
    expect(find.text('Accepting'), findsNothing, reason: 'several places: each one’s on its page');
    expect(find.text('2 places · each has its own switches'), findsOneWidget);
    expect(find.text('Accepted by itself at 1 of your 2 places.'), findsOneWidget);
    await looks(t, 'orders-settings-places');
    await tap(t, find.text('Places').last);
    expect(find.text('Where you make and hand over orders'), findsOneWidget);
    expect(find.text('Main  Main place', findRichText: true), findsOneWidget, reason: 'the place and its tag');
    expect(find.text('12 Allen Avenue · Pickup here\nIkeja, Ogba · 2 staff'), findsOneWidget);
    expect(find.textContaining('Anything else goes to Main.'), findsOneWidget);
    expect(find.text('Staff by place'), findsOneWidget);
    await looks(t, 'places');
    await tap(t, find.text('Ikeja branch'));
    expect(find.text('Every order waits for someone'), findsOneWidget);
    // Asked first: the orders waiting are accepted too.
    final before = s.sent.length;
    await tap(t, find.bySemanticsLabel('Accept orders by itself'));
    expect(find.text('Turn on auto-accept?'), findsOneWidget);
    await tap(t, find.text('Not now'));
    expect(s.sent.length, before, reason: 'nothing turned on');
    await tap(t, find.bySemanticsLabel('Accept orders by itself'));
    await tap(t, find.text('Turn on'));
    expect(s.sent.last, 'PUT /v1/order-places/$_ikeja {"auto_accept":true}');
    expect(find.text('Auto-accept on'), findsOneWidget);
    expect(find.text('Customers and businesses'), findsOneWidget);
    expect(find.text(businessWaitsWords), findsOneWidget);
    await tap(t, find.bySemanticsLabel('Show customers the usual wait'));
    expect(s.sent.last, 'PUT /v1/order-places/$_ikeja {"show_wait":true}');
    expect(find.text('Customers see how long it usually takes'), findsOneWidget);
    // Refused: it goes back, with the server's words.
    s.refusePlace = true;
    await tap(t, find.bySemanticsLabel('Accept orders by itself'));
    expect(find.text('You can’t change this place.'), findsOneWidget);
    expect(find.text('Customers and businesses'), findsOneWidget);
    await t.pump(const Duration(seconds: 7));
  });

  testWidgets('a place’s page: its areas and pickup saved; a new place added; one closed', (t) async {
    final s = _Server(two: true);
    await show(t, PlacesPage(auth: auth(s)), height: 1400);
    await tap(t, find.text('Ikeja branch'));
    expect(find.text('Delivery areas it serves'), findsOneWidget);
    expect(find.text('Close this place'), findsOneWidget);
    await looks(t, 'place-page');
    await tap(t, find.bySemanticsLabel('Lekki, not served here'));
    await tap(t, find.bySemanticsLabel('Ogba, served here'));
    await tap(t, find.bySemanticsLabel('Customers can pick up here'));
    // Its own hours, on the shop card's sheet.
    await tap(t, find.bySemanticsLabel(RegExp('^Opening hours: your shop’s')));
    expect(find.text('Opening hours'), findsWidgets);
    await tap(t, find.bySemanticsLabel('Monday open'));
    await looks(t, 'place-hours');
    await tap(t, find.bySemanticsLabel('Save').last);
    expect(find.text('Mon, 09:00 to 18:00'), findsOneWidget);
    expect(find.text('Closed on the other 6 days'), findsOneWidget);
    expect(find.text('Use your shop’s hours'), findsOneWidget);
    await looks(t, 'place-own-hours');
    await tap(t, find.bySemanticsLabel('Save'));
    expect(
      s.sent.last,
      'PUT /v1/order-places/$_ikeja {"name":"Ikeja branch","address":"12 Allen Avenue","pickup":false,"zones":["Ikeja","Lekki"],'
      '"hours":{"days":[[{"open":"09:00","close":"18:00"}],[],[],[],[],[],[]]}}',
    );
    expect(find.text('Delivery only'), findsNothing, reason: 'address first');
    expect(find.textContaining('12 Allen Avenue · Delivery only'), findsOneWidget);
    // The main place: no Close.
    await tap(t, find.text('Main  Main place', findRichText: true));
    expect(find.text('Close this place'), findsNothing);
    expect(find.text('Main place'), findsOneWidget);
    await tap(t, find.bySemanticsLabel('Back to Places'));
    // A new place.
    await tap(t, find.bySemanticsLabel('Add a place'));
    expect(find.text('New place'), findsOneWidget);
    expect(find.text('Accept orders by itself'), findsNothing, reason: 'its switches once it is there');
    await looks(t, 'place-new');
    await t.enterText(find.byType(EditableText).first, 'Lekki shop');
    await settle(t);
    await tap(t, find.bySemanticsLabel('Lekki, not served here'));
    await tap(t, find.bySemanticsLabel('Add this place'));
    expect(s.sent.last, 'POST /v1/order-places {"name":"Lekki shop","address":"","pickup":true,"zones":["Lekki"],"hours":null}');
    expect(find.text('Lekki shop'), findsOneWidget);
    // Closed, after asking.
    await tap(t, find.text('Lekki shop'));
    await tap(t, find.bySemanticsLabel(RegExp('^Close this place')));
    expect(find.text('Close Lekki shop?'), findsOneWidget);
    expect(find.textContaining('Its open orders move to Main. Customers with an accepted order to collect here are sent its address'), findsOneWidget);
    await tap(t, find.bySemanticsLabel('Close it'));
    expect(s.sent.last, 'DELETE /v1/order-places/$_lekki ');
    expect(find.text('Lekki shop'), findsNothing);
    await t.pump(const Duration(seconds: 4));
  });

  for (final mode in [TkMode.light, TkMode.dark]) {
    testWidgets('places put in order: Reorder, up and down (the main place stays first), Done sends the order (${mode.name})', (t) async {
      final s = _Server(two: true);
      s.places.add({'id': _lekki, 'name': 'Lekki shop', 'pickup': false, 'zones': <String>['Lekki'], 'main': false, 'auto_accept': false});
      await show(t, PlacesPage(auth: auth(s)), height: 1100, mode: mode);
      expect(find.textContaining('first place that serves'), findsOneWidget);
      expect(find.text('Which place gets an order'), findsOneWidget);
      await tap(t, find.bySemanticsLabel('Put your places in order'));
      expect(find.text('Reorder places'), findsOneWidget);
      expect(t.widget<Semantics>(find.ancestor(of: find.bySemanticsLabel('Move Main up'), matching: find.byType(Semantics)).first).properties.enabled, isNot(true), reason: 'the first cannot go up');
      if (mode == TkMode.light) await looks(t, 'places-reorder');
      // Lekki shop up one: just after Main, which does not move.
      await tap(t, find.bySemanticsLabel('Move Lekki shop up'));
      for (final no in ['Move Lekki shop up', 'Move Main down']) {
        expect(t.widget<Semantics>(find.ancestor(of: find.bySemanticsLabel(no), matching: find.byType(Semantics)).first).properties.enabled, isNot(true), reason: 'the main place stays first');
      }
      expect(s.sent, isEmpty, reason: 'nothing sent before Done');
      await tap(t, find.bySemanticsLabel('Done'));
      expect(s.sent.last, 'PUT /v1/order-places {"order":["$_main","$_lekki","$_ikeja"]}');
      expect(find.text('Places put in order'), findsOneWidget);
      expect(find.text('Reorder places'), findsNothing);
      final ys = [for (final n in ['Main  Main place', 'Lekki shop', 'Ikeja branch']) t.getTopLeft(find.text(n, findRichText: true).first).dy];
      expect(ys, orderedEquals([...ys]..sort()), reason: 'shown in the new order');
      await t.pump(const Duration(seconds: 4));
    });
  }

  testWidgets('Reorder left with Cancel or back: nothing sent; one place: no Reorder', (t) async {
    final s = _Server(two: true);
    await show(t, PlacesPage(auth: auth(s)), height: 1100);
    await tap(t, find.bySemanticsLabel('Put your places in order'));
    await tap(t, find.bySemanticsLabel('Leave the order as it was'));
    expect(find.text('Reorder places'), findsNothing);
    await tap(t, find.bySemanticsLabel('Put your places in order'));
    await tap(t, find.bySemanticsLabel('Back to Places'));
    expect(find.text('Reorder places'), findsNothing);
    expect(find.text('Places'), findsOneWidget, reason: 'still on Places');
    expect(s.sent, isEmpty);
    final one = _Server();
    await show(t, PlacesPage(auth: auth(one)));
    expect(find.bySemanticsLabel('Put your places in order'), findsNothing);
  });

  testWidgets('staff by place: who runs the shop has no sheet; a member’s places saved', (t) async {
    final s = _Server(two: true);
    await show(t, StaffByPlacePage(auth: auth(s)));
    expect(find.text('Sees every place'), findsOneWidget);
    expect(find.text('Sees some places'), findsNothing);
    expect(find.text('Owner'), findsOneWidget);
    expect(find.text('Staff'), findsOneWidget);
    expect(find.bySemanticsLabel(RegExp('^Bola Ade.*Choose their places')), findsNothing);
    await tap(t, find.bySemanticsLabel(RegExp('^Ada Obi, All places. Choose their places')));
    expect(find.text('Ada’s places'), findsOneWidget);
    expect(find.text('Owners and managers always see every place.'), findsOneWidget);
    await tap(t, find.text('Ikeja branch'));
    await looks(t, 'staff-by-place-sheet');
    await tap(t, find.bySemanticsLabel('Save'));
    expect(s.sent.last, 'PUT /v1/order-staff/$_ada {"place_ids":["$_ikeja"]}');
    expect(find.text('Staff · Ikeja branch'), findsOneWidget);
    expect(find.text('Sees some places'), findsOneWidget);
    await t.pump(const Duration(seconds: 4));
    await looks(t, 'staff-by-place');
    // All places again: none.
    await tap(t, find.bySemanticsLabel(RegExp('^Ada Obi, Ikeja branch')));
    await tap(t, find.text('All places'));
    await tap(t, find.bySemanticsLabel('Save'));
    expect(s.sent.last, 'PUT /v1/order-staff/$_ada {"place_ids":[]}');
    await t.pump(const Duration(seconds: 4));
  });

  testWidgets('one place: the Places row, to add a second', (t) async {
    final s = _Server();
    await show(t, OrdersSettingsPage(auth: auth(s)));
    expect(find.text('Add a branch or pickup point'), findsOneWidget);
    await tap(t, find.text('Places').last);
    expect(find.text('Main  Main place', findRichText: true), findsOneWidget);
    expect(find.text('Staff by place'), findsNothing, reason: 'one place: nothing to choose');
    expect(find.textContaining('Anything else goes to'), findsNothing);
    expect(find.bySemanticsLabel('Add a place'), findsOneWidget);
  });

  testWidgets('customers: how long orders usually take, a switch per place saved at once', (t) async {
    final s = _Server();
    await show(t, OrdersSettingsPage(auth: auth(s)));
    expect(find.text('Show how long orders usually take'), findsOneWidget, reason: 'one place: no name');
    expect(find.text('Off: customers see the stage only'), findsOneWidget);
    await tap(t, find.bySemanticsLabel('Show how long orders usually take'));
    expect(s.sent.last, 'PUT /v1/order-places/$_main {"show_wait":true}');
    expect(find.text('Customers see how long it usually takes'), findsOneWidget);
    expect(find.text('On: their order says how long it usually takes'), findsOneWidget);
    expect(s.places.first['auto_accept'], isFalse, reason: 'auto-accept left as it was');
    await t.pump(const Duration(seconds: 4));
    await looks(t, 'orders-settings-customers');
    await tap(t, find.bySemanticsLabel('Show how long orders usually take'));
    expect(s.sent.last, 'PUT /v1/order-places/$_main {"show_wait":false}');
    expect(find.text('Customers see the stage only'), findsOneWidget);
    expect(find.text('Off: customers see the stage only'), findsOneWidget);
    await t.pump(const Duration(seconds: 4));
  });

  testWidgets('a refused switch goes back, with the server’s words', (t) async {
    final s = _Server()..refusePlace = true;
    await show(t, OrdersSettingsPage(auth: auth(s)));
    await tap(t, find.bySemanticsLabel('Accept every order by itself'));
    await tap(t, find.text('Turn on'));
    expect(s.sent.single, 'PUT /v1/order-places/$_main {"auto_accept":true}');
    expect(find.text('You can’t change this place.'), findsOneWidget);
    expect(find.text('Every order waits for someone'), findsOneWidget);
    expect(find.text('Customers and businesses'), findsNothing);
    expect(t.widget<TkSwitch>(find.byType(TkSwitch).first).on, isFalse);
  });

  testWidgets('renaming the working stage, a second step, and all three off', (t) async {
    final s = _Server();
    await show(t, OrdersSettingsPage(auth: auth(s)));
    await tap(t, find.bySemanticsLabel(RegExp('^Rename Preparing')));
    expect(find.text('Name the working stage'), findsOneWidget);
    await looks(t, 'orders-settings-rename');
    await t.enterText(find.byType(EditableText), 'Cooking');
    await settle(t);
    await tap(t, find.bySemanticsLabel('Save'));
    expect(s.sent.last, 'PUT /v1/order-settings {"working_name":"Cooking"}');
    expect(find.text('Cooking'), findsNWidgets(2));
    // A second step after it.
    await tap(t, find.bySemanticsLabel(RegExp('^Second step: none')));
    await t.enterText(find.byType(EditableText), 'Packing');
    await settle(t);
    await tap(t, find.bySemanticsLabel('Save'));
    expect(s.sent.last, 'PUT /v1/order-settings {"working2_name":"Packing"}');
    expect(find.text('Packing'), findsNWidgets(2));
    expect(find.text('Second step · Change', findRichText: true), findsOneWidget);
    await looks(t, 'orders-settings-two-steps');
    // Taken away: its orders move on, so it is asked first.
    Future<void> emptied() async {
      await tap(t, find.bySemanticsLabel(RegExp('^Second step: Packing')));
      await t.enterText(find.byType(EditableText), '');
      await settle(t);
      await tap(t, find.bySemanticsLabel('Save'));
      expect(find.text('Stop using Packing?'), findsOneWidget);
      expect(find.text('Unfinished orders in Packing move to Ready. Nobody is told.'), findsOneWidget);
    }

    final before = s.sent.length;
    await emptied();
    await tap(t, find.text('Keep it'));
    expect(s.sent, hasLength(before));
    expect(find.text('Packing'), findsNWidgets(2));
    await emptied();
    await tap(t, find.text('Stop using it'));
    expect(s.sent.last, 'PUT /v1/order-settings {"working2_name":""}');
    expect(find.text('Add a second step'), findsOneWidget);
    await tap(t, find.bySemanticsLabel(RegExp('^Second step: none')));
    await t.enterText(find.byType(EditableText), 'Packing');
    await settle(t);
    await tap(t, find.bySemanticsLabel('Save'));
    // Each stage off; the last refused with the server's words.
    await tap(t, find.bySemanticsLabel('Use Cooking'));
    expect(s.sent.last, 'PUT /v1/order-settings {"working_on":false}');
    expect(find.textContaining('Second step', findRichText: true), findsNothing, reason: 'only with the working stage on');
    expect(find.text('Add a second step'), findsNothing);
    expect(find.bySemanticsLabel('To accept, then Ready, then On the way, then Done'), findsOneWidget);
    await tap(t, find.bySemanticsLabel('Use Ready'));
    expect(s.sent.last, 'PUT /v1/order-settings {"ready_on":false}');
    await tap(t, find.bySemanticsLabel('Use On the way'));
    expect(s.sent.last, 'PUT /v1/order-settings {"on_the_way_on":false}');
    expect(find.text('Use at least one stage between accepting and done.'), findsOneWidget);
    await snap(t, 'orders-settings-refused');
    expect(t.widget<TkSwitch>(find.byType(TkSwitch).last).on, isTrue, reason: 'refused: it stays on');
  });

  testWidgets('the day’s end and the idle time, picked', (t) async {
    final s = _Server();
    await show(t, OrdersSettingsPage(auth: auth(s)));
    await tap(t, find.bySemanticsLabel(RegExp('^The day ends at')));
    await looks(t, 'orders-settings-day-end');
    await tap(t, find.text('1:00 am'));
    expect(s.sent.last, 'PUT /v1/order-settings {"day_end":"01:00"}');
    expect(find.text('1:00 am'), findsOneWidget);
    await tap(t, find.bySemanticsLabel(RegExp('^Let go of an order after')));
    await tap(t, find.text('1 hour'));
    expect(s.sent.last, 'PUT /v1/order-settings {"take_idle_minutes":60}');
    expect(find.text('1 hour'), findsOneWidget);
  });

  testWidgets('the Orders tab: the way in for who runs the shop; To accept says auto-accept is on', (t) async {
    final s = _Server(auto: true);
    await show(t, OrdersTab(auth: auth(s), now: () => now), height: 2000);
    expect(find.text('Nothing to accept. Auto-accept is on.'), findsOneWidget);
    await snap(t, 'orders-tab-auto');
    await tap(t, find.bySemanticsLabel('Orders settings'));
    expect(find.byType(OrdersSettingsPage), findsOneWidget);
    expect(find.bySemanticsLabel('Back to Orders'), findsOneWidget);
    // With every place waiting, today's line.
    final off = _Server();
    await show(t, OrdersTab(auth: auth(off), now: () => now), height: 2000);
    expect(find.text('Nothing here now'), findsOneWidget);
    expect(find.textContaining('Auto-accept'), findsNothing);
  });

  testWidgets('a cashier sees no way in, and no settings are read', (t) async {
    final s = _Server(auto: true);
    await show(t, OrdersTab(auth: auth(s, permissions: const ['order.handle']), now: () => now), height: 2000);
    expect(find.bySemanticsLabel('To accept 0'), findsOneWidget);
    expect(find.bySemanticsLabel('Orders settings'), findsNothing);
    expect(find.text('Nothing here now'), findsOneWidget);
  });

  testWidgets('settings that could not be read: said, and tried again', (t) async {
    final s = _Server();
    var down = true;
    Completer<void>? wait;
    final f = Fixture('chats');
    final a = f.auth(also: (r) async {
      if (r.url.path == '/v1/order-settings') await wait?.future;
      return down && r.url.path == '/v1/order-settings' ? s.ok({'error': 'That did not go.'}, 500) : s.answer(r);
    });
    await show(t, OrdersSettingsPage(auth: a));
    expect(find.text('Couldn’t load your settings'), findsOneWidget);
    await looks(t, 'orders-settings-error');
    // While it is read again its words say so.
    wait = Completer<void>();
    await t.tap(find.bySemanticsLabel('Try again'));
    await t.pump();
    expect(find.text('Trying…'), findsOneWidget);
    wait.complete();
    wait = null;
    await settle(t);
    expect(find.text('Try again'), findsOneWidget, reason: 'it failed again');
    down = false;
    await tap(t, find.bySemanticsLabel('Try again'));
    expect(find.text('Your day'), findsOneWidget);
  });

  testWidgets('a long name keeps Main place, every area and the staff show, and Reorder has room for a finger', (t) async {
    const long = 'The Lekki Phase One Kitchen and Grill by the Admiralty Toll';
    final zones = [for (var i = 1; i <= 30; i++) 'Delivery area $i'];
    final s = _Server(two: true);
    s.places.first.addAll({'name': long, 'zones': zones});
    await show(t, PlacesPage(auth: auth(s)), height: 2400);
    bool cut(Pattern words) => t.renderObject<RenderParagraph>(find.textContaining(words, findRichText: true).first).didExceedMaxLines;
    expect(cut('Main place'), isFalse);
    expect(cut('Delivery area 30'), isFalse);
    final words = t.getRect(find.text('Reorder'));
    await t.tapAt(words.bottomCenter + const Offset(0, 12));
    await t.pumpAndSettle();
    expect(find.text('Reorder places'), findsOneWidget);
    expect(cut('Main place'), isFalse);
  });

  testWidgets('a line break pasted into a place’s name is a space', (t) async {
    final s = _Server();
    await show(t, PlacePage(auth: auth(s), place: null, places: s.places, zones: s.zones, staff: s.staff), height: 2400);
    await t.enterText(find.byType(EditableText).first, 'Lekki shop\n4 Admiralty Way');
    await t.pump();
    expect(find.text('Lekki shop 4 Admiralty Way'), findsOneWidget);
  });

  test('a place’s own hours in words', () {
    Map<String, dynamic> week(List<String> days) => {
      'days': [for (final d in days) if (d.isEmpty) <Object>[] else [{'open': d.split('-').first, 'close': d.split('-').last}]],
    };
    const x = '08:00-18:30';
    expect(placeHoursWords(week([x, x, x, x, x, x, ''])), ('Mon to Sat, 08:00 to 18:30', 'Closed on Sunday'));
    expect(placeHoursWords(week([x, x, x, x, x, '', ''])), ('Mon to Fri, 08:00 to 18:30', 'Closed on Saturday and Sunday'));
    expect(placeHoursWords(week([x, x, x, x, x, x, x])), ('Every day, 08:00 to 18:30', 'Open every day'));
    expect(placeHoursWords(week(['', '', '', '', '', '', ''])).$1, 'Closed every day');
    expect(placeHoursWords(week([x, '09:00-17:00', '10:00-17:00', x, x, x, x])).$1, 'Mon 08:00 to 18:30, other days differ');
  });

  testWidgets('places, a place and staff at large text on a small phone: nothing cut off', (t) async {
    final s = _Server(two: true);
    final a = auth(s);
    for (final home in [PlacesPage(auth: a), PlacePage(auth: a, place: s.places.last, places: s.places, zones: s.zones, staff: s.staff), StaffByPlacePage(auth: a)]) {
      await expectLargeText(t, TaskiemApp(mode: TkMode.light, home: home), drive: settle);
    }
  });

  testWidgets('at large text on a small phone: nothing cut off, all pressable', (t) async {
    final s = _Server(two: true);
    await expectLargeText(t, TaskiemApp(mode: TkMode.dark, home: OrdersSettingsPage(auth: auth(s))), drive: (t) async {
      await settle(t);
      await snap(t, 'orders-settings-large');
      await t.scrollUntilVisible(find.text('Let go of an order after'), 200);
      await settle(t);
      await snap(t, 'orders-settings-large-1');
      // Nothing cut with "…".
      final cut = <String>[];
      void look(RenderObject r) {
        if (r is RenderParagraph && r.didExceedMaxLines) cut.add(r.text.toPlainText());
        r.visitChildren(look);
      }

      look(t.binding.renderViews.first);
      expect(cut, isEmpty);
    });
  });
}

Future<void> settle(WidgetTester t) async {
  for (var i = 0; i < 8; i++) {
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 30)));
    await t.pump();
  }
  await t.pump(const Duration(milliseconds: 800));
}
