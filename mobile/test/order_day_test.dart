// The day of orders in the Taskiem chat (order_day_card.dart; a busy day,
// phase 4): the pinned bar under the chat's head ("214 orders today · 3
// need you ›", need you only when some do, hidden with nothing open,
// opening Orders); the day card, today's live from the bar's counts with
// its stages and Open orders, a closed day's record, a gone one's line;
// and Order notifications in Settings, its choice saved with PUT.

import 'dart:convert';

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:taskiem/api/api.g.dart' show Me;
import 'package:taskiem/api/transport.dart';
import 'package:taskiem/app/auth.dart';
import 'package:taskiem/app/session.dart';
import 'package:taskiem/chat/chats.dart';
import 'package:taskiem/chat/order_day_card.dart';
import 'package:taskiem/chat/order_notices.dart';
import 'package:taskiem/chat/taskiem.dart';
import 'package:taskiem/kit/page.dart' show TkPageScreen;
import 'package:taskiem/main.dart';
import 'package:taskiem/theme/theme.dart';

import 'looks.dart';
import 'support.dart';

const _json = {'content-type': 'application/json; charset=utf-8'};

Map<String, Object?> _stages({int accept = 3, int preparing = 41, int ready = 18, int way = 9, int done = 143, int cancelled = 4}) => {
  'stages': [
    {'stage': 'to_accept', 'name': 'To accept', 'orders': accept, 'total_kobo': 4500000},
    {'stage': 'working', 'name': 'Preparing', 'orders': preparing, 'total_kobo': 24000000},
    {'stage': 'ready', 'name': 'Ready', 'orders': ready, 'total_kobo': 11000000},
    {'stage': 'on_the_way', 'name': 'On the way', 'orders': way, 'total_kobo': 6000000},
    {'stage': 'done', 'name': 'Done', 'orders': done, 'total_kobo': 82900000},
    {'stage': 'cancelled', 'name': 'Cancelled', 'orders': cancelled, 'total_kobo': 600000},
  ],
};

Map<String, Object?> _day({String day = '2026-11-11', int orders = 214, int kobo = 128400000, int need = 3, int done = 143, int cancelled = 4, Map<String, Object?>? stages, bool closed = false}) => {
  'day': day,
  'day_end': '22:00',
  'closed': closed,
  ...(stages ?? _stages(accept: need, done: done, cancelled: cancelled)),
  'orders': orders,
  'total_kobo': kobo,
  'need_you': need,
  'done': done,
  'cancelled': cancelled,
};

Map<String, dynamic> _msg(String id, String kind, String text, String at) => {'id': id, 'channel': 'web', 'inbound': false, 'kind': kind, 'text': text, 'created_at': at};

