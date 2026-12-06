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
import 'package:taskiem/chat/sale_page.dart';
import 'package:taskiem/kit/mobile.dart' show TkListRow;
import 'package:taskiem/voice/voice_command.dart';
import 'package:taskiem/voice/voice_list.dart';
import 'package:taskiem/voice/voice_mic.dart' show VoiceRecorder;
import 'package:taskiem/voice/voice_settings.dart';
import 'package:taskiem/voice/voice_news.dart';
import 'package:taskiem/voice/voice_notes.dart';
import 'package:taskiem/voice/voice_queue.dart';

import 'looks.dart';
import 'support.dart';

/// A stand-in voice server: commands sent, read after one look.
class _Server {
  bool down = false;
  final sent = <String>[];
  final states = <String, String>{};
  final words = <String, String>{};
  final lines = <String, String>{};
  final posts = <String>[];
  final puts = <Map<String, dynamic>>[];
  Map<String, dynamic> languages = {
    'operator': ['en'],
    'languages': ['pcm'],
    'on': ['en', 'pcm'],
    'default_language': 'en',
    'voice_notes': true,
    'voice_available': true,
    'catalogues': [
      {'language': 'pcm', 'reviewed': true, 'entries': 10, 'reviewed_entries': 10},
      {'language': 'yo', 'reviewed': false, 'entries': 10, 'reviewed_entries': 4},
    ],
  };
  final asked = <String>[];
  final answers = <Object?>[];
  List<Map<String, dynamic>> notes = [];
  // Made from a note (Make it into something): what was made, and the
  // words it was made with.
  final made = <Map<String, dynamic>>[];
  final makes = <String>[];
  // Several things said in one recording (§27): the others, by the
  // recording's own command.
  final partsOf = <String, List<Map<String, dynamic>>>{};
  Map<String, dynamic> settings = {
    'on': true,
    'at_once': true,
    'keep_days': 90,
    'big_figure_kobo': null,
    'big_figure_learnt_kobo': 2500000,
    'month': {'seconds': 3470, 'commands': 612, 'people': 4},
  };

