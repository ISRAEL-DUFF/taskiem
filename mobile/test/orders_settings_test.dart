// Orders settings (a busy day, phase 3; docs/spec/busy-day.md, the
// drawing's "7 · Orders settings"): auto-accept per place, the stages used
// and their names, the day's end and the idle time, each saved at once;
// opened from the Orders tab's head by those who run the shop, and To
// accept's empty line saying when auto-accept is on; whether customers see
// how long orders usually take (phase 6), per place.

import 'dart:convert';

import 'package:flutter/rendering.dart';
import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:taskiem/api/api.g.dart' show Me;
import 'package:taskiem/app/auth.dart';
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

/// The stand-in server: the settings, the places, and what is sent.
class _Server {
  _Server({bool two = false, bool auto = false})
    : places = [
        {'id': _main, 'name': 'Main', 'pickup': true, 'zones': <String>[], 'main': true, 'auto_accept': auto},
        if (two) {'id': _ikeja, 'name': 'Ikeja branch', 'address': '12 Allen Avenue', 'pickup': true, 'zones': <String>[], 'main': false, 'auto_accept': false},
      ];

  final List<Map<String, dynamic>> places;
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
        return ok({'settings': settings, 'stages': stages, 'places': places});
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
    for (final w in ['Auto-accept', 'Customers', 'Stages you use', 'Your day']) {
      expect(find.text(w), findsOneWidget, reason: w);
    }
    expect(find.text('Accept every order by itself'), findsOneWidget);
    expect(find.text('Every order waits for someone'), findsOneWidget);
    expect(find.text('Main'), findsNothing, reason: 'a one-place business never sees places');
    expect(find.text('Preparing'), findsOneWidget);
    expect(find.text('Second step'), findsOneWidget);
    expect(find.text('None'), findsOneWidget);
    expect(find.text('Ready'), findsOneWidget);
    expect(find.text('On the way'), findsOneWidget);
    expect(find.text('The day ends at'), findsOneWidget);
    expect(find.text('10:00 pm'), findsOneWidget);
    expect(find.text('Let go of an order after'), findsOneWidget);
    expect(find.text('30 minutes'), findsOneWidget);
    await looks(t, 'orders-settings');
  });

  testWidgets('two places: a row each, by name; switching sends the place and toasts', (t) async {
    final s = _Server(two: true, auto: true);
    await show(t, OrdersSettingsPage(auth: auth(s)));
    expect(find.text('Main'), findsNWidgets(2), reason: 'Auto-accept and Customers');
    expect(find.text('Ikeja branch'), findsNWidgets(2));
    expect(find.text('Accept every order by itself'), findsNothing);
    expect(find.text('Every order is accepted the moment it comes in'), findsOneWidget);
    expect(find.text('Every order waits for someone'), findsOneWidget);
    await snap(t, 'orders-settings-two');
    await tap(t, find.bySemanticsLabel('Accept every order at Ikeja branch by itself'));
    expect(s.sent.last, 'PUT /v1/order-places/$_ikeja {"auto_accept":true}');
    expect(find.text('Auto-accept on'), findsOneWidget);
    expect(find.text('Every order is accepted the moment it comes in'), findsNWidgets(2));
    await tap(t, find.bySemanticsLabel('Accept every order at Main by itself'));
    expect(s.sent.last, 'PUT /v1/order-places/$_main {"auto_accept":false}');
    expect(find.text('Auto-accept off'), findsOneWidget);
  });

  testWidgets('customers: how long orders usually take, a switch per place saved at once', (t) async {
    final s = _Server();
    await show(t, OrdersSettingsPage(auth: auth(s)));
    expect(find.text('Show how long orders usually take'), findsOneWidget, reason: 'one place: no name');
    expect(find.text('Off: customers see the stage only'), findsOneWidget);
    await tap(t, find.bySemanticsLabel('Show how long orders usually take'));
    expect(s.sent.last, 'PUT /v1/order-places/$_main {"show_wait":true}');
    expect(find.text('Customers see how long it usually takes'), findsOneWidget);
    expect(find.text('Usually ready in about … shows on their order'), findsOneWidget);
    expect(s.places.first['auto_accept'], isFalse, reason: 'auto-accept left as it was');
    await t.pump(const Duration(seconds: 4));
    await looks(t, 'orders-settings-customers');
    await tap(t, find.bySemanticsLabel('Show how long orders usually take'));
    expect(s.sent.last, 'PUT /v1/order-places/$_main {"show_wait":false}');
    expect(find.text('Customers see the stage only'), findsOneWidget);
    expect(find.text('Off: customers see the stage only'), findsOneWidget);
    // Two places: a row each, by name.
    final two = _Server(two: true);
    await show(t, OrdersSettingsPage(auth: auth(two)));
    await tap(t, find.bySemanticsLabel('Show how long orders at Ikeja branch usually take'));
    expect(two.sent.last, 'PUT /v1/order-places/$_ikeja {"show_wait":true}');
    expect(find.text('Usually ready in about … shows on their order'), findsOneWidget);
    expect(find.text('Off: customers see the stage only'), findsOneWidget, reason: 'Main still off');
    // Refused: it goes back, with the server's words.
    two.refusePlace = true;
    await tap(t, find.bySemanticsLabel('Show how long orders at Main usually take'));
    expect(find.text('You can’t change this place.'), findsOneWidget);
    expect(find.text('Off: customers see the stage only'), findsOneWidget);
    await t.pump(const Duration(seconds: 7));
  });

  testWidgets('a refused switch goes back, with the server’s words', (t) async {
    final s = _Server()..refusePlace = true;
    await show(t, OrdersSettingsPage(auth: auth(s)));
    await tap(t, find.bySemanticsLabel('Accept every order by itself'));
    expect(s.sent.single, 'PUT /v1/order-places/$_main {"auto_accept":true}');
    expect(find.text('You can’t change this place.'), findsOneWidget);
    expect(find.text('Every order waits for someone'), findsOneWidget);
    expect(find.text('Every order is accepted the moment it comes in'), findsNothing);
    expect(t.widget<TkSwitch>(find.byType(TkSwitch).first).on, isFalse);
  });

  testWidgets('renaming the working stage, a second step, and all three off', (t) async {
    final s = _Server();
    await show(t, OrdersSettingsPage(auth: auth(s)));
    await tap(t, find.bySemanticsLabel(RegExp('^Rename Preparing')));
    expect(find.text('Name the working stage'), findsOneWidget);
    await snap(t, 'orders-settings-rename');
    await t.enterText(find.byType(EditableText), 'Cooking');
    await settle(t);
    await tap(t, find.bySemanticsLabel('Save'));
    expect(s.sent.last, 'PUT /v1/order-settings {"working_name":"Cooking"}');
    expect(find.text('Cooking'), findsOneWidget);
    // A second step after it.
    await tap(t, find.bySemanticsLabel(RegExp('^Second step: none')));
    await t.enterText(find.byType(EditableText), 'Packing');
    await settle(t);
    await tap(t, find.bySemanticsLabel('Save'));
    expect(s.sent.last, 'PUT /v1/order-settings {"working2_name":"Packing"}');
    expect(find.text('Packing'), findsOneWidget);
    // Each stage off; the last refused with the server's words.
    await tap(t, find.bySemanticsLabel('Use Cooking'));
    expect(s.sent.last, 'PUT /v1/order-settings {"working_on":false}');
    expect(find.text('Second step'), findsNothing, reason: 'only with the working stage on');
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
    await snap(t, 'orders-settings-day-end');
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
