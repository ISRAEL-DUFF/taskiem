import 'dart:async';
// The app with no connection, as WhatsApp works (docs/spec/mobile-app-
// explore-and-offline.md §3): it opens at once on what the phone kept,
// who is signed in included; the chats, a conversation and its files read
// offline; a message written offline is kept and goes once back; signing
// out leaves nothing behind.

import 'dart:convert';
import 'dart:io';
import 'dart:typed_data';

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:taskiem/api/api.g.dart';
import 'package:taskiem/api/transport.dart';
import 'package:taskiem/app/auth.dart';
import 'package:taskiem/app/session.dart';
import 'package:taskiem/app/store.dart';
import 'package:taskiem/chat/attachments.dart';
import 'package:taskiem/chat/chats.dart';
import 'package:taskiem/chat/conversation.dart';
import 'package:taskiem/chat/made_tools.dart' show MadeRun, MadeRuns;
import 'package:taskiem/main.dart';
import 'package:taskiem/school/score_reading.dart' show ReadingOutbox;
import 'package:taskiem/theme/theme.dart';

import 'support.dart';

const _link = '3af349e2-b776-4306-bdb8-10df59687c55';

void main() {
  setUpAll(loadFonts);
  late Directory tmp;
  late MemoryKeyStore keys;
  setUp(() {
    tmp = Directory.systemTemp.createTempSync('offline');
    LocalStore.enabled = true;
    LocalStore.dataRoot = () async => Directory('${tmp.path}/data');
    LocalStore.mediaRoot = () async => Directory('${tmp.path}/media');
    keys = MemoryKeyStore();
  });
  tearDown(() {
    LocalStore.current?.close();
    LocalStore.current = null;
    LocalStore.enabled = false;
    tmp.deleteSync(recursive: true);
  });

  /// The fixture's answers while [online] says so; else no connection.
  ({Auth auth, List<String> asked}) signedIn(Fixture f, bool Function() online, {Future<http.Response?> Function(http.Request)? also}) {
    final asked = <String>[];
    final a = f.auth(also: (req) async {
      if (!online()) throw http.ClientException('no connection');
      asked.add('${req.method} ${req.url.path}');
      return also?.call(req);
    });
    return (auth: a, asked: asked);
  }

  Future<void> settle(WidgetTester t) async {
    for (var i = 0; i < 6; i++) {
      await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 40)));
      await t.pump();
    }
  }

  test('a file seen once opens again from the phone, offline too', () async {
    final store = await LocalStore.open('t_u', keys);
    LocalStore.current = store;
    var fetched = 0;
    var online = true;
    final transport = Transport(
      base: 'http://localhost',
      token: 'x',
      client: MockClient((req) async {
        if (!online) throw http.ClientException('no connection');
        fetched++;
        return http.Response.bytes([1, 2, 3, 4], 200, headers: {'content-type': 'application/pdf'});
      }),
    );
    final m = LinkMessage(
      id: 'f1',
      link: 'L1',
      kind: 'file',
      mine: false,
      createdAt: DateTime.utc(2026, 11, 13),
      attachment: const LinkMessageAttachment(kind: 'pdf', size: 4, type: 'application/pdf'),
    );
    expect((await ChatFiles(transport).fetch(m))!.bytes, [1, 2, 3, 4]);
    // The phone's copy is written behind the answer (not awaited): wait
    // until it is there, not a fixed time a slow machine can outrun.
    for (var i = 0; i < 200 && await keptMedia(ChatFiles.path(m)) == null; i++) {
      await Future<void>.delayed(const Duration(milliseconds: 25));
    }
    online = false;
    // The app opened again: nothing in memory, no connection.
    expect((await ChatFiles(transport).fetch(m))!.bytes, [1, 2, 3, 4]);
    expect(fetched, 1);
  });

  test('opened offline: signed in at once as who was kept, permissions and all; a session the server ended signs out', () async {
    final f = Fixture('chats');
    // Signed in before: the token, and who it was, kept.
    var online = true;
    var meStatus = 200;
    final client = f.client(also: (req) async {
      if (!online) throw http.ClientException('no connection');
      if (req.url.path == '/v1/me' && meStatus != 200) return http.Response('{"error":"Session ended."}', meStatus);
      return null;
    });
    final first = Auth(transport: Transport(base: 'http://localhost', client: client), store: SessionStore(keys));
    await keys.write('token', 'tok');
    await first.start();
    expect(first.state, AuthState.signedIn);
    expect(first.local, isNotNull, reason: 'its store opened once who it is was known');
    first.local!.close();

    online = false;
    final later = Auth(transport: Transport(base: 'http://localhost', client: client), store: SessionStore(keys));
    await later.start();
    expect(later.state, AuthState.signedIn);
    expect(later.restored, isTrue);
    expect(later.can('link.manage'), isTrue, reason: 'permissions as kept');
    expect(later.me!.tenantName, f.json('/v1/me')['tenant_name']);
    later.local!.close();

    // Back online, the session ended meanwhile: signed out, nothing left.
    online = true;
    meStatus = 401;
    final ended = Auth(transport: Transport(base: 'http://localhost', client: client), store: SessionStore(keys));
    await ended.start();
    for (var i = 0; i < 20 && ended.state != AuthState.signedOut; i++) {
      await Future<void>.delayed(const Duration(milliseconds: 20));
    }
    expect(ended.state, AuthState.signedOut);
    expect(Directory('${tmp.path}/data').listSync(), isEmpty);
    expect(keys.values.keys.where((k) => k.startsWith('store-key:')), isEmpty);
  });

  testWidgets('the chats offline: as kept, said quietly; read whole again once back', (t) async {
    final f = Fixture('chats');
    final store = await t.runAsync(() => LocalStore.open('t_u', keys));
    var online = true;
    final s = signedIn(f, () => online);
    s.auth.local = store;
    final first = ChatsData(s.auth, now: () => f.at);
    await t.runAsync(first.load);
    expect(first.conversations, isNotEmpty);
    first.dispose();

    // The app opened again, offline: the list at once, as kept.
    online = false;
    final again = signedIn(f, () => online);
    again.auth.local = store;
    final chats = ChatsData(again.auth, now: () => f.at);
    expect(chats.loaded, isTrue);
    expect(chats.conversations.map((c) => c.name), first.conversations.map((c) => c.name));
    t.view.physicalSize = const Size(390, 844);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: ChatsScreen(data: chats)));
    await settle(t);
    expect(find.text('Bayo Rice Mills'), findsOneWidget, reason: 'drawn from what was kept, before any answer');
    await t.runAsync(chats.load);
    await t.pump();
    expect(find.textContaining('You’re offline. These are your chats as they were'), findsOneWidget);
    // Back.
    online = true;
    await t.runAsync(chats.load);
    await t.pump();
    expect(find.textContaining('You’re offline'), findsNothing);
    store!.close();
  });

  test('a conversation offline: as kept; a message written then is kept, and goes once back, once', () async {
    final f = Fixture('chat-tunde');
    final store = await LocalStore.open('t_u', keys);
    var online = true;
    final sent = <Map<String, dynamic>>[];
    final s = signedIn(
      f,
      () => online,
      also: (req) async {
        if (req.method == 'POST' && req.url.path == '/v1/link-chats/$_link/messages') {
          final b = jsonDecode(req.body) as Map<String, dynamic>;
          sent.add(b);
          return http.Response(
            jsonEncode({
              'message': {'id': 'm-new', 'link': _link, 'mine': true, 'kind': 'text', 'body': b['text'], 'created_at': f.at.toIso8601String()},
            }),
            201,
            headers: {'content-type': 'application/json'},
          );
        }
        return null;
      },
    );
    s.auth.local = store;
    final chats = ChatsData(s.auth, now: () => f.at);
    await chats.load();
    final conv = chats.conversations.firstWhere((c) => c.link == _link);
    final first = ConversationData(chats, conv, follow: false);
    await first.open();
    final shown = first.messages!.map((m) => m.id).toList();
    expect(shown, isNotEmpty);
    first.dispose();

    // Opened again with no connection: the messages as kept.
    online = false;
    final again = ConversationData(chats, conv, follow: false);
    await again.open();
    expect(again.messages!.map((m) => m.id), shown);
    expect(again.offline, isTrue);
    expect(again.error, isNull, reason: 'said quietly, not as an error');
    await again.send('Are you open tomorrow?');
    expect(again.outbox.single.failed, isFalse, reason: 'waiting with its clock, not failed');
    expect(store.outbox().single.json['text'], 'Are you open tomorrow?');
    again.dispose();

    // The app closed; back online later: it goes from the list's load, once.
    online = true;
    await chats.load();
    for (var i = 0; i < 20 && store.outbox().isNotEmpty; i++) {
      await Future<void>.delayed(const Duration(milliseconds: 20));
    }
    expect(store.outbox(), isEmpty);
    expect(sent.single['text'], 'Are you open tomorrow?');
    expect(sent.single['client_id'], isNotEmpty);
    store.close();
  });

  test('a conversation whose first read failed opens as usual once it is read: the unread marked, older ones offered', () async {
    final f = Fixture('chat-tunde');
    var online = true;
    final s = signedIn(f, () => online, also: (req) async {
      if (req.method != 'GET' || req.url.path != '/v1/link-chats/$_link/messages') return null;
      final page = f.json(req.url.path);
      final list = (page['messages'] as List).cast<Map<String, dynamic>>();
      list.last
        ..['mine'] = false
        ..['read_at'] = null;
      return http.Response(jsonEncode(page), 200, headers: {'content-type': 'application/json'});
    });
    final chats = ChatsData(s.auth, now: () => f.at);
    await chats.load();
    final d = ConversationData(chats, chats.conversations.firstWhere((c) => c.link == _link), follow: false);
    online = false;
    await d.open();
    expect(d.messages, isNull);
    expect(d.error, isNotNull);
    online = true;
    await d.pull();
    expect(d.messages, isNotEmpty);
    expect(d.error, isNull);
    expect(d.unread, isNotNull);
    d.dispose();
  });

  test('kept offline, an answer that cannot be read is not sent again and again (the "@Taskiem" loop of 21 November 2026)', () async {
    final f = Fixture('chat-tunde');
    final store = await LocalStore.open('t_u', keys);
    var online = true;
    var sends = 0;
    final s = signedIn(
      f,
      () => online,
      also: (req) async {
        if (req.method == 'POST' && req.url.path == '/v1/link-chats/$_link/messages') {
          sends++;
          // The old answer to "@Taskiem": Taskiem's words, no message.
          return http.Response(jsonEncode({'messages': []}), 202, headers: {'content-type': 'application/json'});
        }
        return null;
      },
    );
    s.auth.local = store;
    final chats = ChatsData(s.auth, now: () => f.at);
    await chats.load();
    final conv = chats.conversations.firstWhere((c) => c.link == _link);
    online = false;
    final c = ConversationData(chats, conv, follow: false);
    await c.open();
    await c.send('@Taskiem sold 5 butter');
    c.dispose();
    online = true;
    for (var n = 0; n < 3; n++) {
      await chats.load();
      for (var i = 0; i < 10; i++) {
        await Future<void>.delayed(const Duration(milliseconds: 20));
      }
    }
    expect(sends, 1);
    expect(store.outbox(), isEmpty);
    store.close();
  });

  test('signing out leaves nothing of the business on the phone', () async {
    final f = Fixture('chats');
    final s = signedIn(f, () => true);
    await keys.write('token', 'tok');
    final a = Auth(transport: s.auth.transport, store: SessionStore(keys));
    a.me = s.auth.me;
    a.local = await LocalStore.open('t_u', keys);
    a.local!.write('chats', {'x': 1});
    await a.local!.keepMedia('/v1/links/x/logo', Uint8List.fromList([1]));
    await a.signOut();
    expect(a.local, isNull);
    expect(LocalStore.current, isNull);
    expect(Directory('${tmp.path}/data').listSync(), isEmpty);
    expect(Directory('${tmp.path}/media').listSync(), isEmpty);
  });

  test('what changed while closed comes into what is kept: written, reacted to, deleted', () async {
    final f = Fixture('chats');
    final store = await LocalStore.open('t_u', keys);
    store.keepMessages(_link, [
      {'id': 'old', 'link': _link, 'kind': 'text', 'mine': false, 'body': 'Gone soon', 'created_at': '2026-11-12T09:00:00Z'},
      {'id': 'kept', 'link': _link, 'kind': 'text', 'mine': true, 'body': 'Two bags', 'created_at': '2026-11-12T09:01:00Z'},
    ]);
    final asked = <String>[];
    final s = signedIn(
      f,
      () => true,
      also: (req) async {
        if (req.url.path != '/v1/link-chats/changes') return null;
        final since = req.url.queryParameters['since'];
        asked.add(since ?? '');
        final body = since == null
            ? {'messages': <Object>[], 'gone': <Object>[], 'until': '2026-11-13T08:00:00Z', 'more': false}
            : {
                'messages': [
                  {'id': 'new', 'link': _link, 'kind': 'text', 'mine': false, 'body': 'Rice is back', 'created_at': '2026-11-13T08:30:00Z'},
                  {
                    'id': 'kept',
                    'link': _link,
                    'kind': 'text',
                    'mine': true,
                    'body': 'Two bags',
                    'created_at': '2026-11-12T09:01:00Z',
                    'reactions': [
                      {'emoji': '👍', 'count': 1},
                    ],
                  },
                ],
                'gone': [
                  {'id': 'old', 'link': _link},
                ],
                'until': '2026-11-13T09:00:00Z',
                'more': false,
              };
        return http.Response(jsonEncode(body), 200, headers: {'content-type': 'application/json'});
      },
    );
    s.auth.local = store;
    final chats = ChatsData(s.auth, now: () => f.at);
    // The first time: only where to begin.
    await chats.syncChanges();
    expect(store.messages(_link).map((m) => m['id']), ['old', 'kept']);
    // Then what changed since.
    await chats.syncChanges();
    expect(asked, ['', '2026-11-13T08:00:00Z']);
    final kept = store.messages(_link);
    expect(kept.map((m) => m['id']), ['kept', 'new']);
    expect(kept.first['reactions'], isNotEmpty);
    expect(store.read('changes_until'), '2026-11-13T09:00:00Z');
    chats.dispose();
    store.close();
  });

  test('pages kept: asked again with their ETag, unchanged a 304; offline, the kept page; the chats keep their own', () async {
    final store = await LocalStore.open('t_u', keys);
    var online = true;
    final seen = <String?>[];
    final transport = Transport(
      base: 'http://localhost',
      token: 'x',
      client: MockClient((req) async {
        if (!online) throw http.ClientException('no connection');
        seen.add(req.headers['If-None-Match']);
        if (req.headers['If-None-Match'] == 'W/"v1"') return http.Response('', 304, headers: {'etag': 'W/"v1"'});
        return http.Response(jsonEncode({'orders': ['AK-1']}), 200, headers: {'content-type': 'application/json', 'etag': 'W/"v1"'});
      }),
    );
    transport.pages = store;
    expect(await transport.send('GET', '/v1/storefront/orders'), {'orders': ['AK-1']});
    expect(await transport.send('GET', '/v1/storefront/orders'), {'orders': ['AK-1']}, reason: 'a 304: the kept page');
    expect(seen, [null, 'W/"v1"']);
    expect(transport.offline.value, isFalse);
    online = false;
    expect(await transport.send('GET', '/v1/storefront/orders'), {'orders': ['AK-1']});
    expect(transport.offline.value, isTrue);
    // Never read before: offline is offline.
    await expectLater(transport.send('GET', '/v1/money/summary'), throwsA(isA<Offline>()));
    // The chats are not kept here: their own store says offline its way.
    online = true;
    await transport.send('GET', '/v1/link-chats');
    online = false;
    await expectLater(transport.send('GET', '/v1/link-chats'), throwsA(isA<Offline>()));
    // Nor a search, nor a write.
    expect(Transport.keeps('/v1/stock', {'q': 'rice'}), isFalse);
    online = true;
    await transport.send('POST', '/v1/storefront/orders', body: const {});
    expect(transport.offline.value, isFalse);
    store.close();
  });

  test('a page kept from before: drawn at once, brought up to date behind it, the screen told; read again, the fresh copy with no request', () async {
    final store = await LocalStore.open('t_u', keys);
    store.writePage('/v1/money/summary', jsonEncode({'in': 100}), 'W/"old"');
    final answer = Completer<http.Response>();
    var asked = 0;
    final transport = Transport(
      base: 'http://localhost',
      token: 'x',
      client: MockClient((req) {
        asked++;
        return answer.future;
      }),
    )..pages = store;
    final told = <String>[];
    final sub = Transport.pageChanged.stream.listen(told.add);
    // Drawn at once, though the server has not answered.
    expect(await transport.send('GET', '/v1/money/summary'), {'in': 100});
    expect(transport.updating.value, 1);
    answer.complete(http.Response(jsonEncode({'in': 250}), 200, headers: {'content-type': 'application/json', 'etag': 'W/"new"'}));
    await Future<void>.delayed(Duration.zero);
    await Future<void>.delayed(Duration.zero);
    expect(transport.updating.value, 0);
    expect(told, ['/v1/money/summary']);
    expect(await transport.send('GET', '/v1/money/summary'), {'in': 250}, reason: 'the reload it caused: from the phone');
    expect(asked, 1);
    await sub.cancel();
    store.close();
  });

  test('only the pages named are kept: never who is signed in, the settings, a form, a section or a search', () {
    for (final p in ['/v1/money/summary', '/v1/storefront/orders', '/v1/stock', '/v1/explore', '/v1/links/L1/statement', '/v1/dashboard']) {
      expect(Transport.keeps(p, null), isTrue, reason: p);
    }
    for (final p in ['/v1/me', '/v1/app/config', '/v1/business-profile', '/v1/link-settings', '/v1/storefront', '/v1/members/u1', '/v1/link-chats', '/v1/money/exports/x/reveal']) {
      expect(Transport.keeps(p, null), isFalse, reason: p);
    }
    expect(Transport.keeps('/v1/explore', {'section': 'near', 'offset': '12'}), isFalse);
    expect(Transport.keeps('/v1/explore', {'q': 'rice'}), isFalse);
    // The stock a sale is taken from: kept, but asked of the server first.
    expect(Transport.atOnce('/v1/stock'), isFalse);
    expect(Transport.atOnce('/v1/money/summary'), isTrue);
  });

  test('a slow refresh answered after a newer read is not kept over it; a write ends the answer from the phone', () async {
    final store = await LocalStore.open('t_u', keys);
    store.writePage('/v1/money/summary', jsonEncode({'in': 100}), 'W/"a"');
    final slow = Completer<http.Response>();
    var n = 0;
    http.Response ok(int v) => http.Response(jsonEncode({'in': v}), 200, headers: {'content-type': 'application/json', 'etag': 'W/"$v"'});
    final transport = Transport(
      base: 'http://localhost',
      token: 'x',
      client: MockClient((req) async {
        n++;
        if (req.method != 'GET') return http.Response('{}', 200, headers: {'content-type': 'application/json'});
        return n == 1 ? slow.future : ok(300);
      }),
    )..pages = store;
    final told = <String>[];
    final sub = Transport.pageChanged.stream.listen(told.add);
    expect(await transport.send('GET', '/v1/money/summary'), {'in': 100}, reason: 'drawn at once');
    // A payment recorded, the page read again: the server's newest.
    await transport.send('POST', '/v1/money/entries', body: const {});
    expect(await transport.send('GET', '/v1/money/summary'), {'in': 300});
    // The first, slow answer arrives last: not kept, nobody told.
    slow.complete(ok(200));
    await Future<void>.delayed(Duration.zero);
    await Future<void>.delayed(Duration.zero);
    expect(told, isEmpty);
    expect(jsonDecode(store.readPage('/v1/money/summary')!.body), {'in': 300});
    await sub.cancel();
    store.close();
  });

  test('another business: what was shown and brought up to date starts afresh', () async {
    final a = await LocalStore.open('t1_u', keys);
    final b = await LocalStore.open('t2_u', keys);
    b.writePage('/v1/money/summary', jsonEncode({'in': 7}), 'W/"b"');
    var asked = 0;
    final transport = Transport(
      base: 'http://localhost',
      token: 'x',
      client: MockClient((req) async {
        asked++;
        return http.Response(jsonEncode({'in': 1}), 200, headers: {'content-type': 'application/json', 'etag': 'W/"1"'});
      }),
    )..pages = a;
    await transport.send('GET', '/v1/money/summary');
    expect(asked, 1);
    transport.pages = b;
    // B's own kept page, at once, as on a fresh start.
    expect(await transport.send('GET', '/v1/money/summary'), {'in': 7});
    a.close();
    b.close();
  });

  // Moving to another business: the last one's store, name and permissions
  // never meet the next one's session, however who-am-I answers.
  group('another business', () {
    http.Response answer(Object b, [int status = 200]) => http.Response(jsonEncode(b), status, headers: {'content-type': 'application/json'});
    Map<String, dynamic> meOf(String biz) => {
      'tenant_id': 't$biz',
      'tenant_name': 'Shop $biz',
      'auth_method': 'password',
      'permissions': ['link.manage'],
      'roles': ['owner'],
      'user': {'id': 'u1', 'name': 'Ada'},
    };

    /// Answers by the token asked with; [me] answers GET /v1/me.
    ({Auth Function() open, List<String> asked}) server({required Future<http.Response> Function(String biz) me, Future<http.Response?> Function(http.Request req, String biz)? also}) {
      final asked = <String>[];
      final client = MockClient((req) async {
        final biz = (req.headers['Authorization'] ?? '').replaceFirst('Bearer tok-', '');
        asked.add('$biz ${req.method} ${req.url.path}');
        if (req.url.path == '/v1/me') return me(biz);
        if (req.url.path == '/v1/me/switch') {
          final to = '${(jsonDecode(req.body) as Map)['tenant_id']}'.replaceFirst('t', '');
          return answer({'token': 'tok-$to', 'tenant_id': 't$to', 'user_id': 'u1'});
        }
        return await also?.call(req, biz) ?? answer({'error': 'not here'}, 404);
      });
      return (open: () => Auth(transport: Transport(base: 'http://localhost', client: client), store: SessionStore(keys)), asked: asked);
    }

    test('who-am-I not read on moving: nothing of the last business is opened, then or at the next start; its own once it is', () async {
      var down = false;
      final s = server(me: (biz) async => down ? throw http.ClientException('weak') : answer(meOf(biz)));
      await keys.write('token', 'tok-A');
      final a = s.open();
      await a.start();
      a.local!.write('chats', {'whose': 'A'});
      a.local!.writePage('/v1/money/summary', '{"whose":"A"}', null);
      down = true;
      await a.switchTo('tB');
      expect(a.state, AuthState.signedIn);
      expect(a.transport.token, 'tok-B');
      expect(a.me, isNull);
      expect(a.can('link.manage'), isFalse, reason: 'the last business’s permissions are not this one’s');
      expect(a.local, isNull);
      expect(a.transport.pages, isNull);
      expect(LocalStore.current, isNull);
      expect(keys.values['token'], 'tok-B');
      expect(keys.values['scope'], isNull);

      // Opened again with no connection: not as the last business.
      final again = s.open();
      await again.start();
      expect(again.state, AuthState.signedIn);
      expect(again.me, isNull);
      expect(again.local, isNull);
      // Known once it can be read: this business, on its own store.
      down = false;
      await again.refreshMe();
      expect(again.me!.tenantName, 'Shop B');
      expect(again.local!.scope, 'tB_u1');
      expect(again.local!.read('chats'), isNull);
      expect(keys.values['scope'], 'tB_u1');

      // Back to the first: what was kept of it is still there, offline too.
      await again.switchTo('tA');
      expect(again.local!.read('chats'), {'whose': 'A'});
      again.local!.close();
      down = true;
      final offline = s.open();
      await offline.start();
      expect(offline.me!.tenantName, 'Shop A', reason: 'opened offline as who was kept');
      expect(offline.can('link.manage'), isTrue);
      expect(offline.local!.read('chats'), {'whose': 'A'});
    });

    test('until the next business is known the last one’s screens keep their own session, its end signs nobody out, and it moves all at once', () async {
      final held = Completer<void>();
      final s = server(
        me: (biz) async {
          if (biz == 'B') await held.future;
          return answer(meOf(biz));
        },
        also: (req, biz) async => biz == 'A' && req.url.path == '/v1/money/summary' ? answer({'error': 'unauthenticated'}, 401) : null,
      );
      await keys.write('token', 'tok-A');
      final a = s.open();
      await a.start();
      final told = <(String?, String?, String?)>[];
      a.addListener(() => told.add((a.transport.token, a.me?.tenantName, a.local?.scope)));
      final before = a.session;
      final moving = a.switchTo('tB');
      while (!s.asked.contains('B GET /v1/me')) {
        await Future<void>.delayed(const Duration(milliseconds: 5));
      }
      expect((a.transport.token, a.me!.tenantName, a.local!.scope, a.session), ('tok-A', 'Shop A', 'tA_u1', before));
      expect(keys.values['scope'], isNull, reason: 'closed now, the app does not open the last business with the next one’s session');
      // A screen of the last business still asks: its session has ended.
      await expectLater(a.transport.send('GET', '/v1/money/summary'), throwsA(isA<ApiError>()));
      expect(a.state, AuthState.signedIn);
      held.complete();
      await moving;
      expect(told, [('tok-B', 'Shop B', 'tB_u1')]);
      expect(a.session, before + 1);
    });

    test('a message written in one business is never sent, nor its list kept, with the next one’s session', () async {
      final gone = Completer<void>();
      final s = server(
        me: (biz) async => answer(meOf(biz)),
        also: (req, biz) async {
          if (req.method != 'POST') return null;
          await gone.future;
          return answer({
            'message': {'id': 'm-1', 'link': 'L1', 'kind': 'text', 'mine': true, 'text': 'one', 'created_at': '2026-11-13T10:00:00Z'},
          });
        },
      );
      await keys.write('token', 'tok-A');
      final a = s.open();
      await a.start();
      final store = a.local!;
      final at = DateTime.utc(2026, 11, 13, 10);
      store.keepOut((id: 'o1', conv: 'L1', at: at, json: {'text': 'one'}, file: null));
      store.keepOut((id: 'o2', conv: 'L1', at: at.add(const Duration(minutes: 1)), json: {'text': 'two'}, file: null));
      final chats = ChatsData(a);
      final flushing = chats.flushOutbox();
      await Future<void>.delayed(const Duration(milliseconds: 20));
      await a.switchTo('tB');
      gone.complete();
      await flushing;
      await chats.flushOutbox();
      expect(s.asked.where((x) => x.startsWith('B POST')), isEmpty);
      expect(chats.local, isNull);
      expect(a.local!.scope, 'tB_u1');
      expect(a.local!.outbox(), isEmpty);
      await a.switchTo('tA');
      expect(a.local!.outbox().map((o) => o.id), contains('o2'), reason: 'it waits in its own business');
      chats.dispose();
    });

    test('kept from before as another business than the server says: it starts afresh as that one', () async {
      final held = Completer<void>();
      final s = server(
        me: (biz) async {
          await held.future;
          return answer(meOf('B'));
        },
      );
      await keys.write('token', 'tok-B');
      await keys.write('scope', 'tA_u1');
      final kept = await LocalStore.open('tA_u1', keys);
      kept
        ..write('me', meOf('A'))
        ..write('chats', {'whose': 'A'})
        ..close();
      final a = s.open();
      await a.start();
      expect(a.me!.tenantName, 'Shop A');
      final before = a.session;
      held.complete();
      for (var i = 0; i < 100 && a.me!.tenantName != 'Shop B'; i++) {
        await Future<void>.delayed(const Duration(milliseconds: 10));
      }
      expect(a.me!.tenantName, 'Shop B');
      expect(a.session, greaterThan(before), reason: 'the home and its chats are built again');
      expect(a.local!.read('chats'), isNull);
    });

    test('who-am-I asked before moving and answered after is not taken', () async {
      final late = Completer<http.Response>();
      var slow = false;
      final s = server(me: (biz) async => slow && biz == 'A' ? late.future : answer(meOf(biz)));
      await keys.write('token', 'tok-A');
      final a = s.open();
      await a.start();
      slow = true;
      final asking = a.refreshMe();
      await a.switchTo('tB');
      late.complete(answer(meOf('A')));
      await asking;
      expect(a.me!.tenantName, 'Shop B');
      expect(a.local!.scope, 'tB_u1');
      expect(keys.values['scope'], 'tB_u1');
    });

    test('what a session keeps in memory (what was run, the menu) is not met again in the next', () async {
      final s = server(me: (biz) async => answer(meOf(biz)));
      await keys.write('token', 'tok-A');
      final a = s.open();
      await a.start();
      final run = MadeRun(id: 'r1', command: 'restock', name: 'Restock', values: const [], at: DateTime.utc(2026, 11, 13));
      final runs = MadeRuns(a)..add(run);
      expect(MadeRuns(a).runs.map((r) => r.id), ['r1']);
      final outbox = ReadingOutbox.of(a);
      expect(ReadingOutbox.of(a), same(outbox));
      await a.switchTo('tB');
      runs.add(MadeRun(id: 'r2', command: 'restock', name: 'Restock', values: const [], at: DateTime.utc(2026, 11, 13)));
      expect(MadeRuns(a).runs, isEmpty, reason: 'nor on the phone, by a screen still closing');
      expect(ReadingOutbox.of(a), isNot(same(outbox)), reason: 'the last one is stopped: it would send nothing more');
      runs.dispose();
      await Future<void>.delayed(const Duration(milliseconds: 20));
    });
  });
}