  Map<String, dynamic> cmd(String id) => {
    'id': id,
    'said_at': '2026-11-02T10:00:00Z',
    'state': states[id] ?? 'received',
    'words': words[id] ?? '',
    'line': lines[id] ?? (states[id] == 'recorded' ? 'Sale recorded: ${words[id]}' : ''),
    'reason': states[id] == 'unsorted' ? 'No amount heard' : '',
    if (states[id] == 'unsorted') ...{
      'ask': 'amount',
      'question': 'How much was the ${(words[id] ?? '').replaceFirst('sold ', '')}?',
      'choices': [
        {'label': '₦5,000', 'value': '500000'},
        {'label': '₦10,000', 'value': '1000000'},
      ],
    },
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
    if (req.method == 'DELETE' && u.path.split('/').length == 5) {
      posts.add('${u.path.split('/')[4]} deleted');
      return http.Response('', 204);
    }
    if (req.method == 'GET' && u.path == '/v1/voice/commands' && u.queryParameters['parts_of'] != null) {
      final first = u.queryParameters['parts_of']!;
      return _json({
        'commands': [
          ...(partsOf[first] ?? const []).reversed,
          if (words.containsKey(first)) {...cmd(first), 'part': 1, 'parts': (partsOf[first]?.length ?? 0) + 1},
        ],
        'to_sort': (partsOf[first] ?? const []).where((p) => p['state'] == 'unsorted').length,
      });
    }
    if (u.path == '/v1/languages') {
      if (req.method == 'PUT') {
        final body = (jsonDecode(req.body) as Map).cast<String, dynamic>();
        puts.add(body);
        languages = {
          ...languages,
          ...body,
          'on': ['en', ...(body['languages'] as List)],
        };
      }
      return _json(languages);
    }
    if (req.method == 'GET' && u.path == '/v1/voice/names') {
      return _json({
        'products': ['Rice (bag)', 'Indomie', 'Peak milk', 'Jollof rice', 'Beans', 'Garri', 'Ofada', 'Zobo'],
        'products_count': 42,
        'people': ['Tunde', 'Kunle', 'Bisola', 'Emeka', 'Ngozi'],
        'people_count': 5,
      });
    }
    if (req.method == 'GET' && u.path == '/v1/voice/commands' && u.queryParameters['from_note'] != null) {
      return _json({
        'commands': [
          for (final m in made)
            if (m['from_note'] == u.queryParameters['from_note']) m,
        ],
        'to_sort': 0,
      });
    }
    if (req.method == 'GET' && u.path == '/v1/voice/commands' && notes.any((n) => (u.queryParameters['ids'] ?? '').contains(n['id'] as String))) {
      final ids = u.queryParameters['ids']!.split(',');
      return _json({
        'commands': [
          for (final n in notes)
            if (ids.contains(n['id'])) n,
        ],
        'to_sort': 0,
      });
    }
    if (req.method == 'POST' && u.path.endsWith('/make')) {
      final from = u.path.split('/')[4];
      final w = (jsonDecode(req.body) as Map)['words'] as String;
      makes.add(w);
      final m = {...cmd('99999999-9999-4999-8999-99999999999${made.length}'), 'state': 'recorded', 'words': w, 'line': 'Debt recorded: Ada Obi owes ₦5,000', 'from_note': from};
      made.insert(0, m);
      return _json(m, 201);
    }
    if (req.method == 'GET' && u.path == '/v1/voice/commands' && u.queryParameters['tab'] != 'notes' && u.queryParameters['about'] == null) {
      final ids = (u.queryParameters['ids'] ?? '').split(',').where((x) => x.isNotEmpty).toList();
      // Read by the time it is asked after.
      for (final id in ids) {
        states[id] = words[id]!.contains('2') ? 'unsorted' : 'recorded';
      }
      final list = ids.isNotEmpty
          ? ids
          : [
              for (final id in sent.reversed)
                if (u.queryParameters['tab'] != 'to_sort' || states[id] == 'unsorted' || states[id] == 'held') id,
            ];
      return _json({
        'commands': [
          for (final id in list)
            {
              ...cmd(id),
              if (partsOf[id] != null) ...{'part': 1, 'parts': partsOf[id]!.length + 1},
            },
        ],
        'to_sort': states.values.where((s) => s == 'unsorted').length,
      });
    }
    if (u.path == '/v1/voice/settings') {
      if (req.method == 'PUT') {
        final body = (jsonDecode(req.body) as Map).cast<String, dynamic>();
        puts.add(body);
        settings = {...settings, ...body};
      }
      return _json(settings);
    }
    if (req.method == 'GET' && u.queryParameters['made'] != null) {
      return _json({
        'commands': [
          for (final id in sent)
            if (states[id] == 'sale') cmd(id),
        ],
        'to_sort': 0,
      });
    }
    if (req.method == 'GET' && u.path == '/v1/voice/commands' && (u.queryParameters['tab'] == 'notes' || u.queryParameters['about'] != null)) {
      asked.add(u.query);
      final q = u.queryParameters['q'] ?? '';
      return _json({
        'commands': [
          for (final n in notes)
            if (n['words'].toString().toLowerCase().contains(q.toLowerCase())) n,
        ],
        'to_sort': 0,
      });
    }
    if (req.method == 'DELETE' && u.path.endsWith('/recording')) {
      posts.add('${u.path.split('/')[4]} delete');
      return http.Response('', 204);
    }
    if (req.method == 'POST' && u.path == '/v1/voice/commands/send') {
      final ids = ((jsonDecode(req.body) as Map)['ids'] as List).cast<String>();
      posts.add('send ${ids.join(',')}');
      for (final id in ids) {
        states[id] = 'sent';
      }
      return _json({
        'results': [
          for (final id in ids) {'id': id, 'sent': true, 'command': cmd(id)},
        ],
        'sent': ids.length,
      });
    }
    if (req.method == 'POST' && u.path.startsWith('/v1/voice/commands/')) {
      final parts = u.path.split('/');
      posts.add('${parts[4]} ${parts[5]}');
      if (parts[5] == 'answer') answers.add(req.headers['content-type']!.startsWith('multipart/') ? 'by voice' : jsonDecode(req.body));
      states[parts[4]] = switch (parts[5]) {
        'nothing' => 'nothing',
        'keep' => 'note',
        'undo' => 'undone',
        _ => 'recorded',
      };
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

/// A microphone that hears one answer.
class _Mic implements VoiceRecorder {
  @override
  Future<bool> start() async => true;
  @override
  Stream<double> get level => Stream.value(0.6);
  @override
  Future<Uint8List?> stop({required bool keep}) async => keep ? _rec(7) : null;
  @override
  void dispose() {}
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
    expect(told[1].action, 'Answer');
    expect(told[1].text, 'A question about “sold 2 rice”');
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
    await t.pumpWidget(
      TaskiemApp(
        mode: TkMode.light,
        home: VoiceListPage(queue: q),
      ),
    );
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 50)));
    await t.pumpAndSettle();
    expect(find.text('How much was the 2 rice?'), findsOneWidget, reason: 'the question, in a sentence');
    expect(find.textContaining('“sold 2 rice”'), findsOneWidget);
    expect(find.text('₦5,000'), findsOneWidget, reason: 'its likely answers as taps');
    expect(find.text('sold 1 rice'), findsNothing, reason: 'recorded: not in Questions');
    expect(find.text('Questions (1)'), findsOneWidget);
    await looks(t, 'voice-questions');
    await t.tap(find.text('How much was the 2 rice?'));
    await t.pumpAndSettle();
    expect(find.text('Change what I heard'), findsOneWidget);
    expect(find.text('I have a question'), findsOneWidget, reason: 'its own page');
    await t.ensureVisible(find.text('Just keep it'));
    await t.pumpAndSettle();
    await t.tap(find.text('Just keep it'));
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 50)));
    await t.pumpAndSettle();
    expect(s.posts, ['${s.sent[1]} keep']);
    expect(find.text('Note'), findsOneWidget, reason: 'kept as a note, not a failure');
    await t.tap(find.bySemanticsLabel('Back to voice'));
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 50)));
    await t.pumpAndSettle();
    await t.tap(find.text('Everything'));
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
    await t.pumpWidget(
      TaskiemApp(
        mode: TkMode.light,
        home: Align(
          alignment: Alignment.bottomCenter,
          child: VoiceNewsLines(queue: q, onAction: (n) => pressed.add(n.action)),
        ),
      ),
    );
    await t.runAsync(() async {
      await q.add(_rec(1), where: 'today', seconds: 3);
      await q.add(_rec(2), where: 'today', seconds: 3);
      await Future<void>.delayed(const Duration(milliseconds: 1700));
    });
    await t.pump();
    expect(find.text('Sale recorded: sold 1 rice'), findsOneWidget);
    expect(find.text('A question about “sold 2 rice”'), findsOneWidget);
    expect(find.text('Answer'), findsOneWidget);
    await t.tap(find.text('Answer'));
    expect(pressed, ['Answer']);
    await t.pump(const Duration(seconds: 6));
    await t.pumpWidget(const SizedBox());
    q.dispose();
  });

  testWidgets('a question: played, its words, the question with its taps, Answer by voice, Type it, the quieter ways', (t) async {
    final s = _Server();
    final q = VoiceQueue(_auth(s));
    const id = '11111111-1111-4111-8111-111111111111';
    final c = VoiceCommand({
      ...s.cmd(id),
      'state': 'unsorted',
      'words': 'sold three Indomie, uh, for',
      'reason': 'No amount heard',
      'ask': 'amount',
      'question': 'How much were the 3 Indomie?',
      'choices': [
        {'label': '₦1,500', 'value': '150000'},
        {'label': '₦4,500', 'value': '450000'},
      ],
      'action': 'sales.sell',
      'seconds': 6,
    });
    await t.pumpWidget(
      TaskiemApp(
        mode: TkMode.light,
        home: VoiceCommandPage(auth: q.auth, command: c, now: () => DateTime.utc(2026, 12, 5)),
      ),
    );
    await t.pumpAndSettle();
    expect(find.text('I have a question'), findsOneWidget);
    expect(find.text('“sold three Indomie, uh, for”'), findsOneWidget);
    expect(find.text('How much were the 3 Indomie?'), findsOneWidget);
    expect(find.text('No amount heard'), findsNothing, reason: 'asked as a question, not a fault');
    expect(find.text('Answer by voice'), findsOneWidget);
    expect(find.text('Type it'), findsOneWidget);
    expect(find.text('Change what I heard'), findsOneWidget);
    expect(find.text('Just keep it'), findsOneWidget);
    expect(find.bySemanticsLabel('What was said, 0:06'), findsOneWidget);
    await looks(t, 'voice-command');
    // A tap answers it.
    await t.tap(find.text('₦4,500'));
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 50)));
    await t.pumpAndSettle();
    expect(s.answers, [
      {'value': '450000'},
    ]);
    expect(find.text('Recorded'), findsOneWidget, reason: 'the page shows what it came to');
    await t.pump(const Duration(seconds: 10));
    await t.pumpWidget(const SizedBox());
    q.dispose();
  });

  testWidgets('a question answered by voice is its own answer, never a new command; Type it answers in words', (t) async {
    final s = _Server();
    final q = VoiceQueue(_auth(s));
    const id = '55555555-5555-4555-8555-555555555555';
    final c = VoiceCommand({...s.cmd(id), 'state': 'unsorted', 'words': 'spent on diesel', 'ask': 'amount', 'question': 'How much was it?', 'action': 'money.spent'});
    await t.pumpWidget(
      TaskiemApp(
        mode: TkMode.light,
        home: VoiceCommandPage(auth: q.auth, command: c, recorder: _Mic.new),
      ),
    );
    await t.pumpAndSettle();
    await t.ensureVisible(find.text('Answer by voice'));
    await t.pumpAndSettle();
    await t.tap(find.text('Answer by voice'));
    await t.pump();
    await t.pump(const Duration(milliseconds: 400));
    expect(find.text('Listening…'), findsOneWidget);
    expect(find.text('How much was it?'), findsWidgets, reason: 'the listening sheet says what it answers');
    await t.tap(find.text('Done'));
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 80)));
    await t.pumpAndSettle();
    expect(s.answers, ['by voice']);
    expect(s.sent, isEmpty, reason: 'not sent as a new command');
    expect(find.text('Recorded'), findsOneWidget);
    // Type it, on a fresh one.
    s.answers.clear();
    await t.pumpWidget(const SizedBox());
    await t.pumpWidget(
      TaskiemApp(
        mode: TkMode.light,
        home: VoiceCommandPage(auth: q.auth, command: c, recorder: _Mic.new),
      ),
    );
    await t.pumpAndSettle();
    await t.ensureVisible(find.text('Type it'));
    await t.pumpAndSettle();
    await t.tap(find.text('Type it'));
    await t.pumpAndSettle();
    await t.enterText(find.byType(EditableText), '5k');
    await t.pump();
    await t.tap(find.text('Answer'));
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 80)));
    await t.pumpAndSettle();
    expect(s.answers, [
      {'words': '5k'},
    ]);
    await t.pump(const Duration(seconds: 10));
    await t.pumpWidget(const SizedBox());
    q.dispose();
  });

  testWidgets('Questions: messages and payments first, each a sentence with its taps; a tap answers', (t) async {
    final s = _Server();
    final q = VoiceQueue(_auth(s));
    await t.runAsync(() async {
      await q.add(_rec(1), where: 'today', seconds: 3);
      await q.add(_rec(2), where: 'today', seconds: 3);
      await Future<void>.delayed(const Duration(milliseconds: 1700));
    });
    const held = '66666666-6666-4666-8666-666666666666';
    s.sent.add(held);
    s.states[held] = 'held';
    s.words[held] = 'invoice Kemi 18,500 for hair braiding';
    await t.pumpWidget(
      TaskiemApp(
        mode: TkMode.light,
        home: VoiceListPage(queue: q),
      ),
    );
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 50)));
    await t.pumpAndSettle();
    expect(find.text('Send or pay'), findsOneWidget);
    expect(find.text('Questions'), findsWidgets);
    expect(t.getTopLeft(find.text('Send')).dy, lessThan(t.getTopLeft(find.text('How much was the 2 rice?')).dy), reason: 'messages first');
    await t.tap(find.text('₦10,000'));
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 80)));
    await t.pumpAndSettle();
    expect(s.answers, [
      {'value': '1000000'},
    ]);
    await t.pump(const Duration(seconds: 10));
    await t.pumpWidget(const SizedBox());
    q.dispose();
  });

  testWidgets('a held message: Send it, or not; the recording deleted, its words kept', (t) async {
    final s = _Server();
    final q = VoiceQueue(_auth(s));
    const id = '22222222-2222-4222-8222-222222222222';
    final c = VoiceCommand({...s.cmd(id), 'state': 'held', 'words': 'invoice Kemi 18,500 for hair braiding', 'line': 'Invoice to Kemi Adeyemi, ₦18,500'});
    await t.pumpWidget(
      TaskiemApp(
        mode: TkMode.light,
        home: VoiceCommandPage(auth: q.auth, command: c),
      ),
    );
    await t.pumpAndSettle();
    expect(find.text('Message to check'), findsOneWidget);
    expect(find.text('Will be made when you send'), findsOneWidget);
    expect(find.text("Don't send"), findsOneWidget);
    await looks(t, 'voice-held');
    await t.tap(find.text('Send'));
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 50)));
    await t.pumpAndSettle();
    expect(s.posts, ['$id send']);
    expect(find.text('Recorded'), findsOneWidget, reason: 'the page shows what it came to');
    await t.tap(find.text('Delete the recording'));
    await t.pumpAndSettle();
    await t.tap(find.text('Delete'));
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 50)));
    await t.pumpAndSettle();
    expect(s.posts.last, '$id delete');
    expect(find.text('The recording is no longer kept.'), findsOneWidget);
    await t.pump(const Duration(seconds: 10));
    await t.pumpWidget(const SizedBox());
    q.dispose();
  });

  testWidgets('Settings › Voice: on, at once, keeping, the big figure, the month', (t) async {
    final s = _Server();
    final a = _auth(s);
    await t.pumpWidget(
      TaskiemApp(
        mode: TkMode.light,
        home: VoiceSettingsPage(auth: a),
      ),
    );
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 50)));
    await t.pumpAndSettle();
    expect(find.text('Use your voice'), findsOneWidget);
    expect(find.text('90 days'), findsOneWidget);
    expect(find.text('Learnt'), findsOneWidget);
    expect(find.textContaining('now ₦25,000'), findsOneWidget);
    expect(find.text('58'), findsOneWidget, reason: '3,470 seconds: 58 minutes');
    expect(find.text('612 voice notes · 4 people'), findsOneWidget);
    expect(find.text('Remind me in the evening'), findsOneWidget);
    await looks(t, 'voice-settings');

    await t.pumpWidget(const SizedBox());
  });

  testWidgets('a sale by voice: by voice, what was said, its items', (t) async {
    final s = _Server();
    const id = '33333333-3333-4333-8333-333333333333';
    s.sent.add(id);
    s.states[id] = 'sale';
    s.words[id] = 'sold two rice 5k';
    final a = _auth(s);
    final sale = {
      'id': '44444444-4444-4444-8444-444444444444',
      'reference': 'S-7QX4KD',
      'lines': [
        {'item': 'Rice', 'quantity': 2, 'unit': 'bag', 'price_kobo': 250000, 'line_kobo': 500000},
      ],
      'amount_kobo': 500000,
      'paid_how': 'cash',
      'status': 'recorded',
      'sold_at': '2026-11-02T11:41:00Z',
    };
    await t.pumpWidget(
      TaskiemApp(
        mode: TkMode.light,
        home: SalePage(auth: a, sale: sale, voiceId: id),
      ),
    );
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 50)));
    await t.pumpAndSettle();
    expect(find.text('₦5,000'), findsNWidgets(2), reason: 'the total, and the line');
    expect(find.textContaining('by voice'), findsOneWidget);
    expect(find.text('“sold two rice 5k”'), findsOneWidget);
    expect(find.text('What was said'), findsOneWidget);
    await looks(t, 'voice-sale');
    await t.pumpWidget(const SizedBox());
  });

  testWidgets('a sale made by voice: Undo, asked first', (t) async {
    final s = _Server();
    final q = VoiceQueue(_auth(s));
    const id = '33333333-3333-4333-8333-333333333333';
    final c = VoiceCommand({...s.cmd(id), 'state': 'recorded', 'words': 'sold two rice 9000', 'line': 'Sale recorded: 2 rice, ₦9,000', 'made_kind': 'sale', 'made_id': 'x1', 'can_undo': true});
    await t.pumpWidget(
      TaskiemApp(
        mode: TkMode.light,
        home: VoiceCommandPage(auth: q.auth, command: c),
      ),
    );
    await t.pumpAndSettle();
    await looks(t, 'voice-undo');
    await t.tap(find.text('Undo this sale'));
    await t.pumpAndSettle();
    expect(find.textContaining('its stock goes back'), findsOneWidget);
    await t.tap(find.text('Undo').last);
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 50)));
    await t.pumpAndSettle();
    expect(s.posts, ['$id undo']);
    expect(find.text('Undone'), findsWidgets);
    expect(find.text('Undo this sale'), findsNothing);
    await t.pump(const Duration(seconds: 10));
    await t.pumpWidget(const SizedBox());
    q.dispose();
  });

  testWidgets('someone else\'s, seen by who checks the records: played, nothing to sort (voice.md D11)', (t) async {
    final s = _Server();
    final q = VoiceQueue(_auth(s));
    const id = '33333333-3333-4333-8333-333333333334';
    final c = VoiceCommand({
      ...s.cmd(id),
      'state': 'held',
      'words': 'invoice acme 25k',
      'line': 'Invoice to Acme Ltd, ₦25,000: made, not sent',
      'made_kind': 'invoice',
      'made_id': 'x1',
      'by': {'id': 'u2', 'name': 'Bola'},
      'can_undo': false,
      'can_sort': false,
    });
    await t.pumpWidget(
      TaskiemApp(
        mode: TkMode.light,
        home: VoiceCommandPage(auth: q.auth, command: c),
      ),
    );
    await t.pumpAndSettle();
    expect(find.text('Send'), findsNothing);
    expect(find.text("Don't send"), findsNothing);
    expect(find.text('Delete the recording'), findsNothing);
    expect(find.textContaining('Bola said it'), findsOneWidget);
    await t.pump(const Duration(seconds: 10));
    await t.pumpWidget(const SizedBox());
    q.dispose();
  });

  testWidgets('a question: Do it myself opens its place; I did it myself answers it', (t) async {
    final s = _Server();
    final q = VoiceQueue(_auth(s));
    const id = '44444444-4444-4444-8444-444444444444';
    final opened = <String>[];
    final c = VoiceCommand({...s.cmd(id), 'state': 'unsorted', 'words': 'pay Musa', 'reason': 'Over this month\'s voice: play it and fill it in', 'action': 'pay.person'});
    await t.pumpWidget(
      TaskiemApp(
        mode: TkMode.light,
        home: VoiceCommandPage(auth: q.auth, command: c, onOpenPath: opened.add),
      ),
    );
    await t.pumpAndSettle();
    await t.ensureVisible(find.text('Do it myself'));
    await t.pumpAndSettle();
    await t.tap(find.text('Do it myself'));
    expect(opened, ['/payments']);
    await t.ensureVisible(find.text('I did it myself'));
    await t.pumpAndSettle();
    await t.tap(find.text('I did it myself'));
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 50)));
    await t.pumpAndSettle();
    expect(s.posts, ['$id filled']);
    await t.pump(const Duration(seconds: 10));
    await t.pumpWidget(const SizedBox());
    q.dispose();
  });

  testWidgets('an invoice made and held: made, only its message waits', (t) async {
    final s = _Server();
    final q = VoiceQueue(_auth(s));
    const id = '55555555-5555-4555-8555-555555555555';
    final c = VoiceCommand({
      ...s.cmd(id),
      'state': 'held',
      'words': 'invoice Kemi 18,500',
      'line': 'Invoice INV-0012, Kemi Adeyemi, ₦18,500: made, not sent',
      'made_kind': 'invoice',
      'made_id': 'inv1',
      'can_undo': true,
    });
    await t.pumpWidget(
      TaskiemApp(
        mode: TkMode.light,
        home: VoiceCommandPage(auth: q.auth, command: c),
      ),
    );
    await t.pumpAndSettle();
    expect(find.text('Made, waiting to be sent'), findsOneWidget);
    expect(find.textContaining('only its message waits'), findsOneWidget);
    expect(find.text('Undo this invoice'), findsOneWidget);
    await looks(t, 'voice-held-made');
    await t.pumpWidget(const SizedBox());
    q.dispose();
  });

  testWidgets('Send the messages: the held ones, each checked, sent at once', (t) async {
    final s = _Server();
    final q = VoiceQueue(_auth(s));
    final page = _HeldList(s);
    await t.pumpWidget(
      TaskiemApp(
        mode: TkMode.light,
        home: VoiceListPage(queue: q),
      ),
    );
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 50)));
    await t.pumpAndSettle();
    expect(page.ids.length, 3);
    await t.tap(find.text('Send the messages (3)'));
    await t.pumpAndSettle();
    await looks(t, 'voice-send-all');
    await t.tap(find.text('Invoice to Bola, ₦2,000'));
    await t.pumpAndSettle();
    await t.tap(find.text('Send 2'));
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 50)));
    await t.pumpAndSettle();
    expect(s.posts, ['send ${page.ids[2]},${page.ids[0]}'], reason: 'newest first, as listed');
    expect(find.text('2 messages sent'), findsOneWidget);
    await t.pump(const Duration(seconds: 10));
    await t.pumpWidget(const SizedBox());
    q.dispose();
  });

  testWidgets('Settings › Voice: the month\'s minutes of the plan\'s, and used up', (t) async {
    final s = _Server();
    s.settings = {
      ...s.settings,
      'month': {'seconds': 18000, 'commands': 900, 'people': 4, 'limit_minutes': 300},
    };
    final a = _auth(s);
    await t.pumpWidget(
      TaskiemApp(
        mode: TkMode.light,
        home: VoiceSettingsPage(auth: a),
      ),
    );
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 50)));
    await t.pumpAndSettle();
    expect(find.text('300 of 300'), findsOneWidget);
    expect(find.text('This month\'s voice is used up'), findsOneWidget);
    await looks(t, 'voice-settings-over');
    await t.pumpWidget(const SizedBox());
  });

  testWidgets('notes: kept, about a customer, found by a search, opened, deleted (voice.md §25.2)', (t) async {
    final s = _Server();
    final q = VoiceQueue(_auth(s));
    const id = '66666666-6666-4666-8666-666666666666';
    final ada = {'kind': 'customer', 'id': 'key:book:1', 'name': 'Ada Obi'};
    s.notes = [
      {
        ...s.cmd(id),
        'state': 'note',
        'words': 'Ada said she will pay on Friday',
        'line': 'Kept as a note · about Ada Obi · Friday 11 December',
        'links': [ada],
        'about_on': '2026-12-11',
      },
      {
        ...s.cmd('77777777-7777-4777-8777-777777777777'),
        'state': 'note',
        'words': 'the bread supplier is raising prices next month',
        'line': 'Kept as a note',
        'links': [
          {'kind': 'product', 'id': 'p1', 'name': 'Bread'},
        ],
      },
      {...s.cmd('88888888-8888-4888-8888-888888888888'), 'state': 'note', 'words': 'remember to fix the shelf', 'line': 'Kept as a note'},
    ];
    await t.pumpWidget(
      TaskiemApp(
        mode: TkMode.light,
        home: VoiceListPage(queue: q, tab: VoiceTab.notes, now: () => DateTime.utc(2026, 12, 6, 12)),
      ),
    );
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 50)));
    await t.pumpAndSettle();
    expect(find.text('“Ada said she will pay on Friday”'), findsOneWidget);
    expect(find.textContaining('Ada Obi · Friday 11 December'), findsOneWidget);
    expect(find.textContaining('Bread'), findsOneWidget);
    expect(find.textContaining('Kept, nothing'), findsNothing);
    await looks(t, 'voice-notes');
    // A search, asked of the server.
    await t.enterText(find.byType(EditableText), 'shelf');
    await t.pump(const Duration(milliseconds: 400));
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 50)));
    await t.pumpAndSettle();
    expect(s.asked.last, contains('q=shelf'));
    expect(find.text('“remember to fix the shelf”'), findsOneWidget);
    expect(find.text('“Ada said she will pay on Friday”'), findsNothing);
    await t.pumpWidget(const SizedBox());
    // One note: what it is about, each opening the notes about it.
    final c = VoiceCommand(s.notes.first);
    await t.pumpWidget(
      TaskiemApp(
        mode: TkMode.light,
        home: VoiceCommandPage(auth: q.auth, command: c, now: () => DateTime.utc(2026, 12, 6, 12)),
      ),
    );
    await t.pumpAndSettle();
    expect(find.text('Note'), findsOneWidget);
    expect(find.text('What you said'), findsOneWidget);
    expect(find.text('Ada Obi'), findsOneWidget);
    expect(find.text('Friday 11 December'), findsOneWidget);
    await looks(t, 'voice-note');
    await t.tap(find.text('Ada Obi'));
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 50)));
    await t.pumpAndSettle();
    expect(find.byType(VoiceAboutPage), findsOneWidget);
    expect(find.text('Notes about Ada Obi'), findsOneWidget);
    expect(s.asked.last, contains('about=customer%3Akey%3Abook%3A1'));
    await t.tap(find.bySemanticsLabel('Back'));
    await t.pumpAndSettle();
    await t.ensureVisible(find.text('Delete the note'));
    await t.tap(find.text('Delete the note'));
    await t.pumpAndSettle();
    await t.tap(find.text('Delete').last);
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 50)));
    await t.pumpAndSettle();
    expect(s.posts, ['$id deleted']);
    await t.pump(const Duration(seconds: 10));
    await t.pumpWidget(const SizedBox());
    q.dispose();
  });

  testWidgets('notes used: a question answered from the notes, a note made into something (voice.md §25.2)', (t) async {
    final s = _Server();
    final q = VoiceQueue(_auth(s));
    const note = '66666666-6666-4666-8666-666666666666';
    final ada = {'kind': 'customer', 'id': 'key:book:1', 'name': 'Ada Obi'};
    s.notes = [
      {
        ...s.cmd(note),
        'said_at': '2026-12-01T11:57:00Z',
        'state': 'note',
        'words': 'Ada said she will pay on Friday',
        'line': 'Kept as a note',
        'links': [ada],
        'about_on': '2026-12-04',
      },
      {
        ...s.cmd('77777777-7777-4777-8777-777777777777'),
        'said_at': '2026-11-20T09:00:00Z',
        'state': 'note',
        'words': 'Ada says end of the month for the balance',
        'line': 'Kept as a note',
        'links': [ada],
      },
    ];
    // Asked about the notes: answered from them, each shown.
    final asked = VoiceCommand({
      ...s.cmd('55555555-5555-4555-8555-555555555555'),
      'state': 'answered',
      'words': 'what did Ada say about paying?',
      'line': '2 notes about Ada Obi, the newest: “Ada said she will pay on Friday” (on Tuesday)',
      'from_notes': [note, '77777777-7777-4777-8777-777777777777'],
    });
    await t.pumpWidget(
      TaskiemApp(
        mode: TkMode.light,
        home: VoiceCommandPage(auth: q.auth, command: asked, now: () => DateTime.utc(2026, 12, 6, 12)),
      ),
    );
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 50)));
    await t.pumpAndSettle();
    expect(find.text('From your notes'), findsOneWidget);
    expect(find.text('“Ada said she will pay on Friday”'), findsOneWidget);
    expect(find.text('Your note on Tuesday · Ada Obi'), findsOneWidget);
    expect(find.text('Your note on 20 November · Ada Obi'), findsOneWidget);
    await looks(t, 'voice-from-notes');
    await t.pumpWidget(const SizedBox());
    // A note made into a debt: its words put as they should be read; the
    // note stays, and shows what it made.
    await t.pumpWidget(
      TaskiemApp(
        mode: TkMode.light,
        home: VoiceCommandPage(auth: q.auth, command: VoiceCommand(s.notes.first), now: () => DateTime.utc(2026, 12, 6, 12)),
      ),
    );
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 50)));
    await t.pumpAndSettle();
    expect(find.text('Do something with it'), findsOneWidget);
    expect(find.text('Made from this note'), findsNothing);
    await t.ensureVisible(find.text('Make it into something'));
    await t.tap(find.text('Make it into something'));
    await t.pumpAndSettle();
    await t.tap(find.text('A debt'));
    await t.pumpAndSettle();
    expect(find.text('Make it a debt'), findsOneWidget);
    expect(find.text('Ada Obi owes '), findsOneWidget);
    await t.enterText(find.byType(EditableText).last, 'Ada Obi owes 5000');
    await t.pump();
    await t.tap(find.text('Make it'));
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 50)));
    await t.pumpAndSettle();
    expect(s.makes, ['Ada Obi owes 5000']);
    await t.ensureVisible(find.text('Made from this note'));
    expect(find.text('Debt recorded: Ada Obi owes ₦5,000'), findsWidgets);
    expect(find.text('Note'), findsOneWidget);
    await t.pump(const Duration(seconds: 10));
    await t.pumpWidget(const SizedBox());
    q.dispose();
  });

  testWidgets('Settings › Voice: Bring notes back on their day, on unless turned off', (t) async {
    final s = _Server();
    final q = VoiceQueue(_auth(s));
    await t.pumpWidget(
      TaskiemApp(
        mode: TkMode.light,
        home: VoiceSettingsPage(auth: q.auth),
      ),
    );
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 50)));
    await t.pumpAndSettle();
    await t.ensureVisible(find.text('Bring notes back on their day'));
    expect(find.text('A note about a day shows on Today that morning'), findsOneWidget);
    await t.pumpWidget(const SizedBox());
    q.dispose();
  });

  testWidgets('several things in one voice note: a line each, its page lists them, each its own row (voice.md §27)', (t) async {
    final s = _Server();
    final q = VoiceQueue(_auth(s));
    await t.pumpWidget(
      TaskiemApp(
        mode: TkMode.light,
        home: Align(
          alignment: Alignment.bottomCenter,
          child: VoiceNewsLines(queue: q, onAction: (_) {}),
        ),
      ),
    );
    // The first said is read as a sale, then Ada's payment and a question.
    await t.runAsync(() async {
      await q.add(_rec(1), where: 'today', seconds: 9);
      final first = s.sent.single;
      s.partsOf[first] = [
        {
          ...s.cmd('a2a2a2a2-0000-4000-8000-000000000002'),
          'state': 'recorded',
          'words': 'Ada paid 5k cash',
          'line': 'Recorded: Ada paid ₦5,000 cash',
          'can_undo': true,
          'part': 2,
          'parts': 3,
          'part_of': first,
        },
        {
          ...s.cmd('a3a3a3a3-0000-4000-8000-000000000003'),
          'state': 'unsorted',
          'words': 'and I bought gas',
          'reason': 'How much?',
          'question': 'How much was the gas?',
          'part': 3,
          'parts': 3,
          'part_of': first,
        },
      ];
      await Future<void>.delayed(const Duration(milliseconds: 1800));
    });
    await t.pump();
    expect(find.text('From one voice note'), findsOneWidget);
    expect(find.text('Sale recorded: sold 1 rice'), findsOneWidget);
    expect(find.text('Recorded: Ada paid ₦5,000 cash'), findsOneWidget);
    expect(find.text('A question about “and I bought gas”'), findsOneWidget);
    // The question among them counted once, as the server counts it.
    expect(q.toSort, 1);
    await t.pump(const Duration(seconds: 6));
    await t.pumpWidget(const SizedBox());

    // Its page: the things in it, this one among them, each opening.
    const first = 'a1a1a1a1-0000-4000-8000-000000000001';
    s.words[first] = 'sold 1 rice';
    s.states[first] = 'recorded';
    s.partsOf[first] = [
      for (final p in s.partsOf[s.sent.single]!) {...p, 'part_of': first},
    ];
    final page = VoiceCommand({...s.cmd(first), 'part': 1, 'parts': 3});
    await t.pumpWidget(
      TaskiemApp(
        mode: TkMode.light,
        home: VoiceCommandPage(auth: q.auth, command: page, now: () => DateTime.utc(2026, 11, 2, 12)),
      ),
    );
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 50)));
    await t.pumpAndSettle();
    await looks(t, 'voice-parts');
    await t.ensureVisible(find.text('3 things in this voice note'));
    expect(find.text('This one · Recorded'), findsOneWidget);
    expect(find.text('How much was the gas?'), findsOneWidget);
    expect(find.text('Recorded: Ada paid ₦5,000 cash'), findsOneWidget);
    await t.tap(find.text('How much was the gas?'));
    await t.pumpAndSettle();
    expect(find.text('I have a question'), findsOneWidget);
    await t.pumpWidget(const SizedBox());

    // In the list, each its own row, saying which.
    expect((voiceRow(VoiceCommand(s.partsOf[first]!.first), DateTime.utc(2026, 11, 2, 12)) as TkListRow).sub, contains('2 of 3'));
    q.dispose();
  });

  testWidgets('a question answered: its figure, what is in it, the page it is from (voice.md §27)', (t) async {
    final s = _Server();
    final q = VoiceQueue(_auth(s));
    final opened = <String>[];
    final asked = VoiceCommand({
      ...s.cmd('b1b1b1b1-0000-4000-8000-000000000001'),
      'state': 'answered',
      'words': 'how much came in today?',
      'line': '₦38,000 came in today, 14 sales',
      'answer': {
        'figure': '₦38,000',
        'lines': ['₦38,000 came in today, 14 sales', '14 sales: ₦33,000, 9 by voice', '2 payments: ₦5,000'],
        'see': 'money',
      },
    });
    await t.pumpWidget(
      TaskiemApp(
        mode: TkMode.light,
        home: VoiceCommandPage(auth: q.auth, command: asked, onOpenPath: opened.add, now: () => DateTime.utc(2026, 11, 2, 12)),
      ),
    );
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 50)));
    await t.pumpAndSettle();
    expect(find.text('₦38,000'), findsOneWidget);
    expect(find.text('In it'), findsOneWidget);
    expect(find.text('2 payments: ₦5,000'), findsOneWidget);
    expect(find.text('Only shown: nothing is recorded when you ask.'), findsOneWidget);
    await looks(t, 'voice-answer');
    await t.ensureVisible(find.text('See today’s money'));
    await t.pumpAndSettle();
    await t.tap(find.text('See today’s money'));
    expect(opened, ['/money']);
    await t.pumpWidget(const SizedBox());
    q.dispose();
  });

  testWidgets('Settings › Voice › Names I listen for: products and first names, never customers (voice.md D16, §27)', (t) async {
    final s = _Server();
    final q = VoiceQueue(_auth(s));
    await t.pumpWidget(
      TaskiemApp(
        mode: TkMode.light,
        home: VoiceSettingsPage(auth: q.auth),
      ),
    );
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 50)));
    await t.pumpAndSettle();
    await t.ensureVisible(find.text('Names I listen for'));
    await t.tap(find.text('Names I listen for'));
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 50)));
    await t.pumpAndSettle();
    expect(find.text('Your products · 42'), findsOneWidget);
    expect(find.text('Rice (bag)'), findsOneWidget);
    expect(find.text('+34'), findsOneWidget);
    expect(find.text('Tunde'), findsOneWidget);
    expect(find.text('Customers’ and suppliers’ names'), findsOneWidget);
    await looks(t, 'voice-names');
    await t.pumpWidget(const SizedBox());
    q.dispose();
  });

  testWidgets('Settings › Voice › Hearing › Languages: each on or off with its state, the one I answer in, voice notes (voice.md §15, V3)', (t) async {
    final s = _Server();
    final q = VoiceQueue(_auth(s));
    await t.pumpWidget(
      TaskiemApp(
        mode: TkMode.light,
        home: VoiceSettingsPage(auth: q.auth),
      ),
    );
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 50)));
    await t.pumpAndSettle();
    await t.ensureVisible(find.text('Languages'));
    await t.tap(find.text('Languages'));
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 50)));
    await t.pumpAndSettle();
    expect(find.text('Ready · Always on'), findsOneWidget);
    expect(find.text('Pidgin'), findsOneWidget);
    expect(find.text('Beta: more waits for you to check'), findsNWidgets(3));
    await looks(t, 'voice-languages');
    await t.tap(find.bySemanticsLabel('Yoruba'));
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 50)));
    await t.pumpAndSettle();
    expect(s.puts.last['languages'], ['pcm', 'yo']);
    await t.pumpWidget(const SizedBox());
    q.dispose();
  });
}

/// Three held messages in the stand-in's To sort.
class _HeldList {
  _HeldList(_Server s) {
    for (final (i, who) in [(1, 'Ada'), (2, 'Bola'), (3, 'Chidi')]) {
      final id = '6666666$i-6666-4666-8666-666666666666';
      ids.add(id);
      s.sent.add(id);
      s.states[id] = 'held';
      s.words[id] = 'invoice $who';
      s.lines[id] = 'Invoice to $who, ₦$i,000';
    }
  }
  final ids = <String>[];
}
