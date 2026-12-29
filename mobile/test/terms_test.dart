// New terms asked of people already signed in (lib/screens/terms.dart), and
// the versions shown sent with every yes.

import 'dart:convert';

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:taskiem/api/api.g.dart';
import 'package:taskiem/api/transport.dart';
import 'package:taskiem/app/auth.dart';
import 'package:taskiem/app/links.dart';
import 'package:taskiem/app/session.dart';
import 'package:taskiem/main.dart';
import 'package:taskiem/screens/sign_up.dart';
import 'package:taskiem/screens/welcome.dart';
import 'package:taskiem/screens/you.dart';
import 'package:taskiem/theme/theme.dart';

import 'auth_test.dart' show FakeServer;
import 'everyone_test.dart' show personalMe, press, typeIn;
import 'looks.dart';
import 'support.dart' show loadFonts;

http.Response _json(Object body, [int status = 200]) => http.Response(jsonEncode(body), status, headers: {'content-type': 'application/json; charset=utf-8'});

Map<String, dynamic> _asked(String terms, [String privacy = '2027-01-15']) => {'url': 'https://taskiem.test/terms/$terms', 'terms_version': terms, 'privacy_version': privacy};

http.Response _changed() => _json({
  'error': 'Our terms or privacy notice changed while this was open. Read them, then answer again.',
  'terms_changed': true,
  'terms': _asked('2027-02-01'),
}, 409);

