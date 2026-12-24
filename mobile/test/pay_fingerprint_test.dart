// Paying by fingerprint (docs/spec/fingerprint-key.md; lib/app/pay_key.dart,
// lib/screens/you_fingerprint.dart): the Pay sheet pays with this phone's
// key when it has one (the server's words signed after the fingerprint),
// goes back to the passkey or PIN when the server refuses, and offers to
// turn it on; Settings › Fingerprint turns it on with the PIN, lists the
// phones and removes them. Pictured light and dark.

import 'dart:convert';

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:taskiem/api/api.g.dart';
import 'package:taskiem/api/transport.dart';
import 'package:taskiem/app/auth.dart';
import 'package:taskiem/app/passkey.dart';
import 'package:taskiem/app/pay_key.dart';
import 'package:taskiem/app/session.dart';
import 'package:taskiem/chat/pay_sheet.dart';
import 'package:taskiem/kit/kit.dart' show TkField;
import 'package:taskiem/kit/sheet.dart';
import 'package:taskiem/main.dart';
import 'package:taskiem/screens/you_fingerprint.dart';
import 'package:taskiem/theme/theme.dart';

import 'guidelines.dart';
import 'passkey_test.dart' show FakePasskeys;
import 'pay_test.dart' show payment;
import 'support.dart' show loadFonts, snap, typePin;
import 'looks.dart';

const _json = {'content-type': 'application/json; charset=utf-8'};

/// The phone's secure hardware, stood in: keys by alias, signatures that
/// say what they signed.
class FakePayKeys implements PayKeyPlatform {
  FakePayKeys({this.can = true});
  bool can;
  final keys = <String, String>{};
  final signed = <String>[];
  bool cancel = false;

  @override
  Future<bool> available() async => can;
  @override
  Future<String> create(String alias, {required String prompt}) async {
    if (cancel) throw const FingerprintCancelled();
    return keys[alias] = 'PUB-$alias';
  }

  @override
  Future<String> sign(String alias, String words, {required String prompt}) async {
    if (cancel) throw const FingerprintCancelled();
    if (!keys.containsKey(alias)) throw const FingerprintGone();
    signed.add(words);
    return 'SIG:$words';
  }

  @override
  Future<void> remove(String alias) async => keys.remove(alias);
}

class _NoPasskeys extends FakePasskeys {
  @override
  Future<bool> available() async => false;
}

class _Api {
  final calls = <http.Request>[];
  final routes = <String, Object? Function(http.Request r)>{};
  final keys = MemoryKeyStore();

  List<Map<String, dynamic>> sent(String method, String path) => [
    for (final c in calls.where((c) => c.method == method && c.url.path == path))
      c.body.isEmpty ? <String, dynamic>{} : jsonDecode(c.body) as Map<String, dynamic>,
  ];

  late final Auth auth = () {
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
      store: SessionStore(keys, describe: () async => (name: 'Tecno Spark 10', platform: 'android')),
    );
    a.me = Me.fromJson({
      'tenant_id': 't1',
      'tenant_name': 'Mama’s Kitchen',
      'personal': false,
      'roles': ['owner'],
      'permissions': ['money.pay'],
      'auth_method': 'phone',
      'user': {'id': 'u1', 'name': 'Ada Obi', 'email': 'ada@example.com', 'phone': '+2348031230000'},
      'businesses': <Object>[],
    });
    a.state = AuthState.signedIn;
    return a;
  }();
}

http.Response _err(int status, String code, String words, [Map<String, dynamic> more = const {}]) =>
    http.Response(jsonEncode({'error': words, 'code': code, ...more}), status, headers: _json);

Map<String, dynamic> _device(String id, String name, {String device = 'd1', String? used}) => {
  'id': id,
  'device_id': device,
  'name': name,
  'platform': 'android',
  'created_at': '2026-11-20T09:00:00Z',
  'last_used_at': ?used,
};

