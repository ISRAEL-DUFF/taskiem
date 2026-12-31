// The home's Today tab (web Home.tsx, lib/home.ts): the day's money and
// orders, what needs the person (an approval approved here), the latest
// runs, the set-up left, the workflows running; each leading to its screen,
// the web's in the browser.

import 'dart:async';
import 'dart:convert';

import 'package:flutter/rendering.dart';
import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:taskiem/app/links.dart';
import 'package:taskiem/chat/approve.dart' show ApproveSheet;
import 'package:taskiem/chat/chats.dart';
import 'package:taskiem/chat/invoice_match.dart' show InvoiceMatchPage;
import 'package:taskiem/api/api.g.dart' show Me;
import 'package:taskiem/chat/today_tab.dart';
import 'package:taskiem/screens/sign_in_way.dart' show SignInWayScreen;
import 'package:taskiem/kit/sheet.dart' show TkSheet;
import 'package:taskiem/main.dart';
import 'package:taskiem/kit/mobile.dart' show TkCountUp;
import 'package:taskiem/theme/theme.dart';
import 'package:taskiem/voice/voice_list.dart' show VoiceTab;

import 'looks.dart';
import 'guidelines.dart';
import 'support.dart';

// Thursday 12 November 2026, 13:00 in Lagos.
final _now = DateTime.utc(2026, 11, 12, 12);

final _approval = {
  'run_id': 'R1',
  'step_id': 'pay',
  'step_name': 'Pay Bayo Rice Mills',
  'workflow': 'Pay suppliers',
  'environment': 'prod',
  'requested_at': '2026-11-12T10:30:00Z',
  'approvals': 0,
  'required': 1,
  'level': 1,
  'levels': 1,
  'sole_approver': false,
  'subject': {'amount_kobo': 15600000},
};

Map<String, dynamic> _topic(String id, String name, String icon, String color, List<(String, String, String)> rows) => {
  'id': id, 'name': name, 'icon': icon, 'color': color,
  'actions': [for (final (aid, title, line) in rows) {'id': aid, 'title': title, 'line': line, 'icon': icon, 'does': 'show', 'opens': 'show'}],
};

final _catalogue = {
  'topics': [
    _topic('sales', 'Sales', 'sell', 'lime', [('sales.today', "Today's sales", 'What came in today'), ('sales.week', 'How we did this week', 'Sales, money in and out')]),
    _topic('stock', 'Stock', 'stock', 'orange', [('stock.low', "See what's low", 'Items about to run out')]),
    _topic('products', 'Products', 'products', 'teal', [('products.list', 'Your products', 'What you sell')]),
    _topic('orders', 'Orders', 'orders', 'blue', [('orders.open', 'Open orders', 'Waiting for you')]),
    _topic('money', 'Money', 'money', 'lime', [('money.today', 'Money today', 'In and out')]),
    _topic('owe', 'Debtors', 'customers', 'red', [('owe.list', 'Debtors', 'Everyone, biggest first')]),
    _topic('staff', 'Staff and tasks', 'tasks', 'blue', [('staff.mine', 'Your tasks', 'What is on you today')]),
    _topic('auto', 'Automations', 'workflows', 'teal', [('auto.list', 'Your automations', 'What runs for you')]),
    _topic('account', 'Your account', 'you', 'violet', [('account.me', 'Your account', 'You and your business')]),
  ],
};

