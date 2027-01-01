// Pay one person (P1; docs/spec/chat-pay-people.md): the Pay sheet a
// catalogue action with confirm "passkey" opens (prepared with POST
// /v1/payments, the bank's name large, the warnings, Pay with the passkey
// for this payment, Pay again), paying an account number with its bank
// picked, the Payments page (statuses, Cancel, the owner's limits per
// role), and the link to one payment. Pictured light and dark.

import 'dart:async';
import 'dart:convert';

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:taskiem/api/api.g.dart';
import 'package:taskiem/api/transport.dart';
import 'package:taskiem/app/applinks.dart';
import 'package:taskiem/app/auth.dart';
import 'package:taskiem/app/config.dart' show taskiemUrl;
import 'package:taskiem/app/passkey.dart';
import 'package:taskiem/app/route.dart';
import 'package:taskiem/app/session.dart';
import 'package:taskiem/chat/connect.dart' show openTaskiemLink;
import 'package:taskiem/chat/pin_pad.dart' show PinPadSheet;
import 'package:taskiem/chat/pay_sheet.dart';
import 'package:taskiem/chat/payments_page.dart';
import 'package:taskiem/chat/riders_page.dart' show RidersPage;
import 'package:taskiem/kit/kit.dart' show TkField;
import 'package:taskiem/kit/sheet.dart';
import 'package:taskiem/main.dart';
import 'package:taskiem/theme/theme.dart';

import 'guidelines.dart';
import 'looks.dart';
import 'passkey_test.dart' show FakePasskeys;
import 'support.dart' show loadFonts, snap, typePin;

const _json = {'content-type': 'application/json; charset=utf-8'};

/// A stand-in server: answers by "METHOD /path", every request kept.
class _Api {
  final calls = <http.Request>[];
  final routes = <String, Object? Function(http.Request r)>{};

  List<Map<String, dynamic>> sent(String method, String path) => [
    for (final c in calls.where((c) => c.method == method && c.url.path == path))
      c.body.isEmpty ? <String, dynamic>{} : jsonDecode(c.body) as Map<String, dynamic>,
  ];

  Auth auth({bool owner = true}) {
    final a = Auth(
      transport: Transport(
        base: 'http://localhost',
        token: 'tok',
        client: MockClient((req) async {
          calls.add(req);
          final f = routes['${req.method} ${req.url.path}'];
          if (f == null) return http.Response(jsonEncode({'error': 'not here'}), 404, headers: _json);
          final out = await (f(req) as dynamic);
          if (out is http.Response) return out;
          return http.Response(jsonEncode(out ?? {}), 200, headers: _json);
        }),
      ),
      store: SessionStore(MemoryKeyStore(), describe: () async => (name: 'Test phone', platform: 'android')),
    );
    a.me = Me.fromJson({
      'tenant_id': 't1',
      'tenant_name': 'Mama’s Kitchen',
      'personal': false,
      'roles': [if (owner) 'owner' else 'cashier'],
      'permissions': ['money.pay'],
      'auth_method': 'phone',
      'user': {'id': 'u1', 'name': 'Ada Obi', 'email': 'ada@example.com', 'phone': '+2348031230000'},
      'businesses': <Object>[],
    });
    a.state = AuthState.signedIn;
    return a;
  }
}

http.Response _err(int status, String code, String words, [Map<String, dynamic> more = const {}]) =>
    http.Response(jsonEncode({'error': words, 'code': code, ...more}), status, headers: _json);

/// A payment with every field the API marks required.
Map<String, dynamic> payment(
  String id, {
  String status = 'prepared',
  String payee = 'Bayo, rider',
  String? name = 'Adebayo Musa',
  String bank = 'Guaranty Trust Bank',
  String account = '••6789',
  int kobo = 4500000,
  String purpose = 'delivery',
  bool first = false,
  bool changed = false,
  bool again = false,
  String at = '2026-11-21T09:30:00Z',
}) => {
  'id': id,
  'saved_id': 's1',
  'personal': false,
  'payee': payee,
  'bank_name': bank,
  'account': account,
  'account_name': name,
  'amount_kobo': kobo,
  'purpose': purpose,
  'purpose_note': '',
  'note': '',
  'first_payment': first,
  'changed_account': changed,
  'needs_ok': status == 'waiting_ok' ? 'limit' : '',
  'status': status,
  'reason': status == 'failed' ? 'The bank refused the account.' : null,
  'fee_kobo': status == 'paid' ? 2500 : null,
  'run_id': null,
  'started_from': 'chat',
  'prepared_by': 'u1',
  'confirmed_by': null,
  'created_at': at,
  'confirmed_at': null,
  'finished_at': null,
  'again': again,
};

final _payPerson = ChatAction.fromJson({
  'id': 'pay.person',
  'title': 'Pay someone',
  'line': 'From your balance, checked with the bank',
  'icon': 'money',
  'does': 'asks',
  'opens': 'form',
  'tool': 'pay',
  'confirm': 'passkey',
  'fields': [
    {'key': 'who', 'label': 'Who are you paying?', 'hint': 'One of your saved accounts, like @chidi.', 'kind': 'payee'},
    {'key': 'amount', 'label': 'How much?', 'kind': 'money'},
    {
      'key': 'for',
      'label': 'What is it for?',
      'kind': 'choice',
      'choices': ['a bill', 'wages', 'a delivery', 'a refund', 'stock bought', 'other'],
    },
    {'key': 'note', 'label': 'A few words for their bank statement?', 'kind': 'text', 'optional': true},
  ],
});

final _payAccount = ChatAction.fromJson({
  'id': 'pay.account',
  'title': 'Pay an account number',
  'line': 'Any bank: its name is checked first',
  'icon': 'money',
  'does': 'asks',
  'opens': 'form',
  'tool': 'pay',
  'add': true,
  'confirm': 'passkey',
  'fields': [
    {'key': 'number', 'label': 'What is the account number?', 'hint': '10 digits.', 'kind': 'account'},
    {'key': 'bank', 'label': 'Which bank is it with?', 'kind': 'bank'},
    {'key': 'amount', 'label': 'How much?', 'kind': 'money'},
    {
      'key': 'for',
      'label': 'What is it for?',
      'kind': 'choice',
      'choices': ['a bill', 'wages', 'a delivery', 'a refund', 'stock bought', 'other'],
    },
  ],
});

/// A screen that opens [open]'s sheet over it, and keeps what it closed with.
class _Host extends StatefulWidget {
  const _Host(this.open, this.closed);
  final Future<Object?> Function(BuildContext context) open;
  final List<Object?> closed;

  @override
  State<_Host> createState() => _HostState();
}

class _HostState extends State<_Host> {
  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addPostFrameCallback((_) async => widget.closed.add(await widget.open(context)));
  }

  @override
  Widget build(BuildContext context) => const SizedBox.expand();
}