void main() {
  setUpAll(loadFonts);

  Future<void> settle(WidgetTester t) async {
    for (var i = 0; i < 8; i++) {
      await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 30)));
      await t.pump();
    }
    await t.pump(const Duration(milliseconds: 500));
  }

  Auth auth(FakeServer server) => Auth(
    transport: Transport(base: 'http://localhost', client: server.client()),
    store: SessionStore(MemoryKeyStore(), describe: () async => (name: 'A phone', platform: 'android')),
  );

  const line = 'Read and agree to Taskiem\'s terms';
  const news = 'New prices from 1 February';

  Future<FakeServer> open(WidgetTester t, {bool business = false}) async {
    t.view.physicalSize = const Size(390 * 2, 844 * 2);
    t.view.devicePixelRatio = 2;
    addTearDown(t.view.reset);
    final server = FakeServer();
    final me = {
      ...personalMe(),
      if (business) ...{'tenant_id': 'b1', 'tenant_name': 'Mama’s Kitchen', 'tenant_kind': 'business', 'personal': false, 'roles': ['owner']},
      'terms': _asked('2027-01-15'),
    };
    // Asked until it is answered.
    server.answers['GET /v1/me'] = () => _json({...me, if (server.calls.any((c) => c.path == '/v1/me/terms')) 'terms': null});
    server.answers['POST /v1/me/terms'] = () => _json({'accepted': true});
    server.answers['GET /v1/me/announcement'] = () => _json({
      'announcement': {'id': '0190f0c2-0000-7000-8000-000000000001', 'title': news, 'words': 'Plans cost a little more.', 'until': '2027-02-01T23:00:00Z', 'seen': true},
    });
    final a = auth(server)
      ..transport.token = 'tok-p'
      ..me = Me.fromJson(me)
      ..state = AuthState.signedIn;
    await t.pumpWidget(business ? TaskiemApp(auth: a) : TaskiemApp(home: YouHome(auth: a)));
    await settle(t);
    return server;
  }

  List<Object?> answers(FakeServer s) => [for (final c in s.calls) if (c.path == '/v1/me/terms') c.body];

  testWidgets('asked over the bar until answered: read, then agree', (t) async {
    final was = openInBrowser;
    addTearDown(() => openInBrowser = was);
    Uri? opened;
    openInBrowser = (u) async {
      opened = u;
      return true;
    };
    final server = await open(t);
    expect(find.text(line), findsOneWidget);
    expect(find.text(news), findsNothing, reason: 'one line at a time');
    await looks(t, 'terms-line');
    // Closed without an answer: still asked.
    await t.tap(find.text(line));
    await settle(t);
    await looks(t, 'terms-open');
    await t.tapAt(const Offset(195, 40));
    await settle(t);
    expect(find.text('I agree'), findsNothing);
    expect(answers(server), isEmpty);

    await t.tap(find.text(line));
    await settle(t);
    await t.tap(find.text('Read them'));
    await settle(t);
    expect(opened, Uri.parse('https://taskiem.test/terms/2027-01-15'));
    await t.tap(find.text('I agree'));
    await settle(t);
    expect(answers(server), [{'accept': true, 'terms_version': '2027-01-15', 'privacy_version': '2027-01-15'}]);
    expect(find.text(line), findsNothing);
    expect(find.text(news), findsOneWidget);
  });

  testWidgets('in a business too: Not now is an answer', (t) async {
    final server = await open(t, business: true);
    await t.tap(find.text(line));
    await settle(t);
    await t.tap(find.text('Not now'));
    await settle(t);
    expect(answers(server), [{'accept': false, 'terms_version': '2027-01-15', 'privacy_version': '2027-01-15'}]);
    expect(find.text(line), findsNothing);
    await t.pumpWidget(const SizedBox());
    await t.pump(const Duration(seconds: 5));
  });

  testWidgets('changed while it was open: said, and the new ones are answered', (t) async {
    final server = await open(t);
    server.answers['POST /v1/me/terms'] = _changed;
    await t.tap(find.text(line));
    await settle(t);
    await t.tap(find.text('I agree'));
    await settle(t);
    expect(find.textContaining('changed while this was open'), findsOneWidget);
    server.answers['POST /v1/me/terms'] = () => _json({'accepted': true});
    await t.tap(find.text('I agree'));
    await settle(t);
    expect(answers(server).last, {'accept': true, 'terms_version': '2027-02-01', 'privacy_version': '2027-01-15'});
    expect(find.text(line), findsNothing);
  });

  testWidgets('a new account agrees to those shown, and reads others that came since', (t) async {
    t.view.physicalSize = const Size(390, 1400);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
    final server = FakeServer();
    server.answers['GET /v1/signup'] = () => _json({'enabled': false, 'terms': _asked('2027-01-15')});
    server.answers['POST /v1/auth/phone/verify'] = () => _json({'status': 'new', 'ticket': 'tk-1', 'expires_in': 900});
    server.answers['POST /v1/auth/phone/create'] = _changed;
    await t.pumpWidget(TaskiemApp(home: WelcomeScreen(auth: auth(server)..state = AuthState.signedOut, step: WelcomeStep.code, phone: '+2348031230000')));
    await settle(t);
    await typeIn(t, find.byKey(const ValueKey('code')), '123456');
    await press(t, 'Continue');
    await typeIn(t, find.byKey(const ValueKey('name')), 'Tolu Ade');
    await press(t, 'I\'m 18 or over');
    Future<void> agree() async {
      await t.tap(find.textContaining('I agree to Taskiem\'s'));
      await settle(t);
      await press(t, 'Create');
    }

    Map<String, dynamic> sent() => server.calls.lastWhere((c) => c.path == '/v1/auth/phone/create').body!;
    await agree();
    expect(sent()['terms_version'], '2027-01-15');
    expect(find.textContaining('changed while this was open'), findsOneWidget);
    // The tick is off again.
    await press(t, 'Create');
    expect(find.text('Agree to the terms and privacy notice to go on.'), findsOneWidget);
    await agree();
    expect(sent()['terms_version'], '2027-02-01');
  });

  testWidgets('signing up with email the same', (t) async {
    t.view.physicalSize = const Size(390, 1400);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
    final server = FakeServer();
    server.answers['GET /v1/signup'] = () => _json({'enabled': true, 'terms': _asked('2027-01-15')});
    server.answers['POST /v1/signup'] = _changed;
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: SignUpScreen(auth: auth(server))));
    await settle(t);
    final fields = find.byType(EditableText);
    await t.tap(find.text(signupKinds.first.short));
    for (final (i, words) in ['Ada Foods', 'Ada', 'ada@example.com', 'madeup-key-long-enough'].indexed) {
      await t.enterText(fields.at(i), words);
    }
    Future<void> agree() async {
      await t.tap(find.textContaining('I agree to Taskiem\'s'));
      await settle(t);
      await press(t, 'Create account');
    }

    await agree();
    expect(server.calls.last.body!['terms_version'], '2027-01-15');
    expect(find.textContaining('changed while this was open'), findsOneWidget);
    await press(t, 'Create account');
    expect(find.text('Agree to the terms and privacy notice to go on.'), findsOneWidget);
    await agree();
    expect(server.calls.last.body!['terms_version'], '2027-02-01');
  });
}
