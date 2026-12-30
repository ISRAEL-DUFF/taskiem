// The Taskiem chat's leak card (leak_card.dart; web ChatLeakCard.tsx): a
// leak Taskiem found, in Money's words, closed from the card (Recovered
// with how much came back, Written off, Not a leak), then saying how, by
// whom and when, with Undo for 24 hours, which opens it again. Pictured
// light and dark: open, the Recovered sheet, closed, and reopened.

import 'dart:convert';

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:taskiem/api/api.g.dart' show Me;
import 'package:taskiem/api/transport.dart';
import 'package:taskiem/app/auth.dart';
import 'package:taskiem/app/session.dart';
import 'package:taskiem/chat/leak_card.dart';
import 'package:taskiem/kit/page.dart' show TkPageScreen;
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
  await t.pump(const Duration(milliseconds: 400));
}

void phone(WidgetTester t, [double tall = 800]) {
  t.view.physicalSize = Size(360, tall);
  t.view.devicePixelRatio = 1;
  addTearDown(t.view.reset);
}

/// Thursday 10 December 2026, 10:30 in Lagos.
final _now = DateTime.utc(2026, 12, 10, 9, 30);

const _detail = 'a fee of ₦450 on ₦30,000 through Paystack (main), where the agreed rate makes ₦300';
const _open = {
  'leak_id': 'l1',
  'kind': 'fee',
  'title': '₦150 more in fees than agreed',
  'amount_kobo': 15000,
  'detail': _detail,
  'status': 'open',
};

Map<String, Object?> _leak(Map<String, Object?> extra) => {
  'id': 'l1',
  'kind': 'fee',
  'amount_kobo': 15000,
  'detail': _detail,
  'opened_at': '2026-12-10T08:00:00Z',
  ...extra,
};

Widget _app(Auth auth, Map<String, Object?> card) => TaskiemApp(
  mode: TkMode.light,
  home: TkPageScreen(title: 'Taskiem', children: [LeakChatCard(auth: auth, card: LeakCardData.parse(jsonEncode(card))!, now: () => _now)]),
);

