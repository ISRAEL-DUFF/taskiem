// Debtors in the app (owing.dart; docs/spec/app-finishing-touches.md,
// items 2 and 3): the customer picker in Someone owes you ("Did you mean"
// before someone new, the id sent), Someone paid showing what it pays and
// recording it once, the Debtors card (late first, merge suggested,
// Remind all asked first), a customer's sheet, and the Payment recorded
// card with Undo; with many, four rows and See all opening its own page
// (search, chips, Show more), and the card closed to one line. Pictured.

import 'dart:async';
import 'dart:convert';
import 'dart:io' show Platform;

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:taskiem/api/api.g.dart' show ChatAction, ChatAlert, ChatField, Debtor, Me;
import 'package:taskiem/api/transport.dart';
import 'package:taskiem/app/auth.dart';
import 'package:taskiem/app/session.dart';
import 'package:taskiem/chat/alerts.dart' show AlertCards;
import 'package:taskiem/chat/menu_card.dart' show ActionFormSheet;
import 'package:taskiem/chat/owing.dart';
import 'package:taskiem/kit/mobile.dart' show TkListRow;
import 'package:taskiem/kit/open_money.dart' show showTkOpenSheet;
import 'package:taskiem/kit/page.dart' show TkPageScreen;
import 'package:taskiem/main.dart';
import 'package:taskiem/theme/theme.dart';

import 'looks.dart';
import 'guidelines.dart' show expectPressable;
import 'support.dart' show loadFonts;

const _json = {'content-type': 'application/json; charset=utf-8'};

class _Api {
  final calls = <http.Request>[];
  final routes = <String, Object? Function(http.Request r)>{};

  /// What a payment recorded waits for.
  Completer<void>? gate;

  List<http.Request> sent(String method, String path) => [for (final c in calls.where((c) => c.method == method && c.url.path == path)) c];
  Map<String, dynamic> body(http.Request r) => r.body.isEmpty ? <String, dynamic>{} : jsonDecode(r.body) as Map<String, dynamic>;

  Auth auth({List<String> roles = const ['owner']}) {
    final a = Auth(
      transport: Transport(
        base: 'http://localhost',
        token: 'tok',
        client: MockClient((req) async {
          calls.add(req);
          final f = routes['${req.method} ${req.url.path}'];
          if (gate != null && req.url.path == '/v1/debtors/payments') await gate!.future;
          if (f == null) return http.Response(jsonEncode({'error': 'not here'}), 404, headers: _json);
          final out = f(req) ?? {};
          return out is http.Response ? out : http.Response(jsonEncode(out), 200, headers: _json);
        }),
      ),
      store: SessionStore(MemoryKeyStore(), describe: () async => (name: 'Test phone', platform: 'android')),
    );
    a.me = Me.fromJson({
      'tenant_id': 't1',
      'tenant_name': 'Ada Kitchen',
      'personal': false,
      'roles': roles,
      'permissions': ['invoice.read', 'invoice.manage'],
      'auth_method': 'phone',
      'user': {'id': 'u1', 'name': 'Ada Obi', 'email': 'ada@adakitchen.test', 'phone': '+2348031230000'},
      'businesses': <Object>[],
    });
    a.state = AuthState.signedIn;
    return a;
  }
}

Future<void> settle(WidgetTester t) async {
  for (var i = 0; i < 8; i++) {
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 30)));
    await t.pump(const Duration(milliseconds: 100));
  }
  await t.pump(const Duration(milliseconds: 400));
}

void phone(WidgetTester t, [double tall = 1000]) {
  t.view.physicalSize = Size(360, tall);
  t.view.devicePixelRatio = 1;
  addTearDown(t.view.reset);
}

/// Thursday 17 December 2026.
final _now = DateTime(2026, 12, 17, 22, 5);

/// Every owing screen on the test's day, never the real one.
void _fixClock() => owingNow = () => _now;

