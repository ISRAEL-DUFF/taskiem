// The app's settings (docs/spec/mobile-app.md §3.6; S1–S5 of
// docs/spec/mobile-app-m3-fixes.md), as a person uses them: who they are
// and adding an email, the app lock, chat tools, and the chats they link
// (WhatsApp with its approval PIN, Telegram, Slack).

import 'dart:convert';

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:taskiem/api/api.g.dart';
import 'package:taskiem/app/auth.dart';
import 'package:taskiem/app/links.dart';
import 'package:taskiem/app/notify.dart';
import 'package:taskiem/app/prefs.dart';
import 'package:taskiem/app/session.dart';
import 'package:taskiem/kit/forms.dart' show TkSwitch;
import 'package:taskiem/main.dart';
import 'package:taskiem/screens/signed_in.dart';
import 'package:taskiem/theme/theme.dart';

import 'lock_test.dart' show FakeUnlocker;
import 'looks.dart';
import 'support.dart';

http.Response _json(Object body, [int status = 200]) => http.Response(jsonEncode(body), status, headers: {'content-type': 'application/json'});

/// Settings is one list: a row opens its own page.
Future<void> openRow(WidgetTester t, String title) async {
  final row = find.text(title).first;
  await t.ensureVisible(row);
  await t.pumpAndSettle();
  await t.tap(row);
  await t.pumpAndSettle();
  for (var i = 0; i < 6; i++) {
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 30)));
    await t.pump();
  }
}

