// Settings and its pages at the moments they once went wrong: the
// Notifications row while the phone is still finding out, a refusal while the
// phone blocks them, and Discover’s Area put away while it saves.

import 'dart:async';
import 'dart:convert';
import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:taskiem/api/api.g.dart';
import 'package:taskiem/api/transport.dart';
import 'package:taskiem/app/auth.dart';
import 'package:taskiem/app/notify.dart';
import 'package:taskiem/app/prefs.dart';
import 'package:taskiem/app/session.dart';
import 'package:taskiem/chat/discover_settings.dart';
import 'package:taskiem/main.dart';
import 'package:taskiem/screens/signed_in.dart';
import 'package:taskiem/theme/theme.dart';
import 'lock_test.dart' show FakeUnlocker;
import 'notify_test.dart' show PushServer, FakeFirebase, signedIn;
import 'support.dart';

const jh = {'content-type': 'application/json; charset=utf-8'};
http.Response j(Object b, [int s = 200]) => http.Response(jsonEncode(b), s, headers: jh);

Future<void> settle(WidgetTester t) async {
  for (var i = 0; i < 8; i++) {
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 30)));
    await t.pump(const Duration(milliseconds: 60));
  }
}

Future<void> showSettings(WidgetTester t, Auth auth, PhoneNotifications n) async {
  t.view.physicalSize = const Size(390, 2400);
  t.view.devicePixelRatio = 1;
  addTearDown(t.view.reset);
  final prefs = Prefs(MemoryKeyStore());
  await prefs.load();
  await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: SignedInScreen(auth: auth, prefs: prefs, unlocker: FakeUnlocker(), notify: n)));
  await settle(t);
}

Map<String, dynamic> disc({Map<String, dynamic>? hours, String? area}) => {
  'listed': true, 'chosen': null, 'default': true, 'category': 'food', 'hours': hours, 'area': area, 'missing': <String>[], 'missing_line': null,
  'shown': true, 'hidden': null, 'chat_off': null,
  'listing': {'business': 't1', 'name': 'Mama’s Kitchen', 'area': 'Yaba', 'category': 'food', 'can_chat': true, 'has_shop': true, 'has_book': false, 'hours': hours, 'photos': <Object>[]},
};

Auth authOf(FutureOr<http.Response> Function(http.Request r) f) {
  final a = Auth(
    transport: Transport(base: 'http://localhost', token: 'tok', client: MockClient((r) async => f(r))),
    store: SessionStore(MemoryKeyStore(), describe: () async => (name: 'T', platform: 'android')),
  );
  a.me = Me.fromJson({'tenant_id': 't1', 'tenant_name': 'M', 'personal': false, 'roles': <String>[], 'permissions': ['storefront.manage'], 'auth_method': 'phone', 'businesses': <Object>[]});
  a.state = AuthState.signedIn;
  return a;
}

final wk = {'days': [for (var i = 0; i < 7; i++) [{'open': '08:00', 'close': '17:00'}]]};