Map<String, dynamic> _debtor(String id, String name, int kobo, {int open = 1, int late = 0, bool soon = false, String? due}) => {
  'customer_id': id,
  'name': name,
  'owed_kobo': kobo,
  'open': open,
  'days_late': late,
  'due_soon': soon,
  'credit_kobo': 0,
  'oldest_due': ?due,
};

final _debtors = [
  _debtor('key:book:1', 'Suleiman', 650000, late: 38, due: '2026-11-09'),
  _debtor('key:book:2', 'Xenos', 5500000),
  _debtor('phone:x', 'Xenos cloud technologies', 2170000, open: 2),
  _debtor('key:book:4', 'Vedhub smart phones and accessories', 100000, open: 2, soon: true, due: '2026-12-18'),
];

/// 48 who owe, as the server orders them: 12 late (latest first), 5 due
/// soon, then the biggest; long names and a billion in all.
final _many = [
  for (var i = 0; i < 48; i++)
    {
      ..._debtor(
        'phone:+234803555${(i).toString().padLeft(4, '0')}',
        const {
              0: 'Sule Bello',
              1: 'Xenos cloud technologies and logistics',
              2: 'Ada Okafor',
              5: 'Chinedu Okafor',
              13: 'Vedhub smart phones and accessories limited',
              20: 'Adaeze Okonkwo-Hamilton International Trading Company',
            }[i] ??
            'Customer ${i + 1}',
        i == 20 ? 98000000000 : (48 - i) * 2500000,
        open: 1 + i % 3,
        late: i < 12 ? 40 - i * 3 : 0,
        soon: i >= 12 && i < 17,
        due: i >= 12 && i < 17 ? '2026-12-18' : null,
      ),
      'phone': '+234803555${(i).toString().padLeft(4, '0')}',
    },
];

void _routes(_Api api) {
  api.routes['GET /v1/debtors'] = (_) => {
    'debtors': _debtors,
    'total_kobo': 8420000,
    'can_merge': true,
    'revealed': false,
    'merges': [
      {'a': _debtors[1], 'b': _debtors[2], 'why': 'name'},
    ],
  };
  api.routes['GET /v1/debtors/search'] = (r) => r.url.queryParameters['q'] == 'xenos'
      ? {
          'matches': [_debtors[1], _debtors[2]],
          'exact': true,
        }
      : {
          'matches': [_debtors[1], _debtors[2]],
          'exact': false,
        };
  api.routes['POST /v1/debtors/payment-plan'] = (r) {
    final kobo = (jsonDecode(r.body) as Map)['amount_kobo'] as int;
    return {
      'customer_id': 'phone:x',
      'amount_kobo': kobo,
      'owed_kobo': 2170000,
      'left_kobo': 2170000 - kobo,
      'credit_kobo': 0,
      'parts': [
        {'invoice_id': 'i1', 'number': 'INV-0007', 'description': 'Cloud hosting', 'due_on': '2026-12-04', 'days_late': 13, 'due_kobo': 1200000, 'pays_kobo': 1200000, 'full': true},
        {'invoice_id': 'i2', 'number': 'INV-0009', 'description': 'Domain renewal', 'due_on': '2026-12-22', 'days_late': 0, 'due_kobo': 970000, 'pays_kobo': kobo - 1200000, 'full': false},
      ],
      'open': <Object>[],
    };
  };
  api.routes['POST /v1/debtors/payments'] = (r) => {
    'entry_id': 'e-1',
    'customer_id': 'phone:x',
    'name': 'Xenos cloud technologies',
    'amount_kobo': 1700000,
    'parts': <Object>[],
    'owed_kobo': 470000,
    'credit_kobo': 0,
    'repeated': false,
  };
  api.routes['POST /v1/debtors/remind'] = (_) => {
    'reminded': [
      for (final d in _debtors)
        {
          'customer_id': d['customer_id'],
          'name': d['name'],
          'due_kobo': d['owed_kobo'],
          'channels': ['sms'],
        },
    ],
    'sent': 4,
  };
  api.routes['POST /v1/debtors/payments/e-9/undo'] = (_) => {'entry_id': 'e-9', 'customer_id': 'email:i', 'owed_kobo': 1680000, 'credit_kobo': 0};
}

