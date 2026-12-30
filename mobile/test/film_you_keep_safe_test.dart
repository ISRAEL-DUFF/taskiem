// A film: keep it safe (customers, Episode 10). Tobi mutes a chat, reads what
// Taskiem says about where chats are kept (not end-to-end encrypted), blocks
// someone, then in Settings opens PIN, turns on Pay with my fingerprint (with
// his PIN), reads Privacy (what businesses see) and the Delete your account
// page (read, not pressed). Set-up from people_test.dart (a person's chat in
// You), pin_test.dart, pay_fingerprint_test.dart (the phone's key stood in),
// you_settings_test.dart (Privacy, Delete). Skipped unless VIDEO_DIR is set.
//
//   VIDEO_DIR=/tmp/films flutter test test/film_you_keep_safe_test.dart

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:taskiem/app/pay_key.dart';
import 'package:taskiem/main.dart';
import 'package:taskiem/screens/you.dart';
import 'package:taskiem/theme/theme.dart';

import 'film.dart';
import 'film_you_ep910_world.dart';
import 'my_chats_test.dart' show answer;
import 'pay_fingerprint_test.dart' show FakePayKeys;
import 'people_test.dart' show peopleChat;
import 'support.dart' show loadFonts;

void main() {
  setUpAll(loadFonts);

  testWidgets('film: you keep safe', (t) async {
    // This phone has a fingerprint to use (its secure chip, stood in).
    final wasKeys = payKeys;
    payKeys = FakePayKeys();
    addTearDown(() => payKeys = wasKeys);
    final api = tobiApi();
    youRoutes(api, group: false, person: true);
    var muted = false;
    var blocked = false;
    Map<String, dynamic> chatJson() => {...peopleChat(name: 'Dapo Ige', phone: '+2348031234567', blocked: blocked), 'muted': muted};
    api.routes['GET /v1/me/people/pc1'] = (_) => chatJson();
    api.routes['GET /v1/me/people/pc1/messages'] = (_) => {
      'messages': [
        {'id': 'm1', 'mine': false, 'kind': 'text', 'body': 'Did you see the match?', 'read_at': null, 'created_at': '2026-11-24T11:50:00Z'},
        {'id': 'm2', 'mine': false, 'kind': 'text', 'body': 'Send me ₦5,000 for the ticket', 'read_at': null, 'created_at': '2026-11-24T11:52:00Z'},
      ],
      'more': false,
    };
    api.routes['POST /v1/me/people/pc1/read'] = (_) => answer({}, 204);
    api.routes['PUT /v1/me/people/pc1'] = (r) {
      muted = api.body(r)['muted'] ?? muted;
      return chatJson();
    };
    api.routes['POST /v1/me/people/pc1/block'] = (_) {
      blocked = true;
      return {'blocked': true, 'removed': false, 'reported': false};
    };
    api.routes['GET /v1/me/people/blocked'] = (_) => {
      'people': [
        if (blocked) {'person_id': 'p1', 'name': 'Dapo Ige', 'chat_id': 'pc1', 'at': '2026-11-24T12:40:00Z'},
      ],
    };
    api.routes['GET /v1/me/privacy'] = (_) => {
      'shown_to_businesses': {'name': 'Tobi Adewale', 'phone': '+2348031230000', 'photo': false},
      'businesses': [
        {'business_id': 'ada', 'business': 'Ada’s Kitchen', 'chat_id': 'c1', 'orders': 3, 'last_order_at': '2026-11-23T14:00:00Z'},
      ],
      'erase': {'words': 'Each business keeps its own records. Ask each one in its chat to erase your details.', 'how': 'ask_in_chat'},
    };
    api.routes['GET /v1/me/pin'] = (_) => {
      'set': true, 'digits': 4, 'ways': ['code'], 'code_to': '+234••••••0000', 'set_at': '2026-11-21T09:30:00Z',
    };
    var fingerprintOn = false;
    api.routes['GET /v1/me/fingerprint'] = (_) => {
      'devices': [
        if (fingerprintOn) {'id': 'k9', 'device_id': 'd1', 'name': 'Tecno Spark 10', 'platform': 'android', 'created_at': tobiNow.toIso8601String()},
      ],
      'one_kobo': 50000000, 'day_kobo': 100000000, 'left_today_kobo': 100000000, 'proofs': ['pin', 'code'],
    };
    api.routes['POST /v1/me/fingerprint'] = (_) {
      fingerprintOn = true;
      return answer({'device': {'id': 'k9', 'device_id': 'd1', 'name': 'Tecno Spark 10', 'platform': 'android', 'created_at': tobiNow.toIso8601String()}}, 201);
    };
    final auth = tobiAuth(api);
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: YouHome(auth: auth, now: () => tobiNow, presence: false)));
    await _settle(t);

    final film = Film.start(t, 'you-keep-safe');
    film.say('Tobi gets a message he does not like. Open the chat.', who: 'Tobi · his phone');
    await film.hold(3.2);
    await film.tap(find.text('Dapo Ige'), then: 1.4);
    await _settle(t);
    film.say('Tap More, then Mute notifications to stop the alerts.');
    await film.hold(2.6);
    await film.tap(find.bySemanticsLabel('More about this conversation'), then: 1.0);
    await film.hold(1.0);
    await film.tap(find.text('Mute notifications'), then: 0.8);
    await _settle(t);
    film.say('The chat is muted. Tap More again, then About Dapo Ige.');
    await film.hold(2.6);
    await film.tap(find.bySemanticsLabel('More about this conversation'), then: 1.0);
    await film.hold(1.0);
    await film.tap(find.text('About Dapo Ige'), then: 1.2);
    await _settle(t);
    film.say('Taskiem keeps chats on its servers. They are not end-to-end encrypted.');
    await t.ensureVisible(find.textContaining('not end-to-end encrypted'));
    await t.pump();
    await film.hold(6.0);
    film.say('To stop them writing, tap Block Dapo Ige, then Block.');
    await film.hold(1.0);
    await film.tap(find.text('Block Dapo Ige'), then: 1.2);
    await film.hold(2.6);
    await film.tap(find.text('Block').last, then: 1.0);
    await _settle(t);
    await film.hold(2.4);
    film.say('Go back to Chats. Tap More, then Settings.');
    await film.tap(find.bySemanticsLabel(RegExp('^Back')).last, then: 0.8);
    await film.tap(find.bySemanticsLabel(RegExp('^Back')).last, then: 0.8);
    await _settle(t);
    await film.hold(1.2);
    await film.tap(find.bySemanticsLabel('More').last, then: 1.0);
    await film.hold(1.0);
    await film.tap(find.text('Settings'), then: 1.2);
    await _settle(t);
    film.say('In Settings, tap PIN. It shows what your PIN can pay.');
    await film.hold(2.6);
    await film.tap(find.text('PIN'), then: 1.2);
    await _settle(t);
    await film.hold(4.0);
    await film.tap(find.bySemanticsLabel(RegExp('^Back')).last, then: 0.8);
    await _settle(t);
    film.say('Tap Fingerprint to pay with this phone’s fingerprint instead.');
    await film.hold(2.4);
    await film.tap(find.text('Fingerprint'), then: 1.2);
    await _settle(t);
    await film.hold(2.0);
    film.say('Switch on Pay with my fingerprint, then type your PIN.');
    await film.tap(find.bySemanticsLabel('Pay with my fingerprint').last, then: 1.2);
    await _settle(t);
    await film.hold(1.6);
    await film.keyboard(true, kind: 'number');
    await film.tap(find.byKey(const ValueKey('fingerprint-pin')), then: 0.4);
    await film.type(find.descendant(of: find.byKey(const ValueKey('fingerprint-pin')), matching: find.byType(EditableText)), '1234');
    await film.hold(0.8);
    await film.keyboard(false);
    film.say('Tap Turn it on. This phone now pays up to ₦500,000.');
    await film.hold(1.6);
    await film.tap(find.text('Turn it on'), then: 1.0);
    await _settle(t);
    await film.hold(3.6);
    await film.tap(find.bySemanticsLabel(RegExp('^Back')).last, then: 0.8);
    await _settle(t);
    film.say('Privacy shows what a business sees: your name and number.');
    await t.ensureVisible(find.text('Privacy'));
    await t.pump();
    await film.hold(2.4);
    await film.tap(find.text('Privacy'), then: 1.2);
    await _settle(t);
    await film.hold(3.4);
    await film.tap(find.bySemanticsLabel(RegExp('^Back')).last, then: 0.8);
    await _settle(t);
    film.say('Delete your account is at the bottom of Settings.');
    await t.ensureVisible(find.text('Delete your account'));
    await t.pump();
    await film.hold(2.4);
    await film.tap(find.text('Delete your account'), then: 1.2);
    await _settle(t);
    film.say('It says what goes and what businesses keep. Nothing is deleted yet.');
    await film.hold(5.0);
    await film.finish();
    await t.pumpWidget(const SizedBox());
    await t.pump(const Duration(seconds: 6));
  }, skip: !filming);
}

Future<void> _settle(WidgetTester t) async {
  for (var i = 0; i < 8; i++) {
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 30)));
    await t.pump();
  }
  await t.pump(const Duration(milliseconds: 400));
}
