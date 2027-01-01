// Who can pay later (docs/spec/business-links.md §16.11, the third step):
// the row on Orders settings, the list, letting another business, and one
// business's own page: a limit or No limit chosen before it is saved, and
// stopping it asked first.

import 'dart:convert';

import 'package:flutter/rendering.dart';
import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:taskiem/api/api.g.dart' show Me;
import 'package:taskiem/app/auth.dart';
import 'package:taskiem/chat/chats.dart';
import 'package:taskiem/chat/orders_settings.dart';
import 'package:taskiem/chat/pay_later_page.dart';
import 'package:taskiem/chat/taskiem.dart';
import 'package:taskiem/kit/sheet.dart' show TkCta;
import 'package:taskiem/main.dart';
import 'package:taskiem/theme/theme.dart';

import 'guidelines.dart';
import 'looks.dart';
import 'support.dart';

/// The stand-in server: how it trades with each, as the engine answers.
class _Server {
  final trades = <String, Map<String, dynamic>>{
    'L1': {'name': 'Rivers Foods', 'pay_later': true, 'no_limit': false, 'credit_limit_kobo': 50000000, 'terms_days': 30, 'owed_kobo': 18000000},
    'L2': {'name': 'Tolu Bakery', 'pay_later': true, 'no_limit': false, 'credit_limit_kobo': 20000000, 'terms_days': 7, 'owed_kobo': 21000000},
    'L3': {'name': 'Ada’s Kitchen', 'pay_later': true, 'no_limit': true, 'credit_limit_kobo': null, 'terms_days': 14, 'owed_kobo': 6400000},
    'L4': {'name': 'Kofo Stores', 'pay_later': true, 'no_limit': false, 'credit_limit_kobo': null, 'terms_days': null, 'owed_kobo': 0},
    'L5': {'name': 'Eko Supplies', 'pay_later': false, 'no_limit': false, 'credit_limit_kobo': null, 'terms_days': null, 'owed_kobo': 0, 'orders': 12, 'last_order_at': '2026-11-10T09:00:00Z'},
    'L6': {'name': 'Zuma Hotel', 'pay_later': false, 'no_limit': false, 'credit_limit_kobo': null, 'terms_days': null, 'owed_kobo': 0, 'orders': 0},
  };
  final sent = <String>[];
  String? refuse;

  Map<String, dynamic> trade(String id) {
    final t = trades[id]!;
    final limit = t['credit_limit_kobo'] as int?;
    return {
      'invoice_at': 'delivered',
      'auto_accept': false,
      ...t,
      'needs_limit': t['pay_later'] == true && limit == null && t['no_limit'] != true,
      'left_kobo': limit == null || t['pay_later'] != true ? null : (limit - (t['owed_kobo'] as int)).clamp(0, limit),
    };
  }

  Future<http.Response?> answer(http.Request req) async {
    http.Response ok(Object b, [int code = 200]) => http.Response(jsonEncode(b), code, headers: {'content-type': 'application/json'});
    final p = req.url.path;
    if (req.method != 'GET') sent.add('${req.method} $p ${req.body}');
    if (p == '/v1/pay-later') {
      final all = [for (final id in trades.keys) (id, trade(id))];
      return ok({
        'later': [
          for (final (id, t) in [...all.where((x) => x.$2['needs_limit'] == true), ...all.where((x) => x.$2['needs_limit'] != true)])
            if (t['pay_later'] == true)
              {'link': id, 'business': id, 'name': t['name'], 'limit_kobo': t['credit_limit_kobo'], 'no_limit': t['no_limit'], 'needs_limit': t['needs_limit'], 'terms_days': t['terms_days'], 'owed_kobo': t['owed_kobo'], 'left_kobo': t['left_kobo']},
        ],
        'now': [
          for (final (id, t) in all)
            if (t['pay_later'] != true) {'link': id, 'business': id, 'name': t['name'], 'orders': t['orders'] ?? 1, 'last_order_at': ?t['last_order_at']},
        ],
      });
    }
    if (p == '/v1/order-settings') {
      return ok({
        'settings': {'working_on': true, 'working_name': 'Preparing', 'ready_on': true, 'ready_name': 'Ready', 'on_the_way_on': true, 'on_the_way_name': 'On the way', 'day_end': '22:00', 'take_idle_minutes': 30},
        'places': [
          {'id': 'p1', 'name': 'Main', 'main': true, 'auto_accept': true},
        ],
      });
    }
    final m = RegExp(r'^/v1/links/(L\d)/trade$').firstMatch(p);
    if (m != null) {
      if (req.method == 'PUT') {
        if (refuse case final why?) {
          refuse = null;
          return ok({'error': why}, 409);
        }
        trades[m[1]!]!.addAll((jsonDecode(req.body) as Map).cast<String, dynamic>());
      }
      return ok(trade(m[1]!));
    }
    return null;
  }
}

