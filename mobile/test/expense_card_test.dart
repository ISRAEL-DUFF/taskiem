// The Taskiem chat's expense and spending cards (expense_card.dart; web
// ChatExpenseCard.tsx): a spend said in words, changed (label, paid from)
// and saved once; "what did I spend this month?" as bars by label, with
// See it on Money. Pictured light and dark (draft and saved).

import 'dart:convert';

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:taskiem/api/api.g.dart' show Me;
import 'package:taskiem/api/transport.dart';
import 'package:taskiem/app/auth.dart';
import 'package:taskiem/app/session.dart';
import 'package:taskiem/chat/expense_card.dart';
import 'package:taskiem/kit/page.dart' show TkPageScreen;
import 'package:taskiem/main.dart';
import 'package:taskiem/theme/theme.dart';

import 'looks.dart';
import 'support.dart' show holdWords, loadFonts;

const _json = {'content-type': 'application/json; charset=utf-8'};

class _Api {
  final calls = <http.Request>[];
  final routes = <String, Object? Function(http.Request r)>{};

  List<Map<String, dynamic>> sent(String method, String path) => [
    for (final c in calls.where((c) => c.method == method && c.url.path == path))
      c.body.isEmpty ? <String, dynamic>{} : jsonDecode(c.body) as Map<String, dynamic>,
  ];

  Auth auth({List<String> permissions = const ['invoice.read', 'invoice.manage']}) {
    final a = Auth(
      transport: Transport(
        base: 'http://localhost',
        token: 'tok',
        client: MockClient((req) async {
          calls.add(req);
          final f = routes['${req.method} ${req.url.path}'];
          if (f == null) return http.Response(jsonEncode({'error': 'not here'}), 404, headers: _json);
          final out = f(req);
          if (out is http.Response) return out;
          return http.Response(jsonEncode(out ?? {}), 200, headers: _json);
        }),
      ),
      store: SessionStore(MemoryKeyStore(), describe: () async => (name: 'Test phone', platform: 'android')),
    );
    a.me = Me.fromJson({
      'tenant_id': 't1',
      'tenant_name': 'Ada Foods',
      'personal': false,
      'roles': ['owner'],
      'permissions': permissions,
      'auth_method': 'phone',
      'user': {'id': 'u1', 'name': 'Ada Obi', 'email': 'ada@adafoods.test', 'phone': '+2348031230000'},
      'businesses': <Object>[],
    });
    a.state = AuthState.signedIn;
    return a;
  }
}

Future<void> settle(WidgetTester t) async {
  for (var i = 0; i < 6; i++) {
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 30)));
    await t.pump();
  }
  await t.pump(const Duration(milliseconds: 400));
}

void phone(WidgetTester t, [double tall = 900]) {
  t.view.physicalSize = Size(360, tall);
  t.view.devicePixelRatio = 1;
  addTearDown(t.view.reset);
}

/// Thursday 10 December 2026, 10:30 in Lagos.
final _now = DateTime.utc(2026, 12, 10, 9, 30);

const _draft = {
  'amount_kobo': 1200000,
  'what': 'diesel',
  'vendor': 'Total',
  'label': 'Diesel',
  'channel': 'cash',
  'occurred_at': '2026-12-10T09:20:00Z',
  'state': 'draft',
};

const _spending = {
  'title': 'Spent this month',
  'period': 'this month',
  'from': '2026-12-01',
  'to': '2026-12-10',
  'total_kobo': 128550000,
  'bought_to_sell_kobo': 70200000,
  'bought_to_keep_kobo': 0,
  'running_costs_kobo': 58350000,
  'labels': [
    {'name': 'Rice and grains', 'kobo': 70200000, 'bought_to_sell_kobo': 70200000, 'bought_to_keep_kobo': 0, 'running_costs_kobo': 0},
    {'name': 'Salaries', 'kobo': 32000000, 'bought_to_sell_kobo': 0, 'bought_to_keep_kobo': 0, 'running_costs_kobo': 32000000},
    {'name': 'Fuel', 'kobo': 9600000, 'bought_to_sell_kobo': 0, 'bought_to_keep_kobo': 0, 'running_costs_kobo': 9600000},
    {'name': 'Rent', 'kobo': 9000000, 'bought_to_sell_kobo': 0, 'bought_to_keep_kobo': 0, 'running_costs_kobo': 9000000},
    {'name': 'Gas', 'kobo': 7600000, 'bought_to_sell_kobo': 0, 'bought_to_keep_kobo': 0, 'running_costs_kobo': 7600000},
    {'name': 'Other', 'kobo': 150000, 'bought_to_sell_kobo': 0, 'bought_to_keep_kobo': 0, 'running_costs_kobo': 150000, 'other': true},
  ],
};