void main() {
  setUpAll(loadFonts);
  setUp(() => TkField.debugHideCaret = true);

  Future<void> settle(WidgetTester t) async {
    for (var i = 0; i < 8; i++) {
      await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 40)));
      await t.pump();
    }
    await t.pump(const Duration(milliseconds: 600));
  }

  void phone(WidgetTester t) {
    t.view.physicalSize = const Size(360, 800);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
  }

  testWidgets('Pay someone: @name chips, prepared, the bank’s name large, a first payment, paid with the passkey', (t) async {
    phone(t);
    final was = passkeys;
    final fake = FakePasskeys();
    passkeys = fake;
    addTearDown(() => passkeys = was);
    final api = _Api();
    api.routes['GET /v1/chat/actions/pay.person/choices'] = (_) => {
      'fields': {
        'who': ['@bayo', '@chidi'],
      },
    };
    api.routes['POST /v1/payments'] = (_) => {'payment': payment('p1', first: true)};
    api.routes['POST /v1/me/step-up/options'] = (_) => {
      'publicKey': {'challenge': 'ch', 'rpId': 'taskiem.test'},
    };
    // Asked first with no proof: the server asks for the passkey.
    api.routes['POST /v1/payments/p1/confirm'] = (r) => (jsonDecode(r.body) as Map).containsKey('passkey')
        ? http.Response(jsonEncode({'payment': payment('p1', status: 'sending', first: true)}), 202, headers: _json)
        : http.Response(
            jsonEncode({
              'error': 'confirm with your passkey',
              'step_up': 'required',
              'methods': ['passkey'],
              'pin_why': 'no_pin',
              'pin_words': 'You have no PIN set: confirm with your passkey.',
            }),
            403,
            headers: _json,
          );
    final closed = <Object?>[];
    await t.pumpWidget(
      TaskiemApp(
        mode: TkMode.light,
        home: _Host((c) => showTkSheet<Payment>(c, (_) => PaySheet(auth: api.auth(), action: _payPerson)), closed),
      ),
    );
    await settle(t);

    expect(find.text('Pay someone'), findsWidgets);
    expect(find.text('@bayo'), findsOneWidget);
    await t.tap(find.text('@bayo'));
    final boxes = find.descendant(of: find.byType(PaySheet), matching: find.byType(EditableText));
    await t.enterText(boxes.at(1), '45k');
    // A label is never chosen for them; one tapped is sent.
    await t.ensureVisible(find.text('Delivery'));
    await t.tap(find.text('Delivery'));
    await settle(t);
    await snap(t, 'pay-form');
    await t.tap(find.text('Continue'));
    await settle(t);

    final body = api.sent('POST', '/v1/payments').single;
    expect(body, {'payee': 'bayo', 'amount_kobo': 4500000, 'purpose': 'delivery', 'from': 'chat'});
    // The bank's name large, the payee, bank and masked account under it.
    expect(find.text('Adebayo Musa'), findsOneWidget);
    expect(find.text('Bayo, rider · Guaranty Trust Bank · ••6789'), findsOneWidget);
    expect(find.text('First payment to this account. Check the account number and name with them before you pay.'), findsOneWidget);
    expect(find.text('Pay ₦45,000'), findsOneWidget);
    // No PIN set and no fingerprint here: the passkey, said why first.
    expect(find.text('You have no PIN set, so it needs your passkey.'), findsOneWidget);
    await looks(t, 'pay-check');
    await snap(t, 'pay-confirm');

    await t.tap(find.text('Pay ₦45,000'));
    await settle(t);
    expect(api.sent('POST', '/v1/me/step-up/options').single, {'operation': 'money.pay', 'target': 'payment:p1'});
    expect(fake.asked, hasLength(1));
    final confirms = api.sent('POST', '/v1/payments/p1/confirm');
    expect(confirms, hasLength(2));
    expect(confirms.first.containsKey('passkey'), isFalse);
    final confirm = confirms.last;
    expect(confirm['passkey'], isA<Map<String, dynamic>>());
    expect(confirm.containsKey('again'), isFalse);
    // Sent: the page says it went, a green tick and Successful (never a
    // clock while the bank has it), until Done.
    expect(find.text('Transfer successful'), findsWidgets);
    expect(find.text('Successful'), findsOneWidget);
    expect(find.text('Sending'), findsNothing);
    await snap(t, 'pay-sent');
    await t.tap(find.text('Done'));
    await settle(t);
    expect(find.byType(PaySheet), findsNothing);
    expect((closed.single! as Payment).status, 'sending');
    // Paid: nothing let go.
    expect(api.sent('POST', '/v1/payments/p1/cancel'), isEmpty);
  });

  testWidgets('the same payment in the last day: said as the sheet opens, and Pay again sends again with the passkey', (t) async {
    phone(t);
    final was = passkeys;
    final fake = FakePasskeys();
    passkeys = fake;
    addTearDown(() => passkeys = was);
    final api = _Api();
    api.routes['POST /v1/me/step-up/options'] = (_) => {
      'publicKey': {'challenge': 'ch', 'rpId': 'taskiem.test'},
    };
    api.routes['POST /v1/payments/p2/confirm'] = (r) {
      final b = jsonDecode(r.body) as Map<String, dynamic>;
      if (b['again'] != true) return _err(409, 'pay_again', 'You paid Bayo, rider ₦45,000 in the last day. Pay again?');
      if (b['passkey'] == null) {
        return _err(403, '', 'confirm with your passkey', {
          'step_up': 'required',
          'methods': ['passkey'],
          'pin_why': 'pin_passkey_only',
          'pin_words': 'The account changed since it was last paid: confirm this one with your passkey.',
        });
      }
      return http.Response(jsonEncode({'payment': payment('p2', status: 'waiting_ok')}), 202, headers: _json);
    };
    final closed = <Object?>[];
    final auth = api.auth(owner: false);
    await t.pumpWidget(
      TaskiemApp(
        mode: TkMode.light,
        home: _Host((c) => showTkSheet<Payment>(c, (_) => PaymentSheet(auth: auth, payment: Payment.fromJson(payment('p2', changed: true)))), closed),
      ),
    );
    await settle(t);
    expect(find.textContaining('The account changed since they were last paid.'), findsOneWidget);
    expect(find.text('Cancel this payment'), findsOneWidget);
    // Asked as it opens, with no proof: the same payment again is said.
    expect(find.text('You paid Bayo, rider ₦45,000 in the last day. Pay again?. Pay again only if this is a second payment.'), findsOneWidget);
    expect(find.text('Pay again ₦45,000'), findsOneWidget);
    // A changed account: the passkey, said why before it is asked for.
    expect(find.text('Needs your passkey'), findsOneWidget);
    expect(find.text('You changed this account’s details since you last paid it, so it needs your passkey.'), findsOneWidget);
    expect(find.text('Use PIN instead'), findsNothing);
    await snap(t, 'pay-again');
    await t.tap(find.text('Pay again ₦45,000'));
    await settle(t);
    expect(fake.asked, hasLength(1));
    final sent = api.sent('POST', '/v1/payments/p2/confirm');
    expect(sent.last['again'], true);
    expect(sent.last['passkey'], isA<Map<String, dynamic>>());
    expect(find.text('Sent for the owner’s OK'), findsWidgets);
    expect(find.text('Transfer successful'), findsNothing, reason: 'waiting for the owner’s OK is not done yet');
    await t.pump(const Duration(seconds: 2));
  });

  for (final mode in [TkMode.light, TkMode.dark]) {
    testWidgets('the passkey needed and this phone cannot use one: pay it from the web, or less with the PIN (${mode.name})', (t) async {
      phone(t);
      final was = passkeys;
      passkeys = _NoPasskeys();
      addTearDown(() => passkeys = was);
      final api = _Api();
      // Over the PIN's limit: the passkey only.
      api.routes['POST /v1/payments/p3/confirm'] = (_) => _err(403, '', 'confirm with your passkey', {
        'step_up': 'required',
        'methods': ['passkey'],
        'pin_why': 'pin_limit',
        'pin_words': 'Over your PIN’s limit of ₦100,000 a payment: use your passkey for this one.',
      });
      await t.pumpWidget(
        TaskiemApp(
          mode: mode,
          home: _Host((c) => showTkSheet<Payment>(c, (_) => PaymentSheet(auth: api.auth(), payment: Payment.fromJson(payment('p3', kobo: 15000000)))), []),
        ),
      );
      await settle(t);
      expect(find.text('Pay this one from the web'), findsOneWidget);
      expect(
        find.text('This phone can’t use your passkey. Pay this one from the web with your passkey, or pay less than ₦100,000 with your PIN.'),
        findsOneWidget,
      );
      expect(find.text('Your PIN'), findsNothing);
      expect(find.text('Use PIN instead'), findsNothing);
      await snap(t, 'pay-from-web-${mode.name}');
      // Pay waits: nothing is sent to pay it.
      await t.tap(find.text('Pay ₦150,000'));
      await settle(t);
      expect(api.sent('POST', '/v1/payments/p3/confirm'), [<String, dynamic>{}]);
    });
  }

  for (final mode in [TkMode.light, TkMode.dark]) {
    testWidgets('no fingerprint here, the PIN offered: the PIN pad at once, never the passkey first (${mode.name})', (t) async {
      phone(t);
      final was = passkeys;
      final fake = FakePasskeys();
      passkeys = fake;
      addTearDown(() => passkeys = was);
      final api = _Api();
      var wrong = 0;
      api.routes['POST /v1/payments/p4/confirm'] = (r) {
        final b = jsonDecode(r.body) as Map<String, dynamic>;
        if (b['pin'] == null) {
          return _err(403, '', 'confirm with your passkey, or your PIN', {
            'step_up': 'required',
            'methods': ['passkey', 'pin'],
            'pin_limit_kobo': 10000000,
          });
        }
        if (b['pin'] != '4829') {
          wrong++;
          return _err(403, 'pin_wrong', 'That PIN is not right. 4 tries left.');
        }
        return http.Response(jsonEncode({'payment': payment('p4', status: 'sending')}), 202, headers: _json);
      };
      final closed = <Object?>[];
      await t.pumpWidget(
        TaskiemApp(
          mode: mode,
          home: _Host((c) => showTkSheet<Payment>(c, (_) => PaymentSheet(auth: api.auth(), payment: Payment.fromJson(payment('p4')))), closed),
        ),
      );
      await settle(t);
      // The PIN is asked for only when Pay is tapped (the founder, 2
      // December 2026): nothing of it on the page, the passkey a choice.
      expect(find.byType(PinPadSheet), findsNothing);
      expect(find.text('Needs your passkey'), findsNothing);
      expect(find.text('Use passkey instead'), findsOneWidget);
      await snap(t, 'pay-pin-first-${mode.name}');
      await t.tap(find.text('Pay ₦45,000'));
      await settle(t);
      // The sheet slides in: what it pays, its limit, the pad.
      expect(find.text('Enter your PIN'), findsOneWidget);
      expect(find.text('Pay ₦45,000 to Adebayo Musa'), findsOneWidget);
      expect(find.text('Your PIN pays up to ₦100,000 now.'), findsOneWidget);
      await typePin(t, '1111');
      await settle(t);
      expect(wrong, 1);
      // A wrong PIN: the sheet stays, emptied, the tries left said.
      expect(find.text('That PIN is not right. 4 tries left.'), findsOneWidget);
      expect(find.bySemanticsLabel('0 of 4 digits typed'), findsOneWidget);
      await snap(t, 'pay-pin-${mode.name}');
      await typePin(t, '4829');
      await settle(t);
      expect(find.byType(PinPadSheet), findsNothing);
      final sent = api.sent('POST', '/v1/payments/p4/confirm');
      expect(sent.last, {'pin': '4829'});
      expect(sent.any((b) => b.containsKey('passkey')), isFalse);
      expect(fake.asked, isEmpty);
      expect(find.text('Transfer successful'), findsWidgets);
      await t.tap(find.text('Done').last);
      await settle(t);
      expect((closed.single! as Payment).status, 'sending');
    });
  }

  testWidgets('Use passkey instead, then Use PIN instead: the way switches and pays', (t) async {
    phone(t);
    final was = passkeys;
    final fake = FakePasskeys()..cancel = true;
    passkeys = fake;
    addTearDown(() => passkeys = was);
    final api = _Api();
    api.routes['POST /v1/me/step-up/options'] = (_) => {
      'publicKey': {'challenge': 'ch', 'rpId': 'taskiem.test'},
    };
    api.routes['POST /v1/payments/p6/confirm'] = (r) {
      final b = jsonDecode(r.body) as Map<String, dynamic>;
      if (b['pin'] == '4829') return http.Response(jsonEncode({'payment': payment('p6', status: 'sending')}), 202, headers: _json);
      return _err(403, '', 'confirm with your passkey, or your PIN', {
        'step_up': 'required',
        'methods': ['passkey', 'pin'],
        'pin_limit_kobo': 10000000,
      });
    };
    await t.pumpWidget(
      TaskiemApp(
        mode: TkMode.light,
        home: _Host((c) => showTkSheet<Payment>(c, (_) => PaymentSheet(auth: api.auth(), payment: Payment.fromJson(payment('p6')))), []),
      ),
    );
    await settle(t);
    await t.tap(find.text('Use passkey instead'));
    await settle(t);
    expect(find.text('Your PIN'), findsNothing);
    // Chosen by the person: no reason line, straight to the passkey.
    expect(find.text('Needs your passkey'), findsNothing);
    await t.tap(find.text('Pay ₦45,000'));
    await settle(t);
    expect(fake.asked, hasLength(1));
    // The passkey's sheet closed: the PIN is still there to choose.
    await t.tap(find.text('Use PIN instead'));
    await settle(t);
    expect(find.text('Use passkey instead'), findsOneWidget);
    await t.tap(find.text('Pay ₦45,000'));
    await settle(t);
    await typePin(t, '4829');
    await settle(t);
    expect(api.sent('POST', '/v1/payments/p6/confirm').last, {'pin': '4829'});
    expect(find.text('Transfer successful'), findsWidgets);
    await t.pump(const Duration(seconds: 2));
  });

  for (final mode in [TkMode.light, TkMode.dark]) {
    testWidgets('over the PIN’s limit, no fingerprint: the passkey, said why before it is asked for (${mode.name})', (t) async {
      phone(t);
      final was = passkeys;
      final fake = FakePasskeys();
      passkeys = fake;
      addTearDown(() => passkeys = was);
      final api = _Api();
      api.routes['POST /v1/me/step-up/options'] = (_) => {
        'publicKey': {'challenge': 'ch', 'rpId': 'taskiem.test'},
      };
      api.routes['POST /v1/payments/p7/confirm'] = (r) => (jsonDecode(r.body) as Map).containsKey('passkey')
          ? http.Response(jsonEncode({'payment': payment('p7', status: 'sending', kobo: 15000000)}), 202, headers: _json)
          : _err(403, '', 'confirm with your passkey', {
              'step_up': 'required',
              'methods': ['passkey'],
              'pin_why': 'pin_limit',
              'pin_words': 'Over your PIN’s limit of ₦100,000 a payment: use your passkey for this one.',
            });
      await t.pumpWidget(
        TaskiemApp(
          mode: mode,
          home: _Host((c) => showTkSheet<Payment>(c, (_) => PaymentSheet(auth: api.auth(), payment: Payment.fromJson(payment('p7', kobo: 15000000)))), []),
        ),
      );
      await settle(t);
      expect(find.text('Needs your passkey'), findsOneWidget);
      expect(find.text('This is above your PIN’s limit, so it needs your passkey.'), findsOneWidget);
      expect(find.text('Your PIN'), findsNothing);
      expect(find.text('Use PIN instead'), findsNothing);
      expect(fake.asked, isEmpty);
      await snap(t, 'pay-passkey-why-${mode.name}');
      // The line was on the sheet: Pay asks for the passkey at once.
      await t.tap(find.text('Pay ₦150,000'));
      await settle(t);
      expect(fake.asked, hasLength(1));
      expect(api.sent('POST', '/v1/payments/p7/confirm').last['passkey'], isA<Map<String, dynamic>>());
      await t.pump(const Duration(seconds: 2));
    });
  }

  testWidgets('the PIN cannot pay it after all (over today’s limit, locked): on to the passkey with its words', (t) async {
    phone(t);
    final was = passkeys;
    final fake = FakePasskeys()..cancel = true;
    passkeys = fake;
    addTearDown(() => passkeys = was);
    final api = _Api();
    api.routes['POST /v1/me/step-up/options'] = (_) => {
      'publicKey': {'challenge': 'ch', 'rpId': 'taskiem.test'},
    };
    var locked = false;
    api.routes['POST /v1/payments/p5/confirm'] = (r) {
      final b = jsonDecode(r.body) as Map<String, dynamic>;
      if (b['pin'] != null) {
        return locked
            ? _err(403, 'pin_locked', 'Your PIN is locked after too many wrong tries, until 14:05. Use your passkey instead.')
            : _err(403, 'pin_limit', 'Over your PIN’s limit of ₦200,000 a day (₦20,000 left today): use your passkey for this one.');
      }
      return _err(403, '', 'confirm with your passkey, or your PIN', {
        'step_up': 'required',
        'methods': ['passkey', 'pin'],
        'pin_limit_kobo': 10000000,
      });
    };
    await t.pumpWidget(
      TaskiemApp(
        mode: TkMode.light,
        home: _Host((c) => showTkSheet<Payment>(c, (_) => PaymentSheet(auth: api.auth(), payment: Payment.fromJson(payment('p5')))), []),
      ),
    );
    await settle(t);
    await t.tap(find.text('Pay ₦45,000'));
    await settle(t);
    await typePin(t, '4829');
    await settle(t);
    // The PIN cannot pay it: the sheet closes, the passkey said why.
    expect(find.byType(PinPadSheet), findsNothing);
    expect(find.text('Needs your passkey'), findsOneWidget);
    expect(find.text('This is above your PIN’s limit, so it needs your passkey.'), findsOneWidget);
    expect(find.text('Your PIN'), findsNothing);
    expect(find.text('Use PIN instead'), findsNothing);
    // Said first: the passkey only on the next tap.
    expect(fake.asked, isEmpty);
    await t.tap(find.text('Pay ₦45,000'));
    await settle(t);
    expect(fake.asked, hasLength(1));

    // Locked: the server's words, then the passkey.
    locked = true;
    final api2 = _Api()..routes.addAll(api.routes);
    await t.pumpWidget(const SizedBox());
    await t.pumpWidget(
      TaskiemApp(
        mode: TkMode.light,
        home: _Host((c) => showTkSheet<Payment>(c, (_) => PaymentSheet(auth: api2.auth(), payment: Payment.fromJson(payment('p5')))), []),
      ),
    );
    await settle(t);
    await t.tap(find.text('Pay ₦45,000'));
    await settle(t);
    await typePin(t, '4829');
    await settle(t);
    expect(find.text('Your PIN is locked after too many wrong tries, until 14:05. Use your passkey instead.'), findsOneWidget);
    expect(find.text('Your PIN'), findsNothing);
  });

  testWidgets('a payment the chat prepared (send 200 to @israel): its link opens Confirm here, paid with the PIN on its sheet', (t) async {
    phone(t);
    const id = '01a237e3-5865-777e-a3fa-8b8573743501';
    final api = _Api();
    api.routes['GET /v1/payments/$id'] = (_) => {'payment': payment(id)};
    api.routes['POST /v1/payments/$id/confirm'] = (r) {
      final b = jsonDecode(r.body) as Map<String, dynamic>;
      if (b['pin'] == '4829') return http.Response(jsonEncode({'payment': payment(id, status: 'sending')}), 202, headers: _json);
      return _err(403, '', 'confirm with your PIN', {
        'step_up': 'required',
        'methods': ['pin', 'passkey'],
        'pin_limit_kobo': 10000000,
      });
    };
    final closed = <Object?>[];
    await t.pumpWidget(
      TaskiemApp(
        mode: TkMode.light,
        home: _Host((c) async {
          await openTaskiemLink(c, api.auth(), Uri.parse('https://staging.taskiem.test/payments/$id'));
          return null;
        }, closed),
      ),
    );
    await settle(t);
    // The payment's own Confirm page, not the browser.
    expect(find.byType(PaymentSheet), findsOneWidget);
    expect(find.text('Confirm'), findsOneWidget);
    await t.tap(find.text('Pay ₦45,000'));
    await settle(t);
    await typePin(t, '4829');
    await settle(t);
    expect(api.sent('POST', '/v1/payments/$id/confirm').last, {'pin': '4829'});
    expect(find.text('Transfer successful'), findsWidgets);
  });

  testWidgets('Pay an account number: 10 digits, the bank from the list, its name checked as it is prepared', (t) async {
    phone(t);
    final api = _Api();
    api.routes['GET /v1/payments/banks'] = (_) => {
      'banks': [
        {'code': '044', 'name': 'Access Bank'},
        {'code': '058', 'name': 'Guaranty Trust Bank'},
      ],
      'from': 'iswallet/taskiem',
    };
    api.routes['POST /v1/payments'] = (_) => {'payment': payment('p4', payee: 'Account ••6789', name: 'Chidi Okeke', purpose: 'stock')};
    await t.pumpWidget(
      TaskiemApp(
        mode: TkMode.light,
        home: _Host((c) => showTkSheet<Payment>(c, (_) => PaySheet(auth: api.auth(), action: _payAccount)), []),
      ),
    );
    await settle(t);
    final boxes = find.descendant(of: find.byType(PaySheet), matching: find.byType(EditableText));
    await t.enterText(boxes.at(0), '01234');
    await t.enterText(boxes.at(1), '20000');
    await t.ensureVisible(find.text('Stock bought'));
    await t.tap(find.text('Stock bought'));
    await t.tap(find.text('Choose the bank'));
    await settle(t);
    await t.tap(find.text('Guaranty Trust Bank'));
    await settle(t);
    expect(find.text('An account number is 10 digits.'), findsOneWidget);
    await t.enterText(boxes.at(0), '0123456789');
    await settle(t);
    await snap(t, 'pay-account');
    await t.tap(find.text('Continue'));
    await settle(t);
    expect(api.sent('POST', '/v1/payments').single, {
      'account_number': '0123456789',
      'amount_kobo': 2000000,
      'bank_name': 'Guaranty Trust Bank',
      'purpose': 'stock',
      'from': 'chat',
    });
    expect(find.text('Chidi Okeke'), findsOneWidget);
    expect(find.text('Guaranty Trust Bank · ••6789'), findsOneWidget);

    // Back to the form: the prepared one let go.
    await t.tap(find.bySemanticsLabel('Back').last);
    await settle(t);
    expect(api.sent('POST', '/v1/payments/p4/cancel'), hasLength(1));
    expect(find.text('Continue'), findsOneWidget);
  });

  testWidgets('a refusal is said on the sheet', (t) async {
    phone(t);
    final api = _Api();
    api.routes['POST /v1/payments'] = (_) => _err(409, 'no_provider', 'Connect a payments account first: people are paid from it.');
    api.routes['GET /v1/chat/actions/pay.person/choices'] = (_) => {'fields': {}};
    await t.pumpWidget(
      TaskiemApp(
        mode: TkMode.light,
        home: _Host(
          (c) => showTkSheet<Payment>(
            c,
            (_) => PaySheet(auth: api.auth(), action: _payPerson, initial: const {'who': '@bayo', 'amount': '45000', 'for': 'wages'}),
          ),
          [],
        ),
      ),
    );
    await settle(t);
    await t.tap(find.text('Continue'));
    await settle(t);
    expect(find.text('Connect a payments account first: people are paid from it.'), findsOneWidget);
    expect(api.sent('POST', '/v1/payments').single['purpose'], 'wages');
  });

  testWidgets('Payments: statuses in words, one opened and cancelled; the owner’s limits per role', (t) async {
    phone(t);
    final api = _Api();
    final list = [
      payment('a1', at: '2026-11-21T10:00:00Z'),
      payment(
        'a2',
        status: 'waiting_ok',
        payee: 'Ngozi, supplier',
        name: 'Ngozi Eze Ventures',
        bank: 'Access Bank',
        account: '••1234',
        kobo: 18000000,
        purpose: 'stock',
        at: '2026-11-20T15:00:00Z',
      ),
      payment(
        'a3',
        status: 'paid',
        payee: 'Musa',
        name: 'Musa Bello',
        bank: 'Opay',
        account: '••4321',
        kobo: 1250000,
        purpose: 'wages',
        at: '2026-11-19T08:00:00Z',
      ),
      payment(
        'a4',
        status: 'failed',
        payee: 'Account ••0001',
        name: 'Tunde Ade',
        bank: 'Kuda',
        account: '••0001',
        kobo: 500000,
        purpose: 'refund',
        at: '2026-11-18T12:00:00Z',
      ),
    ];
    api.routes['GET /v1/payments'] = (r) {
      final s = r.url.queryParameters['status'];
      return {
        'payments': [
          for (final p in list)
            if (s == null || p['status'] == s) p,
        ],
      };
    };
    api.routes['GET /v1/pay-limits'] = (_) => {
      'limits': [
        {'role': 'shift_manager', 'one_kobo': 5000000, 'day_kobo': 20000000},
      ],
    };
    api.routes['GET /v1/roles'] = (_) => {
      'roles': [
        {'name': 'owner'},
        {'name': 'cashier'},
        {'name': 'shift_manager'},
      ],
    };
    api.routes['POST /v1/payments/a1/cancel'] = (_) => {'payment': payment('a1', status: 'cancelled')};
    api.routes['PUT /v1/pay-limits/cashier'] = (r) => {'role': 'cashier', ...jsonDecode(r.body) as Map<String, dynamic>};
    await t.pumpWidget(
      TaskiemApp(
        mode: TkMode.light,
        home: SentPaymentsPage(auth: api.auth(), follow: false),
      ),
    );
    await settle(t);
    expect(find.text('Payments'), findsWidgets);
    expect(find.text('Not sent yet'), findsWidgets);
    expect(find.text('Waiting for an OK'), findsWidgets);
    expect(find.text('Not paid'), findsWidgets);
    expect(find.text('₦180,000'), findsOneWidget);
    expect(find.text('What others may pay'), findsOneWidget);
    expect(find.text('₦50,000 a payment · ₦200,000 a day'), findsOneWidget);
    expect(find.text('Nothing without your OK'), findsOneWidget);
    await looks(t, 'payments');

    // A filter: asked of the server (the chips scroll sideways: brought
    // into view first, as a person would).
    await t.ensureVisible(find.text('Paid').first);
    await settle(t);
    await t.tap(find.text('Paid').first);
    await settle(t);
    expect(api.calls.lastWhere((c) => c.url.path == '/v1/payments').url.queryParameters['status'], 'paid');
    // The rows under the filter's own words, not "Sent", which these may
    // not have been.
    expect(find.text('Sent'), findsNothing);
    expect(find.text('Other payments'), findsNothing);
    expect(find.text('Musa Bello'), findsOneWidget);
    expect(find.text('Adebayo Musa'), findsNothing);
    await t.ensureVisible(find.text('All').first);
    await settle(t);
    await t.tap(find.text('All').first);
    await settle(t);

    // One not sent yet: opened, and cancelled.
    await t.tap(find.text('Adebayo Musa'));
    await settle(t);
    expect(find.byType(PaymentSheet), findsOneWidget);
    expect(find.text('Confirm'), findsOneWidget);
    await t.tap(find.text('Cancel this payment'));
    await settle(t);
    expect(api.sent('POST', '/v1/payments/a1/cancel'), hasLength(1));
    expect(find.byType(PaymentSheet), findsNothing);

    // A role's limit.
    await t.ensureVisible(find.text('Cashier'));
    await t.tap(find.text('Cashier'));
    await settle(t);
    expect(find.byType(PayLimitSheet), findsOneWidget);
    final boxes = find.descendant(of: find.byType(PayLimitSheet), matching: find.byType(EditableText));
    await t.enterText(boxes.at(0), '300k');
    await t.enterText(boxes.at(1), '200k');
    await t.pump();
    expect(find.text('One payment is no more than a day’s total.'), findsOneWidget);
    await t.enterText(boxes.at(0), '50k');
    await t.pump(const Duration(seconds: 5));
    await looks(t, 'pay-limit');
    await t.tap(find.text('Save'));
    await settle(t);
    expect(api.sent('PUT', '/v1/pay-limits/cashier').single, {'one_kobo': 5000000, 'day_kobo': 20000000});
    await t.pump(const Duration(seconds: 5));
  });

  testWidgets('a payment sent shows what became of it; staff see no limits', (t) async {
    phone(t);
    final api = _Api();
    api.routes['GET /v1/payments'] = (_) => {
      'payments': [payment('b1', status: 'paid')],
    };
    api.routes['GET /v1/payments/b1'] = (_) => {'payment': payment('b1', status: 'paid')};
    await t.pumpWidget(
      TaskiemApp(
        mode: TkMode.light,
        home: SentPaymentsPage(auth: api.auth(owner: false), follow: false, open: 'b1'),
      ),
    );
    await settle(t);
    expect(find.byType(PaymentSheet), findsOneWidget);
    expect(find.text('Fee'), findsOneWidget);
    expect(find.text('₦25'), findsOneWidget);
    expect(find.text('Done'), findsOneWidget);
    expect(find.text('Pay ₦45,000'), findsNothing);
    await snap(t, 'payment-paid');
    await t.tap(find.text('Done'));
    await settle(t);
    expect(find.text('What others may pay'), findsNothing);
    expect(api.calls.where((c) => c.url.path == '/v1/pay-limits'), isEmpty);
  });

  testWidgets('an OK that did not reach the payment is given again; staff are told before they confirm that it waits', (t) async {
    phone(t);
    final api = _Api();
    var left = 1;
    Map<String, dynamic> now() => {...payment('b2', status: 'sending'), 'awaits_your_ok': left > 0};
    api.routes['GET /v1/payments'] = (_) => {
      'payments': [now()],
    };
    api.routes['GET /v1/payments/b2'] = (_) => {'payment': now()};
    api.routes['POST /v1/payments/b2/confirm'] = (r) {
      if ((jsonDecode(r.body) as Map)['pin'] == '4829') {
        left = 0;
        return http.Response(jsonEncode({'payment': now()}), 202, headers: _json);
      }
      return _err(403, '', 'confirm with your PIN', {
        'step_up': 'required',
        'methods': ['pin', 'passkey'],
        'pin_limit_kobo': 10000000,
      });
    };
    await t.pumpWidget(
      TaskiemApp(
        mode: TkMode.light,
        home: SentPaymentsPage(auth: api.auth(owner: false), follow: false, open: 'b2'),
      ),
    );
    await settle(t);
    expect(find.textContaining('Nothing was paid yet: your OK did not reach this payment.'), findsOneWidget);
    await t.tap(find.text('Confirm it again'));
    await settle(t);
    // The PIN is asked as for any payment.
    await t.tap(find.text('Confirm ₦45,000'));
    await settle(t);
    await typePin(t, '4829');
    await settle(t);
    await t.pump(const Duration(seconds: 2));
    await settle(t);
    expect(api.sent('POST', '/v1/payments/b2/confirm').last, {'pin': '4829'});
    expect(find.text('Confirm it again'), findsNothing);
    await t.pumpWidget(const SizedBox());
    // Not confirmed yet, and over this person's limit.
    api.routes['GET /v1/payments/b3'] = (_) => {
      'payment': {...payment('b3'), 'will_wait': 'limit'},
    };
    await t.pumpWidget(
      TaskiemApp(
        mode: TkMode.light,
        home: SentPaymentsPage(auth: api.auth(owner: false), follow: false, open: 'b3'),
      ),
    );
    await settle(t);
    expect(find.textContaining('it waits for an owner’s OK'), findsOneWidget);
    await t.pumpWidget(const SizedBox());
    await t.pump(const Duration(seconds: 5));
  });

  testWidgets('large text and what can be pressed: the Pay form, the check, Payments', (t) async {
    final api = _Api();
    api.routes['GET /v1/chat/actions/pay.person/choices'] = (_) => {
      'fields': {
        'who': ['@bayo', '@chidi'],
      },
    };
    api.routes['GET /v1/payments'] = (_) => {
      'payments': [payment('c1', first: true), payment('c2', status: 'waiting_ok', kobo: 18000000)],
    };
    api.routes['GET /v1/pay-limits'] = (_) => {'limits': <Object>[]};
    api.routes['GET /v1/roles'] = (_) => {
      'roles': [
        {'name': 'cashier'},
      ],
    };
    final auth = api.auth();
    await expectLargeText(
      t,
      TaskiemApp(
        mode: TkMode.light,
        home: _Host((c) => showTkSheet<Payment>(c, (_) => PaySheet(auth: auth, action: _payPerson)), []),
      ),
      drive: settle,
    );
    await expectLargeText(
      t,
      TaskiemApp(
        mode: TkMode.dark,
        home: _Host(
          (c) => showTkSheet<Payment>(c, (_) => PaymentSheet(auth: auth, payment: Payment.fromJson(payment('c1', first: true, changed: true, again: true)))),
          [],
        ),
      ),
      drive: settle,
    );
    await expectLargeText(
      t,
      TaskiemApp(
        mode: TkMode.light,
        home: SentPaymentsPage(auth: auth, follow: false),
      ),
      drive: settle,
    );
  });

  testWidgets('an account number with no bank: the likely banks first, checked for me, one picked; the message’s name in amber', (t) async {
    phone(t);
    final api = _Api();
    api.routes['GET /v1/payments/banks'] = (r) => {
      'banks': [
        {'code': '058', 'name': 'Guaranty Trust Bank', 'likely': r.url.queryParameters['account'] == '0123456789'},
        {'code': '044', 'name': 'Access Bank', 'likely': r.url.queryParameters['account'] == '0123456789'},
        {'code': '057', 'name': 'Zenith Bank', 'likely': r.url.queryParameters['account'] == '0123456789'},
        {'code': '011', 'name': 'First Bank of Nigeria'},
      ],
      'from': 'iswallet/taskiem',
    };
    final answers = {
      '058': {'bank_name': 'Guaranty Trust Bank', 'bank_code': '058', 'account_name': 'CHIDI OKEKE'},
      '044': {'bank_name': 'Access Bank', 'bank_code': '044', 'problem': 'No account ••6789 at Access Bank.'},
      '057': {'bank_name': 'Zenith Bank', 'bank_code': '057', 'problem': 'The bank did not say just now.'},
      '011': {'bank_name': 'First Bank of Nigeria', 'bank_code': '011', 'account_name': 'CHIDI OKEKE'},
    };
    api.routes['POST /v1/payments/name-check'] = (r) {
      final codes = ((jsonDecode(r.body) as Map)['bank_codes'] as List?)?.cast<String>() ?? ['058', '044', '057'];
      return {
        'account': '••6789',
        'banks': [for (final c in codes) answers[c]],
      };
    };
    api.routes['POST /v1/payments'] = (_) => {'payment': payment('p6', payee: 'Account ••6789', name: 'CHIDI OKEKE', first: true)};
    await t.pumpWidget(
      TaskiemApp(
        mode: TkMode.light,
        home: _Host(
          (c) => showTkSheet<Payment>(
            c,
            (_) => PaySheet(
              auth: api.auth(),
              action: _payAccount,
              initial: const {'number': '0123456789', 'amount': '45000'},
              from: 'message',
              said: 'Chidi Okafor',
            ),
          ),
          [],
        ),
      ),
    );
    await settle(t);
    expect(api.calls.where((c) => c.url.path == '/v1/payments/banks').last.url.queryParameters['account'], '0123456789');

    // The banks on a page of their own: the likely ones first, each with
    // the bank's name for the number, checked as it opens; then all.
    await t.tap(find.text('Choose the bank'));
    await settle(t);
    expect(find.byType(PayBankPage), findsOneWidget);
    expect(find.text('Likely for 0123456789'), findsOneWidget);
    expect(api.sent('POST', '/v1/payments/name-check').single, {'account_number': '0123456789'});
    expect(find.text('CHIDI OKEKE'), findsOneWidget);
    expect(find.text('No account ••6789 at Access Bank.'), findsOneWidget);
    expect(find.text('The bank did not say just now.'), findsOneWidget);
    expect(find.text('All banks'), findsOneWidget);
    expect(find.text('First Bank of Nigeria'), findsOneWidget);
    await snap(t, 'pay-banks');
    // Picked: what it said is under the bank, the number kept.
    await t.tap(find.text('Access Bank').first);
    await settle(t);
    expect(find.byType(PayBankPage), findsNothing);
    expect(find.text('No account ••6789 at Access Bank. Try another bank: the number stays.'), findsOneWidget);

    // Another bank from the full list: checked in its turn, its name in
    // the accent right under the bank.
    await t.tap(find.text('Access Bank'));
    await settle(t);
    await t.tap(find.text('First Bank of Nigeria'));
    await settle(t);
    expect(api.sent('POST', '/v1/payments/name-check').last['bank_codes'], ['011']);
    expect(find.bySemanticsLabel('The bank says CHIDI OKEKE'), findsOneWidget);
    await snap(t, 'pay-name');
    // The message's other name is said on Confirm.
    // Shown with its comma, sent as it is.
    expect(find.text('45,000'), findsOneWidget);
    await t.tap(find.text('Continue'));
    await settle(t);
    expect(api.sent('POST', '/v1/payments').last['amount_kobo'], 4500000);
    expect(find.text('The message says Chidi Okafor; the bank says CHIDI OKEKE. Check with them before you pay.'), findsOneWidget);
    await t.tap(find.bySemanticsLabel('Back').last);
    await settle(t);
    // A new number: what the banks said of the old one let go.
    final boxes = find.descendant(of: find.byType(PaySheet), matching: find.byType(EditableText));
    await t.enterText(boxes.at(0), '012345678');
    await settle(t);
    expect(find.bySemanticsLabel('The bank says CHIDI OKEKE'), findsNothing);
  });

  testWidgets('the likely banks on the bank page: each bank’s answer, the person picks; nothing paid without a pick', (t) async {
    phone(t);
    final api = _Api();
    api.routes['GET /v1/payments/banks'] = (r) => {
      'banks': [
        {'code': '058', 'name': 'Guaranty Trust Bank', 'likely': true},
        {'code': '044', 'name': 'Access Bank', 'likely': true},
        {'code': '057', 'name': 'Zenith Bank', 'likely': true},
        {'code': '011', 'name': 'First Bank of Nigeria'},
      ],
      'from': 'iswallet/taskiem',
    };
    api.routes['POST /v1/payments/name-check'] = (r) => {
      'account': '••6789',
      'banks': [
        {'bank_name': 'Guaranty Trust Bank', 'bank_code': '058', 'account_name': 'CHIDI OKEKE'},
        {'bank_name': 'Access Bank', 'bank_code': '044', 'problem': 'No account ••6789 at Access Bank.'},
        {'bank_name': 'Zenith Bank', 'bank_code': '057', 'problem': 'The bank did not say just now.'},
      ],
    };
    api.routes['POST /v1/payments'] = (_) => {'payment': payment('p6', payee: 'Account ••6789', name: 'CHIDI OKEKE', first: true)};
    await t.pumpWidget(
      TaskiemApp(
        mode: TkMode.light,
        home: _Host(
          (c) => showTkSheet<Payment>(
            c,
            (_) => PaySheet(
              auth: api.auth(),
              action: _payAccount,
              initial: const {'number': '0123456789', 'amount': '45000'},
              from: 'message',
              said: 'Chidi Okafor',
            ),
          ),
          [],
        ),
      ),
    );
    await settle(t);
    // Nothing chosen yet: Continue waits.
    await t.tap(find.text('Continue'));
    await settle(t);
    expect(api.sent('POST', '/v1/payments'), isEmpty);
    await t.tap(find.text('Choose the bank'));
    await settle(t);
    expect(api.sent('POST', '/v1/payments/name-check').single, {'account_number': '0123456789'});
    expect(find.text('CHIDI OKEKE'), findsOneWidget);
    expect(find.text('No account ••6789 at Access Bank.'), findsOneWidget);
    expect(find.text('The bank did not say just now.'), findsOneWidget);
    await t.tap(find.text('CHIDI OKEKE'));
    await settle(t);
    // The bank's name right under the bank, not asked for again.
    expect(api.sent('POST', '/v1/payments/name-check'), hasLength(1));
    expect(find.text('Guaranty Trust Bank'), findsOneWidget);
    expect(find.bySemanticsLabel('The bank says CHIDI OKEKE'), findsOneWidget);
    await t.ensureVisible(find.text('Delivery'));
    await t.tap(find.text('Delivery'));
    await settle(t);
    await looks(t, 'pay-likely-banks');
    await t.tap(find.text('Continue'));
    await settle(t);
    expect(api.sent('POST', '/v1/payments').single, {
      'account_number': '0123456789',
      'amount_kobo': 4500000,
      'bank_name': 'Guaranty Trust Bank',
      'purpose': 'delivery',
      'from': 'message',
    });
    // Said before paying.
    expect(find.text('The message says Chidi Okafor; the bank says CHIDI OKEKE. Check with them before you pay.'), findsOneWidget);
    expect(sameName('Chidi Okeke', 'OKEKE CHIDI JOHN'), isTrue);
    expect(sameName('Chidi Okafor', 'CHIDI OKEKE'), isFalse);
  });

  testWidgets('Pay on a rider with a bank kept: Send money with rider_id, no label chosen for them', (t) async {
    t.view.physicalSize = const Size(360, 1400);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
    final api = _Api();
    Map<String, dynamic> rider(String id, String name, {String bank = ''}) => {
      'id': id,
      'name': name,
      'phone': '0803 123 4567',
      'zones': ['Lekki'],
      'fee_kobo': 100000,
      'active': true,
      'reached': 'whatsapp',
      'presence': {'state': 'free'},
      'bank': bank,
      'created_at': '2026-11-01T10:00:00Z',
    };
    api.routes['GET /v1/riders'] = (_) => {
      'riders': [rider('R1', 'Musa', bank: 'GTBank ••6789'), rider('R2', 'Tolu')],
      'zones': <Object>[],
    };
    api.routes['GET /v1/riders/pay'] = (_) => {'lines': <Object>[], 'payouts': <Object>[]};
    api.routes['GET /v1/riders/owed'] = (_) => {'owed': <Object>[]};
    api.routes['GET /v1/chat/actions'] = (_) => {
      'topics': [
        {
          'id': 'pay',
          'name': 'Pay',
          'icon': 'money',
          'color': 'lime',
          'actions': [_payPerson.toJson()],
        },
      ],
    };
    api.routes['POST /v1/payments'] = (_) => {'payment': payment('p7', payee: 'Musa', name: 'MUSA BELLO')};
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: RidersPage(auth: api.auth())));
    await settle(t);
    // Only the rider with a bank account kept has Pay.
    expect(find.bySemanticsLabel('Pay Musa'), findsOneWidget);
    expect(find.bySemanticsLabel('Pay Tolu'), findsNothing);
    await looks(t, 'riders-pay');
    await t.tap(find.bySemanticsLabel('Pay Musa'));
    await settle(t);
    expect(find.text('Pay Musa'), findsWidgets);
    await t.enterText(find.descendant(of: find.byType(PaySheet), matching: find.byType(EditableText)).first, '3,000');
    await settle(t);
    await t.tap(find.text('Continue'));
    await settle(t);
    // Labels start empty (the founder, 2 December 2026).
    expect(api.sent('POST', '/v1/payments').single, {'rider_id': 'R1', 'amount_kobo': 300000, 'purpose': 'other', 'from': 'tools'});
    expect(find.text('MUSA BELLO'), findsOneWidget);
    await t.tap(find.bySemanticsLabel('Back').last);
    await settle(t);
  });

  test('a link to a payment opens it over Payments', () {
    expect(appPageOf(Uri.parse('$taskiemUrl/payments/0193-abc')), '/payments/0193-abc');
    expect(appPageOf(Uri.parse('$taskiemUrl/payments')), '/payments');
    final one = routeOf('/payments/0193-abc');
    expect((one.tab, one.screen, one.id), (tabMoney, RouteScreen.payments, '0193-abc'));
    final all = routeOf('/payments');
    expect((all.screen, all.id), (RouteScreen.payments, ''));
    // A batch prepared from the chat: the batch over Payments.
    expect(appPageOf(Uri.parse('$taskiemUrl/payments/batches/0193-b')), '/payments/batches/0193-b');
    final batch = routeOf('/payments/batches/0193-b');
    expect((batch.tab, batch.screen, batch.id), (tabMoney, RouteScreen.paymentBatch, '0193-b'));
    expect(purposeOf('stock bought'), 'stock');
    expect(purposeOf('a delivery'), 'delivery');
    expect(purposeOf('for the generator'), 'other');
  });

  /// The Pay sheet with the PIN typed, the confirm answered by [answer].
  Future<_Api> paying(WidgetTester t, List<Object?> closed, Object? Function() answer, {String Function()? status}) async {
    phone(t);
    final api = _Api();
    api.routes['GET /v1/payments/p4'] = (_) => {'payment': payment('p4', status: status?.call() ?? 'prepared')};
    api.routes['POST /v1/payments/p4/confirm'] = (r) => (jsonDecode(r.body) as Map)['pin'] == null
        ? _err(403, '', 'confirm', {'step_up': 'required', 'methods': ['passkey', 'pin'], 'pin_limit_kobo': 10000000})
        : answer();
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: _Host((c) => showTkSheet<Payment>(c, (_) => PaymentSheet(auth: api.auth(), payment: Payment.fromJson(payment('p4')))), closed)));
    await settle(t);
    await t.tap(find.text('Pay ₦45,000'));
    await settle(t);
    await typePin(t, '4829');
    return api;
  }

  int proofs(_Api api) => api.sent('POST', '/v1/payments/p4/confirm').where((b) => b['pin'] != null).length;

  testWidgets('the PIN sheet put away while it pays: Sent all the same, never "not paid"', (t) async {
    final hold = Completer<http.Response>();
    final closed = <Object?>[];
    final api = await paying(t, closed, () => hold.future);
    await t.pump();
    await t.binding.handlePopRoute();
    await settle(t);
    expect(find.byType(PinPadSheet), findsNothing);
    hold.complete(http.Response(jsonEncode({'payment': payment('p4', status: 'sending')}), 202, headers: _json));
    await settle(t);
    expect(find.text('Not paid'), findsNothing);
    expect(find.text('Pay ₦45,000'), findsNothing, reason: 'it is not offered again');
    expect(proofs(api), 1);
    await t.pumpWidget(const SizedBox());
    await t.pump(const Duration(seconds: 5));
  });

  testWidgets('the answer lost, the payment gone: read again and shown as sent', (t) async {
    var paid = false;
    final api = await paying(t, [], () {
      paid = true;
      throw http.ClientException('connection reset');
    }, status: () => paid ? 'paid' : 'prepared');
    await settle(t);
    expect(find.text('Not paid'), findsNothing);
    expect(find.text('Pay ₦45,000'), findsNothing);
    expect(proofs(api), 1);
    await t.pumpWidget(const SizedBox());
    await t.pump(const Duration(seconds: 5));
  });

  testWidgets('the answer lost and the payment not read: not known yet, asked again until it is', (t) async {
    var reads = 0;
    final api = await paying(t, [], () => throw http.ClientException('connection reset'), status: () {
      if (++reads < 3) throw http.ClientException('no network');
      return 'paid';
    });
    await settle(t);
    expect(find.text('Not known yet'), findsOneWidget);
    expect(find.text('Not paid'), findsNothing);
    await t.pump(const Duration(seconds: 3));
    await settle(t);
    await t.pump(const Duration(seconds: 3));
    await settle(t);
    expect(reads, greaterThanOrEqualTo(3));
    expect(find.text('Not known yet'), findsNothing);
    expect(find.text('Pay ₦45,000'), findsNothing);
    expect(proofs(api), 1);
    await t.pumpWidget(const SizedBox());
    await t.pump(const Duration(seconds: 5));
  });

  testWidgets('Payments: more than a page, by Show more; the limits not read are said', (t) async {
    phone(t);
    t.view.physicalSize = const Size(360, 1600);
    final api = _Api();
    api.routes['GET /v1/payments'] = (r) => r.url.queryParameters['offset'] == '1'
        ? {'payments': [payment('p1', status: 'paid'), payment('p2', status: 'paid', payee: 'Old one', name: 'Older Payee')]}
        : {'payments': [payment('p1', status: 'paid')], 'next_offset': 1};
    api.routes['GET /v1/payment-batches'] = (_) => {'batches': <Object>[]};
    var limitsRead = false;
    api.routes['GET /v1/pay-limits'] = (_) => limitsRead ? {'limits': <Object>[]} : _err(500, '', 'Something broke.');
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: SentPaymentsPage(auth: api.auth())));
    await settle(t);
    expect(find.textContaining('Old one'), findsNothing);
    expect(find.text('What others may pay did not load'), findsOneWidget);
    expect(find.textContaining('Nothing without your OK'), findsNothing);
    limitsRead = true;
    await t.tap(find.text('Try again'));
    await settle(t);
    expect(find.text('What others may pay did not load'), findsNothing);
    await t.ensureVisible(find.text('Show more'));
    await t.tap(find.text('Show more'));
    await settle(t);
    expect(find.textContaining('Old'), findsWidgets);
    expect(find.text('Show more'), findsNothing);
    await t.pumpWidget(const SizedBox());
  });
}

class _NoPasskeys extends FakePasskeys {
  @override
  Future<bool> available() async => false;
}
