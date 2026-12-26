// Staging's test mode for phone codes (TASKIEM_PHONE_CODES_TO_CHAT=staging,
// docs/messages.md; screens/test_code.dart): a code the server answers
// (`sent_via: test`, `test_code`) is shown on the code screen in a "Test
// mode" callout with Fill in; a code put in the Taskiem chat
// (`sent_via: taskiem_chat`) is said to be there; "Send by SMS instead" is
// not offered. The way in, Change number, the PIN, deleting the account,
// and the code's message in the Taskiem chat; light and dark.

import 'dart:convert';

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:taskiem/api/api.g.dart' show Me;
import 'package:taskiem/app/auth.dart';
import 'package:taskiem/app/phone.dart';
import 'package:taskiem/app/session.dart';
import 'package:taskiem/api/transport.dart';
import 'package:taskiem/chat/chats.dart';
import 'package:taskiem/chat/taskiem.dart';
import 'package:taskiem/main.dart';
import 'package:taskiem/screens/test_code.dart';
import 'package:taskiem/screens/welcome.dart';
import 'package:taskiem/screens/you.dart' show ChangeNumberScreen;
import 'package:taskiem/screens/you_account.dart';
import 'package:taskiem/screens/you_pin.dart';
import 'package:taskiem/theme/theme.dart';

import 'auth_test.dart' show FakeServer;
import 'guidelines.dart';
import 'my_chats_test.dart' show answer, at, drain, phone, press, settle, typeIn;
import 'support.dart';
import 'you_stage3_test.dart' show you;

http.Response _json(Object body, [int status = 200]) => http.Response(jsonEncode(body), status, headers: {'content-type': 'application/json; charset=utf-8'});

const _chatWords = 'We sent your code to your Taskiem chat. Open it on a phone or computer where you’re signed in.';

Map<String, dynamic> _personal() => {
  'tenant_id': null,
  'personal': true,
  'roles': <String>[],
  'permissions': <String>[],
  'auth_method': 'phone',
  'user': {'id': 'u1', 'name': 'Tolu Ade', 'email': 'p@phone.taskiem.invalid', 'email_placeholder': true, 'phone': '+2348031230000'},
  'businesses': <Object>[],
  'second_proof': {'required': false, 'device_proved': true, 'ways': {'passkey': false, 'email': false, 'password': true}},
  'factors': {'passkey': false, 'totp': false, 'password': false},
};

Auth _welcomeAuth(FakeServer server) => Auth(
  transport: Transport(base: 'http://localhost', client: server.client()),
  store: SessionStore(MemoryKeyStore(), describe: () async => (name: 'Tolu’s Tecno', platform: 'android')),
)..state = AuthState.signedOut;

/// The way in up to its code step, the start answering [start].
Future<FakeServer> _toCode(WidgetTester t, Map<String, dynamic> start, {TkMode mode = TkMode.light}) async {
  final server = FakeServer();
  server.answers['POST /v1/auth/phone/start'] = () => _json(start, 202);
  server.answers['POST /v1/auth/phone/verify'] = () => _json({'status': 'new', 'ticket': 'tk-1', 'expires_in': 900});
  await t.pumpWidget(TaskiemApp(mode: mode, auth: _welcomeAuth(server)));
  await settle(t);
  await typeIn(t, find.byKey(const ValueKey('phone')), '0803 123 0000');
  await press(t, find.text('Continue').last);
  return server;
}

