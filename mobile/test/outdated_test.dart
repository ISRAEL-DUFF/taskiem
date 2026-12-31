// An app older than the server serves: Update Taskiem, left by Try again or
// by coming back to the app once the server serves it.

import 'dart:convert';

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:taskiem/api/transport.dart';
import 'package:taskiem/app/auth.dart';
import 'package:taskiem/app/session.dart';
import 'package:taskiem/main.dart';
import 'package:taskiem/screens/welcome.dart';

import 'auth_test.dart' show FakeServer;
import 'looks.dart';
import 'support.dart' show loadFonts;

void main() {
  setUpAll(loadFonts);

  Future<void> settle(WidgetTester t) async {
    for (var i = 0; i < 8; i++) {
      await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 30)));
      await t.pump();
    }
    await t.pump(const Duration(milliseconds: 500));
  }

  Future<void> comeBack(WidgetTester t) async {
    for (final s in [AppLifecycleState.inactive, AppLifecycleState.hidden, AppLifecycleState.paused, AppLifecycleState.hidden, AppLifecycleState.inactive, AppLifecycleState.resumed]) {
      t.binding.handleAppLifecycleStateChanged(s);
    }
    await settle(t);
  }

  testWidgets('left by Try again, or by coming back to the app', (t) async {
    t.view.physicalSize = const Size(390 * 2, 844 * 2);
    t.view.devicePixelRatio = 2;
    addTearDown(t.view.reset);
    final server = FakeServer();
    void lowest(String v) => server.answers['GET /v1/app/config'] = () => http.Response(jsonEncode({'min_version': v, 'passkeys': false, 'signup': true}), 200);
    lowest('0.2.0');
    final auth = Auth(
      transport: Transport(base: 'http://localhost', client: server.client()),
      store: SessionStore(MemoryKeyStore(), describe: () async => (name: 'A phone', platform: 'android')),
    );
    await t.runAsync(auth.start);
    await t.pumpWidget(TaskiemApp(auth: auth));
    await settle(t);
    expect(find.text('Update Taskiem'), findsOneWidget);
    await looks(t, 'update-taskiem');

    await t.tap(find.text('Try again'));
    await settle(t);
    expect(find.text('It still needs the update.'), findsOneWidget);
    server.offline = true;
    await t.tap(find.text('Try again'));
    await settle(t);
    expect(find.textContaining('could not be reached'), findsOneWidget);
    server.offline = false;
    lowest('0.1.0');
    await t.tap(find.text('Try again'));
    await settle(t);
    expect(find.byType(WelcomeScreen), findsOneWidget);

    // Open for a while, too old meanwhile; then served again.
    auth.now = () => DateTime.now().add(const Duration(minutes: 11));
    lowest('0.2.0');
    await comeBack(t);
    expect(find.text('Update Taskiem'), findsOneWidget);
    lowest('0.1.0');
    await comeBack(t);
    expect(find.byType(WelcomeScreen), findsOneWidget);
  });
}