Map<String, dynamic> _me(List<Map<String, dynamic>> devices, {List<String> proofs = const ['pin', 'code']}) => {
  'devices': devices,
  'one_kobo': 50000000,
  'day_kobo': 100000000,
  'left_today_kobo': 70000000,
  'proofs': proofs,
};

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

  late FakePayKeys fake;
  setUp(() {
    final was = payKeys, wasPasskeys = passkeys;
    fake = FakePayKeys();
    payKeys = fake;
    passkeys = _NoPasskeys();
    addTearDown(() => (payKeys = was, passkeys = wasPasskeys));
  });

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

  Future<List<Object?>> openSheet(WidgetTester t, _Api api, Map<String, dynamic> p, {TkMode mode = TkMode.light}) async {
    final closed = <Object?>[];
    await t.pumpWidget(
      TaskiemApp(
        mode: mode,
        home: _Host((c) => showTkSheet<Payment>(c, (_) => PaymentSheet(auth: api.auth, payment: Payment.fromJson(p))), closed),
      ),
    );
    await settle(t);
    return closed;
  }

  for (final mode in [TkMode.light, TkMode.dark]) {
    testWidgets('this phone has the key: Pay signs the server’s words after the fingerprint (${mode.name})', (t) async {
      phone(t);
      final api = _Api();
      await api.keys.write('paykey:u1', 'k1');
      fake.keys[payKeyAlias('u1')] = 'PUB';
      api.routes['POST /v1/payments/p1/fingerprint'] = (_) => {'challenge': 'Taskiem payment\np1\n4500000\nnonce', 'expires_in': 120, 'limit_kobo': 50000000};
      api.routes['POST /v1/payments/p1/fingerprint/confirm'] = (_) => http.Response(jsonEncode({'payment': payment('p1', status: 'sending')}), 202, headers: _json);
      // The PIN would pay it too: the fingerprint is first all the same.
      api.routes['POST /v1/payments/p1/confirm'] = (_) => _err(403, '', 'confirm with your passkey, or your PIN', {
        'step_up': 'required',
        'methods': ['passkey', 'pin'],
        'pin_limit_kobo': 10000000,
      });
      final closed = await openSheet(t, api, payment('p1'), mode: mode);
      expect(find.text('Pays with your fingerprint'), findsOneWidget);
      expect(find.text('Your PIN'), findsNothing);
      expect(find.text('Needs your passkey'), findsNothing);
      expect(find.text('Use PIN instead'), findsOneWidget);
      expect(find.text('Pay by fingerprint from now on'), findsNothing);
      await snap(t, 'pay-fingerprint-${mode.name}');
      await t.tap(find.text('Pay ₦45,000'));
      await settle(t);
      expect(api.sent('POST', '/v1/payments/p1/fingerprint').single, {'key_id': 'k1'});
      expect(fake.signed, ['Taskiem payment\np1\n4500000\nnonce']);
      expect(api.sent('POST', '/v1/payments/p1/fingerprint/confirm').single, {
        'key_id': 'k1',
        'challenge': 'Taskiem payment\np1\n4500000\nnonce',
        'signature': 'SIG:Taskiem payment\np1\n4500000\nnonce',
      });
      // Only the question with no proof went to confirm: no PIN, no passkey.
      expect(api.sent('POST', '/v1/payments/p1/confirm'), [<String, dynamic>{}]);
      await t.tap(find.text('Done').last);
      await settle(t);
      expect((closed.single! as Payment).status, 'sending');
    });
  }

  testWidgets('over its limit today: on to the PIN at once, said; a payment over ₦500,000 starts at the passkey, said why', (t) async {
    phone(t);
    final api = _Api();
    await api.keys.write('paykey:u1', 'k1');
    fake.keys[payKeyAlias('u1')] = 'PUB';
    api.routes['POST /v1/payments/p2/fingerprint'] =
        (_) => _err(403, 'fingerprint_limit', 'Over your fingerprint’s limit of ₦1,000,000 a day (₦20,000 left today): use your passkey for this one.');
    api.routes['POST /v1/payments/p2/confirm'] = (_) => _err(403, '', 'confirm with your passkey, or your PIN', {
      'step_up': 'required',
      'methods': ['passkey', 'pin'],
      'pin_limit_kobo': 10000000,
    });
    await openSheet(t, api, payment('p2', kobo: 3000000));
    await t.tap(find.text('Pay ₦30,000'));
    await settle(t);
    expect(fake.signed, isEmpty);
    // The PIN's sheet at once, why said under it, no passkey asked for.
    expect(find.text('Your fingerprint can’t pay this one now, so use your PIN.'), findsOneWidget);
    expect(find.text('Enter your PIN'), findsOneWidget);
    expect(find.bySemanticsLabel('Use fingerprint instead'), findsNothing);
    await t.tap(find.bySemanticsLabel('Close'));
    await settle(t);

    // Over ₦500,000: the sheet starts with the passkey, why said.
    passkeys = FakePasskeys();
    final big = _Api();
    await big.keys.write('paykey:u1', 'k1');
    big.routes['POST /v1/payments/p3/confirm'] = (_) => _err(403, '', 'confirm with your passkey', {
      'step_up': 'required',
      'methods': ['passkey'],
      'pin_why': 'pin_limit',
      'pin_words': 'Over your PIN’s limit of ₦100,000 a payment: use your passkey for this one.',
    });
    await t.pumpWidget(const SizedBox());
    await openSheet(t, big, payment('p3', kobo: 60000000));
    expect(find.text('This is above your PIN and fingerprint limits, so it needs your passkey.'), findsOneWidget);
    expect(find.text('Use fingerprint instead'), findsNothing);
    expect(find.text('Pays with your fingerprint'), findsNothing);
    for (final mode in [TkMode.light, TkMode.dark]) {
      await t.pumpWidget(const SizedBox());
      await openSheet(t, big, payment('p3', kobo: 60000000), mode: mode);
      await snap(t, 'pay-passkey-limits-${mode.name}');
    }
  });

  testWidgets('the owner’s OK needed: the fingerprint says no, and the passkey is said why', (t) async {
    phone(t);
    passkeys = FakePasskeys();
    final api = _Api();
    await api.keys.write('paykey:u1', 'k1');
    fake.keys[payKeyAlias('u1')] = 'PUB';
    api.routes['POST /v1/payments/p8/fingerprint'] = (_) => _err(403, 'fingerprint_passkey_only', 'This one needs the owner\'s OK: confirm it with your passkey.');
    api.routes['POST /v1/payments/p8/confirm'] = (_) => _err(403, '', 'confirm with your passkey', {
      'step_up': 'required',
      'methods': ['passkey'],
      'pin_why': 'pin_passkey_only',
      'pin_words': 'This one needs the owner\'s OK: confirm it with your passkey.',
    });
    await openSheet(t, api, payment('p8'));
    expect(find.text('Pays with your fingerprint'), findsOneWidget);
    await t.tap(find.text('Pay ₦45,000'));
    await settle(t);
    expect(find.text('Needs your passkey'), findsOneWidget);
    expect(find.text('This one waits for the owner’s OK, so it needs your passkey.'), findsOneWidget);
    expect((passkeys as FakePasskeys).asked, isEmpty);
  });

  testWidgets('the PIN chosen over the fingerprint and locked: back to the fingerprint, which pays it', (t) async {
    phone(t);
    final api = _Api();
    await api.keys.write('paykey:u1', 'k1');
    fake.keys[payKeyAlias('u1')] = 'PUB';
    api.routes['POST /v1/payments/p9/confirm'] = (r) {
      final b = jsonDecode(r.body) as Map<String, dynamic>;
      if (b['pin'] != null) return _err(403, 'pin_locked', 'Your PIN is locked after too many wrong tries, until 14:05. Use your passkey instead.');
      return _err(403, '', 'confirm with your passkey, or your PIN', {
        'step_up': 'required',
        'methods': ['passkey', 'pin'],
        'pin_limit_kobo': 10000000,
      });
    };
    api.routes['POST /v1/payments/p9/fingerprint'] = (_) => {'challenge': 'words9', 'expires_in': 120, 'limit_kobo': 50000000};
    api.routes['POST /v1/payments/p9/fingerprint/confirm'] = (_) => http.Response(jsonEncode({'payment': payment('p9', status: 'sending')}), 202, headers: _json);
    await openSheet(t, api, payment('p9'));
    await t.tap(find.text('Use PIN instead'));
    await settle(t);
    expect(find.text('Use fingerprint instead'), findsOneWidget);
    await t.tap(find.text('Pay ₦45,000'));
    await settle(t);
    await typePin(t, '4829');
    await settle(t);
    expect(find.text('Your PIN is locked'), findsOneWidget);
    expect(find.text('Pays with your fingerprint'), findsOneWidget);
    expect(find.text('Your PIN'), findsNothing);
    await t.tap(find.text('Pay ₦45,000'));
    await settle(t);
    expect(fake.signed, ['words9']);
    await t.pump(const Duration(seconds: 2));
    await settle(t);
  });

  testWidgets('the same payment again, by fingerprint: said as it opens, and again goes with the signature', (t) async {
    phone(t);
    final api = _Api();
    await api.keys.write('paykey:u1', 'k1');
    fake.keys[payKeyAlias('u1')] = 'PUB';
    api.routes['POST /v1/payments/p10/confirm'] = (r) => (jsonDecode(r.body) as Map)['again'] == true
        ? _err(403, '', 'confirm with your passkey, or your PIN', {
            'step_up': 'required',
            'methods': ['passkey', 'pin'],
            'pin_limit_kobo': 10000000,
          })
        : _err(409, 'pay_again', 'You paid Bayo, rider ₦45,000 in the last day. Pay again?');
    api.routes['POST /v1/payments/p10/fingerprint'] = (_) => {'challenge': 'words10', 'expires_in': 120, 'limit_kobo': 50000000};
    api.routes['POST /v1/payments/p10/fingerprint/confirm'] = (_) => http.Response(jsonEncode({'payment': payment('p10', status: 'sending')}), 202, headers: _json);
    await openSheet(t, api, payment('p10'));
    expect(find.textContaining('You paid Bayo, rider ₦45,000 in the last day. Pay again?'), findsOneWidget);
    await t.tap(find.text('Pay again ₦45,000'));
    await settle(t);
    expect(api.sent('POST', '/v1/payments/p10/fingerprint').single, {'key_id': 'k1', 'again': true});
    expect(api.sent('POST', '/v1/payments/p10/fingerprint/confirm').single['again'], true);
    await t.pump(const Duration(seconds: 2));
    await settle(t);
  });

  testWidgets('the same payment again, by PIN: again goes with the PIN', (t) async {
    phone(t);
    final api = _Api();
    api.routes['POST /v1/payments/p11/confirm'] = (r) {
      final b = jsonDecode(r.body) as Map<String, dynamic>;
      if (b['again'] != true) return _err(409, 'pay_again', 'You paid Bayo, rider ₦45,000 in the last day. Pay again?');
      if (b['pin'] == '4829') return http.Response(jsonEncode({'payment': payment('p11', status: 'sending')}), 202, headers: _json);
      return _err(403, '', 'confirm with your PIN', {
        'step_up': 'required',
        'methods': ['pin'],
        'pin_limit_kobo': 10000000,
      });
    };
    await openSheet(t, api, payment('p11'));
    await t.tap(find.text('Pay again ₦45,000'));
    await settle(t);
    // Said as it opened; Pay again brings the PIN's sheet, and the PIN pays
    // it again.
    expect(find.textContaining('Pay again only if this is a second payment.'), findsOneWidget);
    expect(find.text('Enter your PIN'), findsOneWidget);
    await typePin(t, '4829');
    await settle(t);
    expect(api.sent('POST', '/v1/payments/p11/confirm').last, {'pin': '4829', 'again': true});
    await t.pump(const Duration(seconds: 2));
    await settle(t);
  });

  testWidgets('only a passkey on the account: never asked for it; Set my PIN instead', (t) async {
    phone(t);
    final api = _Api();
    api.routes['GET /v1/me/fingerprint'] = (_) => _me([], proofs: ['passkey']);
    await openSheet(t, api, payment('p5'));
    await t.tap(find.text('Pay by fingerprint from now on'));
    await settle(t);
    expect(find.text('Set your PIN first'), findsOneWidget);
    expect(find.text('Set my PIN'), findsOneWidget);
    expect(find.text('Confirm with my passkey'), findsNothing);
    expect(find.text('Use my passkey instead'), findsNothing);
    await looks(t, 'fingerprint-set-pin-first');
    await t.tap(find.text('Not now'));
    await settle(t);
  });

  testWidgets('no key here: Pay by fingerprint from now on turns it on with the PIN, then Pay uses it', (t) async {
    phone(t);
    final api = _Api();
    api.routes['GET /v1/me/fingerprint'] = (_) => _me([]);
    var tries = 0;
    api.routes['POST /v1/me/fingerprint'] = (r) {
      final b = jsonDecode(r.body) as Map<String, dynamic>;
      if (b['pin'] != '4829') {
        tries++;
        return _err(403, 'proof_needed', 'That PIN is not right. 4 tries left.');
      }
      return http.Response(jsonEncode({'device': _device('k9', 'Tecno Spark 10')}), 201, headers: _json);
    };
    api.routes['POST /v1/payments/p4/fingerprint'] = (_) => {'challenge': 'words', 'expires_in': 120, 'limit_kobo': 50000000};
    api.routes['POST /v1/payments/p4/fingerprint/confirm'] = (_) => http.Response(jsonEncode({'payment': payment('p4', status: 'sending')}), 202, headers: _json);
    await openSheet(t, api, payment('p4'));
    await t.tap(find.text('Pay by fingerprint from now on'));
    await settle(t);
    expect(find.text('Up to ₦500,000 a payment'), findsOneWidget);
    expect(find.text('Send a code to my phone instead'), findsOneWidget);
    await looks(t, 'fingerprint-turn-on');
    final pad = find.descendant(of: find.byKey(const ValueKey('fingerprint-pin')), matching: find.byType(EditableText));
    await t.enterText(pad, '111111');
    await settle(t);
    await t.tap(find.text('Turn it on'));
    await settle(t);
    expect(tries, 1);
    expect(find.text('That PIN is not right. 4 tries left.'), findsOneWidget);
    // Refused: no key is left on the phone the server does not know.
    expect(fake.keys, isEmpty);
    await t.enterText(pad, '4829');
    await settle(t);
    await t.tap(find.text('Turn it on'));
    await settle(t);
    final on = api.sent('POST', '/v1/me/fingerprint').last;
    expect(on['pin'], '4829');
    expect(on['public_key'], 'PUB-taskiem-pay-u1');
    expect((on['device'] as Map)['name'], 'Tecno Spark 10');
    expect(await api.keys.read('paykey:u1'), 'k9');
    expect(find.text('Pays with your fingerprint'), findsOneWidget);
    // The toast ("Fingerprint on: tap Pay") goes before Pay is tapped.
    await t.pump(const Duration(seconds: 5));
    await settle(t);
    await t.tap(find.text('Pay ₦45,000'));
    await settle(t);
    expect(api.sent('POST', '/v1/payments/p4/fingerprint/confirm').single['key_id'], 'k9');
    await t.pump(const Duration(seconds: 5));
    await settle(t);
  });

  testWidgets('a fingerprint added on the phone: the key is gone, said, and off here', (t) async {
    phone(t);
    final api = _Api();
    await api.keys.write('paykey:u1', 'k1');
    api.routes['POST /v1/payments/p5/fingerprint'] = (_) => {'challenge': 'words', 'expires_in': 120, 'limit_kobo': 50000000};
    api.routes['DELETE /v1/me/fingerprint/k1'] = (_) => http.Response('', 204);
    await openSheet(t, api, payment('p5'));
    await t.tap(find.text('Pay ₦45,000'));
    await settle(t);
    expect(find.text('Fingerprint is off'), findsOneWidget);
    expect(await api.keys.read('paykey:u1'), isNull);
    expect(api.sent('DELETE', '/v1/me/fingerprint/k1'), hasLength(1));
  });

  for (final mode in [TkMode.light, TkMode.dark]) {
    testWidgets('Settings › Fingerprint: this phone on, the phones listed, one removed, this one turned off (${mode.name})', (t) async {
      phone(t);
      final api = _Api();
      await api.keys.write('paykey:u1', 'k1');
      fake.keys[payKeyAlias('u1')] = 'PUB';
      var devices = [_device('k1', 'Tecno Spark 10', used: '2026-11-25T08:00:00Z'), _device('k2', 'Ada’s iPhone', device: 'd2')];
      api.routes['GET /v1/me/fingerprint'] = (_) => _me(devices);
      api.routes['DELETE /v1/me/fingerprint/k2'] = (_) {
        devices = devices.where((d) => d['id'] != 'k2').toList();
        return http.Response('', 204);
      };
      api.routes['DELETE /v1/me/fingerprint/k1'] = (_) {
        devices = devices.where((d) => d['id'] != 'k1').toList();
        return http.Response('', 204);
      };
      await t.pumpWidget(TaskiemApp(mode: mode, home: FingerprintScreen(auth: api.auth, now: () => DateTime.utc(2026, 11, 25, 12))));
      await settle(t);
      expect(find.text('On this phone'), findsOneWidget);
      expect(find.text('₦700,000'), findsOneWidget);
      expect(find.textContaining('This phone · turned on'), findsOneWidget);
      expect(find.textContaining('paid today'), findsOneWidget);
      if (mode == TkMode.light) await looks(t, 'fingerprint-settings');
      await snap(t, 'fingerprint-settings-${mode.name}');
      if (mode == TkMode.dark) return;
      await t.tap(find.bySemanticsLabel('Remove Ada’s iPhone'));
      await settle(t);
      await t.tap(find.text('Remove phone'));
      await settle(t);
      expect(api.sent('DELETE', '/v1/me/fingerprint/k2'), hasLength(1));
      expect(find.text('Ada’s iPhone'), findsNothing);
      await t.tap(find.bySemanticsLabel(RegExp('Pay with my fingerprint')).last);
      await settle(t);
      await t.tap(find.text('Turn off'));
      await settle(t);
      expect(api.sent('DELETE', '/v1/me/fingerprint/k1'), hasLength(1));
      expect(await api.keys.read('paykey:u1'), isNull);
      expect(fake.keys, isEmpty);
      expect(find.text('Turn it on'), findsOneWidget);
      await looks(t, 'fingerprint-off');
      await t.pump(const Duration(seconds: 5));
    });
  }

  testWidgets('the turn-on sheet in the dark; large text and what can be pressed, here and in Settings', (t) async {
    phone(t);
    final api = _Api();
    await api.keys.write('paykey:u1', 'k1');
    api.routes['GET /v1/me/fingerprint'] = (_) => _me([_device('k1', 'Tecno Spark 10')], proofs: ['pin', 'code', 'totp']);
    await t.pumpWidget(TaskiemApp(mode: TkMode.dark, home: _Host((c) => turnOnFingerprintSheet(c, api.auth), [])));
    await settle(t);
    await t.tap(find.text('Send a code to my phone instead'));
    await settle(t);
    expect(find.text('Send the code'), findsOneWidget);
    await looks(t, 'fingerprint-turn-on-code');
    await expectPressable(t);
    await expectLargeText(t, TaskiemApp(mode: TkMode.light, home: _Host((c) => turnOnFingerprintSheet(c, api.auth), [])), drive: settle);
    await expectLargeText(t, TaskiemApp(mode: TkMode.dark, home: FingerprintScreen(auth: api.auth)), drive: settle);
  });
}