void main() {
  setUpAll(loadFonts);

  test('where a code went, in words', () {
    expect(sentWords('taskiem_chat', '+2348031234567'), _chatWords);
    expect(sentWords('test', '+2348031234567'), 'We didn’t text +234 803 123 4567: this is a test server.');
    expect(sentWords('whatsapp', '+2348031234567'), 'We sent a 6-digit code to WhatsApp on +234 803 123 4567.');
    expect(sentToWords('taskiem_chat', '+234 803'), 'Sent to your Taskiem chat');
    expect(sentToWords('test', '+234 803'), 'Test mode: nothing sent to +234 803');
    expect(sentToWords('sms', '+234 803'), 'Sent to +234 803 by SMS');
    expect(sentToWords(null, '+234 803'), 'Sent to +234 803 on WhatsApp');
    expect(testModeVia('test') && testModeVia('taskiem_chat') && !testModeVia('sms') && !testModeVia(null), isTrue);
  });

  for (final mode in TkMode.values) {
    testWidgets('the way in, test mode: the code in a callout, Fill in, ${mode.name}', (t) async {
      phone(t, 844);
      final server = await _toCode(t, {'sent_via': 'test', 'test_code': '482913', 'expires_in': 600}, mode: mode);
      expect(find.byType(WelcomeScreen), findsOneWidget);
      expect(find.text('Test mode: your code is 482913'), findsOneWidget);
      expect(find.text('We didn’t text +234 803 123 0000: this is a test server.'), findsOneWidget);
      expect(find.text('Send by SMS instead'), findsNothing, reason: 'no SMS is sent in the test mode');
      await snap(t, 'code-welcome-test-${mode.name}');
      await press(t, find.bySemanticsLabel('Fill in the code').last);
      await press(t, find.text('Continue').last);
      expect(server.calls.lastWhere((c) => c.path == '/v1/auth/phone/verify').body!['code'], '482913');
      expect(find.text('Make your account'), findsOneWidget);
    });

    testWidgets('the way in, test mode: sent to the Taskiem chat, ${mode.name}', (t) async {
      phone(t, 844);
      await _toCode(t, {'sent_via': 'taskiem_chat', 'expires_in': 600}, mode: mode);
      expect(find.text(_chatWords), findsOneWidget);
      expect(find.byType(TestCodeCallout), findsNothing, reason: 'no code in the answer');
      expect(find.text('Send by SMS instead'), findsNothing);
      await snap(t, 'code-welcome-chat-${mode.name}');
    });

    testWidgets('Change number, test mode: both codes in callouts, each filled in, ${mode.name}', (t) async {
      phone(t, 1000);
      final api = you();
      api.routes['GET /v1/me'] = (_) => _personal();
      api.routes['POST /v1/me/phone/start'] = (r) => answer({
        'sent_via': 'test', 'test_code': '111222', 'expires_in': 600, 'needs_old_code': true,
        if ((api.body(r))['confirm_old'] == true) ...{'old_sent_via': 'test', 'old_test_code': '333444'},
      }, 202);
      api.routes['POST /v1/me/phone/verify'] = (_) => {'phone': '+2348031239999'};
      final a = api.auth();
      a.me = Me.fromJson(_personal());
      await t.pumpWidget(TaskiemApp(mode: mode, home: ChangeNumberScreen(auth: a)));
      await settle(t);
      await typeIn(t, find.byKey(const ValueKey('new-phone')), '0803 123 9999');
      await press(t, find.text('Send a code').last);
      await press(t, find.text('Yes, send it a code').last);
      expect(find.text('Test mode: your code for your new number is 111222'), findsOneWidget);
      expect(find.text('Test mode: your code for your old number is 333444'), findsOneWidget);
      expect(find.text('Send by SMS instead'), findsNothing);
      await snap(t, 'code-change-test-${mode.name}');
      await press(t, find.bySemanticsLabel('Fill in the code for your new number').last);
      await press(t, find.bySemanticsLabel('Fill in the code for your old number').last);
      await press(t, find.text('Confirm the new number').last);
      expect(api.body(api.sent('POST', '/v1/me/phone/verify').last), {'code': '111222', 'old_code': '333444', 'phone': '+2348031239999'});
      await drain(t);
    });
  }

  testWidgets('Change number, test mode: both codes in the Taskiem chat', (t) async {
    phone(t, 1000);
    final api = you();
    api.routes['POST /v1/me/phone/start'] = (_) => answer({'sent_via': 'taskiem_chat', 'old_sent_via': 'taskiem_chat', 'expires_in': 600, 'needs_old_code': true}, 202);
    final a = api.auth();
    a.me = Me.fromJson(_personal());
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: ChangeNumberScreen(auth: a)));
    await settle(t);
    await typeIn(t, find.byKey(const ValueKey('new-phone')), '0803 123 9999');
    await press(t, find.text('Send a code').last);
    await press(t, find.text('Yes, send it a code').last);
    expect(find.text('$_chatWords The code for your old number is there too.'), findsOneWidget);
    expect(find.byType(TestCodeCallout), findsNothing);
    await snap(t, 'code-change-chat-light');
    await drain(t);
  });

  for (final mode in TkMode.values) {
    testWidgets('the PIN, test mode: the code in a callout; and in the Taskiem chat, ${mode.name}', (t) async {
      phone(t, 1000);
      final api = you();
      api.routes['GET /v1/me/pin'] = (_) => {'set': false, 'digits': 4, 'ways': ['code'], 'code_to': '+234••••••0000'};
      var via = 'test';
      api.routes['POST /v1/me/pin/code'] = (_) => answer({'sent_via': via, if (via == 'test') 'test_code': '565758', 'expires_in': 600, 'code_to': '+234••••••0000'}, 202);
      api.routes['PUT /v1/me/pin'] = (_) => {'set': true, 'digits': 4, 'ways': ['code'], 'set_at': at.toIso8601String()};
      final a = api.auth();
      a.me = Me.fromJson(_personal());
      await t.pumpWidget(TaskiemApp(mode: mode, home: PinScreen(auth: a, now: () => at)));
      await settle(t);
      await typeIn(t, find.byKey(const ValueKey('pin-new')), '4027');
      await typeIn(t, find.byKey(const ValueKey('pin-again')), '4027');
      await press(t, find.bySemanticsLabel('Send me a code').last);
      expect(find.text('Test mode: your code is 565758'), findsOneWidget);
      expect(find.textContaining('Test mode: nothing sent to +234••••••0000'), findsOneWidget);
      await snap(t, 'code-pin-test-${mode.name}');
      await press(t, find.bySemanticsLabel('Fill in the code').last);
      expect(t.widget<EditableText>(find.descendant(of: find.byKey(const ValueKey('pin-code')), matching: find.byType(EditableText)).first).controller.text, '565758');

      via = 'taskiem_chat';
      await press(t, find.text('Send the code again').last);
      expect(find.byType(TestCodeCallout), findsNothing);
      expect(find.textContaining('Sent to your Taskiem chat. It works for 10 minutes'), findsOneWidget);
      await snap(t, 'code-pin-chat-${mode.name}');
      await drain(t);
    });

    testWidgets('deleting the account, test mode: the code in a callout, ${mode.name}', (t) async {
      phone(t, 1000);
      final api = you();
      api.routes['POST /v1/me/delete/start'] = (_) => answer({'sent_via': 'test', 'test_code': '717273', 'expires_in': 600}, 202);
      await t.pumpWidget(TaskiemApp(mode: mode, home: DeleteAccountScreen(auth: api.auth())));
      await settle(t);
      await press(t, find.textContaining('Send a code to').last);
      expect(find.text('Test mode: your code is 717273'), findsOneWidget);
      expect(find.textContaining('Test mode: nothing sent to'), findsOneWidget);
      expect(find.text('Send by SMS instead'), findsNothing);
      await snap(t, 'code-delete-test-${mode.name}');
      await press(t, find.bySemanticsLabel('Fill in the code').last);
      expect(t.widget<EditableText>(find.descendant(of: find.byKey(const ValueKey('delete-code')), matching: find.byType(EditableText)).first).controller.text, '717273');
      await drain(t);
    });

    testWidgets('the code\'s message in the Taskiem chat, ${mode.name}', (t) async {
      phone(t, 844);
      final f = Fixture('chat-taskiem');
      const words = 'Your Taskiem code is 482913. It expires in 10 minutes. Never share it with anyone. (Test mode: codes come here instead of by SMS.)';
      final msg = {'id': '01a1cac4-716c-71f8-82c9-043b2529bd99', 'channel': 'web', 'inbound': false, 'kind': 'text', 'text': words, 'created_at': f.at.toIso8601String()};
      final chats = ChatsData(
        f.auth(also: (req) async {
          if (req.method == 'GET' && req.url.path == '/v1/taskiem-chat') {
            final all = [...(f.json('/v1/taskiem-chat')['messages'] as List), if (!req.url.queryParameters.containsKey('after')) msg];
            return _json({'messages': req.url.queryParameters.containsKey('after') ? <Object>[] : all});
          }
          // The chat's own alerts would stand over the thread in the picture.
          if (req.url.path == '/v1/chat-alerts') return _json({'alerts': <Object>[]});
          return null;
        }),
        now: () => f.at,
      )..load();
      await t.pumpWidget(TaskiemApp(mode: mode, home: TaskiemScreen(data: TaskiemData(chats, follow: false))));
      for (var i = 0; i < 8; i++) {
        await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 40)));
        await t.pump();
      }
      await t.pumpAndSettle();
      await snap(t, 'code-taskiem-chat-${mode.name}');
      expect(find.textContaining('Your Taskiem code is 482913.', findRichText: true), findsOneWidget);
      await drain(t);
    });
  }

  testWidgets('the test mode callout: large text cuts nothing off, Fill in is labelled and big enough', (t) async {
    await expectLargeText(
      t,
      TaskiemApp(mode: TkMode.dark, home: TkPageBox(child: TestCodeCallout(code: '482913', onFill: () {}))),
    );
    await expectLargeText(
      t,
      TaskiemApp(mode: TkMode.light, home: TkPageBox(child: TestCodeCallout(code: '482913', which: 'for your old number', onFill: () {}))),
    );
  });

  testWidgets('the way in with the callout, at large text', (t) async {
    final server = FakeServer();
    server.answers['POST /v1/auth/phone/start'] = () => _json({'sent_via': 'test', 'test_code': '482913', 'expires_in': 600}, 202);
    await expectLargeText(t, TaskiemApp(mode: TkMode.light, auth: _welcomeAuth(server)), drive: (t) async {
      await typeIn(t, find.byKey(const ValueKey('phone')), '0803 123 0000');
      await press(t, find.text('Continue').last);
      expect(find.byType(TestCodeCallout), findsOneWidget);
    });
  });
}

/// A plain page to hold one widget, as a screen holds it.
class TkPageBox extends StatelessWidget {
  const TkPageBox({super.key, required this.child});
  final Widget child;
  @override
  Widget build(BuildContext context) => Padding(padding: const EdgeInsets.all(16), child: Align(alignment: Alignment.topCenter, child: child));
}