void main() {
  setUpAll(loadFonts);
  holdWords();

  test('reads the cards and says them as the web does', () {
    final c = ExpenseCardData.parse(jsonEncode(_draft))!;
    expect((c.amountKobo, c.label, c.vendor, c.channel, c.saved), (1200000, 'Diesel', 'Total', 'cash', false));
    expect(ExpenseCardData.parse('nope'), isNull);
    expect(accountName('cash'), 'Cash');
    expect(accountName('gtbank/current'), 'Gtbank (current)');
    expect(expenseWhen('2026-12-10T09:20:00Z', _now), 'Today, 10:20');
    expect(expenseWhen('2026-12-09T22:30:00Z', _now), 'Yesterday, 23:30');
    expect(expenseWhen('2026-12-08T08:00:00Z', _now), '8 Dec, 09:00');
    expect(onDay('2026-12-10T09:20:00Z', '2026-12-08'), '2026-12-08T09:20:00Z');
    expect(accountChoices(['gtbank/current'], 'cash'), ['cash', 'gtbank/current']);
    final changed = c.copy(label: 'Fuel', labelId: 'f', channel: 'gtbank/current');
    final body = saveRequest(c, changed).toJson();
    expect(body, {'channel': 'gtbank/current', 'label_id': 'f'});
    expect(saveRequest(c, c).toJson(), isEmpty);
    final s = SpendingChartData.parse(jsonEncode(_spending))!;
    expect((s.toSell, s.toKeep, s.running), (70200000, 0, 58350000));
    expect(s.month, '2026-12');
  });

  testWidgets('The expense card: Change, then Save once; saved, no buttons', (t) async {
    phone(t);
    final api = _Api();
    api.routes['GET /v1/money/labels'] = (_) => {
      'labels': [
        {'id': 'f', 'name': 'Fuel', 'created_by': 'u1', 'created_at': '2026-11-01T10:00:00Z', 'uses': 4},
        {'id': 'g', 'name': 'Generator', 'created_by': 'u1', 'created_at': '2026-11-01T10:00:00Z', 'uses': 2},
      ],
      'suggestions': [
        {'name': 'Fuel', 'label_id': 'f'},
      ],
    };
    api.routes['GET /v1/money/fee-rates'] = (_) => {
      'fee_rates': [
        {'channel': 'gtbank/current', 'percent_bp': 0, 'flat_kobo': 0},
      ],
    };
    api.routes['GET /v1/money/unmatched'] = (_) => {'payments': <Object>[]};
    var saves = 0;
    api.routes['POST /v1/taskiem-chat/expenses/card-1/save'] = (r) {
      saves++;
      final b = jsonDecode(r.body) as Map<String, dynamic>;
      return {
        'entry_id': 'e1',
        'card': {..._draft, 'label': 'Fuel', 'label_id': b['label_id'], 'channel': b['channel'], 'state': 'saved', 'entry_id': 'e1'},
        'messages': [
          {'id': 'm2', 'channel': 'web', 'inbound': false, 'kind': 'text', 'text': 'Recorded. ₦12,000 out, Fuel.', 'created_at': '2026-12-10T09:31:00Z'},
        ],
      };
    };
    final auth = api.auth();
    var said = 0;
    await t.pumpWidget(TaskiemApp(
      mode: TkMode.light,
      home: TkPageScreen(
        title: 'Taskiem',
        children: [ExpenseChatCard(auth: auth, id: 'card-1', card: ExpenseCardData.parse(jsonEncode(_draft))!, now: () => _now, onSaved: () => said++)],
      ),
    ));
    await settle(t);
    expect(find.text('Not saved'), findsOneWidget);
    expect(find.text('₦12,000'), findsOneWidget);
    expect(find.text('Diesel'), findsOneWidget);
    expect(find.text('Total'), findsOneWidget);
    expect(find.text('Cash'), findsOneWidget);
    expect(find.text('Today, 10:20'), findsOneWidget);
    await looks(t, 'expense-card');

    await t.tap(find.text('Change'));
    await settle(t);
    expect(find.text('Change the expense'), findsOneWidget);
    await t.pump(const Duration(milliseconds: 600));
    await looks(t, 'expense-change');
    expect(find.text('Diesel (new)'), findsOneWidget);
    expect(find.text('Generator'), findsOneWidget);
    await t.tap(find.text('Fuel'));
    await t.pump();
    await t.tap(find.text('Gtbank (current)'));
    await t.pump();
    await t.tap(find.text('Done'));
    await settle(t);
    expect(find.text('Fuel'), findsOneWidget);
    expect(find.text('Gtbank (current)'), findsOneWidget);
    expect(saves, 0);

    await t.tap(find.text('Save'));
    await settle(t);
    expect(api.sent('POST', '/v1/taskiem-chat/expenses/card-1/save').single, {'label_id': 'f', 'channel': 'gtbank/current'});
    expect((saves, said), (1, 1));
    expect(find.text('Saved'), findsOneWidget);
    expect(find.text('Save'), findsNothing);
    expect(find.text('Change'), findsNothing);
    await looks(t, 'expense-card-saved');
  });

  testWidgets('The expense card to one who cannot record money: no buttons', (t) async {
    phone(t);
    final auth = _Api().auth(permissions: ['invoice.read']);
    await t.pumpWidget(TaskiemApp(
      mode: TkMode.light,
      home: TkPageScreen(title: 'Taskiem', children: [ExpenseChatCard(auth: auth, id: 'card-1', card: ExpenseCardData.parse(jsonEncode(_draft))!, now: () => _now)]),
    ));
    await settle(t);
    expect(find.text('Not saved'), findsOneWidget);
    expect(find.text('Save'), findsNothing);
  });

  testWidgets('The spending card: a line for each label, and See it on Money', (t) async {
    phone(t);
    final api = _Api();
    api.routes['GET /v1/money/spending'] = (_) => {
      'from': '2026-11-30T23:00:00Z',
      'to': '2026-12-31T23:00:00Z',
      'total_kobo': 0,
      'bought_to_sell_kobo': 0,
      'bought_to_keep_kobo': 0,
      'running_costs_kobo': 0,
      'labels': <Object>[],
      'profit': {'in_kobo': 0, 'fees_kobo': 0, 'costs_kobo': 0, 'profit_kobo': 0},
    };
    final auth = api.auth();
    await t.pumpWidget(TaskiemApp(
      mode: TkMode.light,
      home: TkPageScreen(title: 'Taskiem', children: [SpendingChatCard(auth: auth, chart: SpendingChartData.parse(jsonEncode(_spending))!)]),
    ));
    await settle(t);
    expect(find.text('₦1,285,500'), findsOneWidget);
    expect(find.text('Rice and grains'), findsOneWidget);
    expect(find.text('Other'), findsOneWidget);
    expect(find.text('To sell or make with'), findsOneWidget);
    expect(find.text('₦702,000'), findsNWidgets(2));
    expect(find.text('To keep'), findsOneWidget);
    expect(find.text('₦0'), findsOneWidget);
    expect(find.text('Running'), findsOneWidget);
    expect(find.text('₦583,500'), findsOneWidget);
    await looks(t, 'spending-card');
    await t.tap(find.text('See it on Money'));
    await settle(t);
    expect(find.text('Spending by label'), findsWidgets);
    expect(api.calls.where((c) => c.url.path == '/v1/money/spending').single.url.queryParameters['month'], '2026-12');
  });
}
