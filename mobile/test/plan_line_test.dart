// The Taskiem plan on the phone's home (screens/plan_line.dart): what the
// web's bar says, to whoever pays for it, with where to pay and no way to
// pay in the app.

import 'dart:convert';

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:taskiem/api/api.g.dart';
import 'package:taskiem/api/transport.dart';
import 'package:taskiem/app/auth.dart';
import 'package:taskiem/app/session.dart';
import 'package:taskiem/main.dart';
import 'package:taskiem/screens/plan_line.dart';
import 'package:taskiem/theme/theme.dart';

import 'auth_test.dart' show FakeServer;
import 'support.dart' show loadFonts, snap;

void main() {
  setUpAll(loadFonts);
  const message = 'Your trial ends on 14 January 2027. Choose a plan to keep going.';

  Future<FakeServer> show(WidgetTester t, {required List<String> can, Object? banner}) async {
    t.view.physicalSize = const Size(390, 844);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
    final server = FakeServer();
    server.answers['GET /v1/billing/status'] = () => http.Response(jsonEncode({'status': 'trial', 'banner': banner}), 200, headers: {'content-type': 'application/json'});
    final auth = Auth(
      transport: Transport(base: 'http://localhost', token: 'tok', client: server.client()),
      store: SessionStore(MemoryKeyStore(), describe: () async => (name: 'Ada’s Tecno', platform: 'android')),
    );
    auth.me = Me.fromJson({'tenant_id': 't1', 'tenant_name': 'Ada Foods', 'auth_method': 'password', 'permissions': can});
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: Align(alignment: Alignment.bottomCenter, child: PlanLine(auth: auth, child: const Text('nothing new')))));
    for (var i = 0; i < 4; i++) {
      await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 20)));
      await t.pump();
    }
    return server;
  }

  testWidgets('says what the web says, and where it is paid', (t) async {
    await show(t, can: ['billing.manage'], banner: {'level': 'warning', 'message': message});
    expect(find.text(message), findsOneWidget);
    await t.tap(find.text(message));
    await t.pumpAndSettle();
    expect(find.textContaining('on the web, under Settings, then Billing'), findsOneWidget);
    await snap(t, 'plan-line');
    await t.tap(find.text('Close'));
    await t.pumpAndSettle();
    expect(find.textContaining('then Billing'), findsNothing);
  });

  testWidgets('nothing to say, or not theirs to pay: what was there', (t) async {
    await show(t, can: ['billing.manage']);
    expect(find.text('nothing new'), findsOneWidget);
    final server = await show(t, can: ['run.read'], banner: {'level': 'warning', 'message': message});
    expect(find.text('nothing new'), findsOneWidget);
    expect(server.calls, isEmpty);
  });
}