void main() {
  setUpAll(loadFonts);

  test('a fee leak in its parts; any other words stand as they are', () {
    final f = LeakFee.of(leakDetailWords('a fee of ₦3,000 on ₦200,000.50 through the shop, where the agreed rate makes ₦1,500'))!;
    expect((f.taken, f.amount, f.through, f.agreed), ('₦3,000', '₦200,000.50', 'the shop', '₦1,500'));
    expect(LeakFee.of('Payment FT1 of ₦5,000 matched to nothing'), isNull);
  });

  test('reads the card and says it as the web does', () {
    final c = LeakCardData.parse(jsonEncode(_open))!;
    expect((c.kind, c.amountKobo, c.open), ('fee', 15000, true));
    expect(leakKicker(c), 'Leak · Fee above the agreed rate');
    expect(LeakCardData.parse('nope'), isNull);
    expect(LeakCardData.parse(jsonEncode({'amount_kobo': 1})), isNull);
    expect(LeakCardData.parse(jsonEncode({'more': 4, 'amount_kobo': 900}))!.more, 4);
    final closed = LeakCardData.parse(jsonEncode({..._open, 'status': 'recovered', 'recovered_kobo': 15000, 'closed_at': '2026-12-10T09:16:00Z', 'closed_by': 'u1'}))!;
    expect(leakClosedWords(closed, 'u1', _now), '₦150 came back · closed by you, 10:16');
    expect(leakClosedWords(LeakCardData.parse(jsonEncode({..._open, 'status': 'written_off', 'closed_at': '2026-12-10T09:16:00Z', 'closed_by': 'u2', 'closed_by_name': 'Bola'}))!, 'u1', _now),
        'Written off · closed by Bola, 10:16');
    expect(leakCanUndo(closed, _now), isTrue);
    expect(leakCanUndo(closed, _now.add(const Duration(hours: 24))), isFalse);
    expect(leakCanUndo(LeakCardData.parse(jsonEncode({..._open, 'status': 'resolved', 'closed_at': '2026-12-10T09:16:00Z', 'closed_by': 'system:leaks'}))!, _now), isFalse);
    expect(LeakCardData.parse(jsonEncode(_open)), LeakCardData.parse(jsonEncode(_open)));
  });

  testWidgets('The leak card: Recovered from its sheet, then Undo reopens it', (t) async {
    phone(t);
    final api = _Api();
    api.routes['POST /v1/money/leaks/l1/close'] = (r) {
      final b = jsonDecode(r.body) as Map<String, dynamic>;
      return _leak({'status': b['status'], 'recovered_kobo': b['recovered_kobo'], 'note': b['note'], 'closed_at': '2026-12-10T09:16:00Z', 'closed_by': 'u1'});
    };
    api.routes['POST /v1/money/leaks/l1/reopen'] = (_) => _leak({'status': 'open', 'reopened_at': '2026-12-10T09:31:00Z', 'reopened_by': 'u1'});
    await t.pumpWidget(_app(api.auth(), _open));
    await settle(t);
    expect(find.text('Leak · Fee above the agreed rate'), findsOneWidget);
    expect(find.text('₦150 more in fees than agreed'), findsOneWidget);
    // The sentence in its parts, as a receipt's lines.
    for (final w in ['Through Paystack (main)', '₦30,000', 'The fee you agreed', '₦300', 'The fee taken', '₦450']) {
      expect(find.text(w), findsOneWidget);
    }
    for (final b in ['Recovered', 'Written off', 'Not a leak', 'Assign to']) {
      expect(find.text(b), findsOneWidget);
    }
    await looks(t, 'leak-card');

    await t.tap(find.text('Recovered'));
    await settle(t);
    expect(find.text('How much came back?'), findsOneWidget);
    expect(find.text('150'), findsOneWidget);
    expect(find.text('Note (optional)'), findsOneWidget);
    expect(find.text('Cancel'), findsOneWidget);
    await t.enterText(find.byType(EditableText).last, 'Paystack refunded the difference');
    await t.pump();
    await looks(t, 'leak-recovered-sheet');
    await t.tap(find.text('Close the leak'));
    await settle(t);
    expect(api.sent('POST', '/v1/money/leaks/l1/close').single, {'status': 'recovered', 'recovered_kobo': 15000, 'note': 'Paystack refunded the difference'});
    expect(find.text('How much came back?'), findsNothing);
    expect(find.bySemanticsLabel(RegExp('^Recovered: ')), findsNothing);
    expect(find.text('Recovered'), findsOneWidget, reason: 'the stamp');
    expect(find.text('₦150 came back · closed by you, 10:16'), findsOneWidget);
    expect(find.text('Undo'), findsOneWidget);
    expect(find.text(' for 24 hours'), findsOneWidget);
    expect(find.text('Written off'), findsNothing);
    await t.pump(const Duration(seconds: 4));
    await settle(t);
    await looks(t, 'leak-card-closed');

    await t.tap(find.text('Undo'));
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 60)));
    await t.pump();
    await t.pump(const Duration(milliseconds: 100));
    expect(find.text('Leak reopened'), findsOneWidget);
    expect(api.sent('POST', '/v1/money/leaks/l1/reopen'), hasLength(1));
    await t.pump(const Duration(seconds: 4));
    await settle(t);
    expect(find.text('Undo'), findsNothing);
    for (final b in ['Recovered', 'Written off', 'Not a leak', 'Assign to']) {
      expect(find.text(b), findsOneWidget);
    }
    await looks(t, 'leak-card-reopened');
  });

  testWidgets('Written off closes at once; Assign to picks a member', (t) async {
    phone(t);
    final api = _Api();
    api.routes['POST /v1/money/leaks/l1/close'] = (_) => _leak({'status': 'written_off', 'closed_at': '2026-12-10T09:20:00Z', 'closed_by': 'u1'});
    api.routes['POST /v1/money/leaks/l1/assign'] = (r) => _leak({'status': 'open', 'assigned_to': (jsonDecode(r.body) as Map)['member']});
    await t.pumpWidget(_app(api.auth(permissions: ['invoice.read', 'invoice.manage']), _open));
    await settle(t);
    await t.tap(find.text('Assign to'));
    await settle(t);
    await t.tap(find.text('Ada Obi'));
    await settle(t);
    expect(api.sent('POST', '/v1/money/leaks/l1/assign').single, {'member': 'u1'});
    expect(find.text('Assigned to you'), findsOneWidget);
    await t.pump(const Duration(seconds: 4));
    await t.tap(find.text('Written off'));
    await settle(t);
    expect(api.sent('POST', '/v1/money/leaks/l1/close').single, {'status': 'written_off'});
    expect(find.text('Written off · closed by you, 10:20'), findsOneWidget);
  });

  testWidgets('To one who sees leaks but cannot close them: no buttons', (t) async {
    phone(t);
    await t.pumpWidget(_app(_Api().auth(permissions: ['invoice.read']), _open));
    await settle(t);
    expect(find.text('₦150 more in fees than agreed'), findsOneWidget);
    expect(find.text('Recovered'), findsNothing);
    expect(find.text('Assign to'), findsNothing);
  });

  testWidgets('The leaks past the first three: how many, their total, and Money', (t) async {
    phone(t);
    await t.pumpWidget(_app(_Api().auth(), {'more': 4, 'amount_kobo': 1250000}));
    await settle(t);
    expect(find.text('4 more leaks found'), findsOneWidget);
    expect(find.text('₦12,500 in all. They are on Money, with the others.'), findsOneWidget);
    expect(find.text('See the leaks'), findsOneWidget);
  });
}
