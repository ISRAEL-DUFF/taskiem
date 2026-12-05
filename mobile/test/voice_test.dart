// Voice commands on the phone (docs/spec/voice.md §5, §7, §13): one
// recording after another, each kept before it is sent and sent in the
// order said; kept through no network and sent when it is back; what each
// came to told quietly; the voice list to sort what waits.

import 'dart:convert';
import 'dart:io';
import 'dart:typed_data';

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:taskiem/api/transport.dart';
import 'package:taskiem/app/auth.dart';
import 'package:taskiem/app/session.dart';
import 'package:taskiem/main.dart' show TaskiemApp;
import 'package:taskiem/theme/theme.dart';
import 'package:taskiem/voice/voice_list.dart';
import 'package:taskiem/voice/voice_news.dart';
import 'package:taskiem/voice/voice_queue.dart';

import 'looks.dart';
import 'support.dart';

/// A stand-in voice server: commands sent, read after one look.
class _Server {
  bool down = false;
  final sent = <String>[];
  final states = <String, String>{};
  final words = <String, String>{};
  final posts = <String>[];

  Map<String, dynamic> cmd(String id) => {
    'id': id,
    'said_at': '2026-11-02T10:00:00Z',
    'state': states[id] ?? 'received',
    'words': words[id] ?? '',
    'line': states[id] == 'recorded' ? 'Sale recorded: ${words[id]}' : '',
    'reason': states[id] == 'unsorted' ? 'No amount heard' : '',
    'where': 'today',
    'seconds': 3,
    'by': {'id': 'u1', 'name': 'Ada'},
    'can_undo': false,
    'has_recording': true,
    'twice': false,
    'twice_seen': false,
  };

  Future<http.Response> answer(http.Request req) async {
    if (down) throw const SocketException('no network');
    final u = req.url;
    if (req.method == 'POST' && u.path == '/v1/voice/commands') {
      final id = RegExp(r'name="id"\r\n\r\n([0-9a-f-]+)').firstMatch(utf8.decode(req.bodyBytes, allowMalformed: true))![1]!;
      sent.add(id);
      words[id] = 'sold ${sent.length} rice';
      states[id] = 'received';
      return _json(cmd(id), 202);
    }
    if (req.method == 'GET' && u.path == '/v1/voice/commands') {
      final ids = (u.queryParameters['ids'] ?? '').split(',').where((x) => x.isNotEmpty).toList();
      // Read by the time it is asked after.
      for (final id in ids) {
        states[id] = words[id]!.contains('2') ? 'unsorted' : 'recorded';
      }
      final list = ids.isNotEmpty
          ? ids
          : [
              for (final id in sent.reversed)
                if (u.queryParameters['tab'] != 'to_sort' || states[id] == 'unsorted') id,
            ];
      return _json({'commands': [for (final id in list) cmd(id)], 'to_sort': states.values.where((s) => s == 'unsorted').length});
    }
    if (req.method == 'POST' && u.path.startsWith('/v1/voice/commands/')) {
      final parts = u.path.split('/');
      posts.add('${parts[4]} ${parts[5]}');
      states[parts[4]] = parts[5] == 'nothing' ? 'nothing' : 'recorded';
      return _json(cmd(parts[4]));
    }
    return _json({'error': 'not here'}, 404);
  }

  http.Response _json(Object o, [int status = 200]) => http.Response(jsonEncode(o), status, headers: {'content-type': 'application/json'});
}

Auth _auth(_Server s) {
  final a = Auth(
    transport: Transport(base: 'http://localhost', token: 'fixture', client: MockClient(s.answer)),
    store: SessionStore(MemoryKeyStore(), describe: () async => (name: 'Test phone', platform: 'android')),
  );
  a.state = AuthState.signedIn;
  return a;
}

Uint8List _rec(int n) => Uint8List.fromList(List.filled(40 + n, n));

