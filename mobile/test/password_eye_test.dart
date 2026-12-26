// The eye at the end of every password box (TkField(obscure:), a secret
// TkTextBox): hidden as typed; Show password reads it in clear, Hide hides
// it again; the words, the caret and the autofill stay; never remembered.
// A PIN (CodeBoxes) has no eye.

import 'dart:convert';

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:taskiem/api/transport.dart';
import 'package:taskiem/app/auth.dart';
import 'package:taskiem/app/session.dart';
import 'package:taskiem/chat/approve.dart' show TkTextBox;
import 'package:taskiem/kit/kit.dart';
import 'package:taskiem/main.dart';
import 'package:taskiem/screens/sign_in.dart' show CodeBoxes;
import 'package:taskiem/theme/theme.dart';

import 'auth_test.dart' show FakeServer, me;
import 'support.dart' show loadFonts;

http.Response _json(Object body, [int status = 200]) => http.Response(jsonEncode(body), status, headers: {'content-type': 'application/json; charset=utf-8'});

/// The password box's own field (the second on the sign-in card).
EditableText _password(WidgetTester t) => t.widget<EditableText>(find.byType(EditableText).at(1));

void main() {
  setUpAll(loadFonts);

  Future<void> settle(WidgetTester t) async {
    for (var i = 0; i < 6; i++) {
      await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 30)));
      await t.pump();
    }
    await t.pumpAndSettle();
  }

  testWidgets('sign in: the password hidden, shown with the eye, hidden again; then signed in with it', (t) async {
    t.view.physicalSize = const Size(390, 1000);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
    final server = FakeServer();
    server.answers['GET /v1/signup'] = () => _json({'enabled': false});
    server.answers['GET /v1/app/config'] = () => _json(<String, Object>{});
    server.answers['POST /v1/auth/login'] = () => _json({'token': 'tok-1', 'tenant_id': 't1', 'user_id': 'u1'});
    server.answers['GET /v1/me'] = () => _json(me);
    final auth = Auth(
      transport: Transport(base: 'http://localhost', client: server.client()),
      store: SessionStore(MemoryKeyStore(), describe: () async => (name: 'Test phone', platform: 'android')),
    );
    await t.runAsync(auth.start);
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, auth: auth));
    await settle(t);
    await t.tap(find.bySemanticsLabel('Sign in with email'));
    await settle(t);

    await t.enterText(find.byType(EditableText).first, 'ada@adaskitchen.ng');
    await t.enterText(find.byType(EditableText).at(1), 'jollof on a friday');
    // The caret in the middle of the words, to see it stay there.
    _password(t).controller.selection = const TextSelection.collapsed(offset: 6);
    await t.pump();
    expect(_password(t).obscureText, isTrue, reason: 'hidden as typed');
    expect(_password(t).autofillHints, [AutofillHints.password]);
    expect(find.bySemanticsLabel('Hide password'), findsNothing);

    await t.tap(find.bySemanticsLabel('Show password'));
    await t.pump();
    expect(_password(t).obscureText, isFalse, reason: 'read in clear');
    expect(find.text('jollof on a friday'), findsOneWidget);
    expect(_password(t).controller.text, 'jollof on a friday');
    expect(_password(t).controller.selection, const TextSelection.collapsed(offset: 6), reason: 'the caret stays');
    expect(_password(t).autofillHints, [AutofillHints.password], reason: 'autofill kept');
    expect(find.bySemanticsLabel('Show password'), findsNothing);

    await t.tap(find.bySemanticsLabel('Hide password'));
    await t.pump();
    expect(_password(t).obscureText, isTrue, reason: 'hidden again');
    expect(_password(t).controller.text, 'jollof on a friday');

    await t.tap(find.bySemanticsLabel('Sign in'));
    await settle(t);
    final login = server.calls.lastWhere((c) => c.path == '/v1/auth/login').body!;
    expect(login['email'], 'ada@adaskitchen.ng');
    expect(login['password'], 'jollof on a friday');
    expect(auth.state, AuthState.signedIn);
  });

  Widget box(Widget child) => TaskiemApp(mode: TkMode.light, home: Center(child: Padding(padding: const EdgeInsets.all(16), child: child)));

  testWidgets('a password box starts hidden each time its screen opens', (t) async {
    final c = TextEditingController(text: 'a secret');
    addTearDown(c.dispose);
    await t.pumpWidget(box(TkField(key: const ValueKey('one'), label: 'Password', controller: c, obscure: true)));
    await t.pumpAndSettle();
    await t.tap(find.bySemanticsLabel('Show password'));
    await t.pump();
    expect(t.widget<EditableText>(find.byType(EditableText)).obscureText, isFalse);
    // The screen closed and opened again: a new box, hidden.
    await t.pumpWidget(box(TkField(key: const ValueKey('two'), label: 'Password', controller: c, obscure: true)));
    await t.pumpAndSettle();
    expect(t.widget<EditableText>(find.byType(EditableText)).obscureText, isTrue);
    expect(find.bySemanticsLabel('Show password'), findsOneWidget);
  });

  testWidgets('a box not hidden has no eye', (t) async {
    await t.pumpWidget(box(const TkField(label: 'Email')));
    await t.pumpAndSettle();
    expect(find.byKey(const ValueKey('secret-eye')), findsNothing);
  });

  testWidgets('a secret text box (a key) has the eye, named for what it hides', (t) async {
    final c = TextEditingController(text: 'sk_live_123');
    addTearDown(c.dispose);
    await t.pumpWidget(box(TkTextBox(controller: c, secret: true, secretWhat: 'key', plain: true)));
    await t.pumpAndSettle();
    expect(t.widget<EditableText>(find.byType(EditableText)).obscureText, isTrue);
    await t.tap(find.bySemanticsLabel('Show key'));
    await t.pump();
    expect(t.widget<EditableText>(find.byType(EditableText)).obscureText, isFalse);
    expect(c.text, 'sk_live_123');
    await t.tap(find.bySemanticsLabel('Hide key'));
    await t.pump();
    expect(t.widget<EditableText>(find.byType(EditableText)).obscureText, isTrue);
  });

  testWidgets('a PIN stays hidden: no eye on code boxes', (t) async {
    final c = TextEditingController();
    addTearDown(c.dispose);
    await t.pumpWidget(box(CodeBoxes(controller: c, length: 4, obscure: true, hint: 'Your PIN')));
    await t.pumpAndSettle();
    expect(find.byKey(const ValueKey('secret-eye')), findsNothing);
  });
}
