import 'dart:convert';

import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:taskiem/api/transport.dart';
import 'package:taskiem/app/auth.dart';
import 'package:taskiem/app/session.dart';

/// A stand-in server: answers by method and path, and keeps what it was sent.
class FakeServer {
  final calls = <({String method, String path, Map<String, dynamic>? body, String? auth})>[];
  final answers = <String, http.Response Function()>{};
  bool offline = false;

  http.Client client() => MockClient((req) async {
        if (offline) throw http.ClientException('no network');
        calls.add((
          method: req.method,
          path: req.url.path,
          body: req.body.isEmpty ? null : jsonDecode(req.body) as Map<String, dynamic>,
          auth: req.headers['Authorization'],
        ));
        final a = answers['${req.method} ${req.url.path}'];
        return a == null ? http.Response(jsonEncode({'error': 'not found'}), 404) : a();
      });
}

http.Response json(Object body, [int status = 200]) => http.Response(jsonEncode(body), status);

const me = {'tenant_id': 't1', 'tenant_name': 'Ada Foods', 'auth_method': 'password', 'permissions': <String>[], 'roles': ['owner']};

void main() {
  late FakeServer server;
  late MemoryKeyStore keys;
  Auth auth() => Auth(
        transport: Transport(base: 'http://localhost', client: server.client()),
        store: SessionStore(keys, describe: () async => (name: 'Ada\'s Tecno', platform: 'android')),
      );

  setUp(() {
    server = FakeServer();
    keys = MemoryKeyStore();
    server.answers['GET /v1/me'] = () => json(me);
  });

  test('signing in asks for a session for this phone, and keeps it', () async {
    server.answers['POST /v1/auth/login'] = () => json({'token': 'tok-1', 'tenant_id': 't1', 'user_id': 'u1'});
    final a = auth();
    await a.signIn('ada@example.com', 'correct horse battery');
    final login = server.calls.firstWhere((c) => c.path == '/v1/auth/login');
    expect(login.body!['bearer'], isTrue);
    final device = login.body!['device'] as Map<String, dynamic>;
    expect(device['name'], 'Ada\'s Tecno');
    expect(device['platform'], 'android');
    expect(device['id'], matches(RegExp(r'^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$')));
    expect(keys.values['token'], 'tok-1');
    expect(a.state, AuthState.signedIn);
    expect(a.restored, isFalse);
    expect(a.me!.tenantName, 'Ada Foods');
    expect(server.calls.last.auth, 'Bearer tok-1');
  });

  test('the same install names the same phone every time', () async {
    server.answers['POST /v1/auth/login'] = () => json({'token': 'tok-1'});
    await auth().signIn('ada@example.com', 'x');
    await auth().signIn('ada@example.com', 'x');
    final ids = server.calls.where((c) => c.path == '/v1/auth/login').map((c) => (c.body!['device'] as Map)['id']).toSet();
    expect(ids.length, 1);
  });

  test('a wrong password is the server\'s words, and nothing is kept', () async {
    server.answers['POST /v1/auth/login'] = () => json({'error': 'invalid email or password'}, 401);
    final a = auth();
    await expectLater(a.signIn('ada@example.com', 'nope'), throwsA(isA<ApiError>().having((e) => e.message, 'message', 'invalid email or password')));
    expect(keys.values['token'], isNull);
  });

  test('the code: asked for, then signed in with, for this phone', () async {
    server.answers['POST /v1/auth/chat/start'] = () => json({'status': 'If this number is on a Taskiem account, we have sent a code.', 'expires_in': 600}, 202);
    server.answers['POST /v1/auth/chat/verify'] = () => json({'token': 'tok-2'});
    final a = auth();
    expect(await a.sendCode('08031234567'), startsWith('If this number'));
    await a.signInWithCode('08031234567', '123456');
    final v = server.calls.firstWhere((c) => c.path == '/v1/auth/chat/verify');
    expect(v.body!['code'], '123456');
    expect(v.body!['bearer'], isTrue);
    expect(v.body!['device'], isNotNull);
    expect(keys.values['token'], 'tok-2');
  });

  test('opening the app: a kept session is used; one that has ended is forgotten', () async {
    keys.values['token'] = 'kept';
    final a = auth();
    await a.start();
    expect(a.state, AuthState.signedIn);
    expect(a.restored, isTrue);
    expect(server.calls.last.path, '/v1/me');
    expect(server.calls.last.auth, 'Bearer kept');

    server.answers['GET /v1/me'] = () => json({'error': 'unauthenticated'}, 401);
    final b = auth();
    await b.start();
    expect(b.state, AuthState.signedOut);
    expect(keys.values['token'], isNull);
  });

  test('opening the app offline keeps the person signed in', () async {
    keys.values['token'] = 'kept';
    server.offline = true;
    final a = auth();
    await a.start();
    expect(a.state, AuthState.signedIn);
    expect(keys.values['token'], 'kept');
  });

  test('nothing kept: sign in', () async {
    final a = auth();
    await a.start();
    expect(a.state, AuthState.signedOut);
    // Only the app's config was asked for: nothing with a session.
    expect(server.calls.map((c) => c.path), ['/v1/app/config']);
  });

  test('signing out ends the session on the server, and forgets it here even offline', () async {
    keys.values['token'] = 'kept';
    server.answers['POST /v1/auth/logout'] = () => http.Response('', 204);
    final a = auth();
    await a.start();
    await a.signOut();
    expect(server.calls.last.path, '/v1/auth/logout');
    expect(keys.values['token'], isNull);
    expect(a.state, AuthState.signedOut);

    keys.values['token'] = 'kept';
    final b = auth();
    await b.start();
    server.offline = true;
    await b.signOut();
    expect(keys.values['token'], isNull);
    expect(b.state, AuthState.signedOut);
  });

  test('switching business keeps this phone signed in, in the other business', () async {
    keys.values['token'] = 'kept';
    server.answers['POST /v1/me/switch'] = () => json({'token': 'tok-b', 'tenant_id': 't2', 'user_id': 'u1'});
    final a = auth();
    await a.start();
    expect(a.restored, isTrue);
    server.answers['GET /v1/me'] = () => json({...me, 'tenant_id': 't2', 'tenant_name': 'Bayo Rice'});
    await a.switchTo('t2');
    final sw = server.calls.firstWhere((c) => c.path == '/v1/me/switch');
    expect(sw.body!['tenant_id'], 't2');
    expect(sw.auth, 'Bearer kept');
    expect(keys.values['token'], 'tok-b');
    expect(a.me!.tenantName, 'Bayo Rice');
    // Not a new sign-in: the lock's view of it is unchanged.
    expect(a.restored, isTrue);
  });

  test('versions compare by number', () {
    expect(olderThan('0.1.0', '0.1.0'), isFalse);
    expect(olderThan('0.1.0', '0.2.0'), isTrue);
    expect(olderThan('0.9.0', '0.10.0'), isTrue);
    expect(olderThan('1.0.0+5', '0.10.0'), isFalse);
    expect(olderThan('0.1', '0.1.1'), isTrue);
  });

  test('an app older than the server serves asks to be updated', () async {
    keys.values['token'] = 'kept';
    server.answers['GET /v1/app/config'] = () => json({'min_version': '0.2.0', 'passkeys': false, 'signup': true});
    final a = auth();
    await a.start();
    expect(a.state, AuthState.outdated);
    server.answers['GET /v1/app/config'] = () => json({'min_version': '0.1.0', 'passkeys': false, 'signup': true});
    final b = auth();
    await b.start();
    expect(b.state, AuthState.signedIn);
  });

  test('come back to, the app asks again: after ten minutes, always when too old', () async {
    void lowest(String v) => server.answers['GET /v1/app/config'] = () => json({'min_version': v, 'passkeys': false, 'signup': true});
    int asked() => server.calls.where((c) => c.path == '/v1/app/config').length;
    for (final token in [null, 'kept']) {
      server.calls.clear();
      server.offline = false;
      if (token != null) keys.values['token'] = token;
      lowest('0.1.0');
      final a = auth();
      final open = token == null ? AuthState.signedOut : AuthState.signedIn;
      var at = DateTime(2027, 1, 15, 9);
      a.now = () => at;
      await a.start();
      expect(a.state, open);
      lowest('0.2.0');
      at = at.add(const Duration(minutes: 9));
      await a.again();
      expect(asked(), 1, reason: 'not at every look');
      at = at.add(const Duration(minutes: 2));
      await a.again();
      expect(a.state, AuthState.outdated);

      // Still too old, then not reached: it stays, and says which.
      expect(await a.tryAgain(), isTrue);
      server.offline = true;
      expect(await a.tryAgain(), isFalse);
      expect(a.state, AuthState.outdated);
      server.offline = false;
      lowest('0.1.0');
      await a.again();
      expect(a.state, open, reason: 'the server serves it again');
      if (token != null) expect(a.restored, isTrue, reason: 'the phone\'s lock is asked for');
    }
  });

  test('too old from the start: goes on once the server serves it', () async {
    keys.values['token'] = 'kept';
    server.answers['GET /v1/app/config'] = () => json({'min_version': '0.2.0', 'passkeys': false, 'signup': true});
    final a = auth();
    await a.start();
    expect(a.state, AuthState.outdated);
    server.answers['GET /v1/app/config'] = () => json({'min_version': '0.1.0', 'passkeys': false, 'signup': true});
    await a.again();
    expect(a.state, AuthState.signedIn);
    expect(server.calls.last.auth, 'Bearer kept');
  });

  test('a session ended while the app is open signs this phone out', () async {
    keys.values['token'] = 'kept';
    final a = auth();
    await a.start();
    expect(a.state, AuthState.signedIn);
    server.answers['GET /v1/me/devices'] = () => json({'error': 'unauthenticated'}, 401);
    await expectLater(a.api.listDevices(), throwsA(isA<ApiError>()));
    await Future<void>.delayed(Duration.zero);
    expect(a.state, AuthState.signedOut);
    expect(keys.values['token'], isNull);
  });

  test('a 403 on opening keeps the session: held, not ended', () async {
    keys.values['token'] = 'kept';
    server.answers['GET /v1/me'] = () => json({'error': 'administrators sign in with a passkey: add one to continue', 'enrol_passkey': true}, 403);
    final a = auth();
    await a.start();
    expect(a.state, AuthState.signedIn);
    expect(keys.values['token'], 'kept');
  });

  test('no network answer in time counts as offline', () async {
    final slow = Transport(
      base: 'http://localhost',
      timeout: const Duration(milliseconds: 50),
      client: MockClient((_) => Future.delayed(const Duration(seconds: 2), () => http.Response('{}', 200))),
    );
    await expectLater(slow.send('GET', '/v1/me'), throwsA(isA<Offline>()));
  });
}