void main() {
  setUpAll(loadFonts);

  testWidgets('said one after another: kept, sent in order, told what each came to', (t) async {
    final s = _Server();
    final q = VoiceQueue(_auth(s));
    final told = <VoiceNews>[];
    final sub = q.news.stream.listen(told.add);
    // Three in a rush, with no network: none lost, all kept here.
    s.down = true;
    await t.runAsync(() async {
      await q.add(_rec(1), where: 'today', seconds: 3);
      await q.add(_rec(2), where: 'today', seconds: 4);
      await q.add(_rec(3), where: 'wallet', seconds: 2);
    });
    expect(q.waitingCount, 3);
    expect(s.sent, isEmpty);
    final order = [for (final v in q.waiting) v.id];
    // The network back: sent oldest first, then followed until read.
    s.down = false;
    await t.runAsync(q.send);
    expect(s.sent, order);
    expect(q.waitingCount, 0);
    expect(q.readingCount, 3);
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 1700)));
    await t.pump();
    expect(q.readingCount, 0);
    expect([for (final n in told) n.command.state], ['recorded', 'unsorted', 'recorded']);
    expect(told[0].text, 'Sale recorded: sold 1 rice');
    expect(told[1].action, 'Sort');
    expect(q.toSort, 1);
    await t.runAsync(sub.cancel);
    q.dispose();
  });

  testWidgets('a recording refused for good is let go, the others still sent', (t) async {
    final s = _Server();
    var first = true;
    final a = Auth(
      transport: Transport(
        base: 'http://localhost',
        token: 'fixture',
        client: MockClient((req) async {
          if (req.method == 'POST' && first) {
            first = false;
            return http.Response(jsonEncode({'error': 'a voice command is 60 seconds at most'}), 400, headers: {'content-type': 'application/json'});
          }
          return s.answer(req);
        }),
      ),
      store: SessionStore(MemoryKeyStore(), describe: () async => (name: 'Test phone', platform: 'android')),
    )..state = AuthState.signedIn;
    final q = VoiceQueue(a);
    await t.runAsync(() async {
      await q.add(_rec(1), where: 'today', seconds: 90);
      await q.add(_rec(2), where: 'today', seconds: 3);
    });
    expect(q.waitingCount, 0);
    expect(s.sent, hasLength(1));
    q.dispose();
  });

  testWidgets('the voice list: to sort, and sorting one', (t) async {
    final s = _Server();
    final q = VoiceQueue(_auth(s));
    await t.runAsync(() async {
      await q.add(_rec(1), where: 'today', seconds: 3);
      await q.add(_rec(2), where: 'today', seconds: 3);
      await Future<void>.delayed(const Duration(milliseconds: 1700));
    });
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: VoiceListPage(queue: q)));
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 50)));
    await t.pumpAndSettle();
    expect(find.text('sold 2 rice'), findsOneWidget);
    expect(find.textContaining('Not sorted yet · No amount heard'), findsOneWidget);
    expect(find.text('sold 1 rice'), findsNothing, reason: 'recorded: not in To sort');
    expect(find.text('To sort (1)'), findsOneWidget);
    await t.tap(find.text('sold 2 rice'));
    await t.pumpAndSettle();
    expect(find.text('Change the words'), findsOneWidget);
    await t.tap(find.text('Nothing to do'));
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 50)));
    await t.pumpAndSettle();
    expect(s.posts, ['${s.sent[1]} nothing']);
    await t.tap(find.text('All'));
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 50)));
    await t.pumpAndSettle();
    expect(find.text('sold 1 rice'), findsOneWidget);
    await t.pump(const Duration(seconds: 10));
    await looks(t, 'voice-list');
    await t.pumpWidget(const SizedBox());
    q.dispose();
  });

  testWidgets('what each came to, quietly over the page', (t) async {
    final s = _Server();
    final q = VoiceQueue(_auth(s));
    final pressed = <String>[];
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: Align(alignment: Alignment.bottomCenter, child: VoiceNewsLines(queue: q, onAction: (n) => pressed.add(n.action)))));
    await t.runAsync(() async {
      await q.add(_rec(1), where: 'today', seconds: 3);
      await q.add(_rec(2), where: 'today', seconds: 3);
      await Future<void>.delayed(const Duration(milliseconds: 1700));
    });
    await t.pump();
    expect(find.text('Sale recorded: sold 1 rice'), findsOneWidget);
    expect(find.text('“sold 2 rice”'), findsOneWidget);
    expect(find.text('Sort'), findsOneWidget);
    await t.tap(find.text('Sort'));
    expect(pressed, ['Sort']);
    await t.pump(const Duration(seconds: 6));
    await t.pumpWidget(const SizedBox());
    q.dispose();
  });
}