void main() {
  setUpAll(loadFonts);

  Future<void> settle(WidgetTester t) async {
    for (var i = 0; i < 6; i++) {
      await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 40)));
      await t.pump();
    }
  }

  /// The Taskiem chat, /v1/orders/today answering [today] (404 when null)
  /// and its history holding [cards].
  Future<({List<String> asked, List<int> opened})> chat(WidgetTester t, {Map<String, Object?>? Function()? today, List<Map<String, dynamic>> cards = const []}) async {
    t.view.physicalSize = const Size(390, 844);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
    final f = Fixture('chat-taskiem');
    final asked = <String>[];
    final opened = <int>[];
    final chats = ChatsData(
      f.auth(also: (req) async {
        if (req.method == 'GET' && req.url.path == '/v1/orders/today') {
          asked.add(req.url.toString());
          final d = today?.call();
          if (d == null) return http.Response(jsonEncode({'error': 'not here'}), 404, headers: _json);
          return http.Response(jsonEncode(d), 200, headers: _json);
        }
        if (cards.isNotEmpty && req.method == 'GET' && req.url.path == '/v1/taskiem-chat' && !req.url.queryParameters.containsKey('after')) {
          return http.Response(jsonEncode({'messages': cards}), 200, headers: _json);
        }
        return null;
      }),
      now: () => f.at,
    )..load();
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: TaskiemScreen(data: TaskiemData(chats, follow: false), onOpenOrders: () => opened.add(1))));
    await settle(t);
    return (asked: asked, opened: opened);
  }

  test('reads a day and says it', () {
    final c = OrderDayData.parse(jsonEncode(_day()))!;
    expect(c.open, 71, reason: 'every stage but done and cancelled');
    expect([for (final s in c.middle) s.name], ['Preparing', 'Ready', 'On the way']);
    expect(dayFigure(c), '214 orders · ₦1,284,000');
    expect(dayDoneLine(c), '143 done · 4 cancelled');
    expect(dayDoneLine(OrderDayData.parse(jsonEncode(_day(cancelled: 0)))!), '143 done');
    expect(dayWeekday('2026-11-09'), 'Monday');
    expect(dayWords('2026-12-17'), '17 December');
    expect(OrderDayData.parse('nope'), isNull);
    expect(OrderDayData.parse(jsonEncode({'orders': 2})), isNull);
  });

  testWidgets('the pinned bar: the day, need you, and a tap opens Orders', (t) async {
    final r = await chat(t, today: () => _day());
    expect(r.asked, isNotEmpty, reason: 'read as the chat opens');
    expect(find.text('214 orders today · 3 need you', findRichText: true), findsOneWidget);
    expect(find.bySemanticsLabel('214 orders today, 3 need you. Open orders'), findsOneWidget);
    await t.tap(find.text('214 orders today · 3 need you', findRichText: true));
    await t.pump();
    expect(r.opened, [1]);
  });

  testWidgets('the pinned bar: no need you when none do; read again every 15 seconds', (t) async {
    var need = 0;
    final r = await chat(t, today: () => _day(need: need));
    expect(find.text('214 orders today', findRichText: true), findsOneWidget);
    expect(find.textContaining('need you', findRichText: true), findsNothing);
    final before = r.asked.length;
    need = 2;
    await t.pump(ordersTodayEvery);
    await settle(t);
    expect(r.asked.length, greaterThan(before));
    expect(find.text('214 orders today · 2 need you', findRichText: true), findsOneWidget);
  });

  testWidgets('the pinned bar hides with nothing open, and when the day cannot be read', (t) async {
    await chat(t, today: () => _day(orders: 147, need: 0, stages: _stages(accept: 0, preparing: 0, ready: 0, way: 0)));
    expect(find.byType(OrdersTodayBar), findsOneWidget);
    expect(find.textContaining('orders today', findRichText: true), findsNothing);
  });

  testWidgets('the pinned bar hides when the server does not answer', (t) async {
    await chat(t);
    expect(find.textContaining('orders today', findRichText: true), findsNothing);
  });

  testWidgets('the day card in the chat: today live from the bar, a closed day its record', (t) async {
    var orders = 214;
    final r = await chat(
      t,
      today: () => _day(orders: orders),
      cards: [
        _msg('d1', 'order_day', jsonEncode({..._day(day: '2026-11-09', orders: 188, kobo: 102150000, need: 0, done: 182, cancelled: 4), 'closed': true}), '2026-11-09T08:00:00Z'),
        _msg('t1', 'text', 'Good morning. Your first order came in.', '2026-11-11T08:00:00Z'),
        // Written with the day's first order: its own counts are older.
        _msg('d2', 'order_day', jsonEncode(_day(orders: 120, kobo: 70000000)), '2026-11-11T08:00:01Z'),
      ],
    );
    await seeInThread(t, find.text('Open orders'));
    expect(find.text("Today's orders · updates live"), findsOneWidget);
    expect(find.text('214 orders · ₦1,284,000'), findsOneWidget, reason: "the bar's live counts, not the card's own");
    expect(find.text('120 orders · ₦700,000'), findsNothing);
    expect(find.bySemanticsLabel('Need you: 3'), findsOneWidget);
    expect(find.bySemanticsLabel('Preparing: 41'), findsOneWidget);
    expect(find.bySemanticsLabel('Ready: 18'), findsOneWidget);
    expect(find.bySemanticsLabel('On the way: 9'), findsOneWidget);
    expect(find.text('143 done · 4 cancelled'), findsOneWidget);
    await t.runAsync(() => Scrollable.ensureVisible(t.element(find.text("Today's orders · updates live")), alignment: 0.04));
    await t.pump(const Duration(milliseconds: 400));
    await looks(t, 'taskiem-order-day');

    // Updates in place.
    orders = 215;
    await t.pump(ordersTodayEvery);
    await settle(t);
    expect(find.text('215 orders · ₦1,284,000'), findsOneWidget);

    await t.tap(find.text('Open orders'));
    await t.pump();
    expect(r.opened, [1]);

    await seeInThread(t, find.text("Monday's orders"));
    expect(find.text('Closed'), findsOneWidget);
    expect(find.text('188 orders · ₦1,021,500'), findsOneWidget);
    expect(find.text('182 done · 4 cancelled'), findsOneWidget);
  });

  group('the card alone', () {
    Widget app(List<Map<String, Object?>> cards) => TaskiemApp(
      mode: TkMode.light,
      home: TkPageScreen(
        title: 'Taskiem',
        children: [
          for (final c in cards) ...[OrderDayChatCard(card: OrderDayData.parse(jsonEncode(c))!, onOpen: () {}), const SizedBox(height: 12)],
        ],
      ),
    );

    testWidgets('open, closed and gone', (t) async {
      t.view.physicalSize = const Size(360, 900);
      t.view.devicePixelRatio = 1;
      addTearDown(t.view.reset);
      await t.pumpWidget(app([
        _day(need: 0),
        {..._day(day: '2026-11-09', orders: 188, kobo: 102150000, need: 0, done: 182, cancelled: 4), 'closed': true},
        {'day': '2026-12-17', 'gone': true},
      ]));
      await settle(t);
      // Need you not tinted with none.
      expect(find.bySemanticsLabel('Need you: 0'), findsOneWidget);
      expect(find.text('Open orders'), findsOneWidget, reason: 'only on the open day');
      expect(find.text("Monday's orders"), findsOneWidget);
      expect(find.text('Closed'), findsOneWidget);
      expect(find.text('182 done · 4 cancelled'), findsOneWidget);
      expect(find.text('Orders of 17 December'), findsOneWidget);
      await looks(t, 'order-day-cards');
    });
  });

  group('Order notifications', () {
    Auth auth(List<http.Request> calls, {List<String> permissions = const ['order.handle'], int putStatus = 200}) {
      final a = Auth(
        transport: Transport(
          base: 'http://localhost',
          token: 'tok',
          client: MockClient((req) async {
            calls.add(req);
            if (req.url.path == orderNoticesApi && req.method == 'GET') return http.Response(jsonEncode({'mode': 'busy'}), 200, headers: _json);
            if (req.url.path == orderNoticesApi && req.method == 'PUT') {
              if (putStatus != 200) return http.Response(jsonEncode({'error': 'Not saved just now.'}), putStatus, headers: _json);
              return http.Response(req.body, 200, headers: _json);
            }
            return http.Response(jsonEncode({'error': 'not here'}), 404, headers: _json);
          }),
        ),
        store: SessionStore(MemoryKeyStore(), describe: () async => (name: 'Test phone', platform: 'android')),
      );
      a.me = Me.fromJson({
        'tenant_id': 't1',
        'tenant_name': 'Ada Kitchen',
        'personal': false,
        'roles': ['cashier'],
        'permissions': permissions,
        'auth_method': 'phone',
        'user': {'id': 'u1', 'name': 'Ada Obi', 'email': 'ada@adakitchen.test', 'phone': '+2348031230000'},
        'businesses': <Object>[],
      });
      a.state = AuthState.signedIn;
      return a;
    }

    Future<Widget> app(WidgetTester t, Auth a) async {
      final mode = await t.runAsync(() => readOrderNotices(a));
      return TaskiemApp(mode: TkMode.light, home: TkPageScreen(title: 'Settings', children: [if (mode != null) OrderNoticesSection(auth: a, mode: mode)]));
    }

    testWidgets('the row says the choice; picking one saves it with PUT', (t) async {
      t.view.physicalSize = const Size(360, 760);
      t.view.devicePixelRatio = 1;
      addTearDown(t.view.reset);
      final calls = <http.Request>[];
      await t.pumpWidget(await app(t, auth(calls)));
      await settle(t);
      expect(find.text('Just for you'), findsOneWidget);
      expect(find.text('Order notifications'), findsOneWidget);
      expect(find.text('Summaries when busy'), findsOneWidget);
      await t.tap(find.text('Order notifications'));
      await settle(t);
      await t.pump(const Duration(milliseconds: 400));
      expect(find.text('One message for each order'), findsOneWidget);
      expect(find.text('One message per order; every 5 minutes when more than 5 come in 5 minutes'), findsOneWidget);
      expect(find.text('Cancellations, failed payments, sold out, complaints'), findsOneWidget);
      await looks(t, 'order-notifications');
      await t.tap(find.text('Only what needs me'));
      await settle(t);
      await t.pump(const Duration(milliseconds: 400));
      final put = calls.where((c) => c.method == 'PUT').single;
      expect(jsonDecode(put.body), {'mode': 'needs'});
      expect(find.text('Only what needs me'), findsOneWidget, reason: 'the row says it');
    });

    testWidgets('refused: the choice goes back', (t) async {
      final calls = <http.Request>[];
      await t.pumpWidget(await app(t, auth(calls, putStatus: 500)));
      await settle(t);
      await t.tap(find.text('Order notifications'));
      await settle(t);
      await t.pump(const Duration(milliseconds: 400));
      await t.tap(find.text('Every order'));
      await settle(t);
      await t.pump(const Duration(milliseconds: 600));
      expect(find.text('Summaries when busy'), findsOneWidget);
      await t.pump(const Duration(seconds: 7));
    });

    testWidgets('not shown to those who do not work the orders', (t) async {
      final calls = <http.Request>[];
      await t.pumpWidget(await app(t, auth(calls, permissions: const ['invoice.read'])));
      await settle(t);
      expect(find.text('Order notifications'), findsNothing);
      expect(calls, isEmpty);
    });
  });
}