void main() {
  setUpAll(loadFonts);

  testWidgets('the Notifications row comes and changes while Settings is open', (t) async {
    late Auth auth;
    late PhoneNotifications n;
    await t.runAsync(() async {
      final r = await signedIn(PushServer());
      auth = r.$1;
      n = r.$2;
    });
    await showSettings(t, auth, n);
    expect(find.text('Notifications'), findsNothing, reason: 'not known yet whether this phone has them');
    await t.runAsync(() => n.start());
    await settle(t);
    expect(find.text('Notifications'), findsOneWidget);
    await t.runAsync(() => n.turnOn());
    await settle(t);
    expect(find.text('On · shows what the message says'), findsOneWidget);
    await t.runAsync(() => n.setPreview(false));
    await settle(t);
    expect(find.text('On · says only that something came'), findsOneWidget);
  });

  testWidgets('on, but what it shows not read: only On is said', (t) async {
    late Auth auth;
    late PhoneNotifications n;
    await t.runAsync(() async {
      final r = await signedIn(PushServer());
      auth = r.$1;
      n = r.$2;
      await n.start();
      await n.turnOn();
      await n.setPreview(false);
    });
    n.view = null;
    await showSettings(t, auth, n);
    expect(find.text('On'), findsOneWidget);
    expect(find.textContaining('shows what the message says'), findsNothing);
  });

  testWidgets('blocked by the phone: its own words once, and another refusal still said', (t) async {
    late PhoneNotifications n;
    final server = PushServer();
    await t.runAsync(() async {
      server.devices.add({'id': 'x', 'kind': 'web', 'platform': 'web', 'label': 'Chrome on Mac', 'preview': true, 'kinds': ['orders'], 'created_at': '2026-11-01T10:00:00Z'});
      final r = await signedIn(server, fb: FakeFirebase()..allowed = PushPermission.denied);
      n = r.$2;
      await n.start();
      await n.turnOn();
    });
    t.view.physicalSize = const Size(390, 1600);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: NotificationsPage(notify: n)));
    await settle(t);
    expect(n.error, PhoneNotifications.blockedWords);
    expect(find.text(PhoneNotifications.blockedWords), findsNothing, reason: 'the page says it its own way');
    server.answers['DELETE /v1/me/push'] = () => j({'error': 'Could not remove it.'}, 500);
    await t.runAsync(() => n.remove('x'));
    await settle(t);
    expect(n.error, isNotNull);
    expect(find.text(n.error!), findsOneWidget);
  });

  testWidgets('hours of many kinds: the first open day and how many more', (t) async {
    d(String a, String b) => [{'open': a, 'close': b}];
    final hours = {'days': [d('08:00', '17:00'), d('09:00', '17:00'), d('08:00', '17:00'), d('08:00', '18:00'), d('08:00', '20:00'), d('10:00', '14:00'), <Object>[]]};
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: DiscoverSettingsPage(auth: authOf((r) => j(disc(hours: hours))))));
    await settle(t);
    expect(find.text('Mon 08:00 to 17:00, other days differ; Sun closed'), findsOneWidget);
  });

  Future<void> openArea(WidgetTester t, Auth auth) async {
    t.view.physicalSize = const Size(390, 844);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
    await t.pumpWidget(
      TaskiemApp(
        mode: TkMode.light,
        home: Builder(
          builder: (c) => GestureDetector(
            behavior: HitTestBehavior.opaque,
            onTap: () => Navigator.of(c).push(PageRouteBuilder<void>(pageBuilder: (_, _, _) => DiscoverSettingsPage(auth: auth))),
            child: const Center(child: Text('HOME PAGE')),
          ),
        ),
      ),
    );
    await t.pump();
    await t.tap(find.text('HOME PAGE'));
    await settle(t);
    await t.tap(find.text('Area'));
    await settle(t);
    await t.enterText(find.byType(EditableText).last, 'Lekki');
    await t.pump();
  }

  for (final wait in [0, 160, 600]) {
    testWidgets('Area put away while it saves, answered $wait ms after: Discover stays open', (t) async {
      final ans = Completer<http.Response>();
      await openArea(t, authOf((r) => r.method == 'PUT' ? ans.future : j(disc(hours: wk, area: 'Yaba'))));
      await t.tap(find.text('Save'));
      await t.pump(const Duration(milliseconds: 50));
      await t.tap(find.text('Cancel'));
      await t.pump();
      if (wait > 0) await t.pump(Duration(milliseconds: wait));
      ans.complete(j(disc(hours: wk, area: 'Lekki')));
      await settle(t);
      await t.pump(const Duration(seconds: 1));
      expect(find.text('Discover'), findsWidgets);
      expect(find.text('Lekki'), findsOneWidget, reason: 'saved, on the row');
      await t.pump(const Duration(seconds: 7));
      await t.pump(const Duration(seconds: 1));
    });
  }

  testWidgets('Area put away, then refused: said, and as it was saved when opened again; Cancel alone keeps nothing', (t) async {
    final ans = Completer<http.Response>();
    await openArea(t, authOf((r) => r.method == 'PUT' ? ans.future : j(disc(hours: wk, area: 'Yaba'))));
    await t.tap(find.text('Save'));
    await t.pump(const Duration(milliseconds: 50));
    await t.tap(find.text('Cancel'));
    await settle(t);
    ans.complete(j({'error': 'That area is not one we know.'}, 400));
    await settle(t);
    expect(find.textContaining('not one we know'), findsOneWidget);
    await t.pump(const Duration(seconds: 7));
    await t.pump(const Duration(seconds: 1));
    String typed() => t.widget<EditableText>(find.byType(EditableText).last).controller.text;
    await t.tap(find.text('Area'));
    await settle(t);
    expect(typed(), 'Yaba');
    expect(find.textContaining('not one we know'), findsNothing);
    await t.enterText(find.byType(EditableText).last, 'Surulere');
    await t.pump();
    await t.tap(find.text('Cancel'));
    await settle(t);
    await t.tap(find.text('Area'));
    await settle(t);
    expect(typed(), 'Yaba');
  });
}
