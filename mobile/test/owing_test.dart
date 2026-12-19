// Who owes you in the app (owing.dart; docs/spec/app-finishing-touches.md,
// items 2 and 3): the customer picker in Someone owes you ("Did you mean"
// before someone new, the id sent), Someone paid showing what it pays and
// recording it once, the Who owes you card (late first, merge suggested,
// Remind all asked first), a customer's sheet, and the Payment recorded
// card with Undo. Pictured.

import 'dart:convert';

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:taskiem/api/api.g.dart' show ChatAction, ChatField, Debtor, Me;
import 'package:taskiem/api/transport.dart';
import 'package:taskiem/app/auth.dart';
import 'package:taskiem/app/session.dart';
import 'package:taskiem/chat/menu_card.dart' show ActionFormSheet;
import 'package:taskiem/chat/owing.dart';
import 'package:taskiem/kit/page.dart' show TkPageScreen;
import 'package:taskiem/kit/sheet.dart' show showTkSheet;
import 'package:taskiem/main.dart';
import 'package:taskiem/theme/theme.dart';

import 'looks.dart';
import 'support.dart' show loadFonts;

const _json = {'content-type': 'application/json; charset=utf-8'};

class _Api {
  final calls = <http.Request>[];
  final routes = <String, Object? Function(http.Request r)>{};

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
          if (f == null) return http.Response(jsonEncode({'error': 'not here'}), 404, headers: _json);
          return http.Response(jsonEncode(f(req) ?? {}), 200, headers: _json);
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

  test('says what a customer owes as drawn', () {
    final s = Debtor.fromJson(_debtors[0]);
    final v = Debtor.fromJson(_debtors[3]);
    expect(lateWords(s, _now), '38 days late');
    expect(owesLine(s, _now), 'Owes ₦6,500 · 1 debt · 38 days late');
    expect(lateWords(v, _now), 'due tomorrow');
    expect(owesLine(Debtor.fromJson(_debtors[2]), _now), 'Owes ₦21,700 · 2 debts');
    // Found outside the book: where.
    for (final (from, words) in [('link', 'A linked business'), ('chat', 'Chatted with you'), ('saved', 'Saved')]) {
      final d = Debtor.fromJson({..._debtors[2], 'customer_id': '$from:x', 'from': from, 'owed_kobo': 0, 'open': 0});
      expect(owesLine(d, _now), words);
    }
    expect(dueDay('2026-12-18', _now), 'tomorrow');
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

  testWidgets('the Who owes you card: late first, merge, Remind all asked first; the payment card with Undo', (t) async {
    phone(t, 1300);
    final api = _Api();
    _routes(api);
    await t.pumpWidget(
      TaskiemApp(
        mode: TkMode.light,
        home: TkPageScreen(
          title: 'Taskiem',
          children: [
            DebtorsChatCard(auth: api.auth(), card: const DebtorsCardData(totalKobo: 8420000, count: 4), now: () => _now),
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
    await looks(t, 'chat-who-owes');

    await t.tap(find.text('Remind all'));
    await settle(t);
    expect(find.text('Send to 4 customers?'), findsOneWidget);
    expect(api.sent('POST', '/v1/debtors/remind'), isEmpty);
    await t.tap(find.text('Send').last);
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
    await t.tap(find.text('Undo').last);
    await settle(t);
    expect(api.sent('POST', '/v1/debtors/payments/e-9/undo'), hasLength(1));
    expect(find.text('Payment undone'), findsWidgets);
    expect(find.text('ispend owes what it paid again.'), findsOneWidget);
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
                onTap: () async => values = await showTkSheet<Map<String, String>>(context, (_) => ActionFormSheet(auth: auth, action: action)),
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
    expect(find.text('Still owing after this: ₦4,700'), findsOneWidget);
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
    expect(find.text('Owes ₦21,700'), findsOneWidget);
    expect(find.text('Cloud hosting'), findsOneWidget);
    expect(find.text('Record payment'), findsOneWidget);
    expect(find.text('Send a reminder'), findsOneWidget);
    expect(find.text('Merge with another customer'), findsOneWidget);

    await t.tap(find.text('Send a reminder'));
    await settle(t);
    expect(find.text('Send Xenos cloud technologies a reminder?'), findsOneWidget);
    await t.tap(find.text('Send').last);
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
}