void main() {
  setUpAll(loadFonts);

  test('the day in words', () {
    expect(greeting(_now), 'Good afternoon');
    expect(greeting(DateTime.utc(2026, 11, 12, 6)), 'Good morning');
    expect(todayWords(_now), 'Thursday 12 November');
    expect(shortWhen('2026-11-12T10:30:00Z', _now), '11:30');
    expect(shortWhen('2026-11-11T10:30:00Z', _now), 'Yesterday');
    expect(shortWhen('2026-11-01T10:30:00Z', _now), '1 Nov');
    final orders = [
      {'status': 'paid', 'paid_at': '2026-11-12T09:00:00Z', 'created_at': '2026-11-12T08:00:00Z', 'total_kobo': 500000},
      {'status': 'received', 'created_at': '2026-11-11T08:00:00Z', 'total_kobo': 200000},
    ];
    expect(moneyToday(orders, _now), (kobo: 500000, count: 1));
    // A deposit is what came in, not the whole order.
    expect(moneyToday([{...orders.first, 'paid_kobo': 150000}], _now), (kobo: 150000, count: 1));
    expect(ordersToday(orders, _now), (count: 1, waiting: 1));
    // A linked business's refund on its way by itself waits for nobody.
    expect(ordersToday([{'status': 'refund_due', 'trade_pay': 'refund_due', 'created_at': '2026-11-11T08:00:00Z'}, {'status': 'refund_due', 'trade_pay': 'refund_short', 'created_at': '2026-11-11T08:00:00Z'}], _now), (count: 0, waiting: 1));
    expect(runWords('needs_reconciliation'), 'needs checking');
    expect(scheduleWords('0 9 * * 1-5'), 'Every weekday at 09:00');
    expect(scheduleWords('30 10 * * 5'), 'Every Friday at 10:30');
    expect(scheduleWords('0 * * * *'), 'Every hour, on the hour');
    expect(
      triggerWords({
        'type': 'link',
        'config': {'event': 'order.received'},
      }),
      'A linked customer sends an order',
    );
    expect(triggerWords(null), 'Not set up yet');
  });

  test('a usual day: running totals by the hour, averaged, compared at the same time', () {
    final day = hourTotals([
      {'from': '2026-11-12T08:00:00Z', 'in_settled_kobo': 300000},
      {'from': '2026-11-12T08:00:00Z', 'in_settled_kobo': 200000},
      {'from': '2026-11-12T11:00:00Z', 'in_settled_kobo': 100000},
    ]);
    expect(day.length, 25);
    expect(day[9], 0, reason: '8:00 UTC is 9 am in Lagos: counted from 10 am on');
    expect(day[10], 500000);
    expect(day[13], 600000);
    expect(day[24], 600000);
    expect(usualDay([List.filled(25, 0), const []]), isNull, reason: 'no history');
    final usual = usualDay([day, List.filled(25, 0), [for (var h = 0; h < 25; h++) h < 10 ? 0 : 300000]])!;
    expect(usual[10], 400000, reason: 'the days that took money, averaged');
    expect(lagosHour(_now), 13);
    expect(versusUsual(450000, usual, 13), (kobo: 0, up: null));
    expect(versusUsual(600000, usual, 13), (kobo: 150000, up: true));
    expect(versusUsual(100000, usual, 13), (kobo: -350000, up: false));
    expect(versusUsual(100000, null, 13), isNull);
    expect(usualWords((kobo: 150000, up: true), _now), '₦1,500 ahead of a usual Thursday');
    expect(usualWords((kobo: -350000, up: false), _now), '₦3,500 behind a usual Thursday');
    expect(usualWords((kobo: 2000, up: null), _now), 'About the same as a usual Thursday');
    expect(paidHourTotals([
      {'status': 'paid', 'paid_at': '2026-11-12T09:30:00Z', 'total_kobo': 500000},
      {'status': 'refunded', 'paid_at': '2026-11-12T09:30:00Z', 'total_kobo': 900000},
      {'status': 'paid', 'paid_at': '2026-11-11T09:30:00Z', 'total_kobo': 700000},
    ], _now)[11], 500000);
  });

  Future<List<String>> open(WidgetTester t, {bool needsWay = false, TkMode mode = TkMode.light, VoidCallback? onWallet, void Function(VoiceTab)? onVoice, String? notYours}) async {
    await t.pumpWidget(const SizedBox());
    t.view.physicalSize = const Size(390, 3000);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
    final f = Fixture('chats');
    final asked = <String>[];
    http.Response ok(Object b) => http.Response(jsonEncode(b), 200, headers: {'content-type': 'application/json'});
    final chats = ChatsData(
      f.auth(
        also: (req) async {
          asked.add('${req.method} ${req.url.path}${req.url.query.isEmpty ? '' : '?${req.url.query}'}');
          if (req.method == 'POST' && req.url.path == '/v1/chat/actions/sales.today/run') {
            return http.Response.bytes(
              utf8.encode(jsonEncode({
                'messages': [
                  {'id': 'h1', 'channel': 'web', 'inbound': true, 'kind': 'text', 'text': "Today's sales", 'created_at': '2026-11-12T13:00:00Z'},
                  {'id': 'h2', 'channel': 'web', 'inbound': false, 'kind': 'text', 'text': 'Sales today: ₦45,000 from 3 sales.', 'created_at': '2026-11-12T13:00:00Z'},
                ],
              })),
              200,
              headers: {'content-type': 'application/json; charset=utf-8'},
            );
          }
          if (req.method != 'GET') return ok({'ok': true});
          return switch (req.url.path) {
            // Today's menu (menus-everywhere.md §5): the person's topics.
            '/v1/chat/actions' => ok(_catalogue),
            // The same weekday in the weeks before: ₦20,000 by 9 am.
            '/v1/money/summary' when req.url.queryParameters['from'] != '2026-11-12' => ok({
              'in_settled_kobo': 2000000,
              'out_settled_kobo': 0,
              'buckets': [
                {'from': '${req.url.queryParameters['from']}T08:00:00Z', 'in_settled_kobo': 2000000, 'out_settled_kobo': 0, 'payments': 1},
              ],
            }),
            '/v1/money/summary' => ok({
              'in_settled_kobo': 4500000,
              'out_settled_kobo': 1000000,
              'buckets': [
                {'from': '2026-11-12T08:00:00Z', 'in_settled_kobo': 4500000, 'out_settled_kobo': 0, 'payments': 3},
              ],
            }),
            '/v1/money/unmatched' => ok({
              'payments': [
                {'entry_id': 'E1', 'amount_kobo': 700000, 'channel': 'paystack/main', 'received_at': '2026-11-12T09:00:00Z'},
              ],
            }),
            '/v1/storefront/orders' => ok({
              'orders': [
                {
                  'reference': 'AK-2',
                  'status': 'received',
                  'customer': {'name': 'Tunde'},
                  'total_kobo': 300000,
                  'created_at': '2026-11-12T10:00:00Z',
                },
              ],
            }),
            '/v1/runs' => ok({
              'runs': [
                {'id': 'RN1', 'workflow': 'Chase overdue invoices', 'status': 'failed', 'started_at': '2026-11-12T07:00:00Z'},
              ],
            }),
            '/v1/dashboard' => ok({
              'runs': {'total': 12, 'failed': 1},
            }),
            '/v1/approvals' => ok({
              'approvals': [
                {..._approval, 'not_yours': ?notYours},
              ],
            }),
            '/v1/form-requests' => ok({'requests': []}),
            '/v1/workflows' => ok({
              'workflows': [
                {
                  'id': 'W1',
                  'name': 'Morning reminder',
                  'active_version': 3,
                  'trigger': {
                    'type': 'schedule',
                    'config': {'cron': '0 9 * * 1-5'},
                  },
                  'recent': [1, 1, 0],
                },
                // Stopped: not among those running.
                {'id': 'W2', 'name': 'Old reminder', 'active_version': 1, 'prod': 'stopped'},
              ],
            }),
            '/v1/voice/commands' => ok({
              'commands': [],
              'to_sort': 4,
              'to_sort_by': {'unsorted': 2, 'held': 1, 'ready_to_pay': 1},
              'sales_by_voice_today': 9,
            }),
            // A note back on its day, and last week's notes in a line
            // (voice.md §25.2; the server sends that one on Mondays).
            '/v1/voice/today' => ok({
              'back': [
                {
                  'id': '66666666-6666-4666-8666-666666666666',
                  'said_at': '2026-11-10T11:57:00Z',
                  'state': 'note',
                  'words': 'Ada said she will pay today',
                  'line': 'Kept as a note',
                  'links': [
                    {'kind': 'customer', 'id': 'key:book:1', 'name': 'Ada Obi'},
                  ],
                  'about_on': '2026-11-12',
                  'seconds': 4,
                  'has_recording': true,
                },
              ],
              'last_week': {
                'notes': 6,
                'about': {'customer': 3, 'product': 2},
              },
            }),
            '/v1/onboarding' => ok({
              'items': [
                {'id': 'chat', 'done': true},
                {'id': 'invite', 'done': false},
              ],
              'done': 1,
              'total': 2,
              'complete': false,
              'dismissed': false,
              'self_serve': true,
            }),
            _ => null,
          };
        },
      ),
      now: () => f.at,
    );
    if (needsWay) {
      // No way to sign in on a new phone (screens/sign_in_way.dart).
      final me = jsonDecode(jsonEncode(chats.auth.me!.toJson())) as Map<String, dynamic>;
      chats.auth.me = Me.fromJson({...me, 'user': {...(me['user'] as Map<String, dynamic>? ?? const {}), 'needs_sign_in_way': true}});
    }
    await t.pumpWidget(
      TaskiemApp(
        mode: mode,
        home: TodayTab(auth: chats.auth, now: () => _now, onWallet: onWallet, onVoice: onVoice),
      ),
    );
    await settle(t);
    return asked;
  }

  for (final mode in TkMode.values) {
    testWidgets('no way to sign in on a new phone: Today says so first, and its button opens the page to add one, ${mode.name}', (t) async {
      await open(t, needsWay: true, mode: mode);
      expect(find.text('Add a way to sign in on a new phone.'), findsOneWidget);
      expect(find.text('A code to your number isn’t enough on its own if someone gets your SIM.'), findsOneWidget);
      await snap(t, 'today-sign-in-way-${mode.name}');
      await t.tap(find.bySemanticsLabel('Add a way to sign in'));
      await settle(t);
      expect(find.byType(SignInWayScreen), findsOneWidget);
      expect(find.text('Add an email'), findsOneWidget);
      await snap(t, 'sign-in-way-page-${mode.name}');
    });
  }

  testWidgets('the Wallet button brings the Wallet tab to the front', (t) async {
    var shown = 0;
    await open(t, onWallet: () => shown++);
    await t.ensureVisible(find.bySemanticsLabel(RegExp('^Open the wallet')));
    await t.pump();
    await t.tap(find.bySemanticsLabel(RegExp('^Open the wallet')));
    await settle(t);
    expect(shown, 1);
    expect(find.byType(TodayTab), findsOneWidget, reason: 'nothing pushed over Today');
  });

  testWidgets('the day: money, orders, what needs you, activity, set-up, workflows', (t) async {
    final opened = <String>[];
    final was = openInBrowser;
    openInBrowser = (u) async {
      opened.add(u.path);
      return true;
    };
    addTearDown(() => openInBrowser = was);
    final asked = await open(t);
    await looks(t, 'today');
    expect(find.bySemanticsLabel(RegExp('^Open the wallet')), findsOneWidget, reason: 'the wallet one press from Today');
    expect(find.bySemanticsLabel(RegExp('^Open transactions')), findsOneWidget);
    expect(asked, contains('GET /v1/money/summary?from=2026-11-12&to=2026-11-12'));
    for (final d in ['2026-11-05', '2026-10-29', '2026-10-22', '2026-10-15']) {
      expect(asked, contains('GET /v1/money/summary?from=$d&to=$d'), reason: 'a usual Thursday: the last four');
    }
    expect(find.textContaining('₦25,000 ahead of a usual Thursday'), findsOneWidget);
    expect(find.text('A usual Thursday, last 4 weeks'), findsOneWidget);
    expect(find.textContaining('Good afternoon'), findsOneWidget);
    expect(find.byWidgetPredicate((w) => w is TkCountUp && w.kobo == 4500000), findsOneWidget, reason: 'money in today');
    expect(find.text('₦45,000'), findsNWidgets(2), reason: 'and its best hour: all of it came in one');
    expect(find.text('Best hour, 9 am'), findsOneWidget);
    expect(find.text('3 payments today'), findsOneWidget, reason: 'on the best hour\'s row');
    expect(find.bySemanticsLabel(RegExp('^Orders today: 1, 1 waiting for you')), findsOneWidget);
    expect(find.text('1 waiting for you'), findsOneWidget);
    expect(find.bySemanticsLabel(RegExp('^Jobs done this week: 12')), findsOneWidget);
    expect(find.text('1 needs a look'), findsOneWidget);
    expect(find.text('Pay Bayo Rice Mills'), findsOneWidget);
    expect(find.textContaining('· asked 11:30'), findsOneWidget, reason: 'the amount on its line, the title whole');
    expect(find.text('3'), findsOneWidget, reason: 'needs you: an approval, a payment to match, an order');
    expect(find.text('Match ₦7,000'), findsOneWidget);
    expect(find.text('Order from Tunde'), findsOneWidget);
    expect(find.text('1 failed'), findsOneWidget, reason: 'activity as a tile');
    expect(find.text('Chase overdue invoices'), findsOneWidget);
    expect(find.text('Next: invite a teammate'), findsOneWidget, reason: 'set-up as one row, its next step');
    expect(find.textContaining('WhatsApp or Telegram'), findsNothing, reason: 'done');
    expect(find.text('Morning reminder\nEvery weekday at 09:00'), findsOneWidget);
    expect(find.textContaining('Old reminder'), findsNothing);
    expect(find.text('ran 2 times'), findsOneWidget);
    expect(find.bySemanticsLabel('Back'), findsNothing, reason: 'a tab of its own');

    await t.ensureVisible(find.text('Chase overdue invoices'));
    await t.pump();
    await t.tap(find.text('Chase overdue invoices'));
    await t.pump();
    expect(opened.last, '/runs/RN1');
    await t.tap(find.bySemanticsLabel('Approve Pay Bayo Rice Mills'));
    await t.pumpAndSettle();
    expect(find.byType(ApproveSheet), findsOneWidget);
    await t.tapAt(const Offset(20, 20));
    await t.pumpAndSettle();
    await t.tap(find.text('Match ₦7,000'));
    await t.pumpAndSettle();
    expect(find.byType(InvoiceMatchPage), findsOneWidget);
  });

  testWidgets('Taskiem\'s questions, in Needs you; the sales by voice, in Today (docs/spec/voice.md §7)', (t) async {
    final opened = <VoiceTab>[];
    final asked = await open(t, onVoice: opened.add);
    expect(asked, contains('GET /v1/voice/commands?tab=to_sort&limit=1'));
    expect(find.text('Taskiem has 4 questions'), findsOneWidget);
    expect(find.text('2 to answer · 1 message · 1 to pay'), findsOneWidget);
    expect(find.text('5'), findsOneWidget, reason: 'needs you: an approval, a payment to match, an order, the questions, a note back on its day');
    expect(find.text('Sales by voice'), findsOneWidget);
    // A note back on its day, and last week's notes (voice.md §25.2).
    expect(asked, contains('GET /v1/voice/today?day=2026-11-12'));
    expect(find.text('“Ada said she will pay today”'), findsOneWidget);
    expect(find.text('Your note on Tuesday · Ada Obi'), findsOneWidget);
    expect(find.text('6 notes last week'), findsOneWidget);
    expect(find.text('3 about customers · 2 about products'), findsOneWidget);
    await looks(t, 'today-voice');
    await t.tap(find.text('Taskiem has 4 questions'));
    await t.ensureVisible(find.text('Sales by voice'));
    await t.tap(find.text('Sales by voice'));
    await t.ensureVisible(find.text('6 notes last week'));
    await t.tap(find.text('6 notes last week'));
    expect(opened, [VoiceTab.toSort, VoiceTab.all, VoiceTab.notes]);
  });

  testWidgets("Today's shortcuts: the four topics used most, More for the rest; a tile's rows in a sheet; a row's answer in a sheet", (t) async {
    final asked = await open(t);
    final menu = find.byKey(const ValueKey('today-menu'));
    for (final name in ['Sales', 'Stock', 'More']) {
      expect(find.descendant(of: menu, matching: find.text(name)), findsOneWidget, reason: name);
    }
    expect(find.descendant(of: menu, matching: find.text('Debtors')), findsNothing, reason: 'behind More: four shortcuts (calm)');
    await t.ensureVisible(find.descendant(of: menu, matching: find.text('More')));
    await t.tap(find.descendant(of: menu, matching: find.text('More')));
    await t.pump();
    expect(find.descendant(of: menu, matching: find.text('Debtors')), findsOneWidget, reason: 'More shows the rest');
    await t.ensureVisible(find.descendant(of: menu, matching: find.text('Sales')));
    await t.pump();
    await t.tap(find.descendant(of: menu, matching: find.text('Sales')));
    await settle(t);
    await t.pump(const Duration(milliseconds: 600)); // the sheet arrives
    await looks(t, 'today-topic');
    expect(find.byType(TkSheet), findsOneWidget);
    await t.tap(find.bySemanticsLabel(RegExp(r"^Today's sales\. ")));
    await settle(t);
    expect(asked, contains('POST /v1/chat/actions/sales.today/run'));
    expect(find.text('Sales today: ₦45,000 from 3 sales.'), findsOneWidget);
    expect(find.text("Today's sales"), findsWidgets, reason: 'the answer\'s title');
  });

  testWidgets('an approval they asked for is shown, with no Approve', (t) async {
    await open(t, notYours: 'You asked for this: someone else must decide it');
    expect(find.text('Pay Bayo Rice Mills'), findsOneWidget);
    expect(find.textContaining('somebody else decides it'), findsOneWidget);
    expect(find.text('Approve'), findsNothing);
  });

  testWidgets('the amount to approve is read whole at any text size', (t) async {
    await open(t);
    addTearDown(t.platformDispatcher.clearTextScaleFactorTestValue);
    for (final (w, k) in [(390.0, 1.0), (360.0, 1.4), (340.0, 2.0)]) {
      t.view.physicalSize = Size(w, 4000);
      t.platformDispatcher.textScaleFactorTestValue = k;
      await settle(t);
      final line = find.textContaining('₦156,000 · asked');
      expect(line, findsOneWidget, reason: '$w wide, text $k');
      expect(t.renderObject<RenderParagraph>(find.descendant(of: line, matching: find.byType(RichText))).didExceedMaxLines, isFalse, reason: '$w wide, text $k');
      expect(find.text('Approve'), findsOneWidget);
    }
  });

  testWidgets('at large text on a small phone: nothing cut off, all pressable', (t) async {
    final f = Fixture('chats');
    final chats = ChatsData(
      f.auth(
        also: (req) async => req.method == 'GET' && req.url.path == '/v1/onboarding'
            ? http.Response('{}', 404)
            : req.method == 'GET' && req.url.path == '/v1/chat/actions'
            ? http.Response(jsonEncode(_catalogue), 200)
            : null,
      ),
      now: () => f.at,
    );
    await expectLargeText(
      t,
      TaskiemApp(
        mode: TkMode.dark,
        home: TodayTab(auth: chats.auth, now: () => _now),
      ),
      drive: settle,
    );
  });

  testWidgets('who takes orders sees the ones waiting, with no money card or refund of theirs', (t) async {
    t.view.physicalSize = const Size(390, 3000);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
    http.Response ok(Object b) => http.Response(jsonEncode(b), 200, headers: {'content-type': 'application/json'});
    Map<String, dynamic> order(String ref, String status, String who) => {
      'id': ref,
      'reference': ref,
      'status': status,
      'total_kobo': 1200000,
      'created_at': '2026-11-12T09:00:00Z',
      'paid_at': '2026-11-12T09:01:00Z',
      'customer': {'name': who},
    };
    final f = Fixture('chats');
    final auth = f.auth(
      also: (req) async => switch (req.url.path) {
        '/v1/storefront/orders' => ok({
          'orders': [order('ADA-1', 'received', 'Ngozi'), order('ADA-2', 'refund_due', 'Musa')],
        }),
        '/v1/form-requests' => ok({'requests': []}),
        _ => null,
      },
    );
    auth.me = Me.fromJson({
      ...f.json('/v1/me'),
      'permissions': ['order.handle', 'table.read'],
    });
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: TodayTab(auth: auth, now: () => _now)));
    await settle(t);
    expect(find.text('Order from Ngozi'), findsOneWidget);
    expect(find.text('Refund from Musa'), findsNothing);
    expect(find.text('Nothing needs you right now.'), findsNothing);
    expect(find.text('₦24,000'), findsNothing, reason: "the shop's money");
    await t.pumpWidget(const SizedBox());
  });

  testWidgets('"Nothing needs you" is said only once everything has answered, never for what could not be read', (t) async {
    t.view.physicalSize = const Size(390, 3000);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
    const nothing = 'Nothing needs you right now.';
    http.Response ok(Object b) => http.Response(jsonEncode(b), 200, headers: {'content-type': 'application/json'});
    final held = Completer<void>();
    var broken = true;
    final auth = Fixture('chats').auth(
      also: (req) async {
        switch (req.url.path) {
          case '/v1/form-requests':
            await held.future;
            return ok({'requests': []});
          case '/v1/storefront/orders':
            await held.future;
            return broken ? http.Response('{"error":"The orders could not be read."}', 500) : ok({'orders': []});
          case '/v1/money/unmatched':
            return ok({'payments': []});
          case '/v1/approvals':
            return ok({'approvals': []});
        }
        return null;
      },
    );
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: TodayTab(auth: auth, now: () => _now)));
    await t.pump();
    expect(find.text('Needs you'), findsOneWidget);
    expect(find.text(nothing), findsNothing, reason: 'nothing is read yet');
    expect(find.bySemanticsLabel('Loading what needs you…'), findsOneWidget);
    held.complete();
    await settle(t);
    expect(find.text(nothing), findsNothing);
    expect(find.text('The orders could not be read.'), findsOneWidget);
    // Read again (every 30 seconds): all answered.
    broken = false;
    await t.pump(const Duration(seconds: 31));
    await settle(t);
    expect(find.text('The orders could not be read.'), findsNothing);
    expect(find.text(nothing), findsOneWidget);
    await t.pumpWidget(const SizedBox());
  });
}

Future<void> settle(WidgetTester t) async {
  for (var i = 0; i < 6; i++) {
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 30)));
    await t.pump();
  }
  // The figure counts up and the day's line grows in: let both finish.
  await t.pump(const Duration(milliseconds: 1000));
}
