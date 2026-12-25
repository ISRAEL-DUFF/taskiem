// Paying by voice (docs/spec/voice.md §38): one sheet with what was heard
// and the PIN pad, opened by itself only where and when it was said; which
// account asked first; an hour, then prepared again; Change fills the
// usual form.

import 'dart:async';
import 'dart:convert';
import 'dart:typed_data';

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:taskiem/api/api.g.dart' show Me;
import 'package:taskiem/api/transport.dart';
import 'package:taskiem/app/auth.dart';
import 'package:taskiem/app/passkey.dart';
import 'package:taskiem/app/session.dart';
import 'package:taskiem/chat/pay_sheet.dart' show PaySheet;
import 'package:taskiem/chat/pin_pad.dart' show PinPadSheet;
import 'package:taskiem/main.dart' show TaskiemApp;
import 'package:taskiem/theme/theme.dart';
import 'package:taskiem/voice/voice_news.dart';
import 'package:taskiem/voice/voice_pay.dart';
import 'package:taskiem/voice/voice_queue.dart';

import 'guidelines.dart';
import 'looks.dart';
import 'passkey_test.dart' show FakePasskeys;
import 'support.dart' show loadFonts, typePin;

const _json = {'content-type': 'application/json; charset=utf-8'};

/// A stand-in server: payments said by voice, by id.
class _Pays {
  final calls = <String>[];
  final bodies = <String, Object?>{};
  final payments = <String, Map<String, dynamic>>{};
  bool pin = true;
  bool offline = false;
  Map<String, dynamic>? answered;

  /// Several answers, one after the other: a map, or a refusal.
  final answers = <Object>[];
  final saved = <Object?>[];
  int paid = 0;

  Map<String, dynamic> add(String id, {int kobo = 200000, String? check, bool ranOut = false, bool first = false}) => payments[id] = {
    'id': id,
    'saved_id': 's1',
    'personal': false,
    'payee': 'Mum',
    'bank_name': 'OPay',
    'account': '••5678',
    'account_name': 'FUNKE ADEBAYO',
    'amount_kobo': kobo,
    'purpose': 'other',
    'purpose_note': '',
    'note': '',
    'first_payment': first,
    'changed_account': false,
    'needs_ok': '',
    'status': 'prepared',
    'started_from': 'voice',
    'prepared_by': 'u1',
    'created_at': '2026-12-24T09:15:00Z',
    'expires_at': '2026-12-24T10:15:00Z',
    if (ranOut) 'ran_out': true,
    'voice': {'command': 'c1', 'heard': 'send ${kobo ~/ 100000}k to mum', 'said_at': '2026-12-24T09:15:00Z', 'check': ?check},
  };

