// The way in as it looks, in the open look: the phone, the code, a
// business's chat link, signing in with email and with a code, signing up,
// a forgotten password, and the lock.

import 'dart:convert';

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:taskiem/api/transport.dart';
import 'package:taskiem/app/auth.dart';
import 'package:taskiem/app/lock.dart';
import 'package:taskiem/app/session.dart';
import 'package:taskiem/main.dart';
import 'package:taskiem/screens/app_sign_up.dart';
import 'package:taskiem/screens/chat_link.dart';
import 'package:taskiem/screens/forgot_password.dart';
import 'package:taskiem/screens/sign_in.dart';
import 'package:taskiem/screens/sign_up.dart';
import 'package:taskiem/screens/welcome.dart';
import 'package:taskiem/kit/motion.dart' show tkRepeatingMotion;
import 'package:taskiem/kit/way_in.dart';
import 'package:taskiem/theme/theme.dart';

import 'auth_test.dart' show FakeServer;
import 'lock_test.dart' show FakeUnlocker;
import 'looks.dart';
import 'support.dart' show loadFonts;

http.Response _json(Object body, [int status = 200]) => http.Response(jsonEncode(body), status, headers: {'content-type': 'application/json; charset=utf-8'});

Auth _auth(FakeServer server) => Auth(
  transport: Transport(base: 'http://localhost', client: server.client()),
  store: SessionStore(MemoryKeyStore(), describe: () async => (name: 'Test phone', platform: 'android')),
);

Map<String, dynamic> _card({bool chats = true, bool open = true, bool whatsapp = true}) => {
  'name': 'Mama’s Kitchen',
  'tagline': 'Jollof, small chops and drinks',
  'area': 'Yaba, Lagos',
  'open_now': open,
  'takes_chats': chats,
  'code': 'k7m2q9x4pz',
  'link': 'https://app.taskiem.com/m/k7m2q9x4pz',
  'words': '',
  'choices': [if (chats) 'taskiem', if (whatsapp) 'whatsapp'],
  if (whatsapp) 'whatsapp': {'number': '+2348031112222', 'link': 'https://wa.me/2348031112222'},
  'hours': {
    'days': [
      for (var i = 0; i < 5; i++) [{'open': '09:00', 'close': '18:00'}],
      [{'open': '10:00', 'close': '16:00'}],
      <Object>[],
    ],
  },
};