const _paid = {
  'entry_id': 'e-9',
  'customer_id': 'email:i',
  'name': 'ispend',
  'amount_kobo': 1700000,
  'how': 'transfer',
  'parts': [
    {'invoice_id': 'i12', 'number': 'INV-0012', 'amount_kobo': 1680000, 'paid': true},
  ],
  'owed_kobo': 0,
  'credit_kobo': 20000,
};

void main() {
  setUpAll(loadFonts);
  setUp(_fixClock);
  tearDown(() => owingNow = DateTime.now);

  test('says what a customer owes as drawn', () {
    final s = Debtor.fromJson(_debtors[0]);
    final v = Debtor.fromJson(_debtors[3]);
    expect(lateWords(s, _now), '38 days late');
    expect(owesLine(s, _now), 'Owes ₦6,500 · 1 debt · 38 days late');
    expect(lateWords(v, _now), 'due tomorrow');
    // Due by a time today: late from that time, though no whole day late.
    final at = Debtor.fromJson({..._debtor('c', 'Musa', 1200000, due: '2026-12-17'), 'oldest_time': '17:00', 'late': true});
    expect(isLate(at), isTrue);
    expect(lateWords(at, _now), 'late since 5:00 pm');
    final soon = Debtor.fromJson({..._debtor('c', 'Musa', 1200000, soon: true, due: '2026-12-17'), 'oldest_time': '17:00', 'late': false});
    expect(lateWords(soon, _now), 'due today, 5:00 pm');
    expect(owesLine(Debtor.fromJson(_debtors[2]), _now), 'Owes ₦21,700 · 2 debts');
    // Found outside the book: where.
    for (final (from, words) in [('link', 'A linked business'), ('chat', 'Chatted with you'), ('saved', 'Saved')]) {
      final d = Debtor.fromJson({..._debtors[2], 'customer_id': '$from:x', 'from': from, 'owed_kobo': 0, 'open': 0});
      expect(owesLine(d, _now), words);
    }
    expect(dueDay('2026-12-18', _now), 'tomorrow');
    // The days are Lagos's, wherever the phone is: 23:30 UTC is tomorrow there.
    expect(dueDay('2026-12-18', DateTime.utc(2026, 12, 17, 23, 30)), 'today');
    expect(dueDay('2026-12-22', _now), 'Tue');
    expect(dueDay('2026-11-09', _now), '9 Nov');
    pickedNames['phone:x'] = 'Xenos cloud technologies';
    const who = ChatField(key: 'who', label: 'Who paid?', kind: 'text', picker: 'customer');
    expect(shownValue(who, 'phone:x'), 'Xenos cloud technologies');
    expect(shownValue(who, 'Chidi'), 'Chidi');
    expect(shownValue(const ChatField(key: 'amount', label: 'How much?', kind: 'money'), '5000'), '5000');
    expect(DebtPaidData.parse(jsonEncode(_paid))!.parts.single.number, 'INV-0012');
    expect(DebtorsCardData.parse('{"total_kobo":100,"count":2}')!.count, 2);
    expect(DebtorsCardData.parse('nope'), isNull);
    expect(accountChannel('GTBank shop'), 'gtbank-shop');
    expect(accountChannel(' gtbank/shop '), 'gtbank/shop');
    expect(accountChannel('a/b/c'), isNull);
    expect(accountChannel(''), isNull);
  });

  // For Google Play (mobile/README.md), with STORE_DIR set: customers made
  // up, no real business shown owing.
  testWidgets('the Debtors card for the store', skip: Platform.environment['STORE_DIR'] == null, (t) async {
    phone(t, 1300);
    final api = _Api();
    api.routes['GET /v1/debtors'] = (_) => {
      'debtors': [
        _debtor('key:1', 'Suleiman', 650000, late: 38, due: '2026-11-09'),
        _debtor('key:2', 'Bisi Catering', 5500000),
        _debtor('key:3', 'Mama Ngozi', 2170000, open: 2),
        _debtor('key:4', 'Tunde Bello', 100000, open: 2, soon: true, due: '2026-12-18'),
      ],
      'total_kobo': 8420000,
      'can_merge': true,
      'revealed': false,
      'merges': <Object>[],
    };
    final paid = {..._paid, 'name': 'Kemi Stores'};
    await t.pumpWidget(
      TaskiemApp(
        mode: TkMode.light,
        home: TkPageScreen(
          title: 'Taskiem',
          children: [
            DebtorsChatCard(auth: api.auth(), id: 'm-4', card: const DebtorsCardData(totalKobo: 8420000, count: 4), now: () => _now),
            DebtPaidChatCard(auth: api.auth(), card: DebtPaidData.parse(jsonEncode(paid))!),
          ],
        ),
      ),
    );
    await settle(t);
    await forStore(t, 'store-who-owes');
  });

  testWidgets('the Debtors card: late first, merge, Remind all asked first; the payment card with Undo', (t) async {
    phone(t, 1300);
    final api = _Api();
    _routes(api);
    await t.pumpWidget(
      TaskiemApp(
        mode: TkMode.light,
        home: TkPageScreen(
          title: 'Taskiem',
          children: [
            DebtorsChatCard(auth: api.auth(), id: 'm-4', card: const DebtorsCardData(totalKobo: 8420000, count: 4), now: () => _now),
            DebtPaidChatCard(auth: api.auth(), card: DebtPaidData.parse(jsonEncode(_paid))!),
          ],
        ),
      ),
    );
    await settle(t);
    expect(find.text('₦84,200'), findsOneWidget);
    expect(find.text('4 customers · 1 late'), findsOneWidget);
    expect(find.text('38 days late'), findsOneWidget);
    expect(find.text('2 debts · due tomorrow'), findsOneWidget);
    expect(find.text('Xenos and Xenos cloud technologies may be the same customer.'), findsOneWidget);
    expect(find.text('Payment recorded'), findsOneWidget);
    expect(find.text('From ispend · Transfer'), findsOneWidget);
    expect(find.text('ispend owes nothing now.'), findsOneWidget);
    // Four: no See all.
    expect(find.textContaining('See all'), findsNothing);
    await looks(t, 'chat-who-owes');

    await t.tap(find.text('Remind all'));
    await settle(t);
    expect(find.text('Send to 4 customers?'), findsOneWidget);
    expect(api.sent('POST', '/v1/debtors/remind'), isEmpty);
    await t.tap(find.text('Send reminders'));
    await settle(t);
    final r = api.sent('POST', '/v1/debtors/remind').single;
    expect(api.body(r), {'all': true});
    expect(r.headers['Idempotency-Key'], isNotEmpty);
    expect(find.text('Sent to 4'), findsOneWidget);
    await t.pump(const Duration(seconds: 4));

    // Undo asks, then takes the payment back.
    await t.tap(find.text('Undo'));
    await settle(t);
    expect(find.text('Undo this payment?'), findsOneWidget);
    await t.tap(find.text('Undo payment'));
    await settle(t);
    expect(api.sent('POST', '/v1/debtors/payments/e-9/undo'), hasLength(1));
    expect(find.text('Payment undone'), findsWidgets);
    expect(find.text('ispend owes what it paid again.'), findsOneWidget);
  });

  testWidgets('Debtors with many: four rows, See all opens the page (search, chips, Show more); ✕ folds the card, Show opens it', (t) async {
    phone(t, 900);
    final semantics = t.ensureSemantics();
    final api = _Api();
    _routes(api);
    api.routes['GET /v1/debtors'] = (_) => {'debtors': _many, 'total_kobo': 123456789000, 'can_merge': false, 'revealed': false, 'merges': <Object>[]};
    await t.pumpWidget(
      TaskiemApp(
        mode: TkMode.light,
        home: TkPageScreen(
          title: 'Taskiem',
          children: [DebtorsChatCard(auth: api.auth(), id: 'm-48', card: const DebtorsCardData(totalKobo: 123456789000, count: 48), now: () => _now)],
        ),
      ),
    );
    await settle(t);
    expect(find.text('₦1,234,567,890'), findsOneWidget);
    expect(find.text('48 customers · 12 late'), findsOneWidget);
    // Four rows, late first, then See all; the card never grows.
    for (var i = 0; i < 4; i++) {
      expect(find.text(_many[i]['name'] as String), findsOneWidget);
    }
    expect(find.text(_many[4]['name'] as String), findsNothing);
    expect(find.text('See all 48'), findsOneWidget);
    expect(find.textContaining('Show all'), findsNothing);
    await expectPressable(t);

    await t.tap(find.text('See all 48'));
    await settle(t);
    expect(find.text('Owed to you'), findsOneWidget);
    expect(find.text('Search a name or number'), findsOneWidget);
    expect(find.text('All 48'), findsOneWidget);
    expect(find.text('Late 12'), findsOneWidget);
    expect(find.text('Due soon 5'), findsOneWidget);
    expect(find.text('Biggest first'), findsOneWidget);
    expect(find.text('Remind all'), findsOneWidget);
    expect(find.text('Record payment'), findsOneWidget);
    await expectPressable(t);
    await looks(t, 'who-owes-page');

    // 20 drawn, then Show more: 40, then the last 8.
    final list = find.byType(Scrollable).first;
    await t.scrollUntilVisible(find.text('Show more'), 300, scrollable: list);
    expect(find.text(_many[19]['name'] as String), findsOneWidget);
    expect(find.text(_many[20]['name'] as String), findsNothing);
    await t.tap(find.text('Show more'));
    await settle(t);
    await t.scrollUntilVisible(find.text('Show more'), 300, scrollable: list);
    expect(find.text(_many[39]['name'] as String), findsOneWidget);
    await t.tap(find.text('Show more'));
    await settle(t);
    await t.scrollUntilVisible(find.text(_many[47]['name'] as String), 300, scrollable: list);
    expect(find.text('Show more'), findsNothing);
    await t.drag(list, const Offset(0, 20000));
    await settle(t);

    // Late: only the late, from the top.
    await t.tap(find.text('Late 12'));
    await settle(t);
    expect(find.text(_many[0]['name'] as String), findsOneWidget);
    expect(find.text(_many[12]['name'] as String), findsNothing, reason: 'due soon, not late');
    expect(find.text('Show more'), findsNothing);
    // Biggest first: the biggest leads, late or not.
    await t.tap(find.text('Biggest first'));
    await settle(t);
    final rows = find.byType(TkListRow);
    expect((t.widget<TkListRow>(rows.first)).title, 'Adaeze Okonkwo-Hamilton International Trading Company');
    await t.tap(find.text('All 48'));
    await settle(t);

    // Search: a name in any case, or the phone's digits.
    await t.enterText(find.byType(EditableText).first, 'OKAFOR');
    await t.pump(const Duration(milliseconds: 300));
    await settle(t);
    expect(find.byType(TkListRow), findsNWidgets(2));
    expect(find.text('Ada Okafor'), findsOneWidget);
    expect(find.text('Chinedu Okafor'), findsOneWidget);
    await t.enterText(find.byType(EditableText).first, '0803 555 0017');
    await settle(t);
    expect(find.byType(TkListRow), findsOneWidget);
    expect(find.text(_many[17]['name'] as String), findsOneWidget);
    await t.enterText(find.byType(EditableText).first, 'zzz');
    await settle(t);
    expect(find.text('Nothing matches'), findsOneWidget);

    // Back to the chat; ✕ closes the card to one line, Show opens it.
    await t.tap(find.bySemanticsLabel('Back to Taskiem'));
    await settle(t);
    await t.tap(find.bySemanticsLabel('Close Debtors'));
    await settle(t);
    expect(find.text('₦1,234,567,890'), findsNothing);
    expect(find.text('Debtors · ₦1,234,567,890 · 48 customers'), findsOneWidget);
    expect(debtorsClosed(api.auth(), 'm-48'), isTrue);
    expect(debtorsClosed(api.auth(), 'm-49'), isFalse, reason: 'a new card starts open');
    await expectPressable(t);
    await looks(t, 'chat-who-owes-closed');
    await t.tap(find.text('Show'));
    await settle(t);
    expect(find.text('₦1,234,567,890'), findsOneWidget);
    expect(find.text('See all 48'), findsOneWidget);
    expect(debtorsClosed(api.auth(), 'm-48'), isFalse);
    await looks(t, 'chat-who-owes-many');
    semantics.dispose();
  });

  testWidgets('Someone owes you: the picker asks "Did you mean" before someone new, and sends the id', (t) async {
    phone(t);
    final api = _Api();
    _routes(api);
    final auth = api.auth();
    Map<String, String>? values;
    const action = ChatAction(
      id: 'owe.add',
      title: 'Someone owes you',
      does: 'asks',
      icon: 'customers',
      line: '',
      opens: 'questions',
      fields: [
        ChatField(key: 'who', label: 'Who owes you?', kind: 'text', picker: 'customer'),
        ChatField(key: 'amount', label: 'How much?', kind: 'money'),
        ChatField(key: 'for', label: 'For what?', kind: 'text', optional: true),
      ],
    );
    await t.pumpWidget(
      TaskiemApp(
        mode: TkMode.light,
        home: Builder(
          builder: (context) => TkPageScreen(
            title: 'Taskiem',
            children: [
              GestureDetector(
                onTap: () async => values = await showTkOpenSheet<Map<String, String>>(context, (_) => ActionFormSheet(auth: auth, action: action)),
                child: const Text('Open'),
              ),
            ],
          ),
        ),
      ),
    );
    await t.tap(find.text('Open'));
    await settle(t);
    await t.enterText(find.byType(EditableText).first, 'Xenos Cloud Tech');
    await t.pump(const Duration(milliseconds: 300));
    await settle(t);
    expect(find.text('No customer is called that. Did you mean'), findsOneWidget);
    expect(find.text('No, a new customer “Xenos Cloud Tech”'), findsOneWidget);
    expect(find.text('Save debt'), findsOneWidget);
    await looks(t, 'owe-did-you-mean');

    await t.tap(find.text('Xenos cloud technologies'));
    await settle(t);
    expect(find.text('Change'), findsOneWidget);
    await t.enterText(find.byType(EditableText).first, '55000');
    await t.pump();
    await t.tap(find.text('Save debt'));
    await settle(t);
    expect(values, {'who': 'phone:x', 'amount': '55000', 'for': ''});
    expect(shownValue(action.fields!.first, values!['who']!), 'Xenos cloud technologies');
  });

  testWidgets('Someone paid: what it pays, still owing, Record ₦17,000 once', (t) async {
    phone(t);
    final api = _Api();
    _routes(api);
    final auth = api.auth();
    await t.pumpWidget(
      TaskiemApp(
        mode: TkMode.light,
        home: Builder(
          builder: (context) => TkPageScreen(
            title: 'Taskiem',
            children: [
              GestureDetector(
                onTap: () => openSomeonePaid(context, auth, who: Debtor.fromJson(_debtors[2]), amount: '17000', inChat: true),
                child: const Text('Open'),
              ),
            ],
          ),
        ),
      ),
    );
    final changed = owingChanged.value;
    await t.tap(find.text('Open'));
    await settle(t);
    expect(find.text('It pays, oldest first'), findsOneWidget);
    expect(find.text('INV-0007 · Cloud hosting'), findsOneWidget);
    expect(find.text('Paid in full'), findsOneWidget);
    expect(find.text('₦5,000 of it'), findsOneWidget);
    expect(find.text('Still owing after this'), findsOneWidget);
    expect(find.text('₦4,700'), findsOneWidget);
    await looks(t, 'owe-someone-paid');

    await t.tap(find.text('Record ₦17,000'));
    await settle(t);
    final r = api.sent('POST', '/v1/debtors/payments').single;
    expect(api.body(r), {'customer_id': 'phone:x', 'amount_kobo': 1700000, 'how': 'cash', 'in_chat': true});
    expect(r.headers['Idempotency-Key'], startsWith('paid-'));
    expect(owingChanged.value, changed + 1);
    expect(find.text('Record ₦17,000'), findsNothing);
  });

  testWidgets("a customer's sheet: what they owe, Record payment, Send a reminder, Merge for the owner", (t) async {
    phone(t);
    final api = _Api();
    _routes(api);
    final auth = api.auth();
    await t.pumpWidget(
      TaskiemApp(
        mode: TkMode.light,
        home: Builder(
          builder: (context) => TkPageScreen(
            title: 'Taskiem',
            children: [GestureDetector(onTap: () => openCustomerOwing(context, auth, Debtor.fromJson(_debtors[2])), child: const Text('Open'))],
          ),
        ),
      ),
    );
    await t.tap(find.text('Open'));
    await settle(t);
    expect(find.text('Owes'), findsOneWidget);
    expect(find.text('₦21,700'), findsOneWidget);
    expect(find.text('Cloud hosting'), findsOneWidget);
    expect(find.text('Record payment'), findsOneWidget);
    expect(find.text('Send a reminder'), findsOneWidget);
    expect(find.text('Merge with another customer'), findsOneWidget);
    await looks(t, 'owe-customer');

    await t.tap(find.text('Send a reminder'));
    await settle(t);
    expect(find.text('Send Xenos cloud technologies a reminder?'), findsOneWidget);
    await t.tap(find.text('Send reminder'));
    await settle(t);
    expect(api.body(api.sent('POST', '/v1/debtors/remind').single), {'customer_id': 'phone:x'});
  });

  testWidgets('Someone paid by transfer, no account known yet: the account named, as the chat asks', (t) async {
    phone(t);
    final api = _Api();
    _routes(api);
    api.routes['GET /v1/debtors/accounts'] = (_) => {'accounts': <Object>[]};
    final auth = api.auth();
    await t.pumpWidget(
      TaskiemApp(
        mode: TkMode.light,
        home: Builder(
          builder: (context) => TkPageScreen(
            title: 'Taskiem',
            children: [GestureDetector(onTap: () => openSomeonePaid(context, auth, who: Debtor.fromJson(_debtors[2]), amount: '17000'), child: const Text('Open'))],
          ),
        ),
      ),
    );
    await t.tap(find.text('Open'));
    await settle(t);
    await t.tap(find.text('Transfer'));
    await settle(t);
    expect(find.text('What do you call that account?'), findsOneWidget);
    await t.tap(find.text('Record ₦17,000'));
    await settle(t);
    expect(api.sent('POST', '/v1/debtors/payments'), isEmpty, reason: 'no account named yet');
    await t.enterText(find.byType(EditableText).last, 'GTBank shop');
    await t.pump();
    await t.tap(find.text('Record ₦17,000'));
    await settle(t);
    expect(api.body(api.sent('POST', '/v1/debtors/payments').single), {'customer_id': 'phone:x', 'amount_kobo': 1700000, 'how': 'transfer', 'channel': 'gtbank-shop'});
  });

  testWidgets('a payment undone stays undone: drawn again, read again, or undone on another phone', (t) async {
    phone(t, 1300);
    final api = _Api();
    _routes(api);
    final auth = api.auth();
    Future<void> draw(Map<String, Object?> card) async {
      await t.pumpWidget(const SizedBox());
      await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: TkPageScreen(title: 'Taskiem', children: [DebtPaidChatCard(auth: auth, card: DebtPaidData.parse(jsonEncode(card))!)])));
      await settle(t);
    }

    // As the server says it, once the chat is read again.
    await draw({..._paid, 'entry_id': 'e-1', 'undone': true});
    expect(find.text('Payment undone'), findsOneWidget);
    expect(find.text('Undo'), findsNothing);

    // Undone on another phone meanwhile: the refusal says so, and so does the card.
    api.routes['POST /v1/debtors/payments/e-2/undo'] = (_) => http.Response(jsonEncode({'error': 'conflict: this payment was undone already'}), 409, headers: _json);
    await draw({..._paid, 'entry_id': 'e-2'});
    await t.tap(find.text('Undo'));
    await settle(t);
    await t.tap(find.text('Undo payment'));
    await settle(t);
    expect(find.text('ispend owes what it paid again.'), findsOneWidget);
    await t.pump(const Duration(seconds: 5));

    // Scrolled away and back before the chat is read again.
    await draw({..._paid, 'entry_id': 'e-2'});
    expect(find.text('ispend owes what it paid again.'), findsOneWidget);
    expect(find.text('Undo'), findsNothing);
  });

  testWidgets('Someone paid put away while it records: said on the page, and sent again it is one payment', (t) async {
    phone(t);
    final api = _Api();
    _routes(api);
    final auth = api.auth();
    await t.pumpWidget(
      TaskiemApp(
        mode: TkMode.light,
        home: Builder(
          builder: (context) => TkPageScreen(
            title: 'Debtors',
            children: [GestureDetector(onTap: () => openSomeonePaid(context, auth, who: Debtor.fromJson(_debtors[2]), amount: '17000'), child: const Text('Open'))],
          ),
        ),
      ),
    );
    Future<void> record() async {
      await t.tap(find.text('Open'));
      await settle(t);
      await t.tap(find.text('Record ₦17,000'));
      await settle(t);
    }

    api.gate = Completer<void>();
    await record();
    expect(find.text('Recording…'), findsOneWidget);
    await t.tap(find.text('Cancel'), warnIfMissed: false);
    await settle(t);
    expect(find.text('Recording…'), findsOneWidget, reason: 'Cancel does not leave money half said');
    await t.binding.handlePopRoute();
    await settle(t);
    expect(find.text('Recording…'), findsNothing);
    // Opened again before it is known, the same payment.
    await record();
    api.gate!.complete();
    await settle(t);
    expect(find.text('Recorded ₦17,000 from Xenos cloud technologies'), findsWidgets);
    final keys = [for (final r in api.sent('POST', '/v1/debtors/payments')) r.headers['Idempotency-Key']];
    expect(keys, hasLength(2));
    expect(keys.toSet(), hasLength(1));
    // Another like it, once that one is recorded, is another payment.
    api.gate = null;
    await t.pump(const Duration(seconds: 5));
    await record();
    expect(api.sent('POST', '/v1/debtors/payments').last.headers['Idempotency-Key'], isNot(keys.first));
    await t.pump(const Duration(seconds: 5));
  });

  testWidgets('an overdue reminder that went is done, though putting its card off failed', (t) async {
    phone(t);
    final api = _Api();
    var sends = 0;
    api.routes['POST /v1/invoices/i1/send'] = (_) => ++sends == 1 ? http.Response('{"error":"busy"}', 500, headers: _json) : {};
    final alert = ChatAlert.fromJson({'key': 'overdue:i1', 'kind': 'overdue', 'id': 'i1', 'title': 'INV-0001 is 5 days overdue', 'line': 'Emeka · ₦8,000', 'amount_kobo': 800000, 'at': '2026-12-12T10:00:00Z', 'reference': 'INV-0001'});
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: TkPageScreen(title: 'Taskiem', children: [AlertCards(alerts: [alert], auth: api.auth(), now: _now)])));
    await settle(t);
    await t.tap(find.text('Send reminder'));
    await settle(t);
    await t.tap(find.text('Send reminder'));
    await settle(t);
    // /later is not answered here (404): the reminder went all the same.
    expect(find.text('Send reminder'), findsNothing);
    final keys = [for (final r in api.sent('POST', '/v1/invoices/i1/send')) r.headers['Idempotency-Key']];
    expect(keys, hasLength(2));
    expect(keys.toSet().single, isNotEmpty);
  });
}
