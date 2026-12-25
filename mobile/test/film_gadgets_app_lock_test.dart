// A Gadgets film: turn on the app lock (Episode 10, "Keep it safe"; the Fashion version's current route). Ikenna opens
// Settings, taps the App lock switch under This phone and proves it is him
// with the phone's own fingerprint check (drawn by compose.py); the row says
// what it will do; the page behind it lists when it asks. Then, scene two,
// Taskiem is left for another app and opened again: what the app switcher
// shows, the app's own lock screen, the fingerprint, and Settings as it was.
// Set-up copied from settings_test.dart (the Settings list) and lock_test.dart
// (AppLock). Scene two is the same screen put inside an AppLock, as the real
// app puts every screen: a cut between the scenes, not one continuous run.
//
//   VIDEO_DIR=/tmp/films flutter test test/film_gadgets_app_lock_test.dart
//   python3 video/phone/compose.py --frames /tmp/films/gadgets-app-lock --out lock.mp4 --captions

import 'dart:async';
import 'dart:convert';

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:taskiem/api/api.g.dart';
import 'package:taskiem/app/lock.dart';
import 'package:taskiem/chat/chats.dart';
import 'package:taskiem/kit/mobile.dart' show TkRoute;
import 'package:taskiem/screens/home_tabs.dart';
import 'package:taskiem/app/prefs.dart';
import 'package:taskiem/app/session.dart';
import 'package:taskiem/kit/forms.dart' show TkSwitch;
import 'package:taskiem/main.dart';
import 'package:taskiem/screens/signed_in.dart';
import 'package:taskiem/theme/theme.dart';

import 'film.dart';
import 'support.dart';

http.Response _json(Object body, [int status = 200]) => http.Response(jsonEncode(body), status, headers: {'content-type': 'application/json'});

/// The phone's fingerprint check takes as long as the film says: it waits on [gate].
class _GateUnlocker implements Unlocker {
  Completer<void>? gate;
  @override
  Future<bool> available() async => true;
  @override
  Future<bool> unlock() async {
    await gate?.future;
    return true;
  }
}


/// The linked businesses' conversations and links in the story's names (the
/// recorded answers have a rice mill, a caterer and a bakery).
final _storyNames = <String, String>{
  'Bayo Rice Mills': 'Gwarzo Distributors (Kano)',
  'Rivers Foods Ltd': 'Chiamaka Eze',
  'Eko Events Co.': 'Okoro & Sons Ltd',
  'CoolBox Logistics': 'Kehinde Alabi',
  "Mama Tunde's Market": 'Emeka (rider)',
  "Kola's Bakery": 'Femi Phone Cases',
  'Ifeoma Packaging': 'Ikeja Screen Guards',
  "I'll send you a quote for 6 party trays and 10 small chops trays.": "I'll send you a quote for 20 Nova X5 phones.",
  "Great, please confirm the rider's number on the day.": 'Great, please confirm the delivery time on Saturday.',
  'No problem. My boy will be there before 9.': 'No problem. The phones will be ready before 9.',
  '"logo":true': '"logo":false',
  '"sender_name":"Ada"': '"sender_name":"Ikenna"',
  '"sender_name":"Funke"': '"sender_name":"Maryam"',
};

http.Response? _storyLinks(Fixture f, http.Request req) {
  if (req.method != 'GET' || (req.url.path != '/v1/link-chats' && req.url.path != '/v1/links')) return null;
  var raw = jsonEncode(f.json(req.url.path));
  if (req.url.path == '/v1/links') raw = raw.replaceAll('"name":"Techline Gadgets"', '"name":"Lagos Cables and Cases"');
  _storyNames.forEach((from, to) => raw = raw.replaceAll(from, to));
  return http.Response(raw, 200, headers: {'content-type': 'application/json'});
}

