// A film: open your shop (Fashion, episode 1), on the app's current route.
// Zainab signs in to Taskiem for the first time: the Welcome screen (her
// phone number, the 6-digit code, her name, 18 or over, the terms, Create),
// which opens You; there she taps Start something, A business, types the
// name, picks what it does and taps Start the business. (The older
// AppSignUpScreen conversation is no longer reached from anywhere in the app.)
// Set-up from everyone_test.dart. Skipped unless VIDEO_DIR is set:
//
//   VIDEO_DIR=/tmp/films flutter test test/film_signup_test.dart
//   python3 video/phone/compose.py --frames /tmp/films/open-your-shop --out signup.mp4 --captions

import 'dart:convert';

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:taskiem/api/transport.dart';
import 'package:taskiem/app/auth.dart';
import 'package:taskiem/app/session.dart';
import 'package:taskiem/kit/kit.dart' show TkCheckbox;
import 'package:taskiem/main.dart';
import 'package:taskiem/theme/theme.dart';

import 'auth_test.dart' show FakeServer;
import 'film.dart';
import 'support.dart' show loadFonts;

http.Response _json(Object body, [int status = 200]) => http.Response(jsonEncode(body), status, headers: {'content-type': 'application/json; charset=utf-8'});

Map<String, dynamic> _person() => {
  'tenant_id': null,
  'personal': true,
  'roles': <String>[],
  'permissions': <String>[],
  'auth_method': 'phone',
  'user': {'id': 'u1', 'name': 'Zainab Yusuf', 'email': 'person+x@phone.taskiem.invalid', 'email_placeholder': true, 'phone': '+2348031230142'},
  'businesses': <Object>[],
  'second_proof': {'required': false, 'device_proved': false, 'ways': {'passkey': false, 'email': true, 'password': true}},
};

void main() {
  setUpAll(loadFonts);

  testWidgets('film: open your shop', (t) async {
    final server = FakeServer();
    var started = false;
    server.answers['GET /v1/me'] = () => started
        ? _json({'tenant_id': 't1', 'tenant_name': 'Zuri Atelier', 'tenant_kind': 'business', 'auth_method': 'phone', 'permissions': <String>[], 'roles': ['owner']})
        : _json(_person());
    server.answers['GET /v1/me/invitations'] = () => _json({'invitations': <Object>[]});
    server.answers['POST /v1/auth/phone/start'] = () => _json({'sent_via': 'whatsapp', 'expires_in': 600}, 202);
    server.answers['POST /v1/auth/phone/verify'] = () => _json({'status': 'new', 'ticket': 'tk-1', 'expires_in': 900});
    server.answers['POST /v1/auth/phone/create'] = () => _json({'status': 'created', 'token': 'tok-p', 'personal': true, 'tenant_id': null, 'user_id': 'u1'}, 201);
    server.answers['POST /v1/me/start'] = () {
      started = true;
      return _json({'tenant_id': 't1', 'kind': 'business', 'name': 'Zuri Atelier', 'user_id': 'u1', 'token': 'tok-b'}, 201);
    };
    // A new business has nothing yet: its lists are empty.
    server.answers['GET /v1/link-chats'] = () => _json({'conversations': <Object>[]});
    server.answers['GET /v1/customer-chats'] = () => _json({'chats': <Object>[]});
    server.answers['GET /v1/links'] = () => _json({'links': <Object>[], 'sent': <Object>[]});
    server.answers['GET /v1/chat-alerts'] = () => _json({'alerts': <Object>[]});
    server.answers['GET /v1/settings/chat-tools'] = () => _json({'chat_tools': true});
    server.answers['GET /v1/link-settings'] = () => _json({'findable': false, 'findable_now': false});
    server.answers['GET /v1/taskiem-chat'] = () => _json({'messages': <Object>[]});
    final auth = Auth(
      transport: Transport(base: 'http://localhost', client: server.client()),
      store: SessionStore(MemoryKeyStore(), describe: () async => (name: 'Zainab’s phone', platform: 'android')),
    )..state = AuthState.signedOut;

    await t.pumpWidget(TaskiemApp(mode: TkMode.light, auth: auth));
    for (var i = 0; i < 8; i++) {
      await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 30)));
      await t.pump();
    }
    await t.pump(const Duration(milliseconds: 500));

    final f = Film.start(t, 'open-your-shop');
    Finder box(String key) => find.descendant(of: find.byKey(ValueKey(key)), matching: find.byType(EditableText)).first;

    f.say('Zainab runs Zuri Atelier. She opens Taskiem for the first time.', who: 'Zainab · Zuri Atelier');
    await f.play(2.6);
    f.say('She types her phone number and taps Continue.');
    await f.tap(box('phone'), then: 0.2);
    await f.keyboard(true);
    await f.type(box('phone'), '0803 123 0142', perKey: 0.12);
    await f.hold(0.4);
    await f.keyboard(false);
    await f.tap(find.text('Continue').last, then: 1.6);
    await f.settle();

    f.say('Taskiem sends a code to her WhatsApp. She types it in.');
    await f.hold(1.0);
    await f.tap(box('code'), then: 0.2);
    await f.keyboard(true);
    await f.type(box('code'), '123456', perKey: 0.18);
    await f.hold(0.4);
    await f.keyboard(false);
    await f.tap(find.text('Continue').last, then: 1.6);
    await f.settle();

    f.say('She types her name and ticks that she is 18 or over.');
    await f.hold(0.6);
    await f.tap(box('name'), then: 0.2);
    await f.keyboard(true, kind: 'text');
    await f.type(box('name'), 'Zainab Yusuf', perKey: 0.12);
    await f.hold(0.3);
    await f.keyboard(false);
    await f.tap(find.byType(TkCheckbox).first, then: 1.0);

    f.say('She agrees to the terms and taps Create.');
    await f.tap(find.byType(TkCheckbox).last, then: 1.2);
    await f.tap(find.text('Create').last, then: 1.6);
    await f.settle();
    await f.hold(1.0);

    f.say('Now her business. Under her chats, she taps Start something.');
    await f.hold(1.4);
    await f.tap(find.text('Start something').last, then: 1.4);
    await f.settle();

    f.say('She picks A business, then types her business name.');
    await f.tap(find.text('A business').last, then: 1.0);
    await f.tap(box('business-name'), then: 0.2);
    await f.keyboard(true, kind: 'text');
    await f.type(box('business-name'), 'Zuri Atelier', perKey: 0.12);
    await f.hold(0.3);
    await f.keyboard(false);

    f.say('She chooses what it does: I sell things. Then Start the business.');
    final sells = find.text('I sell things').last;
    await t.ensureVisible(sells);
    await t.pump();
    await f.hold(0.6);
    await f.tap(sells, then: 1.2);
    final go = find.text('Start the business').last;
    await t.ensureVisible(go);
    await t.pump();
    await f.hold(0.8);
    await f.tap(go, then: 1.0);
    await f.settle();
    await f.hold(2.6);
    await f.finish();
  }, skip: !filming);
}