void main() {
  setUpAll(loadFonts);

  /// Settings, signed in as the chats fixture's person with [factors] and
  /// [user]; [answers] by "METHOD path"; every request kept.
  Future<({List<(String, String, Object?)> asked, Prefs prefs, FakeUnlocker u, Auth auth})> open(
    WidgetTester t, {
    Map<String, bool> factors = const {'totp': true, 'password': true},
    Map<String, dynamic>? user,
    Map<String, http.Response Function(Object? body)> answers = const {},
    String? page,
    PhoneNotifications Function(Auth auth)? notify,
  }) async {
    t.view.physicalSize = Size(390, page == 'App lock' ? 844 : 2400);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
    final f = Fixture('chats');
    final asked = <(String, String, Object?)>[];
    final auth = f.auth(also: (req) async {
      final key = '${req.method} ${req.url.path}';
      final body = req.body.isEmpty ? null : jsonDecode(req.body);
      if (req.url.path.startsWith('/v1/me/') || req.url.path == '/v1/settings/chat-tools') asked.add((req.method, req.url.path, body));
      final a = answers[key];
      if (a != null) return a(body);
      if (key == 'GET /v1/me/whatsapp' || key == 'GET /v1/me/telegram' || key == 'GET /v1/me/slack') {
        return _json({'enabled': false, 'linked': false, 'pending': false, 'flows': false, 'pin': {'set': false}});
      }
      if (key == 'GET /v1/settings/chat-tools') return _json({'chat_tools': true});
      if (key == 'GET /v1/devices') return _json({'devices': <Object>[]});
      if (key == 'GET /v1/me/devices') return _json({'devices': <Object>[]});
      if (key == 'GET /v1/me/businesses') return _json({'businesses': <Object>[]});
      return null;
    });
    final me = f.json('/v1/me');
    me['factors'] = factors;
    if (user != null) me['user'] = user;
    auth.me = Me.fromJson(me);
    final prefs = Prefs(MemoryKeyStore());
    await prefs.load();
    final u = FakeUnlocker();
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: SignedInScreen(auth: auth, prefs: prefs, unlocker: u, notify: notify?.call(auth))));
    for (var i = 0; i < 6; i++) {
      await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 30)));
      await t.pump();
    }
    // Settings is one list; [page] is the row to open (its own page).
    if (page != null) await openRow(t, page);
    return (asked: asked, prefs: prefs, u: u, auth: auth);
  }

  Future<void> settle(WidgetTester t) async {
    for (var i = 0; i < 6; i++) {
      await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 30)));
      await t.pump();
    }
  }

  Future<void> field(WidgetTester t, String label, String text) async {
    final box = find.descendant(of: find.ancestor(of: find.text(label), matching: find.byType(Column)).first, matching: find.byType(EditableText));
    await t.ensureVisible(box);
    await t.enterText(box, text);
    await t.pump();
  }

  Future<void> press(WidgetTester t, String label) async {
    final b = find.bySemanticsLabel(label).first;
    await t.ensureVisible(b);
    await t.pump();
    await t.tap(b);
    await settle(t);
  }

  testWidgets('S3: who is signed in; an account made in a chat adds its email', (t) async {
    final o = await open(
      t,
      user: {'id': 'u1', 'name': 'Ada Obi', 'email': 'owner+2348031239001@phone.taskiem.invalid', 'email_placeholder': true},
      answers: {'POST /v1/me/email': (_) => _json({'status': 'sent'})},
    );
    expect(find.text('Ada Obi'), findsOneWidget);
    expect(find.text('owner+2348031239001@phone.taskiem.invalid'), findsNothing, reason: 'a made-up sign-in name is not shown');
    await field(t, 'Email', 'ada@kitchen.ng');
    await press(t, 'Send the link');
    final sent = o.asked.where((a) => a.$1 == 'POST').single;
    expect((sent.$1, sent.$2), ('POST', '/v1/me/email'));
    expect(sent.$3, {'email': 'ada@kitchen.ng'});
    expect(find.text('A link is on its way: open it to confirm'), findsOneWidget);
    await t.pump(const Duration(seconds: 5));
    await t.pumpAndSettle();
  });

  testWidgets('the account\'s phone: Add a phone with none, Change number with one', (t) async {
    await open(t, user: {'id': 'u1', 'name': 'Ada Obi', 'email': 'ada@kitchen.ng'});
    final add = find.text('Add a phone');
    await t.ensureVisible(add);
    expect(add, findsOneWidget);
    expect(find.text('To sign in and set your PIN with a code'), findsOneWidget);
  });

  testWidgets('the account\'s phone, saved: shown with Change number', (t) async {
    await open(t, user: {'id': 'u1', 'name': 'Ada Obi', 'email': 'ada@kitchen.ng', 'phone': '+2348031239001'});
    await looks(t, 'business-settings');
    // The way back to voice when it is off and the bar has no microphone.
    expect(find.text('Talking to Taskiem'), findsOneWidget);
    final change = find.text('Change number');
    await t.ensureVisible(change);
    expect(change, findsOneWidget);
    expect(find.text('Add a phone'), findsNothing);
  });

  testWidgets('S1: the app lock is off until turned on, and every change is made with the phone\'s own unlock', (t) async {
    final o = await open(t, page: 'App lock');
    expect(o.prefs.lock, isFalse, reason: 'off, as WhatsApp\'s');
    expect(find.text('Taskiem opens without asking.'), findsOneWidget);
    o.u.answer = false;
    await t.tap(find.text('After 1 minute'));
    await settle(t);
    expect(o.prefs.lock, isFalse, reason: 'not unlocked: still off');
    o.u.answer = true;
    await t.tap(find.text('After 1 minute'));
    await settle(t);
    expect(o.prefs.lockAfter, const Duration(minutes: 1));
    expect(find.textContaining('after 1 minute away'), findsOneWidget);
    await looks(t, 'settings-app-lock');
    await t.tap(find.text('Immediately'));
    await settle(t);
    expect(o.prefs.lockAfter, Duration.zero);
    await t.tap(find.text('After 30 minutes'));
    await settle(t);
    expect(o.prefs.lockAfter, const Duration(minutes: 30));
    o.u.answer = false;
    await t.tap(find.text('Off'));
    await settle(t);
    expect(o.prefs.lockAfter, const Duration(minutes: 30), reason: 'not unlocked: still on');
    o.u.answer = true;
    await t.tap(find.text('Off'));
    await settle(t);
    expect(o.prefs.lock, isFalse);
    expect(o.u.asked, 6);
  });

  testWidgets('S1: a phone with no lock of its own cannot turn the app lock on', (t) async {
    final o = await open(t, page: 'App lock');
    o.u.has = false;
    await t.tap(find.text('Immediately'));
    await settle(t);
    expect(o.prefs.lock, isFalse);
    expect(find.textContaining('Set a screen lock on this phone first'), findsOneWidget);
    expect(o.u.asked, 0);
    await looks(t, 'settings-app-lock-none');
  });

  testWidgets('S1: the list\'s App lock switch: on locks at once, off turns it off, each with the phone\'s own unlock', (t) async {
    final o = await open(t);
    final sw = find.bySemanticsLabel('App lock').first;
    await t.ensureVisible(sw);
    await t.pumpAndSettle();
    await t.tap(find.byWidgetPredicate((w) => w is TkSwitch && w.label == 'App lock'));
    await settle(t);
    expect(o.prefs.lock, isTrue);
    expect(o.prefs.lockAfter, Duration.zero);
    expect(o.u.asked, 1);
    await t.tap(find.byWidgetPredicate((w) => w is TkSwitch && w.label == 'App lock'));
    await settle(t);
    expect(o.prefs.lock, isFalse);
    expect(o.u.asked, 2);
    o.u.has = false;
    await t.tap(find.byWidgetPredicate((w) => w is TkSwitch && w.label == 'App lock'));
    await settle(t);
    expect(o.prefs.lock, isFalse, reason: 'no lock of its own on this phone');
    await t.pump(const Duration(seconds: 5));
    await t.pumpAndSettle();
  });

  test('S1: the lock\'s choice is kept, and the old always-on setting is not read', () async {
    final keys = MemoryKeyStore();
    await keys.write('app-lock', null);
    final p = Prefs(keys);
    await p.load();
    expect(p.lock, isFalse);
    await p.setLockAfter(const Duration(minutes: 30));
    final again = Prefs(keys);
    await again.load();
    expect(again.lockAfter, const Duration(minutes: 30));
    await again.forgetPerson();
    final next = Prefs(keys);
    await next.load();
    expect(next.lock, isFalse, reason: 'whoever signs in next starts with it off');
  });

  testWidgets('S5: chat tools switched for everyone; refused, it goes back', (t) async {
    var refuse = false;
    final o = await open(
      t,
      answers: {'PUT /v1/settings/chat-tools': (b) => refuse ? _json({'error': 'Only owners and admins can change this.'}, 403) : _json({'chat_tools': (b as Map)['chat_tools']})},
    );
    final row = find.textContaining('Name a business to message it');
    await t.ensureVisible(row);
    await t.tap(row);
    await settle(t);
    expect((o.asked.lastWhere((a) => a.$1 != 'GET').$1, o.asked.lastWhere((a) => a.$1 != 'GET').$2), ('PUT', '/v1/settings/chat-tools'));
    expect(o.asked.lastWhere((a) => a.$1 != 'GET').$3, {'chat_tools': false});
    refuse = true;
    await t.tap(row);
    await settle(t);
    expect(find.text('Only owners and admins can change this.'), findsOneWidget);
    expect(find.bySemanticsLabel(RegExp('Name a business')), findsWidgets);
    await t.pump(const Duration(seconds: 5));
    await t.pumpAndSettle();
  });

  testWidgets('S4, S2: WhatsApp linked by a code, with the authenticator code; then its PIN, on the PIN page', (t) async {
    var linked = false;
    var pinSet = false;
    final o = await open(
      t,
      answers: {
        'GET /v1/me/whatsapp': (_) => _json({
          'enabled': true,
          'flows': true,
          'platform_number': '+234 700 TASKIEM',
          'number': linked ? '+2348031239001' : null,
          'verified_at': linked ? '2026-11-11T10:00:00Z' : null,
          'pin': {'set': pinSet},
        }),
        'POST /v1/me/whatsapp': (_) => _json({'number': '+2348031239001', 'expires_at': '2026-11-11T10:10:00Z'}),
        'POST /v1/me/whatsapp/verify': (_) {
          linked = true;
          return _json({'number': '+2348031239001'});
        },
        'GET /v1/me/pin': (_) => _json({'set': pinSet, 'digits': 4, 'ways': ['code'], 'code_to': '+234••••••9001'}),
      },      page: 'WhatsApp',
    );
    await looks(t, 'settings-whatsapp-link');
    await field(t, 'Your WhatsApp number', '+2348031239001');
    await field(t, 'Authenticator code', '123456');
    await press(t, 'Send a code');
    expect((o.asked.lastWhere((a) => a.$1 != 'GET').$1, o.asked.lastWhere((a) => a.$1 != 'GET').$2), ('POST', '/v1/me/whatsapp'));
    expect(o.asked.lastWhere((a) => a.$1 != 'GET').$3, {'number': '+2348031239001', 'totp': '123456'});
    await looks(t, 'settings-whatsapp-code');
    await t.enterText(find.descendant(of: find.byKey(const ValueKey('whatsapp-code')), matching: find.byType(EditableText)), '654321');
    await t.pump();
    await press(t, 'Link');
    expect(o.asked.where((a) => a.$2 == '/v1/me/whatsapp/verify').single.$3, {'code': '654321'});
    expect(find.text('+234 803 123 9001'), findsOneWidget, reason: 'the number linked, large on the green');
    // The PIN for approving here is the person's one PIN, on its own page.
    expect(find.text('Your PIN'), findsOneWidget);
    await looks(t, 'settings-whatsapp');
    await t.tap(find.text('Set your PIN'));
    await settle(t);
    expect(o.asked.any((a) => a.$1 == 'GET' && a.$2 == '/v1/me/pin'), isTrue);
    expect(o.asked.any((a) => a.$2 == '/v1/me/whatsapp/pin'), isFalse);
    await t.pump(const Duration(seconds: 5));
    await t.pumpAndSettle();
  });

  testWidgets('S4: Telegram\'s one-time link opens Telegram; Slack waits for its Confirm', (t) async {
    final opened = <Uri>[];
    final was = openOutside;
    openOutside = (u) async {
      opened.add(u);
      return true;
    };
    addTearDown(() => openOutside = was);
    var slackPending = false;
    final o = await open(
      t,
      answers: {
        'GET /v1/me/telegram': (_) => _json({'enabled': true, 'linked': false, 'bot_username': 'TaskiemBot'}),
        'POST /v1/me/telegram': (_) => _json({'url': 'https://t.me/TaskiemBot?start=abc', 'expires_at': '2026-11-11T10:10:00Z'}),
        'GET /v1/me/slack': (_) => _json({'enabled': true, 'linked': false, 'pending': slackPending}),
        'POST /v1/me/slack': (_) {
          slackPending = true;
          return _json({'enabled': true, 'linked': false, 'pending': true});
        },
      },      page: 'Telegram',
    );
    await field(t, 'Authenticator code', '123456');
    await press(t, 'Link Telegram');
    expect((o.asked.lastWhere((a) => a.$1 != 'GET').$1, o.asked.lastWhere((a) => a.$1 != 'GET').$2), ('POST', '/v1/me/telegram'));
    expect(o.asked.lastWhere((a) => a.$1 != 'GET').$3, {'totp': '123456'});
    await looks(t, 'settings-telegram');
    await t.tap(find.text('Open'));
    await settle(t);
    expect(opened, [Uri.parse('https://t.me/TaskiemBot?start=abc')]);
    await t.tap(find.bySemanticsLabel('Back to Settings'));
    await t.pumpAndSettle();
    await openRow(t, 'Slack');
    await field(t, 'Authenticator code', '654321');
    await press(t, 'Link Slack');
    expect((o.asked.lastWhere((a) => a.$1 != 'GET').$1, o.asked.lastWhere((a) => a.$1 != 'GET').$2), ('POST', '/v1/me/slack'));
    expect(o.asked.lastWhere((a) => a.$1 != 'GET').$3, {'totp': '654321'});
    expect(find.textContaining('then press Confirm in the message'), findsOneWidget);
    expect(find.bySemanticsLabel('Send the Confirm again'), findsOneWidget);
    await looks(t, 'settings-slack');
  });

  testWidgets('the whole list: every business, this phone, signing in and the chats, each with how it stands', (t) async {
    await open(
      t,
      user: {'id': 'u1', 'name': 'Ada Obi', 'email': 'ada@kitchen.ng', 'phone': '+2348031239001'},
      notify: (auth) => PhoneNotifications(auth: auth, keys: MemoryKeyStore(), platform: null)
        ..available = true
        ..isOn = true,
      answers: {
        'GET /v1/me/businesses': (_) => _json({
          'businesses': [
            {'id': 'b1', 'name': 'Ada’s Kitchen', 'current': true, 'locked': false},
            {'id': 'b2', 'name': 'Swift Dispatch', 'locked': false},
            {'id': 'b3', 'name': 'Tunde Books', 'locked': true},
            {'id': 'b4', 'name': 'Back office', 'kind': 'workflows', 'locked': false},
          ],
        }),
        'GET /v1/me/passkeys': (_) => _json({
          'passkeys': [
            {'id': 'k1', 'name': 'MacBook', 'synced': true, 'created_at': '2026-11-01T10:00:00Z', 'last_used_at': null},
            {'id': 'k2', 'name': 'Ada’s Tecno', 'synced': false, 'created_at': '2026-11-02T10:00:00Z', 'last_used_at': null},
          ],
        }),
        'GET /v1/me/devices': (_) => _json({
          'devices': [
            {'id': 'd1', 'name': 'Ada’s Tecno', 'platform': 'android', 'this': true, 'signed_in_at': '2026-11-01T10:00:00Z', 'last_used_at': '2026-11-14T10:00:00Z'},
            {'id': 'd2', 'name': 'Ada’s iPhone', 'platform': 'ios', 'signed_in_at': '2026-11-01T10:00:00Z', 'last_used_at': DateTime.now().toUtc().subtract(const Duration(days: 44, hours: 1)).toIso8601String()},
          ],
        }),
        'GET /v1/me/whatsapp': (_) => _json({'enabled': true, 'flows': true, 'number': '+2348031239001', 'verified_at': '2026-11-11T10:00:00Z', 'dormant': true, 'pin': {'set': true}}),
        'GET /v1/me/telegram': (_) => _json({'enabled': true, 'linked': true, 'username': 'adaobi', 'bot_username': 'TaskiemBot', 'verified_at': '2026-11-11T10:00:00Z'}),
        'GET /v1/me/slack': (_) => _json({'enabled': true, 'linked': false, 'pending': true}),
        'GET /v1/settings/ai-photo-reading': (_) => _json({'available': true, 'ai_photo_reading': true}),
      },
    );
    expect(find.text('Here now'), findsOneWidget);
    expect(find.text('Switch'), findsNWidgets(2));
    expect(find.text('Workflows'), findsOneWidget);
    expect(find.text('2 · fingerprint, face or screen lock'), findsOneWidget);
    for (final w in ['Resting', 'Linked', 'Waiting']) {
      expect(find.text(w), findsOneWidget);
    }
    await looks(t, 'settings-all');
    // A number that rested: said, with how to link it again.
    await openRow(t, 'WhatsApp');
    expect(find.textContaining('it acts for no one until you link it again'), findsOneWidget);
    expect(find.text('Link it again'), findsOneWidget);
    await looks(t, 'settings-whatsapp-resting');
    await t.tap(find.text('Link it again'));
    await settle(t);
    expect(find.text('Send a code'), findsOneWidget);
    await t.tap(find.bySemanticsLabel('Back to Settings'));
    await t.pumpAndSettle();
    await openRow(t, 'Telegram');
    expect(find.text('@adaobi'), findsOneWidget);
    await looks(t, 'settings-telegram-linked');
    await t.tap(find.bySemanticsLabel('Back to Settings'));
    await t.pumpAndSettle();
    await openRow(t, 'Your phones');
    expect(find.text('Here'), findsOneWidget);
    await looks(t, 'settings-phones');
    // Another phone's Sign out asks first.
    final out = find.bySemanticsLabel(RegExp('^Sign out .+'));
    if (out.evaluate().isNotEmpty) {
      await t.tap(out.first);
      await t.pumpAndSettle();
      expect(find.text('Taskiem closes on that phone. Whoever has it must sign in again.'), findsOneWidget);
    }
  });

  testWidgets('an email not confirmed: linking is refused, and a new link can be asked for there', (t) async {
    var asked = 0;
    await open(
      t,
      factors: const {'password': true},
      answers: {
        'GET /v1/me/telegram': (_) => _json({'enabled': true, 'linked': false}),
        'POST /v1/me/telegram': (_) => http.Response(jsonEncode({'error': 'confirm your email first, with the link we sent you (or ask for a new one), then try again', 'reauth': ['verify_email']}), 403, headers: {'content-type': 'application/json'}),
        'POST /v1/me/email/verify/resend': (_) {
          asked++;
          return _json({'status': 'sent'});
        },
      },
      page: 'Telegram',
    );
    await t.enterText(find.byType(EditableText).last, 'correct horse battery');
    await t.pump();
    await t.tap(find.text('Link Telegram'));
    await t.pumpAndSettle();
    await t.tap(find.text('Send me a new link'));
    await t.pumpAndSettle();
    expect(asked, 1);
    await t.pump(const Duration(seconds: 6));
  });

  testWidgets('a passkey alone: linking asks for this phone’s passkey', (t) async {
    await open(t, factors: const {'passkey': true}, answers: {'GET /v1/me/telegram': (_) => _json({'enabled': true, 'linked': false})}, page: 'Telegram');
    expect(find.textContaining('Your phone asks for your passkey next, to show it is you.'), findsOneWidget);
    final link = t.getSemantics(find.bySemanticsLabel('Link Telegram'));
    expect(link.flagsCollection.isEnabled, isNot(false));
  });

  testWidgets('Appearance: one line saying the look; its sheet changes it at once and stays', (t) async {
    final o = await open(t, user: {'id': 'u1', 'name': 'Ada Obi', 'email': 'ada@kitchen.ng', 'phone': '+2348031239001'});
    t.view.physicalSize = const Size(390, 844);
    await t.pumpAndSettle();
    expect(find.text('Light'), findsOneWidget);
    expect(find.text('Dark'), findsNothing);
    await t.tap(find.text('Appearance'));
    await t.pumpAndSettle();
    await looks(t, 'settings-appearance');
    await t.tap(find.bySemanticsLabel('Automatic'));
    await t.pumpAndSettle();
    expect(o.prefs.theme, ThemeChoice.system);
    expect(t.getSemantics(find.bySemanticsLabel('Automatic')), isSemantics(isChecked: true, isInMutuallyExclusiveGroup: true));
    expect(find.text('Automatic follows your phone’s own setting.'), findsOneWidget, reason: 'the sheet stays');
    await t.tap(find.bySemanticsLabel('Close').first);
    await t.pumpAndSettle();
    expect(find.text('Automatic'), findsOneWidget);
  });
}