void main() {
  setUpAll(loadFonts);

  testWidgets('film: gadgets, turn on the app lock', (t) async {
    final f = Fixture('chats');
    final auth = f.auth(also: (req) async {
      final story = _storyLinks(f, req);
      if (story != null) return story;
      final key = '${req.method} ${req.url.path}';
      if (key == 'GET /v1/me/whatsapp' || key == 'GET /v1/me/telegram' || key == 'GET /v1/me/slack') {
        return _json({'enabled': false, 'linked': false, 'pending': false, 'flows': false, 'pin': {'set': false}});
      }
      if (key == 'GET /v1/settings/chat-tools') return _json({'chat_tools': true});
      if (key == 'GET /v1/me/devices') return _json({'devices': <Object>[]});
      if (key == 'GET /v1/me/businesses') return _json({'businesses': <Object>[]});
      return null;
    });
    final me = f.json('/v1/me');
    me['factors'] = {'totp': false, 'password': true};
    me['tenant_name'] = 'Techline Gadgets';
    me['user'] = {'id': 'u1', 'name': 'Ikenna Nwachukwu', 'email': 'ikenna@techline.example'};
    auth.me = Me.fromJson(me);
    final prefs = Prefs(MemoryKeyStore());
    await prefs.load();
    final u = _GateUnlocker();
    var clock = DateTime(2026, 11, 11, 9);
    // The app as main.dart builds it: the Chats tab on the bottom bar, its
    // ⋯ menu's Settings opening the business's Settings page, and the whole
    // app inside the lock that follows the App lock switch.
    final chats = ChatsData(auth, now: () => f.at, prefs: prefs);
    final home = ListenableBuilder(
      listenable: prefs,
      builder: (context, _) => AppLock(
        active: prefs.lock,
        signedIn: true,
        startLocked: false,
        after: prefs.lockAfter ?? lockAfter,
        unlocker: u,
        now: () => clock,
        child: HomeTabs(
          count: () => chats.tabCount,
          counted: chats,
          tabs: [
            (
              label: 'Chats',
              icon: 'b-chat',
              build: (context) => ChatsScreen(
                data: chats,
                onSearchAll: () {},
                onMenu: () => Navigator.of(context).push(TkRoute<void>(pageBuilder: (_, _, _) => SignedInScreen(auth: auth, prefs: prefs, unlocker: u))),
              ),
            ),
            (label: 'Today', icon: 'b-home', build: (_) => const SizedBox.shrink()),
            (label: 'Wallet', icon: 'b-bank', build: (_) => const SizedBox.shrink()),
            (label: 'Orders', icon: 'b-box', build: (_) => const SizedBox.shrink()),
          ],
        ),
      ),
    );
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: home));
    chats.load();
    for (var i = 0; i < 8; i++) {
      await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 60)));
      await t.pump();
    }
    await t.pump(const Duration(seconds: 1));

    final film = Film.start(t, 'gadgets-app-lock');
    film.say('Ikenna turns on the app lock to keep Techline Gadgets private.', who: 'Ikenna · Techline Gadgets');
    await film.play(2.6);

    film.say('On Chats, tap the three dots, then Settings.');
    await film.tap(find.bySemanticsLabel('More about the chats'), then: 1.0);
    await film.tap(find.text('Settings'), then: 1.0);
    await film.settle();
    film.say('Under This phone, tap the App lock switch.');
    final lockSwitch = find.byWidgetPredicate((w) => w is TkSwitch && w.label == 'App lock');
    await film.drag(find.byType(Scrollable).first, const Offset(0, -200), seconds: 0.8);
    await Scrollable.ensureVisible(t.element(lockSwitch), alignment: 0.3);
    await t.pump();
    await film.hold(1.2);
    final gate = Completer<void>();
    u.gate = gate;
    await film.tap(lockSwitch, then: 0.3);

    film.system('biometric', 2.2, title: 'Unlock Taskiem');
    film.say('The phone asks for his fingerprint first, to prove it is him.');
    await film.play(2.2);
    gate.complete();
    u.gate = null;
    film.say('App lock is on. It asks every time Taskiem opens.');
    await film.play(1.0);
    await film.settle();
    await film.hold(2.4);

    film.say('Tap the row to see when it asks.');
    await film.tap(find.text('App lock').first, then: 1.4);
    await film.settle();
    await film.hold(2.6);
    await film.tap(find.bySemanticsLabel('Back to Settings'), then: 0.8);
    await film.settle();
    await film.hold(1.0);

    film.say('Later, Ikenna comes back to Taskiem after a few minutes away.');
    await film.hold(2.2);
    // Away and back (the test's frames stop while the app is in the
    // background, so the away is not drawn; the lock is what shows).
    t.binding.handleAppLifecycleStateChanged(AppLifecycleState.inactive);
    t.binding.handleAppLifecycleStateChanged(AppLifecycleState.hidden);
    t.binding.handleAppLifecycleStateChanged(AppLifecycleState.paused);
    final gate2 = Completer<void>();
    u.gate = gate2;
    clock = clock.add(const Duration(minutes: 5));
    t.binding.handleAppLifecycleStateChanged(AppLifecycleState.hidden);
    t.binding.handleAppLifecycleStateChanged(AppLifecycleState.inactive);
    t.binding.handleAppLifecycleStateChanged(AppLifecycleState.resumed);
    film.say('Taskiem is locked until he proves it is him.');
    await film.play(1.2);
    film.system('biometric', 2.2, title: 'Unlock Taskiem');
    await film.play(2.2);
    gate2.complete();
    film.say('Fingerprint matched. Taskiem opens, and he carries on.');
    await film.play(1.0);
    await film.settle();
    await film.hold(2.2);
    await film.finish();
  }, skip: !filming);
}