void main() {
  setUpAll(loadFonts);

  Future<void> settle(WidgetTester t) async {
    for (var i = 0; i < 6; i++) {
      await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 30)));
      await t.pump();
    }
    await t.pump(const Duration(milliseconds: 400));
  }

  Future<FakeServer> open(WidgetTester t, Widget Function(Auth auth) home, {double tall = 844, void Function(FakeServer s)? answers}) async {
    t.view.physicalSize = Size(390, tall);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
    final server = FakeServer();
    server.answers['GET /v1/signup'] = () => _json({'enabled': true, 'terms': {'url': 'https://taskiem.com/terms', 'terms_version': '1', 'privacy_version': '1'}});
    answers?.call(server);
    final auth = _auth(server)..state = AuthState.signedOut;
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: home(auth)));
    await settle(t);
    return server;
  }

  double art(WidgetTester t) => t.getSize(find.byType(TkLifeArt)).height;

  Future<void> press(WidgetTester t, String words) async {
    await t.ensureVisible(find.bySemanticsLabel(words).last);
    await t.pump();
    await t.tap(find.bySemanticsLabel(words).last);
    await settle(t);
  }

  testWidgets('the phone, a number that is wrong, the code and a wrong one', (t) async {
    await open(
      t,
      (a) => WelcomeScreen(auth: a, onEmail: () {}, onSignUp: () {}),
      answers: (s) {
        s.answers['POST /v1/auth/phone/start'] = () => _json({'sent_via': 'whatsapp', 'expires_in': 600}, 202);
        s.answers['POST /v1/auth/phone/verify'] = () => _json({'error': 'That code is not right.', 'code_wrong': true}, 401);
      },
    );
    expect(find.text('Sign up your business with email'), findsOneWidget);
    await looks(t, 'welcome');
    await t.enterText(find.byType(EditableText), '0803');
    await press(t, 'Continue');
    expect(find.text('That doesn\'t look like a phone number.'), findsOneWidget);
    await looks(t, 'welcome-wrong');
    await t.enterText(find.byType(EditableText), '0803 123 4567');
    await press(t, 'Continue');
    expect(find.text('Enter the code'), findsOneWidget);
    await t.enterText(find.byType(EditableText), '4821');
    await t.pump();
    await looks(t, 'welcome-code');
    await t.enterText(find.byType(EditableText), '482193');
    await t.pump();
    await press(t, 'Continue');
    await looks(t, 'welcome-code-wrong');
    // What was wrong goes as the code is typed again.
    await t.enterText(find.byType(EditableText), '48');
    await t.pump();
    expect(find.text('That code is not right. Check it, or ask for a new one.'), findsNothing);
    await t.pumpWidget(const SizedBox());
  });

  testWidgets('life on Taskiem: floats, folds away for the keyboard, stands still for who asks', (t) async {
    tkRepeatingMotion = true;
    addTearDown(() => tkRepeatingMotion = false);
    await open(t, (a) => WelcomeScreen(auth: a, onEmail: () {}, onSignUp: () {}), tall: 700, answers: (s) => s.answers['POST /v1/auth/phone/start'] = () => _json({'sent_via': 'whatsapp', 'expires_in': 600}, 202));
    await t.pump(const Duration(seconds: 3));
    Offset order() => t.getTopLeft(find.text('Two plates of jollof, please'));
    final was = order();
    await t.pump(const Duration(milliseconds: 900));
    expect((order() - was).distance, inExclusiveRange(0.3, 12));
    expect(find.bySemanticsLabel(RegExp('jollof')), findsNothing, reason: 'a picture: a screen reader is not told of it');

    // The keyboard: it folds, and the number and its button are in view.
    await t.tap(find.byType(EditableText));
    t.view.viewInsets = const FakeViewPadding(bottom: 290);
    await t.pump();
    await t.pump(const Duration(milliseconds: 400));
    await t.pump(const Duration(milliseconds: 400));
    expect(art(t), 0);
    expect(t.getBottomLeft(find.text('Continue')).dy, lessThan(700 - 290));
    await t.enterText(find.byType(EditableText), '0803 123 4567');

    // Down again, it is back, and what was typed is kept.
    t.view.viewInsets = FakeViewPadding.zero;
    await t.pump();
    await t.pump(const Duration(milliseconds: 400));
    expect(art(t), greaterThan(100));
    expect(find.text('0803 123 4567'), findsWidgets);

    // Sent from the keyboard: still folded while it is sent, not back for a
    // moment before the code's page.
    t.view.viewInsets = const FakeViewPadding(bottom: 290);
    await t.pump();
    await t.pump(const Duration(milliseconds: 400));
    await t.tap(find.text('Continue'));
    t.view.viewInsets = FakeViewPadding.zero;
    await t.pump();
    await t.pump(const Duration(milliseconds: 400));
    if (find.byType(TkLifeArt).evaluate().isNotEmpty) expect(art(t), 0);
    await settle(t);
    expect(find.text('Enter the code'), findsOneWidget);
    expect(find.byType(TkLifeArt), findsNothing);
    await t.pumpWidget(const SizedBox());

    // Less motion asked for: it is simply there, and does not move.
    t.platformDispatcher.accessibilityFeaturesTestValue = const FakeAccessibilityFeatures(disableAnimations: true);
    addTearDown(t.platformDispatcher.clearAccessibilityFeaturesTestValue);
    await open(t, (a) => WelcomeScreen(key: const ValueKey(2), auth: a, onEmail: () {}));
    final still = order();
    await t.pump(const Duration(seconds: 2));
    expect(order(), still);
    await t.pumpWidget(const SizedBox());
  });

  testWidgets('no passkeys on the server: the two apps alone', (t) async {
    await open(t, (a) => SignInScreen(auth: a, passkeys: false, onPhone: () {}));
    expect(find.bySemanticsLabel('Sign in with a passkey'), findsNothing);
    expect(find.text('A code on WhatsApp or Telegram'), findsOneWidget);
  });

  testWidgets('from a chat link: who it opens a chat with; taking no chats here; a link that stopped', (t) async {
    await open(t, (a) => WelcomeScreen(auth: a, onEmail: () {}, chatCode: 'k7m2q9x4pz'), tall: 1000, answers: (s) => s.answers['GET /v1/chat-links/k7m2q9x4pz'] = () => _json(_card()));
    expect(find.text('Sign in to chat with Mama’s Kitchen'), findsOneWidget);
    expect(find.text('Mon to Fri'), findsOneWidget);
    expect(find.text('Chat on WhatsApp instead'), findsOneWidget);
    await looks(t, 'welcome-link');

    await open(t, (a) => WelcomeScreen(key: const ValueKey(2), auth: a, onEmail: () {}, chatCode: 'k7m2q9x4pz'), tall: 1000, answers: (s) => s.answers['GET /v1/chat-links/k7m2q9x4pz'] = () => _json(_card(chats: false, open: false)));
    expect(find.text('Or sign in to Taskiem'), findsOneWidget);
    await looks(t, 'welcome-link-away');

    await open(t, (a) => WelcomeScreen(key: const ValueKey(3), auth: a, onEmail: () {}, chatCode: 'k7m2q9x4pz'), tall: 1000, answers: (s) => s.answers['GET /v1/chat-links/k7m2q9x4pz'] = () => _json({'gone': true, 'error': 'This link no longer works. Ask the business for its new link.'}, 410));
    expect(find.text('Welcome to Taskiem'), findsOneWidget);
    await looks(t, 'welcome-link-gone');
  });

  testWidgets('a chat link, signed in already: both ways, and a phone to add first', (t) async {
    await open(
      t,
      (a) => ChatLinkScreen(auth: a, code: 'k7m2q9x4pz'),
      answers: (s) {
        s.answers['GET /v1/chat-links/k7m2q9x4pz'] = () => _json(_card());
        s.answers['POST /v1/me/chats'] = () => _json({'error': 'Add your phone number first, so Mama’s Kitchen can reach you.'}, 409);
      },
    );
    await looks(t, 'chat-link');
    await press(t, 'Chat on Taskiem');
    expect(find.text('Add your phone'), findsOneWidget);
    await looks(t, 'chat-link-phone');

    await open(t, (a) => ChatLinkScreen(key: const ValueKey(2), auth: a, code: 'oldcode123'), answers: (s) => s.answers['GET /v1/chat-links/oldcode123'] = () => _json({'gone': true, 'error': 'This link no longer works. Ask the business for its new link.'}, 410));
    await looks(t, 'chat-link-gone');
  });

  testWidgets('signing in with email, and with a code', (t) async {
    await open(
      t,
      (a) => SignInScreen(auth: a, signup: false, onPhone: () {}, onForgot: (_) {}),
      tall: 900,
      answers: (s) => s.answers['POST /v1/auth/chat/start'] = () => _json({'expires_in': 600, 'status': 'We sent a code to your WhatsApp. It works for 10 minutes.'}, 202),
    );
    await looks(t, 'sign-in');
    await press(t, 'Sign in with a code on WhatsApp');
    expect(find.text('Sign in with a code'), findsOneWidget);
    await looks(t, 'sign-in-chat');
    await t.enterText(find.byType(EditableText), '0803 123 4567');
    await press(t, 'Send me a code');
    await t.enterText(find.byType(EditableText), '48');
    await t.pump();
    expect(find.text('Enter the code'), findsOneWidget);
    await looks(t, 'sign-in-chat-code');
  });

  testWidgets('signing up with email, and as on WhatsApp', (t) async {
    await open(t, (a) => SignUpScreen(auth: a, onSignIn: () {}), tall: 1340);
    await t.enterText(find.byType(EditableText).at(0), 'Ada Stores');
    await press(t, 'I sell things');
    await t.enterText(find.byType(EditableText).at(1), 'Ada Obi');
    await t.pump();
    await looks(t, 'sign-up');
    await press(t, 'Create account');
    expect(find.text('Give your email.'), findsOneWidget);

    await open(t, (a) => AppSignUpScreen(key: const ValueKey(2), auth: a, onSignIn: () {}, onEmail: () {}));
    await looks(t, 'sign-up-app');
  });

  testWidgets('a forgotten password: the link asked for, a new one, saved', (t) async {
    await open(t, (a) => ForgotPasswordScreen(auth: a, email: 'ada@adastores.ng', onBack: () {}), answers: (s) => s.answers['POST /v1/auth/password/forgot'] = () => _json({'status': 'ok'}, 202));
    await looks(t, 'forgot-password');
    await press(t, 'Email me a link');
    await looks(t, 'forgot-password-sent');

    await open(t, (a) => ResetPasswordScreen(key: const ValueKey(2), auth: a, token: 'x.y', onDone: () {}), answers: (s) => s.answers['POST /v1/auth/password/reset'] = () => _json({'status': 'ok'}));
    await looks(t, 'new-password');
    await t.enterText(find.byType(EditableText).at(0), 'jollof on a friday');
    await t.enterText(find.byType(EditableText).at(1), 'jollof on a friday');
    await press(t, 'Save the new password');
    expect(find.text('Password saved'), findsOneWidget);
    await looks(t, 'new-password-saved');
  });

  testWidgets('the app locked', (t) async {
    t.view.physicalSize = const Size(390, 844);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: AppLock(active: true, unlocker: FakeUnlocker()..answer = false, child: const Text('The chats'))));
    await settle(t);
    expect(find.text('Taskiem is locked'), findsOneWidget);
    await looks(t, 'app-locked');
  });
}
