// The weekly money card of the Taskiem chat (money_week_card.dart; web
// ChatMoneyWeekCard.tsx) and Your accountant (web MoneyAccountant.tsx):
// last week's money in one card; Send to my accountant opening "Send to
// your accountant", filled once (saved in Money's settings) and emailing
// the files; and the row in Money's settings. Pictured light and dark.

import 'dart:convert';

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:taskiem/api/api.g.dart' show Me;
import 'package:taskiem/api/transport.dart';
import 'package:taskiem/app/auth.dart';
import 'package:taskiem/app/session.dart';
import 'package:taskiem/chat/money_week_card.dart';
import 'package:taskiem/kit/kit.dart' show TkField;
import 'package:taskiem/kit/mobile.dart' show TkListRow;
import 'package:taskiem/kit/open_pay.dart' show TkTaskRing;
import 'package:taskiem/kit/page.dart' show TkPageScreen;
import 'package:taskiem/kit/sheet.dart' show TkKitField;
import 'package:taskiem/main.dart';
import 'package:taskiem/theme/theme.dart';

import 'looks.dart';
import 'support.dart' show loadFonts;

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
  await t.pump(const Duration(milliseconds: 500));
}

void phone(WidgetTester t, [double tall = 900]) {
  t.view.physicalSize = Size(360, tall);
  t.view.devicePixelRatio = 1;
  addTearDown(t.view.reset);
}

/// Whether a file's row in the sheet is ticked.
bool tickOn(WidgetTester t, String file) =>
    t.widget<TkTaskRing>(find.descendant(of: find.widgetWithText(TkListRow, file), matching: find.byType(TkTaskRing))).done;

const _week = {
  'from': '2026-12-01',
  'to': '2026-12-07',
  'in_kobo': 248600000,
  'out_kobo': 128400000,
  'invoices_paid': 14,
  'invoices_paid_kobo': 112000000,
  'fees_kobo': 1840000,
  'not_explained': 2,
  'not_explained_kobo': 4500000,
  'leaks': 1,
  'leaks_kobo': 15000,
};

const _none = {'name': '', 'email': '', 'files': ['statement', 'log', 'invoices'], 'saved': false};