  Object? _answer(http.Request r) {
    final path = r.url.path, at = '${r.method} $path';
    final id = path.startsWith('/v1/payments/') ? path.split('/')[3] : '';
    if (at == 'GET /v1/payments/balance') return {'from': 'Taskiem wallet', 'wallet': true, 'quotes_fee': false, 'available_kobo': 18650000};
    if (at == 'GET /v1/me/passkeys') return {'passkeys': []};
    if (at == 'POST /v1/me/step-up' || path.contains('step-up')) return {'challenge': 'x', 'options': {'challenge': 'x'}};
    if (at == 'POST /v1/payments/$id/confirm') {
      final p = payments[id]!;
      final b = (jsonDecode(r.body) as Map).cast<String, dynamic>();
      if (p['ran_out'] == true) return _err(409, {'error': 'This payment ran out', 'code': 'ran_out'});
      if (b['pin'] == null) {
        return _err(403, {'error': 'Confirm it', 'step_up': 'required', 'methods': ['passkey', if (pin) 'pin'], 'pin_limit_kobo': 10000000, if (!pin) 'pin_why': 'pin_limit'});
      }
      if (b['pin'] != '4829') return _err(403, {'error': 'Wrong PIN: 4 tries left', 'code': 'pin_wrong', 'step_up': 'required', 'methods': ['pin']});
      paid++;
      p['status'] = 'sending';
      return {'payment': p};
    }
    if (at == 'POST /v1/payments/$id/again') {
      payments[id]!['status'] = 'cancelled';
      return http.Response(jsonEncode({'payment': add('p2')}), 201, headers: _json);
    }
    if (at == 'POST /v1/payments/$id/cancel') return {'payment': payments[id]!..['status'] = 'cancelled'};
    if (at == 'GET /v1/payments/$id' && payments[id] != null) return {'payment': payments[id]};
    if (at == 'POST /v1/voice/commands/c1/answer') {
      bodies[at] = jsonDecode(r.body);
      return answers.isEmpty ? answered : answers.removeAt(0);
    }
    if (at == 'GET /v1/payments/banks') {
      return {
        'from': 'Taskiem wallet',
        'banks': [
          for (final b in ['Access Bank', 'Wema Bank']) {'code': b, 'name': b, 'likely': b == 'Access Bank'},
        ],
      };
    }
    if (at == 'POST /v1/saved') {
      final b = (jsonDecode(r.body) as Map).cast<String, dynamic>();
      saved.add(b);
      if (b['name'] == 'taken') return _err(409, {'error': 'Taken', 'name_taken': true});
      return http.Response(
        jsonEncode({
          'saved': {'id': 's9', 'kind': 'bank_account', 'name': b['name'], 'title': b['title'], 'hint': 'Access Bank ••6784', 'owner': 'business', 'details': {}, 'to_change': true, 'check': {'state': 'ok'}, 'created_at': '2026-12-24T09:16:00Z', 'updated_at': '2026-12-24T09:16:00Z'},
        }),
        201,
        headers: _json,
      );
    }
    if (at == 'GET /v1/saved') {
      return {
        'limit': 100,
        'saved': [
          {'id': 's1', 'kind': 'bank_account', 'name': 'mum', 'title': 'Mum', 'hint': 'OPay ••5678', 'owner': 'business', 'details': {}, 'to_change': true, 'check': {'state': 'ok'}, 'created_at': '2026-12-01T09:00:00Z', 'updated_at': '2026-12-01T09:00:00Z'},
        ],
      };
    }
    if (at == 'GET /v1/chat/actions') {
      return {
        'topics': [
          {
            'id': 'pay',
            'name': 'Pay', 'color': 'green',
            'icon': 'money',
            'actions': [
              {
                'id': 'pay.person',
                'title': 'Pay someone',
                'line': '',
                'icon': 'money',
                'does': 'asks',
                'opens': 'form',
                'tool': 'pay',
                'confirm': 'passkey',
                'fields': [
                  {'key': 'who', 'label': 'Who are you paying?', 'kind': 'payee'},
                  {'key': 'amount', 'label': 'How much?', 'kind': 'money'},
                ],
              },
            ],
          },
        ],
      };
    }
    return null;
  }

  http.Response _err(int status, Object body) => http.Response(jsonEncode(body), status, headers: _json);

  Auth auth({List<String> can = const ['money.pay']}) {
    final a = Auth(
      transport: Transport(
        base: 'http://localhost',
        token: 'tok',
        client: MockClient((r) async {
          calls.add('${r.method} ${r.url.path}');
          final out = _answer(r);
          if (out is http.Response) return out;
          if (out == null) return _err(404, {'error': 'not here'});
          return http.Response(jsonEncode(out), 200, headers: _json);
        }),
      ),
      store: SessionStore(MemoryKeyStore(), describe: () async => (name: 'Test phone', platform: 'android')),
    );
    a.me = Me.fromJson({
      'tenant_id': 't1',
      'tenant_name': 'Mama’s Kitchen',
      'personal': false,
      'roles': ['owner'],
      'permissions': can,
      'auth_method': 'phone',
      'user': {'id': 'u1', 'name': 'Ada Obi', 'email': 'ada@example.com', 'phone': '+2348031230000'},
      'businesses': <Object>[],
    });
    a.state = AuthState.signedIn;
    return a;
  }
}

VoiceCommand _ready([String made = 'p1', Map<String, dynamic> more = const {}]) => VoiceCommand({
  'id': 'c1',
  'said_at': '2026-12-24T09:15:00Z',
  'state': 'ready_to_pay',
  'action': 'pay.person',
  'made_kind': 'payment',
  'made_id': made,
  'words': 'send 2k to mum',
  'line': '₦2,000 to Mum',
  ...more,
});

VoiceCommand _which() => VoiceCommand({
  'id': 'c1',
  'said_at': '2026-12-24T09:15:00Z',
  'state': 'unsorted',
  'action': 'pay.person',
  'words': 'send 2k to mum',
  'ask': 'chat',
  'question': 'Which account for @mum?',
  'amount_kobo': 200000,
  'choices': [
    {'label': 'Opay: OPay ••5678', 'value': 't:1'},
    {'label': 'Access: Access Bank ••2222', 'value': 't:2'},
    {'label': 'Continue in chat', 'value': 'continue'},
  ],
});

