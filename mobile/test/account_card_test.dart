// The Taskiem chat's account card (account_card.dart; web
// ChatAccountCard.tsx): account details sent alone, the name checked with
// the bank, with Pay (the Send money page filled with the account read
// from the server) and "Save as @francis" (a sheet with the name, Cancel
// and Save); saved, the Saved pill and how to pay it by name; a failed
// save a notice with the server's words. Pictured light and dark: the
// card, the sheet and the saved card.

import 'dart:convert';

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:taskiem/api/api.g.dart' show Me;
import 'package:taskiem/api/transport.dart';
import 'package:taskiem/app/auth.dart';
import 'package:taskiem/app/session.dart';
import 'package:taskiem/chat/account_card.dart';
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

  Auth auth({List<String> permissions = const ['money.pay', 'saved.manage']}) {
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

const _card = {'name': 'FRANCIS OBI', 'bank': 'GTBank', 'account': '••6789', 'save_as': 'francis', 'state': 'read'};

Map<String, Object?> _saved(String name) => {
  'card': {..._card, 'state': 'saved', 'saved_name': name},
  'saved': {
    'id': 's1',
    'owner': 'business',
    'name': name,
    'title': 'FRANCIS OBI',
    'kind': 'bank_account',
    'hint': 'GTBank ••6789',
    'details': {'account_number': '••6789', 'bank_name': 'Guaranty Trust Bank'},
    'check': {'state': 'checked', 'account_name': 'FRANCIS OBI'},
    'to_change': true,
    'created_at': '2026-12-10T09:30:00Z',
    'updated_at': '2026-12-10T09:30:00Z',
  },
};

const _forChoices = ['a bill', 'wages', 'a delivery', 'a refund', 'stock bought', 'other'];
final _actions = {
  'topics': [
    {
      'id': 'money',
      'name': 'Money',
      'icon': 'money',
      'color': 'pine',
      'actions': [
        {
          'id': 'pay.account',
          'title': 'Pay an account number',
          'line': '',
          'icon': 'money',
          'does': 'asks',
          'opens': 'form',
          'confirm': 'passkey',
          'fields': [
            {'key': 'number', 'kind': 'account', 'label': 'Account number'},
            {'key': 'bank', 'kind': 'bank', 'label': 'Which bank?'},
            {'key': 'amount', 'kind': 'money', 'label': 'How much?'},
            {'key': 'for', 'kind': 'choice', 'label': 'What is it for?', 'choices': _forChoices},
          ],
        },
      ],
    },
  ],
};

Widget _app(Auth auth, Map<String, Object?> card) => TaskiemApp(
  mode: TkMode.light,
  home: TkPageScreen(title: 'Taskiem', children: [AccountChatCard(auth: auth, id: 'a1', card: accountCardOf(jsonEncode(card))!)]),
);

void main() {
  setUpAll(loadFonts);

  test('reads the card and says it as the web does', () {
    final c = accountCardOf(jsonEncode(_card))!;
    expect((c.name, c.saveAs, c.state), ('FRANCIS OBI', 'francis', 'read'));
    expect(accountCardLine(c), 'GTBank ••6789');
    expect(accountSavedLine('francis'), 'Send “pay @francis 5k for stock” any time');
    expect(accountCardOf('nope'), isNull);
    expect(accountCardOf(jsonEncode({'name': 'X'})), isNull);
  });

  testWidgets('The account card: Save as from its sheet, then the card says it is saved', (t) async {
    phone(t);
    final api = _Api();
    api.routes['POST /v1/taskiem-chat/accounts/a1/save'] = (r) {
      final name = (jsonDecode(r.body) as Map)['name'] as String;
      if (name == 'francis') return http.Response(jsonEncode({'error': 'That name is taken: choose another.', 'name_taken': true}), 409, headers: _json);
      return _saved(name);
    };
    await t.pumpWidget(_app(api.auth(), _card));
    await settle(t);
    expect(find.text('Account, read from your message'), findsOneWidget);
    expect(find.text('FRANCIS OBI'), findsOneWidget);
    expect(find.text('GTBank ••6789'), findsOneWidget);
    expect(find.text('Name checked with the bank'), findsOneWidget);
    expect(find.text('Pay'), findsOneWidget);
    expect(find.text('Save as @francis'), findsOneWidget);
    expect(find.textContaining('0123'), findsNothing);
    await looks(t, 'account-card');

    await t.tap(find.text('Save as @francis'));
    await settle(t);
    expect(find.text('Save as'), findsOneWidget);
    expect(t.widget<EditableText>(find.byType(EditableText).last).controller.text, 'francis', reason: 'the @ stands before the box');
    expect(find.text('Small letters, numbers and -'), findsOneWidget);
    expect(find.text('Cancel'), findsOneWidget);
    await looks(t, 'account-save-sheet');

    // Taken: the server's words in a notice, the sheet kept.
    await t.tap(find.text('Save'));
    await settle(t);
    expect(api.sent('POST', '/v1/taskiem-chat/accounts/a1/save').single, {'name': 'francis'});
    expect(find.text('That name is taken: choose another.'), findsOneWidget);
    expect(find.text('Save as'), findsOneWidget);
    await t.pump(const Duration(seconds: 7));
    await settle(t);

    // A name that breaks the rule is said before anything is sent.
    await t.enterText(find.byType(EditableText).last, '@F');
    await t.tap(find.text('Save'));
    await settle(t);
    expect(find.text('A name is 2 to 32 letters or numbers, like @mum or @bola-stores.'), findsOneWidget);
    expect(api.sent('POST', '/v1/taskiem-chat/accounts/a1/save'), hasLength(1));
    await t.pump(const Duration(seconds: 7));
    await settle(t);

    await t.enterText(find.byType(EditableText).last, '@francis-o');
    await t.tap(find.text('Save'));
    await settle(t);
    expect(api.sent('POST', '/v1/taskiem-chat/accounts/a1/save').last, {'name': 'francis-o'});
    expect(find.text('Save as'), findsNothing);
    expect(find.text('Saved'), findsOneWidget); // the pill
    expect(find.text('Send “pay @francis-o 5k for stock” any time'), findsOneWidget);
    expect(find.text('Pay'), findsNothing);
    expect(find.textContaining('Save as @'), findsNothing);
    await t.pump(const Duration(seconds: 4));
    await settle(t);
    await looks(t, 'account-card-saved');
  });

  testWidgets('Pay opens the Send money page filled with the account', (t) async {
    phone(t);
    final api = _Api();
    api.routes['GET /v1/chat/actions'] = (_) => _actions;
    api.routes['GET /v1/taskiem-chat/accounts/a1'] = (_) => {'found': true, 'account_number': '0123456789', 'bank_name': 'Guaranty Trust Bank', 'bank_code': '058', 'name': 'FRANCIS OBI'};
    await t.pumpWidget(_app(api.auth(), _card));
    await settle(t);
    await t.tap(find.text('Pay'));
    await settle(t);
    expect(api.sent('GET', '/v1/taskiem-chat/accounts/a1'), hasLength(1));
    expect(find.text('0123456789'), findsOneWidget);
    expect(find.text('Guaranty Trust Bank'), findsWidgets);
  });

  testWidgets('Without saved.manage or money.pay, no buttons', (t) async {
    phone(t);
    final api = _Api();
    await t.pumpWidget(_app(api.auth(permissions: ['invoice.read']), _card));
    await settle(t);
    expect(find.text('FRANCIS OBI'), findsOneWidget);
    expect(find.text('Pay'), findsNothing);
    expect(find.text('Save as @francis'), findsNothing);
  });
}