void main() {
  setUpAll(loadFonts);
  setUp(() => TkField.debugHideCaret = true);
  tearDown(() => TkField.debugHideCaret = false);

  test('reads the card and says it as the web does', () {
    final c = MoneyWeekData.parse(jsonEncode(_week))!;
    expect((c.inKobo, c.outKobo, c.leaks), (248600000, 128400000, 1));
    expect(MoneyWeekData.parse('{}'), isNull);
    expect(MoneyWeekData.parse('nope'), isNull);
    expect(weekWords('2026-12-01', '2026-12-07'), '1 to 7 December');
    expect(weekWords('2026-11-30', '2026-12-06'), '30 November to 6 December');
    expect(c.rows, [('Invoices paid', '14 · ₦1,120,000'), ('Fees', '₦18,400'), ('Not explained', '2 · ₦45,000'), ('Leaks found', '1 · ₦150')]);
    expect(countMoney(0, 0), 'None');
    expect(c.statementPath, '/v1/money/exports/log?from=2026-12-01&to=2026-12-07&format=pdf');
    expect(c.statementName, 'statement-2026-12-01-to-2026-12-07.pdf');
    expect(accountantProblem('', 'bola@example.com', ['log']), isNotNull);
    expect(accountantProblem('Bola', 'bola@', ['log']), isNotNull);
    expect(accountantProblem('Bola', 'bola@example.com', []), isNotNull);
    expect(accountantProblem('Bola', 'bola@example.com', ['log']), isNull);
  });

  testWidgets('The weekly card: Send to my accountant fills the sheet once, saves it and emails the files', (t) async {
    phone(t);
    final api = _Api();
    var saved = Map<String, Object>.from(_none);
    api.routes['GET /v1/money/accountant'] = (_) => saved;
    api.routes['PUT /v1/money/accountant'] = (r) {
      final b = jsonDecode(r.body) as Map<String, dynamic>;
      return saved = {'name': b['name'] as String, 'email': b['email'] as String, 'files': b['files'] as List, 'saved': true};
    };
    api.routes['POST /v1/money/accountant/send'] = (_) => {
      'name': 'Bola Adeyemi',
      'email': 'bola@example.com',
      'files': ['statement', 'log', 'invoices'],
      'messages': [
        {'id': 'd1', 'channel': 'web', 'inbound': false, 'kind': 'diary', 'text': "Sent the week's money to Bola Adeyemi", 'created_at': '2026-12-07T08:10:00Z'},
      ],
    };
    final auth = api.auth();
    var sent = 0;
    await t.pumpWidget(TaskiemApp(
      mode: TkMode.light,
      home: TkPageScreen(title: 'Taskiem', children: [MoneyWeekChatCard(auth: auth, card: MoneyWeekData.parse(jsonEncode(_week))!, onSent: () => sent++)]),
    ));
    await settle(t);
    expect(find.text('Money · 1 to 7 December'), findsOneWidget);
    expect(find.text('₦2,486,000'), findsOneWidget);
    expect(find.text('₦1,284,000'), findsOneWidget);
    expect(find.text('14 · ₦1,120,000'), findsOneWidget);
    expect(find.text('1 · ₦150'), findsOneWidget);
    expect(find.bySemanticsLabel('Get the statement (PDF)'), findsOneWidget);
    expect(find.text('Statement (PDF)'), findsOneWidget);
    await looks(t, 'money-week-card');

    await t.tap(find.text('Send to accountant'));
    await settle(t);
    expect(find.text('Send to your accountant'), findsOneWidget);
    expect(find.text("Saved in Money’s settings. Next week’s files go to this email."), findsOneWidget);
    expect(tickOn(t, 'Statement (PDF)'), isTrue);
    expect(tickOn(t, 'Accounting journal (CSV)'), isFalse);
    await t.enterText(find.descendant(of: find.widgetWithText(TkKitField, 'Name'), matching: find.byType(EditableText)), 'Bola Adeyemi');
    await t.enterText(find.descendant(of: find.widgetWithText(TkKitField, 'Email'), matching: find.byType(EditableText)), 'bola@example.com');
    await t.pump();
    await looks(t, 'money-week-sheet');

    await t.tap(find.text('Email the files'));
    await settle(t);
    expect(api.sent('PUT', '/v1/money/accountant').single, {'name': 'Bola Adeyemi', 'email': 'bola@example.com', 'files': ['statement', 'log', 'invoices']});
    expect(api.sent('POST', '/v1/money/accountant/send').single, {'from': '2026-12-01', 'to': '2026-12-07'});
    expect(find.text('Send to your accountant'), findsNothing);
    expect(find.text('Emailed to Bola Adeyemi'), findsOneWidget);
    expect(sent, 1);

    // Next week: prefilled, nothing saved again.
    await t.pump(const Duration(seconds: 4));
    await t.tap(find.text('Send to accountant'));
    await settle(t);
    expect(find.text('Bola Adeyemi'), findsOneWidget);
    await t.tap(find.text('Email the files'));
    await settle(t);
    expect(api.sent('PUT', '/v1/money/accountant').length, 1);
    expect(api.sent('POST', '/v1/money/accountant/send').length, 2);
  });

  testWidgets('The weekly card to one who cannot read Money: no buttons', (t) async {
    phone(t);
    final auth = _Api().auth(permissions: const []);
    await t.pumpWidget(TaskiemApp(
      mode: TkMode.light,
      home: TkPageScreen(title: 'Taskiem', children: [MoneyWeekChatCard(auth: auth, card: MoneyWeekData.parse(jsonEncode(_week))!)]),
    ));
    await settle(t);
    expect(find.text('Money · 1 to 7 December'), findsOneWidget);
    expect(find.text('Send to accountant'), findsNothing);
  });

  testWidgets("Your accountant in Money's settings: the row opens the sheet, Save keeps it", (t) async {
    phone(t);
    final api = _Api();
    var saved = Map<String, Object>.from(_none);
    api.routes['GET /v1/money/accountant'] = (_) => saved;
    api.routes['PUT /v1/money/accountant'] = (r) {
      final b = jsonDecode(r.body) as Map<String, dynamic>;
      return saved = {'name': b['name'] as String, 'email': b['email'] as String, 'files': b['files'] as List, 'saved': true};
    };
    final auth = api.auth();
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: TkPageScreen(title: 'Money', children: [AccountantRow(auth: auth)])));
    await settle(t);
    expect(find.text('Their name, email and the files to send'), findsOneWidget);
    await t.tap(find.text('Your accountant'));
    await settle(t);
    await t.enterText(find.descendant(of: find.widgetWithText(TkKitField, 'Name'), matching: find.byType(EditableText)), 'Bola Adeyemi');
    await t.enterText(find.descendant(of: find.widgetWithText(TkKitField, 'Email'), matching: find.byType(EditableText)), 'bola@example.com');
    await t.tap(find.text('Accounting journal (CSV)'));
    await t.pump();
    expect(tickOn(t, 'Accounting journal (CSV)'), isTrue);
    await t.tap(find.text('Save'));
    await settle(t);
    expect(api.sent('PUT', '/v1/money/accountant').single['files'], ['statement', 'log', 'invoices', 'journal']);
    expect(find.text('Bola Adeyemi · 4 files'), findsOneWidget);
    expect(api.sent('POST', '/v1/money/accountant/send'), isEmpty);
  });

  testWidgets('Your accountant: what is wrong said in the sheet; who may only look has no Save; none yet', (t) async {
    phone(t);
    final api = _Api();
    var saved = Map<String, Object>.from(_none);
    api.routes['GET /v1/money/accountant'] = (_) => saved;
    Future<void> open(Auth auth) async {
      await t.pumpWidget(const SizedBox());
      await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: TkPageScreen(title: 'Money', children: [AccountantRow(auth: auth)])));
      await settle(t);
      await t.tap(find.text('Your accountant'));
      await settle(t);
    }

    await open(api.auth());
    await t.tap(find.text('Save'));
    await settle(t);
    expect(find.text("Write your accountant's name"), findsOneWidget);
    expect(api.sent('PUT', '/v1/money/accountant'), isEmpty);

    await open(api.auth(permissions: const ['invoice.read']));
    expect(find.text('None yet'), findsOneWidget);
    await looks(t, 'accountant-none');
    await t.tap(find.text('Done'));
    await settle(t);
    expect(find.text('None yet'), findsNothing);

    saved = {'name': 'Bola Adeyemi', 'email': 'bola@example.com', 'files': ['statement', 'log'], 'saved': true};
    await open(api.auth(permissions: const ['invoice.read']));
    expect(find.text('Bola Adeyemi'), findsOneWidget);
    expect(find.text('Someone who manages money can change these.'), findsOneWidget);
    expect(find.text('Save'), findsNothing);
    await t.tap(find.text('Invoices (CSV)'));
    await t.pump();
    expect(tickOn(t, 'Invoices (CSV)'), isFalse);
    await looks(t, 'accountant-read');
  });
}