/// A payment said that still needs one thing.
VoiceCommand _needs(Map<String, dynamic> ask, {List<String> choices = const [], String words = 'send 3k to 0123456784'}) => VoiceCommand({
  'id': 'c1',
  'said_at': '2026-12-24T09:15:00Z',
  'state': 'unsorted',
  'action': ask['category'] == null ? 'pay.account' : 'bills.buy',
  'words': words,
  'ask': 'pick',
  'question': 'Which bank is 0123 456 784 with?',
  'pay_ask': ask,
  'choices': [
    for (final c in choices) {'label': c, 'value': c.replaceAll(RegExp('[₦,]'), '')},
    {'label': 'Continue in chat', 'value': 'continue'},
  ],
});

void main() {
  setUpAll(loadFonts);
  setUp(() => passkeys = FakePasskeys());

  Future<void> settle(WidgetTester t) async {
    for (var i = 0; i < 10; i++) {
      await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 20)));
      await t.pump(const Duration(milliseconds: 100));
    }
  }

  Future<List<String>> open(WidgetTester t, Auth auth, VoiceCommand c) async {
    t.view.physicalSize = const Size(360, 800);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
    late BuildContext page;
    final paths = <String>[];
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: Builder(builder: (context) => ColoredBox(color: TkTheme.tokens(page = context).bg))));
    unawaited(openVoicePay(page, auth, c, onOpenPath: paths.add));
    await settle(t);
    return paths;
  }

  testWidgets('one sheet: the amount, their bank’s name, the words heard; the PIN pays', (t) async {
    final s = _Pays()..add('p1');
    await open(t, s.auth(), _ready());
    expect(find.text('Send to Mum'), findsOneWidget);
    expect(find.text('From your wallet · ₦186,500'), findsOneWidget);
    expect(find.text('₦2,000'), findsOneWidget);
    expect(find.text('FUNKE ADEBAYO'), findsOneWidget);
    expect(find.text('Mum · OPay · ••5678'), findsOneWidget);
    expect(find.text('Heard: “send 2k to mum”'), findsOneWidget);
    // Opened, and nothing paid.
    expect(s.paid, 0);
    await expectPressable(t);
    await looks(t, 'voice-pay');
    // A wrong PIN keeps the sheet, with the tries left.
    await typePin(t, '1111');
    await settle(t);
    expect(find.text('Wrong PIN: 4 tries left'), findsOneWidget);
    await typePin(t, '4829');
    await settle(t);
    expect(s.paid, 1);
    expect(find.byType(PinPadSheet), findsNothing);
    expect(find.text('₦2,000 to Mum. Sent to the bank'), findsOneWidget);
    await t.pump(const Duration(seconds: 7));
  });

  testWidgets('put away: nothing is sent; far over the usual said first', (t) async {
    final s = _Pays()..add('p1', kobo: 2000000, check: 'Much more than you usually send. Check the amount.');
    await open(t, s.auth(), _ready());
    expect(find.text('Much more than you usually send. Check the amount.'), findsOneWidget);
    await looks(t, 'voice-pay-much-more');
    await t.tap(find.bySemanticsLabel('Close').first);
    await settle(t);
    expect(find.byType(PinPadSheet), findsNothing);
    expect(s.paid, 0);
    expect(s.calls.where((c) => c.endsWith('/cancel')), isEmpty);
  });

  testWidgets('over the PIN’s limit: the same sheet with the passkey', (t) async {
    final s = _Pays()
      ..pin = false
      ..add('p1', kobo: 20000000);
    await open(t, s.auth(), _ready());
    expect(find.byType(PinPadSheet), findsNothing);
    expect(find.text('Heard: “send 200k to mum”'), findsOneWidget);
    expect(find.text('Pay with passkey'), findsOneWidget);
    expect(find.text('This is above your PIN’s limit, so it needs your passkey.'), findsOneWidget);
  });

  testWidgets('its hour up: nothing to confirm; prepared again, then the sheet', (t) async {
    final s = _Pays()..add('p1', ranOut: true);
    await open(t, s.auth(), _ready('p1', {'payment': {'ran_out': true}}));
    expect(find.text('This payment ran out'), findsOneWidget);
    expect(find.byType(PinPadSheet), findsNothing);
    await looks(t, 'voice-pay-ran-out');
    await t.tap(find.text('Prepare it again'));
    await settle(t);
    expect(s.calls, contains('POST /v1/payments/p1/again'));
    expect(find.text('Send to Mum'), findsOneWidget);
    await typePin(t, '4829');
    await settle(t);
    expect(s.payments['p2']!['status'], 'sending');
    await t.pump(const Duration(seconds: 7));
  });

  testWidgets('it runs out while the sheet is open: said, never paid', (t) async {
    final s = _Pays()..add('p1');
    await open(t, s.auth(), _ready());
    s.payments['p1']!['ran_out'] = true;
    await typePin(t, '4829');
    await settle(t);
    expect(s.paid, 0);
    expect(find.text('This payment ran out'), findsOneWidget);
  });

  testWidgets('two accounts: asked which, a tap, then the sheet', (t) async {
    final s = _Pays()
      ..add('p1')
      ..answered = _ready().j;
    await open(t, s.auth(), _which());
    expect(find.text('Which account for @mum?'), findsOneWidget);
    expect(find.text('Opay'), findsOneWidget);
    expect(find.text('OPay ••5678'), findsOneWidget);
    expect(find.text('Say which one'), findsOneWidget);
    expect(find.text('Sending ₦2,000.'), findsOneWidget);
    expect(find.text('Continue in chat'), findsNothing);
    await looks(t, 'voice-pay-which');
    await t.tap(find.text('Opay'));
    await settle(t);
    expect(s.calls, contains('POST /v1/voice/commands/c1/answer'));
    expect(find.text('Send to Mum'), findsOneWidget);
  });

  testWidgets('airtime with no amount: the usual ones, or another typed', (t) async {
    final ask = _needs({'need': 'amount', 'category': 'airtime', 'number': '08031234567', 'network': 'MTN'}, choices: ['₦100', '₦200', '₦500', '₦1,000', '₦2,000'], words: 'recharge this MTN phone number 08031234567');
    final s = _Pays()
      ..add('p1')
      ..answers.addAll([ask.j, _ready().j]);
    await open(t, s.auth(), ask);
    expect(find.text('How much airtime?'), findsOneWidget);
    expect(find.text('From your wallet · ₦186,500'), findsOneWidget);
    expect(find.text('0803 123 4567'), findsOneWidget);
    expect(find.text('Say the amount'), findsOneWidget);
    expect(find.text('Continue in chat'), findsNothing);
    await expectPressable(t);
    await looks(t, 'voice-pay-how-much');
    await t.tap(find.text('₦1,000'));
    await settle(t);
    expect(s.bodies.values.last, {'value': '1000'});
    await t.tap(find.text('Another amount'));
    await settle(t);
    await looks(t, 'voice-pay-another-amount');
    await t.tap(find.text('Continue'));
    await settle(t);
    expect(find.text('Type how much, like 500.'), findsOneWidget);
    await t.enterText(find.byType(EditableText), '750');
    await t.tap(find.text('Continue'));
    await settle(t);
    expect(s.bodies.values.last, {'words': '750'});
    expect(find.text('Send to Mum'), findsOneWidget);
  });

  testWidgets('no bank said: the ones the number fits, or another', (t) async {
    final ask = _needs({'need': 'bank', 'amount_kobo': 300000, 'number': '0123456784'}, choices: ['Access Bank', 'First Bank', 'UBA']);
    final s = _Pays()
      ..add('p1')
      ..answers.addAll([ask.j, _ready().j]);
    await open(t, s.auth(), ask);
    expect(find.text('Which bank?'), findsOneWidget);
    expect(find.text('₦3,000 to 0123 456 784'), findsOneWidget);
    expect(find.text('These banks fit the number.'), findsOneWidget);
    await expectPressable(t);
    await looks(t, 'voice-pay-bank');
    await t.tap(find.text('UBA'));
    await settle(t);
    expect(s.bodies.values.last, {'value': 'UBA'});
    await t.tap(find.text('Another bank'));
    await settle(t);
    await t.tap(find.text('Wema Bank').last);
    await settle(t);
    expect(s.bodies.values.last, {'words': 'Wema Bank'});
    expect(find.text('Send to Mum'), findsOneWidget);
  });

  testWidgets('a digit missing, then one misheard: the number put right', (t) async {
    final s = _Pays()
      ..add('p1')
      ..answers.addAll([
        _needs({'need': 'number', 'why': 'bank', 'amount_kobo': 300000, 'number': '0123456789', 'bank': 'Access Bank'}, words: 'send 3k to 0123456789 Access Bank').j,
        http.Response(jsonEncode({'error': 'That is not an account number.'}), 400, headers: _json),
        _ready().j,
      ]);
    await open(t, s.auth(), _needs({'need': 'number', 'why': 'digits', 'amount_kobo': 300000, 'number': '012345678', 'bank': 'Access Bank'}, words: 'send 3k to 012345678 Access Bank'));
    expect(find.text('A digit is missing'), findsOneWidget);
    expect(find.text('₦3,000 · Access Bank'), findsOneWidget);
    expect(find.text('I heard 9 digits. Account numbers have 10.'), findsOneWidget);
    expect(find.text('0123 456 78'), findsOneWidget);
    await expectPressable(t);
    await looks(t, 'voice-pay-digit-missing');
    // Still nine: said here, nothing sent.
    await t.tap(find.text('Check the number'));
    await settle(t);
    expect(find.text('That is 9 digits. Account numbers have 10.'), findsOneWidget);
    expect(s.bodies, isEmpty);
    await t.enterText(find.byType(EditableText), '0123 456 789');
    await t.tap(find.text('Check the number').last);
    await settle(t);
    expect(s.bodies.values.last, {'words': '0123456789'});
    expect(find.text('This is not an Access Bank number. One digit may be wrong.'), findsOneWidget);
    await looks(t, 'voice-pay-check-number');
    // Refused as no answer: asked again, with why.
    await t.tap(find.text('Check the number').last);
    await settle(t);
    expect(find.text('That is not an account number.'), findsOneWidget);
    expect(find.text('This is not an Access Bank number. One digit may be wrong.'), findsOneWidget);
    await t.enterText(find.byType(EditableText), '0123456784');
    await t.tap(find.text('Check the number').last);
    await settle(t);
    expect(find.text('Send to Mum'), findsOneWidget);
  });

  testWidgets('a phone number not whole, an amount refused: asked again with why; then said it ended', (t) async {
    const why = 'That is not a phone number: one has 11 digits, like 0803 123 4567.';
    const short = 'Only ₦300 is available: this needs ₦50,000.';
    Map<String, dynamic> airtime(Map<String, dynamic> over) => _needs({'category': 'airtime', 'network': 'MTN', ...over}, words: 'buy MTN airtime for 0803123456').j;
    final s = _Pays()
      ..add('p1')
      ..answers.addAll([
        airtime({'need': 'amount', 'number': '08031234567', 'problem': short}),
        {'id': 'c1', 'said_at': '2026-12-24T09:15:00Z', 'state': 'answered', 'action': 'bills.buy', 'words': 'x', 'line': 'Not prepared: MTN did not answer.'},
      ]);
    await open(t, s.auth(), VoiceCommand(airtime({'need': 'number', 'number': '0803123456', 'problem': why})));
    expect(find.text('Check the phone number'), findsOneWidget);
    expect(find.text('Phone number'), findsOneWidget);
    expect(find.text(why), findsOneWidget);
    await expectPressable(t);
    await looks(t, 'voice-pay-phone-number');
    await t.tap(find.text('Check the number'));
    await settle(t);
    expect(find.text('That is 10 digits. Phone numbers have 11.'), findsOneWidget);
    expect(s.bodies, isEmpty);
    await t.enterText(find.byType(EditableText), '0803 123 4567');
    await t.tap(find.text('Check the number'));
    await settle(t);
    expect(s.bodies.values.last, {'words': '08031234567'});
    expect(find.text(short), findsOneWidget);
    await t.enterText(find.byType(EditableText), '100');
    await t.tap(find.text('Continue'));
    await settle(t);
    expect(find.text('Not prepared: MTN did not answer.'), findsOneWidget);
    await t.pump(const Duration(seconds: 7));
  });

  testWidgets('an account number said: in full over the PIN; once paid, kept by a name', (t) async {
    final s = _Pays();
    final p = s.add('p1', kobo: 300000, first: true)
      ..['saved_id'] = null
      ..['payee'] = 'BAYO RICE MILLS'
      ..['account_name'] = 'BAYO RICE MILLS'
      ..['bank_name'] = 'Access Bank'
      ..['account'] = '••6784';
    p['voice'] = {'command': 'c1', 'heard': 'send 3k to 0123456784 Access Bank', 'said_at': '2026-12-24T09:15:00Z', 'account': '0123456784', 'save_as': 'bayo'};
    await open(t, s.auth(), _ready());
    expect(find.text('Send to Bayo Rice Mills'), findsOneWidget);
    expect(find.text('0123 456 784'), findsOneWidget);
    expect(find.text('First payment to this account. Check the name and number.'), findsOneWidget);
    await looks(t, 'voice-pay-account');
    await typePin(t, '4829');
    await settle(t);
    expect(s.paid, 1);
    expect(find.text('Save this account?'), findsOneWidget);
    expect(find.text('₦3,000 sent to Bayo Rice Mills'), findsOneWidget);
    expect(find.text('Next time, say “send 3k to Bayo”.'), findsOneWidget);
    await expectPressable(t);
    await looks(t, 'voice-pay-save');
    await t.enterText(find.byType(EditableText), '@taken');
    await t.tap(find.text('Save'));
    await settle(t);
    expect(find.text('That name is taken: choose another.'), findsOneWidget);
    await t.enterText(find.byType(EditableText), '@bayo');
    await t.tap(find.text('Save'));
    await settle(t);
    final b = s.saved.last! as Map;
    expect([b['kind'], b['name'], b['title'], b['bank_name'], b['account_number']], ['bank_account', 'bayo', 'Bayo Rice Mills', 'Access Bank', '0123456784']);
    expect(find.text('Saved as @bayo'), findsOneWidget);
    await t.pump(const Duration(seconds: 7));
  });

  testWidgets('Change: the usual form, filled in; the one said waits until it is sent', (t) async {
    final s = _Pays()..add('p1');
    await open(t, s.auth(), _ready());
    await t.tap(find.text('Change'));
    await settle(t);
    expect(find.byType(PaySheet), findsOneWidget);
    expect(find.text('2,000'), findsOneWidget);
    expect(s.payments['p1']!['status'], 'prepared');
  });

  testWidgets('opens by itself only where and when it was said', (t) async {
    final s = _Pays();
    var now = DateTime(2026, 12, 24, 10, 15);
    final q = VoiceQueue(s.auth(), now: () => now, retries: const [Duration(hours: 1)], retryEvery: const Duration(hours: 1));
    late BuildContext page;
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: Builder(builder: (context) => ColoredBox(color: TkTheme.tokens(page = context).bg))));
    await t.runAsync(() => q.add(Uint8List.fromList([1, 2, 3]), where: 'chats', seconds: 2));
    final c = VoiceCommand({..._ready().j, 'id': q.waiting.single.id});
    expect(voicePayNow(page, q, c, 'chats'), isTrue);
    // Another tab, talking again, or more than half a minute later.
    expect(voicePayNow(page, q, c, 'wallet'), isFalse);
    q.micInUse++;
    expect(voicePayNow(page, q, c, 'chats'), isFalse);
    q.micInUse--;
    now = now.add(const Duration(seconds: 31));
    expect(voicePayNow(page, q, c, 'chats'), isFalse);
    now = now.subtract(const Duration(seconds: 20));
    expect(voicePayNow(page, q, c, 'chats'), isTrue);
    // One of several things said, or another person's.
    expect(voicePayNow(page, q, VoiceCommand({...c.j, 'parts': 2}), 'chats'), isFalse);
    expect(voicePayNow(page, q, VoiceCommand({...c.j, 'can_sort': false}), 'chats'), isFalse);
    // The app left meanwhile.
    q.foreground(false);
    expect(voicePayNow(page, q, c, 'chats'), isFalse);
    // Who may not pay never sees the sheet.
    expect(voicePayOpens(s.auth(can: const ['table.read']), c), isFalse);
    q.dispose();
  });

  testWidgets('taken, it draws no line; not taken, Pay leads to the same sheet', (t) async {
    final s = _Pays()..add('p1');
    final auth = s.auth();
    final q = VoiceQueue(auth);
    var take = true;
    await t.pumpWidget(
      TaskiemApp(
        mode: TkMode.light,
        home: Builder(
          builder: (context) => Align(
            alignment: Alignment.bottomCenter,
            child: VoiceNewsLines(queue: q, taken: (_) => take, onAction: (n) => unawaited(voiceNewsAction(context, q, n))),
          ),
        ),
      ),
    );
    final news = (command: _ready(), text: 'Ready to pay ₦2,000 to Mum', action: 'Pay');
    q.news.add(news);
    await settle(t);
    expect(find.text('Pay'), findsNothing);
    take = false;
    q.news.add(news);
    await settle(t);
    await t.tap(find.text('Pay'));
    await settle(t);
    expect(find.text('Heard: “send 2k to mum”'), findsOneWidget);
    await t.pump(const Duration(seconds: 6));
    q.dispose();
  });
}