void main() {
  setUpAll(loadFonts);
  holdWords();

  Future<_Server> show(WidgetTester t, Widget Function(Auth a) home, {double height = 860, _Server? server, List<String>? perms}) async {
    final s = server ?? _Server();
    await t.pumpWidget(const SizedBox());
    t.view.physicalSize = Size(390, height);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
    final f = Fixture('chats');
    final a = f.auth(also: s.answer);
    if (perms != null) a.me = Me.fromJson({...f.json('/v1/me'), 'permissions': perms});
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: home(a)));
    await settle(t);
    return s;
  }

  Future<void> tap(WidgetTester t, Finder f) async {
    await t.ensureVisible(f.last);
    await t.pumpAndSettle();
    await t.tap(f.last);
    await settle(t);
  }

  Finder box(String label) => find.descendant(of: find.bySemanticsLabel(RegExp('^$label')), matching: find.byType(EditableText));
  bool canSave(WidgetTester t) => t.widget<TkCta>(find.byWidgetPredicate((w) => w is TkCta && w.label == 'Save')).onTap != null;

  test('the words of each', () {
    expect(payLaterCount(const []), 'Everyone pays now');
    expect(payLaterCount(const [{'needs_limit': false}]), '1 business');
    expect(payLaterCount(const [{'needs_limit': true}, {'needs_limit': true}, {}]), '3 businesses · 2 need a limit');
    expect(payLaterTerms(const {'limit_kobo': 50000000, 'terms_days': 1}), '₦500,000 limit · 1 day');
    expect(payLaterTerms(const {'no_limit': true}), 'No limit');
    expect(payNowOrders(const {'orders': 1, 'last_order_at': '2025-12-31T23:30:00Z'}, DateTime(2026, 5)), '1 order · last on 1 Jan', reason: 'the day in Lagos');
  });

  testWidgets('Orders settings: the row, and the list it opens', (t) async {
    await show(t, (a) => OrdersSettingsPage(auth: a), height: 1100);
    expect(find.text('Paying later'), findsOneWidget);
    expect(find.text('4 businesses · 1 needs a limit'), findsOneWidget);
    await looks(t, 'pay-later-settings');
    t.view.physicalSize = const Size(390, 860);
    await tap(t, find.text('Who can pay later'));
    for (final w in ['Need a limit', 'No limit set. Their orders wait for you', '₦500,000 limit · 30 days', '₦320,000', '₦0', 'No limit · 14 days', '₦64,000', 'owed', 'Let another business pay later']) {
      expect(find.text(w), findsOneWidget, reason: w);
    }
    await looks(t, 'pay-later');
    await expectPressable(t);
  });

  testWidgets('Orders settings without link.manage: no such row', (t) async {
    await show(t, (a) => OrdersSettingsPage(auth: a), perms: const ['storefront.manage']);
    expect(find.text('Accept every order by itself'), findsOneWidget);
    expect(find.text('Who can pay later'), findsNothing);
  });

  testWidgets('letting another: which, a limit or No limit chosen first, then back in the list', (t) async {
    final s = await show(t, (a) => PayLaterPage(auth: a));
    await tap(t, find.text('Let another business pay later'));
    expect(find.text('12 orders · last on 10 Nov'), findsOneWidget);
    expect(find.text('No orders yet'), findsOneWidget);
    await looks(t, 'pay-later-which');
    await tap(t, find.text('Eko Supplies'));
    expect(find.text('Choose one of the two to save.'), findsOneWidget);
    expect(canSave(t), isFalse);
    await looks(t, 'pay-later-choose');
    await tap(t, find.text('A limit'));
    expect(canSave(t), isFalse, reason: 'no amount yet');
    await t.enterText(box('Limit'), '0');
    await t.pump();
    expect(find.text('A limit in naira, like 500,000.'), findsOneWidget);
    await t.enterText(box('Limit'), '250,000');
    await t.enterText(box('Days to pay'), '400');
    await t.pump();
    expect(find.text('From 0 to 365 days.'), findsOneWidget);
    expect(canSave(t), isFalse);
    await t.enterText(box('Days to pay'), '14');
    await t.pump();
    await tap(t, find.bySemanticsLabel('Save'));
    expect(s.sent.single, 'PUT /v1/links/L5/trade {"pay_later":true,"no_limit":false,"credit_limit_kobo":25000000,"terms_days":14}');
    expect(find.text('Who can pay later'), findsOneWidget, reason: 'back in the list');
    expect(find.text('₦250,000 limit · 14 days'), findsOneWidget);
    await t.pump(const Duration(seconds: 5));
  });

  testWidgets('one business: what is left as the limit is typed, No limit, and stopping it asked first', (t) async {
    final s = await show(t, (a) => PayLaterTermsPage(auth: a, link: 'L1', name: 'Rivers Foods'));
    expect(find.text('They owe ₦180,000 now, so ₦320,000 is left'), findsOneWidget);
    await looks(t, 'pay-later-terms');
    await expectPressable(t);
    await t.enterText(box('Limit'), '100,000');
    await t.pump();
    expect(find.text('They owe ₦180,000 now, so nothing is left'), findsOneWidget);
    // Another choice, saved at once, keeps what is typed.
    await tap(t, find.text('Raise the invoice'));
    await tap(t, find.text('When I accept an order'));
    expect(s.sent.single, 'PUT /v1/links/L1/trade {"invoice_at":"accepted"}');
    expect(find.text('100,000'), findsOneWidget);
    await t.pump(const Duration(seconds: 5));
    s.sent.clear();
    await tap(t, find.text('No limit'));
    await tap(t, find.bySemanticsLabel('Save'));
    expect(s.sent.single, 'PUT /v1/links/L1/trade {"pay_later":true,"no_limit":true,"credit_limit_kobo":null,"terms_days":30}');
    await t.pump(const Duration(seconds: 5));
    s.sent.clear();
    await tap(t, find.bySemanticsLabel('Can pay later'));
    expect(find.text('Stop Rivers Foods paying later?'), findsOneWidget);
    expect(find.text('They still owe you ₦180,000, due as agreed. From now on they pay as soon as you accept.'), findsOneWidget);
    await looks(t, 'pay-later-stop');
    await tap(t, find.bySemanticsLabel('Keep it'));
    expect(s.sent, isEmpty);
    // Refused: it stays on, and says why.
    s.refuse = 'Not now.';
    await tap(t, find.bySemanticsLabel('Can pay later'));
    await tap(t, find.bySemanticsLabel('Stop it'));
    expect(find.text('Not now.'), findsOneWidget);
    expect(find.text('Up to how much'), findsOneWidget);
    s.sent.clear();
    await tap(t, find.bySemanticsLabel('Can pay later'));
    await tap(t, find.bySemanticsLabel('Stop it'));
    expect(s.sent.single, 'PUT /v1/links/L1/trade {"pay_later":false}');
    expect(find.text('They pay as soon as you accept'), findsWidgets);
    expect(find.text('Up to how much'), findsNothing);
    expect(find.text('Their statement'), findsOneWidget);
    await t.pump(const Duration(seconds: 5));
    await looks(t, 'pay-later-off');
    // Turned on and off again before it is saved: nothing is asked or sent.
    s.sent.clear();
    await tap(t, find.bySemanticsLabel('Can pay later'));
    expect(find.text('Up to how much'), findsOneWidget);
    await tap(t, find.bySemanticsLabel('Can pay later'));
    expect(s.sent, isEmpty);
    expect(find.text('Up to how much'), findsNothing);
  });

  testWidgets('its own switch, until its day; turned off once, for good', (t) async {
    final s = _Server();
    s.trades['L4']!.addAll({'auto_accept': true, 'auto_accept_until': '2026-11-19T09:00:00Z'});
    await show(t, (a) => PayLaterTermsPage(auth: a, link: 'L4', name: 'Kofo Stores'), server: s);
    expect(find.text('Until 19 November. Then the switch in Orders settings does it for everyone'), findsOneWidget);
    expect(find.text('Choose one of the two to save.'), findsOneWidget);
    await looks(t, 'pay-later-notice');
    await tap(t, find.bySemanticsLabel('Accept their orders by themselves'));
    await tap(t, find.bySemanticsLabel('Stop it'));
    expect(s.sent.single, 'PUT /v1/links/L4/trade {"auto_accept":false}');
    expect(find.text('Accept their orders by themselves'), findsNothing);
    await t.pump(const Duration(seconds: 5));
  });

  testWidgets('the note, a week before: Open Orders settings', (t) async {
    final s = _Server();
    t.view.physicalSize = const Size(390, 860);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
    final f = Fixture('chat-taskiem');
    final chats = ChatsData(
      f.auth(
        also: (req) async => req.url.path == '/v1/chat-alerts'
            ? http.Response(
                jsonEncode({
                  'alerts': [
                    {
                      'key': 'one_switch',
                      'kind': 'one_switch',
                      'at': '2026-11-11T13:30:00Z',
                      'title': 'One switch for every order',
                      'line': 'You accept orders from Rivers Foods by themselves today. From 19 November, one switch in Orders settings does it for every business. Turn it on to keep it that way.',
                    },
                  ],
                }),
                200,
                headers: {'content-type': 'application/json'},
              )
            : await s.answer(req),
      ),
      now: () => f.at,
    )..load();
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: TaskiemScreen(data: TaskiemData(chats, follow: false))));
    await settle(t);
    await t.pump(const Duration(seconds: 2));
    final go = find.bySemanticsLabel(RegExp('^Open Orders settings'));
    await t.scrollUntilVisible(go, 200, scrollable: find.byType(Scrollable).last);
    expect(find.textContaining('From 19 November'), findsOneWidget);
    await looks(t, 'pay-later-note');
    await t.tap(go);
    await settle(t);
    expect(find.text('Accept every order by itself'), findsOneWidget);
    expect(find.text('Who can pay later'), findsOneWidget);
  });

  testWidgets('large text on a small phone: every word kept', (t) async {
    for (final home in <Widget Function(Auth)>[
      (a) => PayLaterPage(auth: a),
      (a) => PayLaterTermsPage(auth: a, link: 'L1', name: 'Rivers Foods and Provisions'),
      (a) => PayLaterTermsPage(auth: a, link: 'L5', name: 'Eko Supplies', start: true),
    ]) {
      t.platformDispatcher.textScaleFactorTestValue = 2;
      addTearDown(t.platformDispatcher.clearTextScaleFactorTestValue);
      await show(t, home, height: 1900);
      t.view.physicalSize = const Size(320, 1900);
      await settle(t);
      expect(t.takeException(), isNull);
      for (final p in t.renderObjectList<RenderParagraph>(find.byType(RichText))) {
        expect(p.didExceedMaxLines, isFalse, reason: p.text.toPlainText());
      }
    }
  });

  testWidgets('nobody pays later: the way to let one', (t) async {
    final s = _Server();
    s.trades.removeWhere((_, v) => v['pay_later'] == true);
    await show(t, (a) => PayLaterPage(auth: a), server: s);
    expect(find.text('Everyone pays now'), findsOneWidget);
    await looks(t, 'pay-later-none');
    await tap(t, find.text('Let a business pay later'));
    expect(find.text('Which business?'), findsOneWidget);
  });
}
Future<void> settle(WidgetTester t) async {
  for (var i = 0; i < 8; i++) {
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 30)));
    await t.pump();
  }
  await t.pump(const Duration(milliseconds: 800));
}
