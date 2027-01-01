// Voice commands on the phone (docs/spec/voice.md §5, §7, §13): one
// recording after another, each kept before it is sent and sent in the
// order said; kept through no network and sent when it is back; what each
// came to told quietly; the voice list to sort what waits.

import 'dart:async';
import 'dart:convert';
import 'dart:io';
import 'dart:typed_data';

import 'package:flutter/semantics.dart' show SemanticsAction, SemanticsNode;
import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:just_audio/just_audio.dart' show AudioPlayer, PlayerState;
import 'package:taskiem/app/now_playing.dart';
import 'package:taskiem/chat/composer.dart' show Recorder;
import 'package:taskiem/api/transport.dart';
import 'package:taskiem/app/auth.dart';
import 'package:taskiem/app/session.dart';
import 'package:taskiem/main.dart' show TaskiemApp;
import 'package:taskiem/theme/theme.dart';
import 'package:taskiem/chat/attachments.dart' show handOffFile;
import 'package:taskiem/chat/pick_problem.dart' show openPhoneSettings;
import 'package:taskiem/chat/sale_page.dart';
import 'package:taskiem/kit/mobile.dart' show TkRowEnd;
import 'package:taskiem/chat/team_pages.dart' show TasksPage;
import 'package:taskiem/voice/voice_command.dart';
import 'package:taskiem/chat/approve.dart' show TkTextBox;
import 'package:taskiem/voice/voice_list.dart' as rows show voiceTitle;
import 'package:taskiem/voice/voice_list.dart' hide voiceTitle;
import 'package:taskiem/voice/voice_mic.dart' show VoiceMicButton, VoiceMicFace, VoiceRecorder, showVoiceIntro, voiceMenuHint;
import 'package:taskiem/voice/voice_player.dart' show VoiceRecording, voiceSweepTemp;
import 'package:taskiem/voice/voice_sign_out.dart' show signOutAsking;
import 'package:taskiem/app/route.dart';
import 'package:taskiem/app/store.dart' show LocalStore;
import 'package:taskiem/voice/voice_background.dart';
import 'package:taskiem/api/api.g.dart' show Me;
import 'package:taskiem/chat/today_tab.dart' show TodayTab, voiceSortWords;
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

  /// How long each took, as the app told it (VT11).
  final shown = <({String id, int sent, int shown})>[];

  /// Answers for the next uploads, in turn: a status and its body.
  final refuse = <(int, Map<String, dynamic>)>[];

  /// Each upload's form fields and its session.
  final uploads = <({Map<String, String> fields, String? token})>[];

  /// Held until completed: the next upload's answer.
  Completer<void>? holdUpload;

  /// Held until completed: the Questions tab's answer.
  Completer<void>? holdQuestions;

  /// A recording asked for waits on this (a slow fetch); [recordingFails]
  /// answers 500 instead.
  Completer<void>? holdRecording;
  bool recordingFails = false;
  int recordingAsks = 0;

  /// Answered 409 (someone else sorted it meanwhile), and then recorded.
  final conflict = <String>{};

  /// How many answers by voice fail before one goes.
  int answerFails = 0;

  /// Customers and products the join page finds.
  final customers = <Map<String, dynamic>>[];
  final products = <Map<String, dynamic>>[];
  final asks = <String>[];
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
    'available': true,
    'can_languages': true,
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
    asks.add('${req.method} ${u.path}${u.query.isEmpty ? '' : '?${u.query}'}');
    if (u.path == '/v1/me/switch') return _json({'token': 'next'});
    if (u.path == '/v1/me') return _json({'error': 'not here'}, 404);
    if (u.path == '/v1/chat-refs') {
      final q = (u.queryParameters['q'] ?? '').toLowerCase();
      return _json({
        'refs': [
          for (final c in customers)
            if (c['name'].toString().toLowerCase().contains(q)) {...c, 'kind': 'customer', 'when': '2026-11-02T10:00:00Z'},
        ],
      });
    }
    if (u.path == '/v1/stock') return _json({'items': products, 'keeps_stock': true});
    if (req.method == 'GET' && u.path.endsWith('/recording')) {
      recordingAsks++;
      await holdRecording?.future;
      if (recordingFails) return http.Response(jsonEncode({'error': 'storage is away'}), 500, headers: {'content-type': 'application/json'});
      return http.Response.bytes(_rec(5), 200, headers: {'content-type': 'audio/mp4'});
    }
    if (req.method == 'POST' && u.path.endsWith('/links')) {
      final id = u.path.split('/')[4];
      final b = (jsonDecode(req.body) as Map).cast<String, dynamic>();
      posts.add('$id links ${b['remove'] == true ? '-' : '+'}${b['kind']}:${b['id']}');
      final n = notes.firstWhere((n) => n['id'] == id);
      final links = [...(n['links'] as List? ?? const [])];
      if (b['remove'] == true) {
        links.removeWhere((l) => (l as Map)['id'] == b['id']);
      } else {
        final name = [...customers, ...products].firstWhere((x) => x['id'] == b['id'])['name'];
        links.add({'kind': b['kind'], 'id': b['id'], 'name': name});
      }
      n['links'] = links;
      return _json(n);
    }
    if (req.method == 'POST' && u.path == '/v1/voice/commands') {
      final body = utf8.decode(req.bodyBytes, allowMalformed: true);
      final fields = {for (final m in RegExp(r'name="([a-z_]+)"\r\n\r\n([^\r]*)').allMatches(body)) m[1]!: m[2]!};
      uploads.add((fields: fields, token: req.headers['authorization']?.replaceFirst('Bearer ', '')));
      final hold = holdUpload;
      if (hold != null) {
        holdUpload = null;
        await hold.future;
      }
      if (refuse.isNotEmpty) {
        final (status, b) = refuse.removeAt(0);
        return _json(b, status);
      }
      final id = fields['id']!;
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
      // Only those it knows; one it never heard of is not in the answer.
      final ids = (u.queryParameters['ids'] ?? '').split(',').where(words.containsKey).toList();
      if (u.queryParameters['ids'] != null && ids.isEmpty) return _json({'commands': const [], 'to_sort': states.values.where((s) => s == 'unsorted').length});
      // Read by the time it is asked after.
      for (final id in ids) {
        if ((states[id] ?? 'received') == 'received') states[id] = words[id]!.contains('2') ? 'unsorted' : 'recorded';
      }
      if (u.queryParameters['tab'] == 'to_sort' && holdQuestions != null) {
        final hold = holdQuestions!;
        holdQuestions = null;
        await hold.future;
      }
      final limit = int.tryParse(u.queryParameters['limit'] ?? '') ?? 100;
      final list = ids.isNotEmpty
          ? ids
          : [
              for (final id in sent.reversed)
                if (u.queryParameters['tab'] != 'to_sort' || states[id] == 'unsorted' || states[id] == 'held') id,
            ].skip(u.queryParameters['before'] != null ? limit : 0).take(limit).toList();
      return _json({
        'commands': [
          for (final id in list)
            {
              ...cmd(id),
              if (partsOf[id] != null) ...{'part': 1, 'parts': partsOf[id]!.length + 1},
              for (final MapEntry(key: first, value: others) in partsOf.entries)
                if (others.any((p) => p['id'] == id)) 'part_of': first,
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
    if (req.method == 'POST' && u.path.endsWith('/shown')) {
      final b = (jsonDecode(req.body) as Map).cast<String, dynamic>();
      shown.add((id: u.path.split('/')[4], sent: b['sent_ms'] as int, shown: b['shown_ms'] as int));
      return http.Response('', 204);
    }
    if (req.method == 'POST' && u.path.startsWith('/v1/voice/commands/')) {
      final parts = u.path.split('/');
      if (parts[5] == 'answer' && answerFails > 0) {
        answerFails--;
        return _json({'error': 'Something went wrong. Try again.'}, 500);
      }
      posts.add('${parts[4]} ${parts[5]}');
      if (conflict.remove(parts[4])) {
        states[parts[4]] = 'recorded';
        return _json({'error': 'Someone else sorted it.'}, 409);
      }
      if (parts[5] == 'answer') answers.add(req.headers['content-type']!.startsWith('multipart/') ? 'by voice' : jsonDecode(req.body));
      if (parts[5] == 'answer' && !req.headers['content-type']!.startsWith('multipart/') && (jsonDecode(req.body) as Map)['value'] == 'continue') {
        // Continue in chat (VC0): what was said went on in the Taskiem chat.
        states[parts[4]] = 'answered';
        return _json({...cmd(parts[4]), 'continued': 'web', 'line': 'Continued in your Taskiem chat'});
      }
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

/// A page's picture at a phone's width, as tall as its page.
Future<void> _looks(WidgetTester t, String name) async {
  t.view.physicalSize = const Size(390, 844);
  t.view.devicePixelRatio = 1;
  await t.pumpAndSettle();
  await looks(t, name);
  t.view.reset();
  await t.pumpAndSettle();
}

Auth _auth(_Server s) {
  final a = Auth(
    transport: Transport(base: 'http://localhost', token: 'fixture', client: MockClient(s.answer)),
    store: SessionStore(MemoryKeyStore(), describe: () async => (name: 'Test phone', platform: 'android')),
  );
  a.state = AuthState.signedIn;
  return a;
}

/// A microphone a call takes away.
class _CutMic implements VoiceRecorder {
  final cuts = StreamController<void>.broadcast();
  @override
  Future<bool> start() async => true;
  @override
  Stream<void> get interrupted => cuts.stream;
  @override
  Stream<double> get level => Stream.value(0.6);
  @override
  Future<Uint8List?> stop({required bool keep}) async => keep ? _rec(9) : null;
  @override
  void dispose() {}
}

/// A microphone another app has.
class _BusyMic implements VoiceRecorder {
  @override
  Future<bool> start() async => throw StateError('in use');
  @override
  Stream<void> get interrupted => const Stream.empty();
  @override
  Stream<double> get level => const Stream.empty();
  @override
  Future<Uint8List?> stop({required bool keep}) async => null;
  @override
  void dispose() {}
}

/// A microphone that hears one answer.
class _Mic implements VoiceRecorder {
  @override
  Future<bool> start() async => true;
  @override
  Stream<void> get interrupted => const Stream.empty();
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
    // With no store on this phone, each kept one said so first (VF3).
    expect([for (final n in told) n.command.state], ['on_phone', 'on_phone', 'on_phone', 'recorded', 'unsorted', 'recorded']);
    expect(told.first.text, 'Not saved on this phone: keep Taskiem open until it is sent');
    told.removeRange(0, 3);
    expect(told[0].text, 'Sale recorded: sold 1 rice');
    expect(told[1].action, 'Answer');
    expect(told[1].text, 'A question about “sold 2 rice”');
    expect(q.toSort, 1);
    await t.runAsync(sub.cancel);
    q.dispose();
  });

  testWidgets('how long it took is told once its line shows, only when it went at once and the person stayed (VT11)', (t) async {
    final s = _Server();
    final q = VoiceQueue(_auth(s));
    q.news.stream.listen((_) {});
    Future<void> read() => t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 1700)));
    // Stopped speaking 200 ms before the recording was ready.
    await t.runAsync(() => q.add(_rec(1), where: 'today', seconds: 3, since: const Duration(milliseconds: 200)));
    await read();
    expect(s.shown, hasLength(1));
    expect(s.shown.single.id, s.sent.single);
    expect(s.shown.single.sent, inInclusiveRange(200, 1500));
    expect(s.shown.single.shown, inInclusiveRange(s.shown.single.sent + 1400, 10000));
    // No network at first: how long that took is not Taskiem's, nor for the
    // one waiting behind it.
    s.down = true;
    await t.runAsync(() async {
      await q.add(_rec(2), where: 'today', seconds: 3);
      await q.add(_rec(3), where: 'today', seconds: 3);
    });
    s.down = false;
    await t.runAsync(q.send);
    await read();
    expect(s.sent, hasLength(3));
    expect(q.readingCount, 0);
    expect(s.shown, hasLength(1));
    // Put away while it was read.
    await t.runAsync(() => q.add(_rec(4), where: 'today', seconds: 3));
    await t.runAsync(() async {
      q.foreground(false);
      q.foreground(true);
    });
    await read();
    expect(q.readingCount, 0);
    expect(s.sent, hasLength(4));
    expect(s.shown, hasLength(1));
    q.dispose();
  });

  testWidgets('several things in one recording: how long it took is told once the last of them shows, as on the web', (t) async {
    final s = _Server();
    final q = VoiceQueue(_auth(s));
    q.news.stream.listen((_) {});
    Future<void> read() => t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 1700)));
    const other = 'a2a2a2a2-0000-4000-8000-000000000002';
    await t.runAsync(() async {
      await q.add(_rec(1), where: 'today', seconds: 9);
      s.words[other] = 'Ada paid 5k cash';
      s.partsOf[s.sent.single] = [
        {...s.cmd(other), 'part': 2, 'parts': 2, 'part_of': s.sent.single},
      ];
    });
    await read();
    expect(q.readingCount, 1, reason: 'the second is still read');
    expect(s.shown, isEmpty);
    await read();
    expect(q.readingCount, 0);
    expect(s.shown, hasLength(1));
    expect(s.shown.single.id, s.sent.single, reason: 'told of the recording');
    expect(s.shown.single.shown, greaterThan(3000));
    q.dispose();
  });

  testWidgets('one that waits for a tap is not said to be done', (t) async {
    final s = _Server();
    final q = VoiceQueue(_auth(s));
    // Someone else's: seen, not answered.
    const id = '11111111-1111-4111-8111-111111111111';
    s.states[id] = 'waiting';
    s.lines[id] = 'Sale: 2 bags of rice, ₦90,000';
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: VoiceCommandPage(auth: q.auth, command: VoiceCommand({...s.cmd(id), 'action': 'sales.sell', 'can_sort': false}))));
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 50)));
    await t.pumpAndSettle();
    expect(find.text('Will be recorded when you answer'), findsOneWidget);
    expect(find.text('What I did'), findsNothing);
    await t.pumpWidget(const SizedBox());
    q.dispose();
  });

  testWidgets('a recording refused for good is kept with why, never sent again, said at once; the others still sent; let go by the person (VF3)', (t) async {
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
    final told = <VoiceNews>[];
    final sub = q.news.stream.listen(told.add);
    await t.runAsync(() async {
      await q.add(_rec(1), where: 'today', seconds: 90);
      await q.add(_rec(2), where: 'today', seconds: 3);
    });
    // The refused one stays, with the server's words; the other was sent.
    expect(q.waitingCount, 1);
    expect(s.sent, hasLength(1));
    final refused = q.waiting.single.id;
    expect(q.refusedForGood(refused), isTrue);
    expect(q.whyNotSent(refused), 'a voice command is 60 seconds at most');
    expect(told.where((n) => n.text == 'Not taken: a voice command is 60 seconds at most'), hasLength(1));
    // Never sent again.
    await t.runAsync(q.send);
    expect(s.sent, hasLength(1));
    // Let go by the person.
    q.letGo(refused);
    expect(q.waitingCount, 0);
    await t.runAsync(sub.cancel);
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
    expect(find.text('“sold 1 rice”'), findsNothing, reason: 'recorded: not in Questions');
    expect(find.text('Questions (1)'), findsOneWidget);
    await _looks(t, 'voice-questions');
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
    expect(find.text('“sold 1 rice”'), findsOneWidget);
    await t.pump(const Duration(seconds: 10));
    await _looks(t, 'voice-list');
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
    await _looks(t, 'voice-command');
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

  test('someone else’s unsent message or unpaid payment says so on its row', () {
    VoiceCommand c(String state, bool mine) => VoiceCommand({'id': 'c', 'state': state, 'line': 'Invoice to Kemi, ₦18,500', 'can_sort': mine});
    expect(rows.voiceTitle(c('held', true)), 'Invoice to Kemi, ₦18,500', reason: 'Send is under it');
    expect(rows.voiceTitle(c('held', false)), 'Held: Invoice to Kemi, ₦18,500');
    expect(rows.voiceTitle(c('ready_to_pay', false)), 'Ready to pay: Invoice to Kemi, ₦18,500');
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
    expect(t.widget<TkTextBox>(find.byType(TkTextBox)).long, isTrue, reason: 'long enough for typing by voice, and for a sentence');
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
    await _looks(t, 'voice-held');
    await t.tap(find.text('Send'));
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 50)));
    await t.pumpAndSettle();
    expect(s.posts, ['$id send']);
    expect(find.text('Recorded'), findsOneWidget, reason: 'the page shows what it came to');
    // Saved or shared: the recording itself, in the phone's share sheet.
    final shared = <(int, String, String)>[];
    final was = handOffFile;
    handOffFile = (bytes, name, type, from) async => shared.add((bytes.length, name, type));
    addTearDown(() => handOffFile = was);
    await t.tap(find.text('Save or share the recording'));
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 50)));
    await t.pumpAndSettle();
    expect(shared.single.$1, _rec(5).length);
    expect(shared.single.$2, matches(r'^voice-2026-11-02-\d{4}\.m4a$'));
    expect(shared.single.$3, 'audio/mp4');
    // It could not be got: said, and nothing shared.
    s.recordingFails = true;
    await t.tap(find.text('Save or share the recording'));
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 50)));
    await t.pump(const Duration(milliseconds: 400));
    expect(shared, hasLength(1));
    expect(find.text('storage is away'), findsOneWidget);
    await t.pump(const Duration(seconds: 10));
    await t.pumpAndSettle();
    await t.tap(find.text('Delete the recording'));
    await t.pumpAndSettle();
    await t.tap(find.text('Delete recording'));
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 50)));
    await t.pumpAndSettle();
    expect(s.posts.last, '$id delete');
    expect(find.text('The recording is no longer kept.'), findsOneWidget);
    await t.pump(const Duration(seconds: 10));
    await t.pumpWidget(const SizedBox());
    q.dispose();
  });

  test('a note made into something starts with words the server makes one of', () {
    final now = DateTime(2026, 12, 31, 10);
    VoiceCommand note([Map<String, dynamic> more = const {}]) => VoiceCommand({'words': 'note the caterer wants the big cooler', ...more});
    Map<String, dynamic> link(String kind, String name) => {
      'links': [
        {'kind': kind, 'id': '1', 'name': name},
      ],
    };
    expect(voiceMakeStart('debt', note(link('customer', 'Ada Obi')), now), 'Ada Obi owes ');
    expect(voiceMakeStart('task', note(link('staff', 'Sam')), now), 'Tell Sam to the caterer wants the big cooler');
    expect(voiceMakeStart('reminder', note(), now), 'Remind me to the caterer wants the big cooler');
    expect(voiceMakeStart('reminder', note({'about_on': '2027-01-05'}), now), 'Remind me on 5 January: the caterer wants the big cooler');
    expect(voiceMakeStart('reminder', note({'about_on': '2026-12-30'}), now), 'Remind me to the caterer wants the big cooler');
    expect(voiceMakeLacks(voiceMakeStart('debt', note(), now))?.at, 0);
    expect(voiceMakeLacks(voiceMakeStart('task', note(), now))?.at, 5);
    expect(voiceMakeLacks('Bisi owes 3,000'), isNull);
  });

  test('a note is by who said it', () {
    final n = VoiceCommand({'said_at': '2026-12-31T09:00:00Z', 'by': {'id': 'u2', 'name': 'Sam'}});
    final now = DateTime.utc(2026, 12, 31, 12);
    expect(voiceNoteOnWords(n, now, me: 'u1'), 'Sam’s note today');
    expect(voiceNoteOnWords(n, now, me: 'u2'), 'Your note today');
  });

  test('a recording saved: named by when it was said, its ending by its own bytes', () {
    final said = DateTime(2026, 12, 26, 9, 5);
    expect(voiceFileName(said, voiceFileType([0x1a, 0x45, 0xdf, 0xa3, 0])), 'voice-2026-12-26-0905.webm');
    expect(voiceFileName(said, voiceFileType('OggS...'.codeUnits)), 'voice-2026-12-26-0905.ogg');
    expect(voiceFileName(said, voiceFileType([0, 0, 0, 24, ...'ftypM4A '.codeUnits])), 'voice-2026-12-26-0905.m4a');
    expect(voiceFileType(const []), 'audio/mp4');
  });

  test('To sort in words: a held run is to run, not a message (VC5)', () {
    expect(voiceSortWords({'held': 1, 'to_run': 2}), '1 message · 2 to run');
  });

  testWidgets('a held run of an automation: Run, or Don\'t run (VC5)', (t) async {
    final s = _Server();
    final q = VoiceQueue(_auth(s));
    const id = '22222222-2222-4222-8222-222222222223';
    final c = VoiceCommand({...s.cmd(id), 'state': 'held', 'action': 'auto.run', 'words': 'run Salary reminders', 'line': 'Start Salary reminders (version 1) in prod?'});
    await t.pumpWidget(
      TaskiemApp(
        mode: TkMode.light,
        home: VoiceCommandPage(auth: q.auth, command: c),
      ),
    );
    await t.pumpAndSettle();
    expect(find.text('Run to check'), findsOneWidget);
    expect(find.text('Runs when you tap Run'), findsOneWidget);
    expect(find.text('Start Salary reminders'), findsOneWidget);
    expect(find.text('Version 1 · in prod'), findsOneWidget);
    await _looks(t, 'voice-run');
    expect(find.text('Send'), findsNothing, reason: 'a run is never called Send');
    expect(find.text("Don't run"), findsOneWidget);
    await t.tap(find.text('Run'));
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 50)));
    await t.pumpAndSettle();
    expect(s.posts, ['$id send']);
    await t.pump(const Duration(seconds: 10));
    await t.pumpWidget(const SizedBox());
    q.dispose();
  });

  testWidgets('Settings › Voice: on, at once, keeping, the big figure, the month', (t) async {
    final s = _Server();
    s.settings = {
      ...s.settings,
      'month': {'seconds': 3470, 'commands': 612, 'people': 4, 'limit_minutes': 300},
      'customers': {'answer_at_once': true, 'keep_days': 30},
    };
    final a = _auth(s)..me = Me.fromJson({...Fixture('chats').json('/v1/me'), 'permissions': ['member.manage']});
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
    expect(find.text('Learnt · ten times your usual sale'), findsOneWidget);
    expect(find.text('₦25,000'), findsOneWidget);
    expect(find.textContaining(RegExp(r'^58.*of 300$')), findsOneWidget, reason: '3,470 seconds: 58 minutes');
    expect(find.text('612 voice notes · 4 people'), findsOneWidget);
    expect(find.text('Remind me in the evening'), findsOneWidget);
    await _looks(t, 'voice-settings');
    await t.ensureVisible(find.text('Keep recordings'));
    await t.tap(find.text('Keep recordings'));
    await t.pumpAndSettle();
    expect(find.text('The words stay with the record as long as the record.'), findsOneWidget);
    await _looks(t, 'voice-settings-keep');
    await t.tap(find.text('A year'));
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 50)));
    await t.pumpAndSettle();
    expect(s.puts.last, {'keep_days': 365});
    expect(find.text('A year'), findsOneWidget);
    await t.tap(find.text('A big figure waits'));
    await t.pumpAndSettle();
    await t.tap(find.text('Your own amount'));
    await t.pumpAndSettle();
    expect(find.text('Over it, a voice command waits for a tap'), findsOneWidget);
    await t.enterText(find.byType(EditableText).last, '50000');
    await t.pump();
    await _looks(t, 'voice-settings-amount');
    await t.tap(find.text('Save'));
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 50)));
    await t.pumpAndSettle();
    expect(s.puts.last, {'big_figure_kobo': 5000000});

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
    await _looks(t, 'voice-undo');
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
    expect(find.text('Save or share the recording'), findsOneWidget, reason: 'whoever may play it may save it');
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
    expect(find.text('Made, not sent yet'), findsOneWidget);
    expect(find.textContaining('only its message waits'), findsOneWidget);
    expect(find.text('Invoice INV-0012'), findsOneWidget);
    expect(find.text('₦18,500'), findsOneWidget);
    expect(find.text('Undo this invoice'), findsOneWidget);
    await _looks(t, 'voice-held-made');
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
    await _looks(t, 'voice-send-all');
    await t.tap(find.text('Invoice to Bola').last);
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
    final a = _auth(s)..me = Me.fromJson({...Fixture('chats').json('/v1/me'), 'permissions': ['member.manage']});
    await t.pumpWidget(
      TaskiemApp(
        mode: TkMode.light,
        home: VoiceSettingsPage(auth: a),
      ),
    );
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 50)));
    await t.pumpAndSettle();
    expect(find.textContaining(RegExp(r'^300.*of 300$')), findsOneWidget);
    expect(find.text('Used up'), findsOneWidget);
    expect(find.textContaining('What is said is still kept, in Questions'), findsOneWidget);
    await _looks(t, 'voice-settings-over');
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
    await _looks(t, 'voice-notes');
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
    await _looks(t, 'voice-note');
    await t.tap(find.text('Ada Obi'));
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 50)));
    await t.pumpAndSettle();
    expect(find.byType(VoiceAboutPage), findsOneWidget);
    expect(find.text('Notes about Ada Obi'), findsOneWidget);
    await _looks(t, 'voice-about');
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
    await _looks(t, 'voice-from-notes');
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
    expect(find.text('Shows on Today that morning'), findsOneWidget);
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
    await _looks(t, 'voice-parts');
    await t.ensureVisible(find.text('3 things in this voice note'));
    expect(find.text('This one · Recorded'), findsOneWidget);
    expect(find.text('How much was the gas?'), findsOneWidget);
    expect(find.text('Recorded: Ada paid ₦5,000 cash'), findsOneWidget);
    await t.tap(find.text('How much was the gas?'));
    await t.pumpAndSettle();
    expect(find.text('I have a question'), findsOneWidget);
    await t.pumpWidget(const SizedBox());

    // In the list, each its own row, saying which.
    expect((voiceRow(VoiceCommand(s.partsOf[first]!.first), DateTime.utc(2026, 11, 2, 12)).trailing! as TkRowEnd).under, contains('2 of 3'));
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
    expect(find.text('2 payments'), findsOneWidget);
    expect(find.text('₦5,000'), findsOneWidget, reason: 'its figure at the row\'s end');
    expect(find.text('came in today · 14 sales'), findsOneWidget, reason: 'the figure is not said again');
    expect(find.text('Only shown: nothing is recorded when you ask.'), findsOneWidget);
    await _looks(t, 'voice-answer');
    await t.ensureVisible(find.text('See today’s money'));
    await t.pumpAndSettle();
    await t.tap(find.text('See today’s money'));
    expect(opened, ['/money']);
    await t.pumpWidget(const SizedBox());
    q.dispose();
  });

  testWidgets('a page asked for by name: its button, or where it is when the phone has none (VT7)', (t) async {
    final s = _Server();
    final q = VoiceQueue(_auth(s));
    final opened = <String>[];
    Future<void> show(String name, String path) async {
      final asked = VoiceCommand({
        ...s.cmd('b1b1b1b1-0000-4000-8000-0000000000d7'),
        'state': 'answered',
        'words': 'open $name',
        'line': 'Here is $name.',
        'answer': {
          'lines': ['Here is $name.'],
          'see': 'page',
          'see_query': Uri(queryParameters: {'path': path, 'name': name}).query,
        },
      });
      await t.pumpWidget(const SizedBox());
      await t.pumpWidget(
        TaskiemApp(
          mode: TkMode.light,
          home: VoiceCommandPage(auth: q.auth, command: asked, onOpenPath: opened.add, now: () => DateTime.utc(2026, 11, 2, 12)),
        ),
      );
      await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 50)));
      await t.pumpAndSettle();
    }

    await show('Approvals', '/approvals');
    await t.ensureVisible(find.text('Open Approvals'));
    await t.tap(find.text('Open Approvals'));
    expect(opened, ['/approvals']);
    // One the app has: over this one, not the tab it falls to.
    await show('Tasks', '/tasks');
    await t.ensureVisible(find.text('Open Tasks'));
    await t.tap(find.text('Open Tasks'));
    await t.pump();
    await t.pump(const Duration(seconds: 1));
    expect(find.byType(TasksPage), findsOneWidget);
    expect(opened, ['/approvals']);
    // One it has not: said, with no button that opens another page.
    await show('Billing', '/settings/billing');
    expect(find.text('Open Billing'), findsNothing);
    expect(find.textContaining('Billing is not in the phone app yet'), findsOneWidget);
    // Not a page of Taskiem's: nothing to open.
    await show('Evil', '//evil.test');
    expect(find.text('Open Evil'), findsNothing);
    expect(voicePageOf('path=https%3A%2F%2Fevil.test'), isNull);
    expect(voicePageOf('path=%2Fpayroll&name=Payroll'), (path: '/payroll', name: 'Payroll'));
    await t.pumpWidget(const SizedBox());
    await t.pump(const Duration(seconds: 10));
    q.dispose();
  });

  testWidgets('Continue in chat opens the Taskiem chat, and the command says where it went on (VC0)', (t) async {
    final s = _Server();
    final q = VoiceQueue(_auth(s));
    final opened = <String>[];
    final asked = VoiceCommand({
      ...s.cmd('b1b1b1b1-0000-4000-8000-0000000000c0'),
      'state': 'unsorted',
      'words': 'invoice Bisi 5,000 for cake',
      'reason': "What is Bisi's phone number or email? The invoice goes there.",
      'ask': 'chat',
      'question': "What is Bisi's phone number or email? The invoice goes there.",
      'choices': [
        {'label': 'Continue in chat', 'value': 'continue'},
      ],
    });
    await t.pumpWidget(
      TaskiemApp(
        mode: TkMode.light,
        home: VoiceCommandPage(auth: q.auth, command: asked, onOpenPath: opened.add, now: () => DateTime.utc(2026, 11, 2, 12)),
      ),
    );
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 50)));
    await t.pumpAndSettle();
    expect(find.text("What is Bisi's phone number or email? The invoice goes there."), findsOneWidget);
    await t.ensureVisible(find.text('Continue in chat'));
    await t.tap(find.text('Continue in chat'));
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 50)));
    await t.pumpAndSettle();
    expect(s.answers.last, {'value': 'continue'});
    expect(opened, [voiceTaskiemChatPath]);
    // Opened again: where it went on, and the way back to it.
    expect(find.text('Open the chat'), findsOneWidget);
    await t.tap(find.text('Open the chat'));
    expect(opened, [voiceTaskiemChatPath, voiceTaskiemChatPath]);
    expect(routeOf(voiceTaskiemChatPath).screen, RouteScreen.taskiem);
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
    expect(find.text('Your products'), findsOneWidget);
    expect(find.text('42'), findsOneWidget);
    expect(find.text('Rice (bag)'), findsOneWidget);
    expect(find.text('+34'), findsOneWidget);
    expect(find.text('Tunde'), findsOneWidget);
    expect(find.text('Customers’ and suppliers’ names'), findsOneWidget);
    await _looks(t, 'voice-names');
    await t.pumpWidget(const SizedBox());
    q.dispose();
  });

  testWidgets('Settings › Voice › Hearing › Languages: each on or off with its state, and the one I answer in (voice.md §15, V3; voice notes follow the Voice switch)', (t) async {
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
    expect(find.text('Always on'), findsOneWidget);
    expect(find.text('Ready'), findsNWidgets(2));
    expect(find.text('Pidgin'), findsOneWidget);
    expect(find.text('Beta: more waits for you to check'), findsNWidgets(3));
    await _looks(t, 'voice-languages');
    await t.tap(find.text('I answer in'));
    await t.pumpAndSettle();
    await _looks(t, 'voice-languages-answer');
    await t.tap(find.bySemanticsLabel('Close').last);
    await t.pumpAndSettle();
    await t.tap(find.text('Yorùbá'));
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 50)));
    await t.pumpAndSettle();
    expect(s.puts.last['languages'], ['pcm', 'yo']);
    await t.pumpWidget(const SizedBox());
    q.dispose();
  });
  // --- The outbox (docs/spec/voice.md §13; A1, A2) ---

  testWidgets('outbox: a server error on the first stops the rest, so they are read in the order said (VF3)', (t) async {
    final s = _Server();
    final q = VoiceQueue(_auth(s), retries: const [Duration(hours: 1)]);
    s.down = true;
    await t.runAsync(() async {
      await q.add(_rec(1), where: 'today', seconds: 3);
      await q.add(_rec(2), where: 'today', seconds: 3);
      await q.add(_rec(3), where: 'today', seconds: 3);
    });
    final order = [for (final v in q.waiting) v.id];
    s.down = false;
    s.refuse.add((500, {'error': 'not now'}));
    await t.runAsync(q.send);
    expect(s.sent, isEmpty, reason: 'none sent past the first');
    expect(q.waitingCount, 3);
    await t.runAsync(q.send);
    expect(s.sent, order, reason: 'then all, in the order said');
    q.dispose();
  });

  testWidgets('outbox: 400, 413 and 415 kept as refused (never sent again, let go by the person); 401, 403, 404, 409, 429 and 5xx kept and sent later; a 401 signs nobody out', (t) async {
    final s = _Server();
    final a = _auth(s);
    final q = VoiceQueue(a, retries: const [Duration(hours: 1)]);
    await t.runAsync(() async {
      for (final status in [400, 413, 415]) {
        s.refuse.add((status, {'error': 'refused'}));
        await q.add(_rec(1), where: 'today', seconds: 3);
      }
    });
    expect([for (final v in q.waiting) q.refusedForGood(v.id)], [true, true, true], reason: 'refused for good: kept, with why (VF3)');
    for (final v in [...q.waiting]) {
      q.letGo(v.id);
    }
    expect(q.waitingCount, 0, reason: 'let go by the person');
    for (final status in [401, 403, 404, 409, 429, 500, 503]) {
      s.refuse.add((status, {'error': 'not now'}));
      await t.runAsync(() => q.add(_rec(2), where: 'today', seconds: 3));
      expect(q.waitingCount, 1, reason: '$status keeps it');
      expect(a.state, AuthState.signedIn, reason: '$status signs nobody out');
      expect(a.transport.token, 'fixture');
      await t.runAsync(q.send);
      expect(q.waitingCount, 0, reason: 'sent once the server takes it');
    }
    q.dispose();
  });

  testWidgets('outbox: each recording keeps its business; only this business\'s are sent; a 409 other_business keeps it', (t) async {
    final s = _Server();
    final a = _auth(s)..me = Me.fromJson({...Fixture('chats').json('/v1/me'), 'tenant_id': 'T1'});
    final q = VoiceQueue(a, retries: const [Duration(hours: 1)]);
    // Made in another business: it waits for that one.
    a.voiceKept.add((id: 'aaaaaaaa-0000-4000-8000-00000000000b', at: DateTime.utc(2026, 11, 2), json: {'where': 'today', 'seconds': 2, 'tenant': 'T2'}, file: _rec(1)));
    expect(q.waitingCount, 0);
    await t.runAsync(() => q.add(_rec(2), where: 'today', seconds: 3));
    expect(s.uploads.single.fields['tenant_id'], 'T1', reason: 'sent with the business it was made in');
    expect(s.sent, hasLength(1));
    expect(a.voiceKept.single.json['tenant'], 'T2', reason: 'the other business\'s stays');
    // The server says it is another business's: kept for it.
    s.refuse.add((409, {'error': 'Made in another business', 'code': 'other_business'}));
    await t.runAsync(() => q.add(_rec(3), where: 'today', seconds: 3));
    expect(q.waitingCount, 1);
    // The other business's queue sends its own.
    final other = VoiceQueue(_auth(s)..me = Me.fromJson({...Fixture('chats').json('/v1/me'), 'tenant_id': 'T2'}));
    other.auth.voiceKept.addAll(a.voiceKept.where((v) => v.json['tenant'] == 'T2'));
    await t.runAsync(other.send);
    expect(s.uploads.last.fields['tenant_id'], 'T2');
    expect(other.waitingCount, 0);
    q.dispose();
    other.dispose();
  });

  testWidgets('outbox: one said while a send runs goes in the same run; a 5xx is tried again after a wait', (t) async {
    final s = _Server();
    final q = VoiceQueue(_auth(s), retries: const [Duration(milliseconds: 60)], retryEvery: const Duration(milliseconds: 60));
    await t.runAsync(() async {
      final hold = s.holdUpload = Completer<void>();
      final first = q.add(_rec(1), where: 'today', seconds: 3);
      await Future<void>.delayed(const Duration(milliseconds: 20));
      // Said while the first is on its way.
      await q.add(_rec(2), where: 'today', seconds: 3);
      hold.complete();
      await first;
    });
    expect(s.sent, hasLength(2), reason: 'the second went in the first run');
    expect(q.waitingCount, 0);
    // A server's fault: kept, and tried again by itself.
    s.refuse.add((500, {'error': 'down'}));
    await t.runAsync(() async {
      await q.add(_rec(3), where: 'today', seconds: 3);
      expect(q.waitingCount, 1);
      await Future<void>.delayed(const Duration(milliseconds: 300));
    });
    expect(q.waitingCount, 0, reason: 'sent on the next try');
    expect(s.sent, hasLength(3));
    q.dispose();
  });

  testWidgets('outbox: sent when the app opens, comes back, and when the network is back', (t) async {
    final s = _Server();
    final a = _auth(s);
    final q = VoiceQueue(a, retries: const [Duration(hours: 1)]);
    s.down = true;
    await t.runAsync(() => q.add(_rec(1), where: 'today', seconds: 3));
    expect(q.waitingCount, 1);
    s.down = false;
    await t.runAsync(() async {
      q.start();
      await Future<void>.delayed(const Duration(milliseconds: 50));
    });
    expect(q.waitingCount, 0, reason: 'on opening');
    s.down = true;
    await t.runAsync(() => q.add(_rec(2), where: 'today', seconds: 3));
    q.foreground(false);
    s.down = false;
    await t.runAsync(() async {
      q.foreground(true);
      await Future<void>.delayed(const Duration(milliseconds: 50));
    });
    expect(q.waitingCount, 0, reason: 'on coming back');
    s.down = true;
    await t.runAsync(() => q.add(_rec(3), where: 'today', seconds: 3));
    s.down = false;
    await t.runAsync(() async {
      a.transport.offline.value = true;
      a.transport.offline.value = false;
      await Future<void>.delayed(const Duration(milliseconds: 50));
    });
    expect(q.waitingCount, 0, reason: 'when the network is back');
    q.dispose();
  });

  testWidgets('outbox: switching business stops the old queue before the token changes; nothing sent with the new one', (t) async {
    final s = _Server();
    final a = _auth(s);
    final q = VoiceQueue(a, retries: const [Duration(hours: 1)]);
    await t.runAsync(() async {
      final hold = s.holdUpload = Completer<void>();
      final first = q.add(_rec(1), where: 'today', seconds: 3);
      await Future<void>.delayed(const Duration(milliseconds: 20));
      a.voiceKept.add((id: 'bbbbbbbb-0000-4000-8000-00000000000c', at: DateTime.utc(2026, 11, 2), json: {'where': 'today', 'seconds': 2}, file: _rec(2)));
      await a.switchTo('T2');
      expect(a.transport.token, 'next');
      hold.complete();
      await first;
      await q.send();
    });
    expect(s.uploads.map((u) => u.token), ['fixture'], reason: 'the old queue sent nothing more, never with the new token');
    expect(a.voiceKept, hasLength(1), reason: 'kept for its business');
    q.dispose();
    // After dispose nothing is sent or told (no notify after dispose).
    await t.runAsync(() => q.send());
  });

  testWidgets('outbox: a send that ends after the queue is gone tells no one', (t) async {
    final s = _Server();
    final q = VoiceQueue(_auth(s));
    var told = 0;
    q.addListener(() => told++);
    await t.runAsync(() async {
      final hold = s.holdUpload = Completer<void>();
      final first = q.add(_rec(1), where: 'today', seconds: 3);
      await Future<void>.delayed(const Duration(milliseconds: 20));
      final before = told;
      q.dispose();
      hold.complete();
      await first;
      expect(told, before);
    });
  });

  testWidgets('outbox: the list of waiting ones is read once, not on every count', (t) async {
    final s = _Server();
    final q = VoiceQueue(_auth(s));
    s.down = true;
    await t.runAsync(() => q.add(_rec(1), where: 'today', seconds: 3));
    expect(identical(q.waiting, q.waiting), isTrue, reason: 'kept, not read again for each count');
    expect(q.waiting.single.json['seconds'], 3);
    q.dispose();
  });

  test('the store\'s keeping time never clears the recordings waiting to be sent', () async {
    final tmp = Directory.systemTemp.createTempSync('voice');
    LocalStore.enabled = true;
    LocalStore.dataRoot = () async => Directory('${tmp.path}/data');
    LocalStore.mediaRoot = () async => Directory('${tmp.path}/media');
    try {
      final keys = MemoryKeyStore();
      var clock = DateTime.utc(2026, 10, 1);
      final st = await LocalStore.open('t_u', keys, now: () => clock);
      st.write('chats', {'x': 1});
      st.keepVoice((id: 'v1', at: clock, json: {'where': 'today', 'seconds': 3}, file: _rec(1)));
      st.close();
      clock = DateTime.utc(2026, 11, 13);
      final later = await LocalStore.open('t_u', keys, now: () => clock);
      expect(later.read('chats'), isNull, reason: 'the rest is wiped');
      expect(later.voiceCount(), 1);
      expect(later.voiceWaiting().single.id, 'v1');
      expect(later.voiceFile('v1'), _rec(1));
      later.close();
    } finally {
      LocalStore.enabled = false;
      tmp.deleteSync(recursive: true);
    }
  });

  test('with no screen open: this business\'s recordings sent, the refused kept with why and not sent again (VF3), another\'s kept (C3)', () async {
    final tmp = Directory.systemTemp.createTempSync('voice');
    LocalStore.enabled = true;
    LocalStore.dataRoot = () async => Directory('${tmp.path}/data');
    LocalStore.mediaRoot = () async => Directory('${tmp.path}/media');
    try {
      final s = _Server();
      final a = _auth(s);
      final mine = a.me?.tenantId?.toString();
      final st = await LocalStore.open('t_u', MemoryKeyStore());
      final at = DateTime.utc(2026, 12, 5, 9);
      st.keepVoice((id: 'v1', at: at, json: {'where': 'today', 'seconds': 3, 'tenant': mine}, file: _rec(1)));
      st.keepVoice((id: 'v2', at: at.add(const Duration(seconds: 1)), json: {'where': 'today', 'seconds': 3, 'tenant': mine}, file: _rec(3)));
      st.keepVoice((id: 'v3', at: at.add(const Duration(seconds: 2)), json: {'where': 'today', 'seconds': 3, 'tenant': 'another'}, file: _rec(4)));
      s.refuse.add((413, {'error': 'too big'}));
      final r = await voiceSendKept(a.transport, st, tenant: mine);
      expect(r, (sent: 1, left: 0));
      expect(st.voiceWaiting().map((v) => v.id), ['v1', 'v3'], reason: 'the refused one kept with why; another business\'s waits for it');
      expect(st.voiceWaiting().first.json['refused'], 'too big');
      s.down = true;
      st.keepVoice((id: 'v4', at: at.add(const Duration(seconds: 3)), json: {'where': 'today', 'seconds': 3, 'tenant': mine}, file: _rec(1)));
      expect(await voiceSendKept(a.transport, st, tenant: mine), (sent: 0, left: 1), reason: 'no network: kept');
      st.close();
    } finally {
      LocalStore.enabled = false;
      tmp.deleteSync(recursive: true);
    }
  });

  test('VF3: the background sender leaves score readings to their own outbox; nothing is recorded for no business while a store is open', () async {
    final tmp = Directory.systemTemp.createTempSync('voice');
    LocalStore.enabled = true;
    LocalStore.dataRoot = () async => Directory('${tmp.path}/data');
    LocalStore.mediaRoot = () async => Directory('${tmp.path}/media');
    try {
      final s = _Server();
      final a = _auth(s);
      final mine = a.me?.tenantId?.toString();
      final st = await LocalStore.open('t_u', MemoryKeyStore());
      st.keepVoice((id: 'r1', at: DateTime.utc(2026, 12, 5, 9), json: {'where': 'school', 'seconds': 3, 'tenant': mine, 'reading': 'rd-1'}, file: _rec(1)));
      expect(await voiceSendKept(a.transport, st, tenant: mine), (sent: 0, left: 0));
      expect(s.sent, isEmpty, reason: 'a score reading is never sent as a voice command');
      expect(st.voiceWaiting().map((v) => v.id), ['r1'], reason: 'left for its own outbox');
      // The business not known while a store is open: nothing recorded.
      final b = _auth(s)..me = null;
      b.local = st;
      final q = VoiceQueue(b);
      expect(q.noBusiness, isTrue);
      expect(await q.add(_rec(2), where: 'today', seconds: 3), isFalse);
      expect(st.voiceWaiting().map((v) => v.id), ['r1']);
      // The business known later (review of VF3): the same queue records
      // for it, never stuck until a restart.
      b.me = Me.fromJson({...Fixture('chats').json('/v1/me'), 'tenant_id': 'T1'});
      expect(q.noBusiness, isFalse);
      expect(q.tenant, 'T1');
      expect(await q.add(_rec(3), where: 'today', seconds: 3), isTrue);
      q.dispose();
      st.close();
    } finally {
      LocalStore.enabled = false;
      tmp.deleteSync(recursive: true);
    }
  });

  testWidgets('signing out with recordings not sent asks first', (t) async {
    final s = _Server();
    final a = _auth(s);
    for (final i in [1, 2, 3]) {
      a.voiceKept.add((id: 'cccccccc-0000-4000-8000-00000000000$i', at: DateTime.utc(2026, 11, 2), json: {'where': 'today', 'seconds': 2}, file: _rec(i)));
    }
    await t.pumpWidget(
      TaskiemApp(
        mode: TkMode.light,
        home: Builder(
          builder: (context) => Center(
            child: GestureDetector(onTap: () => unawaited(signOutAsking(context, a)), child: const Text('Sign out')),
          ),
        ),
      ),
    );
    await t.tap(find.text('Sign out'));
    await t.pumpAndSettle();
    expect(find.text('3 recordings have not been sent. Sign out anyway?'), findsOneWidget);
    await t.tap(find.text('Stay signed in'));
    await t.pumpAndSettle();
    expect(a.state, AuthState.signedIn);
    expect(a.voiceKept, hasLength(3));
    await t.tap(find.text('Sign out'));
    await t.pumpAndSettle();
    await t.tap(find.text('Sign out').last);
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 50)));
    await t.pumpAndSettle();
    expect(a.state, AuthState.signedOut);
  });

  // --- The microphone (§5, §8, A4) ---

  testWidgets('the microphone: shown only when voice is on and a speech service is there, at once when Settings save', (t) async {
    final s = _Server();
    final a = _auth(s)..me = Me.fromJson({...Fixture('chats').json('/v1/me'), 'permissions': ['member.manage']});
    final q = VoiceQueue(a);
    await t.runAsync(() async {
      q.start();
      await Future<void>.delayed(const Duration(milliseconds: 50));
    });
    expect(q.mic.value, isTrue);
    s.settings = {...s.settings, 'available': false};
    await t.runAsync(q.loadSettings);
    expect(q.mic.value, isFalse, reason: 'no speech service here');
    s.settings = {...s.settings, 'available': true};
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: VoiceSettingsPage(auth: a)));
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 50)));
    await t.pumpAndSettle();
    expect(q.mic.value, isTrue, reason: 'read again with the page');
    await t.tap(find.bySemanticsLabel('Use your voice'));
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 50)));
    await t.pumpAndSettle();
    expect(s.puts.last, {'on': false}, reason: 'only what changed (A4)');
    expect(q.mic.value, isFalse, reason: 'gone from the bar at once');
    await t.pumpWidget(const SizedBox());
    q.dispose();
  });

  testWidgets('the microphone: with 200 waiting it asks to connect first and records nothing', (t) async {
    final s = _Server();
    final a = _auth(s);
    final q = VoiceQueue(a);
    for (var i = 0; i < voiceMaxWaiting; i++) {
      a.voiceKept.add((id: 'dddddddd-0000-4000-8000-${i.toString().padLeft(12, '0')}', at: DateTime.utc(2026, 11, 2), json: {'where': 'today', 'seconds': 2}, file: _rec(1)));
    }
    expect(q.full, isTrue);
    var made = 0;
    await t.pumpWidget(
      TaskiemApp(
        mode: TkMode.light,
        home: Align(
          alignment: Alignment.bottomCenter,
          child: VoiceMicButton(
            queue: q,
            where: () => 'today',
            recorder: () {
              made++;
              return _Mic();
            },
          ),
        ),
      ),
    );
    await _talk(t);
    await t.pump(const Duration(milliseconds: 300));
    expect(find.text(voiceFullWords), findsOneWidget);
    expect(find.text('Listening…'), findsNothing);
    expect(made, 0);
    expect(await q.add(_rec(1), where: 'today', seconds: 2), isFalse);
    expect(a.voiceKept, hasLength(voiceMaxWaiting), reason: 'none thrown away');
    await t.pump(const Duration(seconds: 5));
    await t.pumpWidget(const SizedBox());
    q.dispose();
  });

  testWidgets('the microphone: held, it records until let go; a tap opens the menu; Talk records until Done', (t) async {
    final s = _Server();
    final q = VoiceQueue(_auth(s));
    s.down = true;
    final mic = _LoudMic();
    await t.pumpWidget(
      TaskiemApp(
        mode: TkMode.light,
        home: Align(
          alignment: Alignment.bottomCenter,
          child: VoiceMicButton(queue: q, where: () => 'today', recorder: () => mic),
        ),
      ),
    );
    // A tap: nothing recorded, the menu with its pill.
    await t.tap(find.bySemanticsLabel('Voice'));
    await t.pump(const Duration(milliseconds: 600));
    expect(find.text('Listening…'), findsNothing, reason: 'a tap never records');
    expect(find.text(voiceMenuHint), findsOneWidget);
    expect(t.getRect(find.text(voiceMenuHint)).bottom, lessThan(t.getRect(find.byType(VoiceMicFace).first).top));
    await t.tap(find.bySemanticsLabel('Voice'));
    await t.pumpAndSettle();
    expect(find.text(voiceMenuHint), findsNothing, reason: 'a second tap closes it');
    // Held: listening, the face grown with its ring.
    final g = await t.startGesture(t.getCenter(find.bySemanticsLabel('Voice')));
    await t.pump(const Duration(milliseconds: 700));
    await t.pump(const Duration(milliseconds: 400));
    expect(find.text('Listening…'), findsOneWidget);
    expect(find.text('Let go to send'), findsOneWidget);
    expect(find.text('Slide left to cancel'), findsOneWidget);
    expect(t.widgetList<VoiceMicFace>(find.byType(VoiceMicFace)).any((f) => f.recording && f.grow > 0.9), isTrue, reason: 'lit and grown over the dimmed page');
    // Loud, then a long pause: held, a pause does not end it.
    mic.levels.add(0.9);
    await t.pump(const Duration(milliseconds: 300));
    mic.levels.add(0.0);
    await t.pump(const Duration(milliseconds: 2600));
    mic.levels.add(0.0);
    await t.pump(const Duration(milliseconds: 300));
    expect(find.text('Listening…'), findsOneWidget, reason: 'still held: still listening');
    expect(t.widgetList<VoiceMicFace>(find.byType(VoiceMicFace)).any((f) => f.progress > 0), isTrue, reason: 'the ring fills with the minute');
    await g.up();
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 50)));
    await t.pumpAndSettle();
    expect(find.text('Listening…'), findsNothing, reason: 'let go: ended');
    expect(q.waitingCount, 1, reason: 'kept');
    // Held, then slid left: thrown away.
    final g2 = await t.startGesture(t.getCenter(find.bySemanticsLabel('Voice')));
    await t.pump(const Duration(milliseconds: 700));
    await t.pump(const Duration(milliseconds: 1200));
    expect(find.text('Listening…'), findsOneWidget);
    await g2.moveBy(const Offset(-120, 0));
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 50)));
    await t.pumpAndSettle();
    expect(find.text('Listening…'), findsNothing, reason: 'slid away: ended');
    await g2.up();
    await t.pumpAndSettle();
    expect(q.waitingCount, 1, reason: 'nothing kept');
    // Talk (a screen reader's way too): records until Done.
    await _talk(t);
    await t.pump(const Duration(milliseconds: 600));
    mic.levels.add(0.9);
    await t.pump(const Duration(milliseconds: 1200));
    expect(find.text('Stops by itself when you stop talking'), findsOneWidget);
    await t.tap(find.text('Done'));
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 50)));
    await t.pumpAndSettle();
    expect(q.waitingCount, 2);
    await t.pumpWidget(const SizedBox());
    q.dispose();
  });

  testWidgets('the open look: listening, held, no microphone, the first time', (t) async {
    t.view.physicalSize = const Size(390, 844);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
    // The recorder stops outside the test's own clock.
    Future<void> ended() async {
      await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 50)));
      await t.pumpAndSettle();
    }

    var opened = 0;
    final was = openPhoneSettings;
    openPhoneSettings = () async => opened++;
    addTearDown(() => openPhoneSettings = was);
    final s = _Server();
    s.down = true;
    final q = VoiceQueue(_auth(s), retries: const [Duration(hours: 1)]);
    await t.runAsync(() async {
      for (final i in [1, 2]) {
        await q.add(_rec(i), where: 'today', seconds: 3);
      }
    });
    final mic = _LoudMic();
    VoiceRecorder used = mic;
    await t.pumpWidget(
      TaskiemApp(
        mode: TkMode.light,
        home: Align(
          alignment: Alignment.bottomCenter,
          child: Padding(padding: const EdgeInsets.only(bottom: 24), child: VoiceMicButton(queue: q, where: () => 'today', recorder: () => used)),
        ),
      ),
    );
    Future<void> say() async {
      for (final l in const [0.3, 0.8, 0.5, 0.95, 0.4, 0.7, 0.2, 0.6, 0.9, 0.35]) {
        mic.levels.add(l);
        await t.pump(const Duration(milliseconds: 120));
      }
    }

    await _talk(t);
    await t.pump(const Duration(milliseconds: 600));
    await say();
    expect(find.text('Waiting to send (2)'), findsOneWidget);
    await looks(t, 'voice-listening');
    await t.tap(find.text('Cancel'));
    await ended();
    expect(q.waitingCount, 2, reason: 'nothing kept');
    // Held: the words either side of the microphone, never under it.
    final g = await t.startGesture(t.getCenter(find.bySemanticsLabel('Voice')));
    await t.pump(const Duration(milliseconds: 700));
    await t.pump(const Duration(milliseconds: 400));
    await say();
    final face = t.getRect(find.byType(VoiceMicFace).last).inflate(10);
    expect(t.getRect(find.text('Slide left to cancel')).overlaps(face), isFalse);
    expect(t.getRect(find.text('Let go to send')).overlaps(face), isFalse);
    await looks(t, 'voice-held-talk');
    await g.moveBy(const Offset(-140, 0));
    await g.up();
    await ended();
    // The phone does not allow it: its settings, one tap away.
    used = _NoMic();
    await _talk(t);
    await t.pump(const Duration(milliseconds: 600));
    expect(find.text('No microphone'), findsOneWidget);
    await looks(t, 'voice-no-mic');
    await t.tap(find.text('Open settings'));
    expect(opened, 1);
    await t.tap(find.text('Done'));
    await ended();
    expect(find.text('No microphone'), findsNothing);
    // The first time.
    final ctx = t.element(find.byType(VoiceMicButton));
    bool? go;
    unawaited(showVoiceIntro(ctx).then((v) => go = v));
    await ended();
    await looks(t, 'voice-first-time');
    await t.tap(find.text('Start talking'));
    await ended();
    expect(go, isTrue);
    await t.pumpWidget(const SizedBox());
    q.dispose();
  });

  testWidgets('the open look: nothing waiting, one refused, and each state of one', (t) async {
    final s = _Server();
    final q = VoiceQueue(_auth(s), retries: const [Duration(hours: 1)], now: () => DateTime(2026, 12, 5, 13, 4));
    DateTime now() => DateTime(2026, 11, 2, 12);
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: VoiceListPage(queue: q, now: now)));
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 50)));
    await _looks(t, 'voice-none');
    s.refuse.add((400, {'error': 'That recording is too long.'}));
    await t.runAsync(() async {
      await q.add(_rec(1), where: 'today', seconds: 61);
      await Future<void>.delayed(const Duration(milliseconds: 80));
    });
    await t.pumpWidget(const SizedBox());
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: VoiceListPage(queue: q, tab: VoiceTab.phone, now: now)));
    await t.pumpAndSettle();
    expect(find.text('Let it go'), findsOneWidget);
    await _looks(t, 'voice-refused');

    const id = '66666666-6666-4666-8666-666666666666';
    Future<void> show(Map<String, dynamic> with_) async {
      await t.pumpWidget(const SizedBox());
      await t.pumpWidget(
        TaskiemApp(
          mode: TkMode.light,
          home: VoiceCommandPage(auth: q.auth, now: now, onOpenPath: (_) {}, command: VoiceCommand({...s.cmd(id), ...with_})),
        ),
      );
      await t.pumpAndSettle();
    }

    await show({'state': 'ready_to_pay', 'action': 'money.send', 'words': 'send Dele Foods 40,000', 'line': '₦40,000 to Dele Foods, ready to pay', 'made_kind': 'payment', 'made_id': 'p1'});
    await _looks(t, 'voice-ready-to-pay');
    expect(find.text('Pay ₦40,000'), findsOneWidget);
    await show({
      'state': 'needs_photo', 'words': 'delivered the Lekki one', 'line': 'Waiting for the photo', 'made_kind': 'delivery_step', 'made_id': 'd1',
      'delivery': {'ref': 'DL-204', 'business': 'Mama Tee Kitchen', 'area': 'Lekki Phase 1', 'step': 'delivered'},
    });
    await _looks(t, 'voice-needs-photo');
    await show({'state': 'recorded', 'words': 'sold 3 indomie 1500', 'line': 'Sale recorded: 3 Indomie, ₦1,500', 'made_kind': 'sale', 'made_id': 's1', 'twice': true, 'can_undo': true, 'wrong': true});
    await _looks(t, 'voice-twice');
    await show({'state': 'recorded', 'words': 'sold 1 rice', 'all_words': 'sold 1 rice, and Ada paid 5,000 cash', 'part': 1, 'parts': 2, 'line': 'Sale recorded: 1 rice, ₦4,500', 'made_kind': 'sale', 'made_id': 's1', 'has_recording': false, 'can_undo': true});
    await _looks(t, 'voice-one-of-several');
    await show({'state': 'unsorted', 'words': '', 'question': '', 'reason': 'I couldn’t hear anything', 'choices': <Object>[]});
    await _looks(t, 'voice-nothing-heard');
    await t.tap(find.text('Type it'));
    await t.pumpAndSettle();
    await _looks(t, 'voice-type-answer');
    await t.tap(find.text('Cancel'));
    await t.pumpAndSettle();
    await show({'state': 'note', 'words': 'Ada owes 5,000, she will pay at the end of the month when her salary comes in, and she wants two more bags of rice kept for her until then'});
    await _looks(t, 'voice-long-note');
    await t.ensureVisible(find.text('Make it into something'));
    await t.tap(find.text('Make it into something'));
    await t.pumpAndSettle();
    await _looks(t, 'voice-make-into');
    await t.tap(find.text('A debt'));
    await t.pumpAndSettle();
    await _looks(t, 'voice-make-debt');
    await t.tap(find.text('Cancel'));
    await t.pumpAndSettle();
    await t.pump(const Duration(seconds: 10));
    await t.pumpWidget(const SizedBox());
    q.dispose();
  });

  testWidgets('VF6: a page opened over Talk ends it, keeping what was said, and closes only the sheet', (t) async {
    final s = _Server();
    final q = VoiceQueue(_auth(s));
    s.down = true;
    final mic = _LoudMic();
    await t.pumpWidget(
      TaskiemApp(
        mode: TkMode.light,
        home: Align(
          alignment: Alignment.bottomCenter,
          child: VoiceMicButton(queue: q, where: () => 'today', recorder: () => mic),
        ),
      ),
    );
    await _talk(t);
    await t.pump(const Duration(milliseconds: 600));
    mic.levels.add(0.9);
    await t.pump(const Duration(milliseconds: 1200));
    expect(find.text('Stops by itself when you stop talking'), findsOneWidget);
    // A link opens a page over the sheet while it listens.
    unawaited(Navigator.of(t.element(find.text('Stops by itself when you stop talking'))).push(PageRouteBuilder<void>(pageBuilder: (_, _, _) => const Center(child: Text('Opened over it')))));
    await t.pump();
    await t.pump(const Duration(milliseconds: 300));
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 50)));
    await t.pumpAndSettle();
    expect(q.waitingCount, 1, reason: 'what was said is kept');
    expect(find.text('Opened over it'), findsOneWidget, reason: 'the page opened over it stays');
    expect(find.text('Stops by itself when you stop talking'), findsNothing, reason: 'the sheet is gone');
    await t.pumpWidget(const SizedBox());
    q.dispose();
  });

  testWidgets('the microphone: a call takes it, what was said is kept; the app sent away keeps it too; busy is not "allow it"', (t) async {
    final s = _Server();
    final q = VoiceQueue(_auth(s));
    s.down = true;
    final cut = _CutMic();
    Widget app(VoiceRecorder Function() r) => TaskiemApp(
      mode: TkMode.light,
      home: Align(
        alignment: Alignment.bottomCenter,
        child: VoiceMicButton(queue: q, where: () => 'today', recorder: r),
      ),
    );
    await t.pumpWidget(app(() => cut));
    await _talk(t);
    await t.pump(const Duration(milliseconds: 1500));
    expect(find.text('Listening…'), findsOneWidget);
    cut.cuts.add(null);
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 50)));
    await t.pumpAndSettle();
    expect(find.text('Listening…'), findsNothing, reason: 'the call ended it');
    expect(q.waitingCount, 1, reason: 'what was said is kept');
    // The app goes to the background while listening.
    await t.pumpWidget(app(_Mic.new));
    await _talk(t);
    await t.pump(const Duration(milliseconds: 1500));
    t.binding.handleAppLifecycleStateChanged(AppLifecycleState.inactive);
    t.binding.handleAppLifecycleStateChanged(AppLifecycleState.hidden);
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 50)));
    t.binding.handleAppLifecycleStateChanged(AppLifecycleState.inactive);
    t.binding.handleAppLifecycleStateChanged(AppLifecycleState.resumed);
    await t.pumpAndSettle();
    expect(find.text('Listening…'), findsNothing);
    expect(q.waitingCount, 2);
    // The microphone busy with something else.
    await t.pumpWidget(app(_BusyMic.new));
    await _talk(t);
    await t.pump(const Duration(milliseconds: 400));
    expect(find.textContaining('The microphone is busy'), findsOneWidget);
    expect(find.textContaining('Allow it'), findsNothing);
    expect(find.text('Open settings'), findsNothing, reason: 'nothing to allow');
    await t.tap(find.text('Done'));
    await t.pumpAndSettle();
    await t.pumpWidget(const SizedBox());
    q.dispose();
  });

  test('a minute is 1:00, never 0:60', () {
    expect(voiceClock(7), '0:07');
    expect(voiceClock(60), '1:00');
    expect(voiceClock(75), '1:15');
  });

  // --- What each came to (§5 step 4) ---

  testWidgets('quiet lines: Undo undoes, asked first; Answer opens the command itself; a screen reader\'s tap takes the line away', (t) async {
    final s = _Server();
    final q = VoiceQueue(_auth(s));
    const id = '33333333-3333-4333-8333-333333333335';
    s.words[id] = 'sold two rice 9000';
    s.states[id] = 'recorded';
    final sale = VoiceCommand({...s.cmd(id), 'line': 'Sale recorded: 2 rice, ₦9,000', 'made_kind': 'sale', 'made_id': 'x1', 'can_undo': true});
    await t.pumpWidget(
      TaskiemApp(
        mode: TkMode.light,
        home: Builder(
          builder: (context) => Align(
            alignment: Alignment.bottomCenter,
            child: VoiceNewsLines(queue: q, onAction: (n) => unawaited(voiceNewsAction(context, q, n))),
          ),
        ),
      ),
    );
    q.news.add((command: sale, text: sale.line, action: 'Undo'));
    await t.pump();
    await t.tap(find.text('Undo'));
    await t.pumpAndSettle();
    expect(find.text('Undo this sale?'), findsOneWidget, reason: 'asked first');
    await t.tap(find.text('Undo').last);
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 50)));
    await t.pumpAndSettle();
    expect(s.posts, ['$id undo']);
    expect(find.text('Undone'), findsOneWidget, reason: 'said what it came to');
    await t.pump(const Duration(seconds: 6));
    await t.pumpAndSettle();
    // Answer: the command's own page.
    const asked = '33333333-3333-4333-8333-333333333336';
    final c = VoiceCommand({...s.cmd(asked), 'state': 'unsorted', 'words': 'sold rice', 'question': 'How much was the rice?'});
    q.news.add((command: c, text: 'A question about “sold rice”', action: 'Answer'));
    await t.pump();
    await t.pump();
    // A screen reader's tap: the line goes as with a finger.
    final sem = t.widget<Semantics>(find.ancestor(of: find.text('Answer'), matching: find.byType(Semantics)).first);
    sem.properties.onTap!();
    await t.pumpAndSettle();
    expect(find.text('A question about “sold rice”'), findsNothing, reason: 'the line went');
    expect(find.byType(VoiceCommandPage), findsOneWidget);
    expect(find.text('How much was the rice?'), findsOneWidget);
    await t.pump(const Duration(seconds: 10));
    await t.pumpWidget(const SizedBox());
    q.dispose();
  });

  testWidgets('quiet line: "Waiting to send (n)" whatever the network strip says', (t) async {
    final s = _Server();
    final q = VoiceQueue(_auth(s), retries: const [Duration(hours: 1)]);
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: Align(alignment: Alignment.bottomCenter, child: VoiceNewsLines(queue: q, onAction: (_) {}))));
    s.refuse.add((503, {'error': 'down'}));
    await t.runAsync(() => q.add(_rec(1), where: 'today', seconds: 3));
    await t.pump();
    expect(q.auth.transport.offline.value, isFalse);
    expect(find.text('Waiting to send (1)'), findsOneWidget);
    await t.pumpWidget(const SizedBox());
    q.dispose();
  });

  // --- Following what was sent ---

  testWidgets('following: one missing from the answer is let go after a few asks; nothing asked while the app is away', (t) async {
    final s = _Server();
    final q = VoiceQueue(_auth(s));
    await t.runAsync(() => q.add(_rec(1), where: 'today', seconds: 3));
    expect(q.readingCount, 1);
    // The server no longer has it (deleted meanwhile).
    s.words.clear();
    s.asks.clear();
    await t.runAsync(() async {
      q.foreground(false);
      await Future<void>.delayed(const Duration(milliseconds: 1700));
    });
    expect(s.asks, isEmpty, reason: 'away: nothing asked');
    await t.runAsync(() async {
      q.foreground(true);
      await Future<void>.delayed(const Duration(milliseconds: 6500));
    });
    expect(q.readingCount, 0, reason: 'let go after three asks');
    final asked = s.asks.where((a) => a.contains('ids=')).length;
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 1700)));
    expect(s.asks.where((a) => a.contains('ids=')).length, asked, reason: 'and asked no more');
    q.dispose();
  });

  // --- The command page (§7, §25) ---

  testWidgets('the command page reads it again as it opens, and after a refusal, so stale buttons go', (t) async {
    final s = _Server();
    final q = VoiceQueue(_auth(s));
    const id = '77777777-7777-4777-8777-777777777778';
    s.words[id] = 'invoice Kemi 18,500';
    s.states[id] = 'held';
    s.lines[id] = 'Invoice to Kemi, ₦18,500';
    // Opened from an old list: it still says "being read".
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: VoiceCommandPage(auth: q.auth, command: VoiceCommand({...s.cmd(id), 'state': 'received'}))));
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 50)));
    await t.pumpAndSettle();
    expect(find.text('Message to check'), findsOneWidget, reason: 'read again as it opens');
    // Someone else sorts it meanwhile: Send is refused, and the page shows it.
    s.conflict.add(id);
    await t.tap(find.text('Send'));
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 80)));
    await t.pumpAndSettle();
    expect(find.text('Someone else sorted it.'), findsOneWidget);
    expect(find.text('Send'), findsNothing, reason: 'the stale button went');
    expect(find.text('Recorded'), findsOneWidget);
    await t.pump(const Duration(seconds: 10));
    await t.pumpWidget(const SizedBox());
    q.dispose();
  });

  testWidgets('an answer by voice that fails is kept: Try again sends it', (t) async {
    final s = _Server();
    final q = VoiceQueue(_auth(s));
    const id = '55555555-5555-4555-8555-555555555556';
    s.answerFails = 1;
    final c = VoiceCommand({...s.cmd(id), 'state': 'unsorted', 'words': 'spent on diesel', 'ask': 'amount', 'question': 'How much was it?'});
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: VoiceCommandPage(auth: q.auth, command: c, recorder: _Mic.new)));
    await t.pumpAndSettle();
    await t.ensureVisible(find.text('Answer by voice'));
    await t.pumpAndSettle();
    await t.tap(find.text('Answer by voice'));
    await t.pump();
    await t.pump(const Duration(milliseconds: 400));
    await t.tap(find.text('Done'));
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 80)));
    await t.pumpAndSettle();
    expect(find.textContaining('Your answer wasn’t sent'), findsOneWidget);
    expect(s.answers, isEmpty);
    expect(find.text('Something went wrong. Try again.'), findsNothing, reason: 'the callout says it, no toast on top');
    await t.ensureVisible(find.text('You said'));
    await t.pumpAndSettle();
    await _looks(t, 'voice-answer-failed');
    // Leaving asks first: the answer is not lost without a word.
    await t.tap(find.bySemanticsLabel('Back to voice'));
    await t.pumpAndSettle();
    expect(find.text('Leave without sending your answer?'), findsOneWidget);
    await t.tap(find.text('Stay'));
    await t.pumpAndSettle();
    await t.ensureVisible(find.text('Try again'));
    await t.pumpAndSettle();
    await t.tap(find.text('Try again'));
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 80)));
    await t.pumpAndSettle();
    expect(s.answers, ['by voice']);
    expect(find.textContaining('Your answer wasn’t sent'), findsNothing);
    await t.pump(const Duration(seconds: 10));
    await t.pumpWidget(const SizedBox());
    q.dispose();
  });

  testWidgets('said twice: "It was said twice: fine" only for who may sort it (A6)', (t) async {
    final s = _Server();
    final q = VoiceQueue(_auth(s));
    final twice = {...s.cmd('88888888-8888-4888-8888-888888888889'), 'state': 'recorded', 'words': 'sold 3 indomie 1500', 'line': 'Sale recorded', 'twice': true};
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: VoiceCommandPage(auth: q.auth, command: VoiceCommand(twice))));
    await t.pumpAndSettle();
    expect(find.text('It was said twice: fine'), findsOneWidget);
    await t.pumpWidget(const SizedBox());
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: VoiceCommandPage(auth: q.auth, command: VoiceCommand({...twice, 'can_sort': false}))));
    await t.pumpAndSettle();
    expect(find.text('It was said twice: fine'), findsNothing);
    await t.pumpWidget(const SizedBox());
    q.dispose();
  });

  testWidgets('one of several things said: "All that was said" under the recording (A5)', (t) async {
    final s = _Server();
    final q = VoiceQueue(_auth(s));
    final part = VoiceCommand({
      ...s.cmd('a2a2a2a2-0000-4000-8000-000000000009'),
      'state': 'recorded',
      'words': 'Ada paid 5k cash',
      'line': 'Recorded: Ada paid ₦5,000 cash',
      'part': 2,
      'parts': 2,
      'part_of': 'a1a1a1a1-0000-4000-8000-000000000009',
      'all_words': 'sold 1 rice, and Ada paid 5k cash',
    });
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: VoiceCommandPage(auth: q.auth, command: part)));
    await t.pumpAndSettle();
    expect(find.text('All that was said'), findsOneWidget);
    expect(find.text('“sold 1 rice, and Ada paid 5k cash”'), findsOneWidget);
    await t.pumpWidget(const SizedBox());
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: VoiceCommandPage(auth: q.auth, command: VoiceCommand({...part.j, 'parts': 1, 'part': 1, 'part_of': null}))));
    await t.pumpAndSettle();
    expect(find.text('All that was said'), findsNothing, reason: 'one thing said: its words are all');
    await t.pumpWidget(const SizedBox());
    q.dispose();
  });

  testWidgets('a payment let go never reads as ready; what was typed has no recording to miss; it is joined by hand', (t) async {
    final s = _Server();
    final q = VoiceQueue(_auth(s));
    const id = '66666666-6666-4666-8666-666666666668';
    s.notes = [
      {...s.cmd(id), 'state': 'nothing', 'has_recording': false, 'seconds': 0, 'words': 'send 1100 to Bayo', 'line': 'Ready to pay ₦1,100 to Bayo.', 'links': <Object>[]},
    ];
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: VoiceCommandPage(auth: q.auth, command: VoiceCommand(s.notes.first))));
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 50)));
    await t.pumpAndSettle();
    expect(find.text('Let go, nothing was paid'), findsOneWidget);
    expect(find.textContaining('Ready to pay'), findsNothing);
    expect(find.text('The recording is no longer kept.'), findsNothing);
    expect(find.text('Join it to a customer or product'), findsOneWidget);
    await t.pumpWidget(const SizedBox());
    q.dispose();
  });

  testWidgets('a note joined to a customer or product by hand, and let go of (A7)', (t) async {
    final s = _Server();
    final a = _auth(s)..me = Me.fromJson({...Fixture('chats').json('/v1/me'), 'permissions': ['table.read']});
    final q = VoiceQueue(a);
    const id = '66666666-6666-4666-8666-666666666667';
    s.notes = [
      {...s.cmd(id), 'state': 'note', 'words': 'the bread man comes on Tuesdays now', 'line': 'Kept as a note', 'links': <Object>[]},
    ];
    s.customers.addAll([
      {'id': 'c0000000-0000-4000-8000-000000000001', 'name': 'Ada Obi', 'party': '0803 *** 1234'},
      {'id': 'c0000000-0000-4000-8000-000000000002', 'name': 'Bola Ade'},
    ]);
    s.products.addAll([
      {'id': 'p0000000-0000-4000-8000-000000000001', 'name': 'Bread', 'available': true, 'category': 'Bakery'},
      {'id': 'p0000000-0000-4000-8000-000000000002', 'name': 'Rice (bag)', 'available': true},
    ]);
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: VoiceCommandPage(auth: a, command: VoiceCommand(s.notes.first))));
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 50)));
    await t.pumpAndSettle();
    await t.tap(find.text('Join it to a customer or product'));
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 80)));
    await t.pumpAndSettle();
    expect(find.byType(VoiceJoinPage), findsOneWidget);
    expect(find.text('Ada Obi'), findsOneWidget);
    expect(find.text('Bread'), findsOneWidget);
    await _looks(t, 'voice-join');
    await t.enterText(find.byType(EditableText), 'bre');
    await t.pump(const Duration(milliseconds: 400));
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 50)));
    await t.pumpAndSettle();
    expect(find.text('Ada Obi'), findsNothing);
    await t.tap(find.text('Bread'));
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 80)));
    await t.pumpAndSettle();
    expect(s.posts, ['$id links +product:p0000000-0000-4000-8000-000000000001']);
    expect(find.text('Bread'), findsOneWidget, reason: 'now in About');
    await t.tap(find.bySemanticsLabel('Remove Bread'));
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 80)));
    await t.pumpAndSettle();
    expect(s.posts.last, '$id links -product:p0000000-0000-4000-8000-000000000001');
    expect(find.text('Bread'), findsNothing);
    await t.pump(const Duration(seconds: 10));
    await t.pumpWidget(const SizedBox());
    q.dispose();
  });

  testWidgets('the player: its copy on the phone goes when it cannot play and when the page closes', (t) async {
    final s = _Server();
    final a = _auth(s);
    final dir = Directory.systemTemp.createTempSync('voiceplay');
    var players = 0;
    try {
      await t.pumpWidget(
        TaskiemApp(
          mode: TkMode.light,
          home: Center(
            child: VoiceRecording(
              auth: a,
              id: '99999999-0000-4000-8000-000000000001',
              seconds: 60,
              folder: () async => dir,
              player: () {
                players++;
                throw StateError('no player here');
              },
            ),
          ),
        ),
      );
      expect(find.bySemanticsLabel('What was said, 1:00'), findsOneWidget, reason: 'a minute, not 0:60');
      for (final n in [1, 2]) {
        await t.tap(find.bySemanticsLabel('What was said, 1:00'));
        // Until the player is asked for and the copy let go (a slow CI
        // machine fetches and writes the copy later), up to 5 s.
        for (var i = 0; i < 125 && (players < n || dir.listSync().isNotEmpty); i++) {
          await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 40)));
          await t.pump();
        }
        expect(players, n, reason: 'each tap starts afresh');
        expect(dir.listSync(), isEmpty, reason: 'the copy went');
      }
      await t.pump(const Duration(seconds: 5));
      await t.pumpWidget(const SizedBox());
    } finally {
      dir.deleteSync(recursive: true);
    }
  });

  testWidgets('the player: fetched as the page opens; tapped while it loads, a ring at once, then it plays by itself; a second tap stops it; a failed fetch says so and tries again', (t) async {
    final s = _Server();
    final a = _auth(s);
    final dir = Directory.systemTemp.createTempSync('voiceplay');
    final made = <_StandInPlayer>[];
    Widget page() => TaskiemApp(
      mode: TkMode.light,
      home: Center(
        child: VoiceRecording(
          auth: a,
          id: '99999999-0000-4000-8000-000000000002',
          seconds: 12,
          folder: () async => dir,
          player: () => _StandInPlayer()..also(made),
        ),
      ),
    );
    Future<void> settle() async {
      for (var i = 0; i < 25; i++) {
        await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 20)));
        await t.pump();
      }
    }

    SemanticsNode node() => t.getSemantics(find.bySemanticsLabel('What was said, 0:12'));
    final handle = t.ensureSemantics();
    try {
      // Slow: the fetch is asked as the page opens, before any tap.
      s.holdRecording = Completer<void>();
      await t.pumpWidget(page());
      await settle();
      expect(s.recordingAsks, 1, reason: 'fetched as the page opens');
      await t.tap(find.bySemanticsLabel('What was said, 0:12'));
      await t.pump();
      expect(node().value, 'Loading', reason: 'the ring at once, on the tap');
      expect(find.byType(RotationTransition), findsOneWidget);
      s.holdRecording!.complete();
      await settle();
      expect(made.single.plays, 1, reason: 'it plays by itself once here, no second tap');
      expect(node().value, '', reason: 'loaded');
      expect(s.recordingAsks, 1, reason: 'the tap used the fetch the page began');
      await t.pumpWidget(const SizedBox());

      // A second tap while it loads stops it: nothing plays.
      made.clear();
      s.holdRecording = Completer<void>();
      await t.pumpWidget(page());
      await settle();
      await t.tap(find.bySemanticsLabel('What was said, 0:12'));
      await t.pump();
      await t.tap(find.bySemanticsLabel('What was said, 0:12'));
      await t.pump();
      expect(node().value, '', reason: 'stopped loading');
      s.holdRecording!.complete();
      await settle();
      expect(made.fold<int>(0, (n, p) => n + p.plays), 0, reason: 'the stopped tap does not play later');
      await t.tap(find.bySemanticsLabel('What was said, 0:12'));
      await settle();
      expect(made.single.plays, 1, reason: 'a tap now plays at once');
      await t.pumpWidget(const SizedBox());

      // The fetch fails: said where the bars were; Try again fetches again.
      made.clear();
      s.holdRecording = null;
      s.recordingFails = true;
      final before = s.recordingAsks;
      await t.pumpWidget(page());
      await settle();
      await t.tap(find.bySemanticsLabel('What was said, 0:12'));
      await settle();
      expect(find.text("Couldn't load it · Try again"), findsOneWidget);
      expect(node().value, "Couldn't load the recording");
      expect(made, isEmpty);
      s.recordingFails = false;
      await t.tap(find.bySemanticsLabel('What was said, 0:12'));
      await settle();
      expect(s.recordingAsks, before + 3, reason: 'the opening fetch, the tap, then Try again: each fetches afresh');
      expect(made.single.plays, 1);
      expect(find.text("Couldn't load it · Try again"), findsNothing);
      await t.pumpWidget(const SizedBox());
      expect(dir.listSync(), isEmpty, reason: 'the copy goes when the page closes');
    } finally {
      handle.dispose();
      dir.deleteSync(recursive: true);
    }
  });

  testWidgets('the player: one plays at a time; another starting pauses the first, and so does the microphone', (t) async {
    final a = _auth(_Server());
    final dir = Directory.systemTemp.createTempSync('voiceplay');
    final made = <_StandInPlayer>[];
    Widget one(String id, String label) => VoiceRecording(auth: a, id: id, label: label, seconds: 12, folder: () async => dir, player: () => _StandInPlayer()..also(made));
    Future<void> play(String label) async {
      await t.tap(find.bySemanticsLabel('$label, 0:12'));
      for (var i = 0; i < 25; i++) {
        await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 20)));
        await t.pump();
      }
    }

    try {
      await t.pumpWidget(
        TaskiemApp(
          mode: TkMode.light,
          home: Column(children: [one('99999999-0000-4000-8000-000000000011', 'First'), one('99999999-0000-4000-8000-000000000012', 'Second')]),
        ),
      );
      await play('First');
      await play('Second');
      expect(made.map((p) => p.playing), [false, true]);
      await NowPlaying.pause();
      expect(made.map((p) => p.playing), [false, false]);
      await t.pumpWidget(const SizedBox());
    } finally {
      dir.deleteSync(recursive: true);
    }
  });

  testWidgets('the player: what plays is paused before the chat’s microphone starts', (t) async {
    final p = _StandInPlayer();
    NowPlaying.play(p);
    final mic = _MicAfter(p);
    await mic.start();
    expect(mic.heard, isFalse, reason: 'it would be recorded over what is said');
  });

  // --- The list (§7, A8) ---

  testWidgets('the list: an older answer never overwrites a newer tab\'s; a full page ends in Show older', (t) async {
    final s = _Server();
    final q = VoiceQueue(_auth(s));
    await t.runAsync(() async {
      for (final i in [1, 3, 4]) {
        await q.add(_rec(i), where: 'today', seconds: 3);
      }
      await Future<void>.delayed(const Duration(milliseconds: 1700));
    });
    final hold = s.holdQuestions = Completer<void>();
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: VoiceListPage(queue: q, limit: 2)));
    await t.pump();
    // Everything picked while Questions is still being read.
    await t.tap(find.text('Everything'));
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 50)));
    await t.pumpAndSettle();
    hold.complete();
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 50)));
    await t.pumpAndSettle();
    expect(find.text('“sold 3 rice”'), findsOneWidget, reason: 'Everything, not the late Questions');
    expect(find.text('“sold 1 rice”'), findsNothing, reason: 'a page of two');
    await t.ensureVisible(find.text('Show older'));
    await t.tap(find.text('Show older'));
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 50)));
    await t.pumpAndSettle();
    expect(s.asks.last, contains('before='));
    expect(find.text('“sold 1 rice”'), findsOneWidget);
    expect(find.text('Show older'), findsNothing, reason: 'that page was not full');
    await t.pumpWidget(const SizedBox());
    q.dispose();
  });

  testWidgets('Waiting to send: safe on the phone, Try sending now; once all are sent, Everything', (t) async {
    final s = _Server();
    final q = VoiceQueue(_auth(s), retries: const [Duration(hours: 1)], now: () => DateTime(2026, 12, 5, 13, 4));
    s.down = true;
    await t.runAsync(() async {
      for (final i in [1, 3, 4]) {
        await q.add(_rec(i), where: 'today', seconds: 3);
      }
    });
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: VoiceListPage(queue: q, tab: VoiceTab.phone, now: () => DateTime(2026, 12, 5, 13, 10))));
    await t.pumpAndSettle();
    expect(find.text('Waiting to send (3)'), findsOneWidget);
    // Each its own row, with its length and its time.
    expect(find.text('Voice note · 0:03'), findsNWidgets(3));
    expect(find.text('Waiting'), findsNWidgets(3));
    expect(find.text('13:04'), findsNWidgets(3));
    expect(find.text('They are safe on this phone and go by themselves, recorded at the time you said them.'), findsOneWidget);
    expect(find.text('Today’s figures show +3 waiting until they are read.'), findsOneWidget);
    await _looks(t, 'voice-waiting');
    await t.tap(find.text('Try sending now'));
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 50)));
    await t.pumpAndSettle();
    expect(find.text('Voice note · 0:03'), findsNWidgets(3), reason: 'still on the phone');
    s.down = false;
    await t.pump(const Duration(seconds: 6));
    await t.pumpAndSettle();
    await t.tap(find.text('Try sending now'));
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 80)));
    await t.pumpAndSettle();
    expect(q.waitingCount, 0);
    expect(find.text('Waiting to send (3)'), findsNothing, reason: 'its chip went');
    expect(find.text('“sold 1 rice”'), findsOneWidget, reason: 'Everything, in its place');
    await t.pump(const Duration(seconds: 10));
    await t.pumpWidget(const SizedBox());
    q.dispose();
  });

  testWidgets('VF6: the list reads itself again once one being read has been read', (t) async {
    final s = _Server();
    final q = VoiceQueue(_auth(s), retries: const [Duration(hours: 1)]);
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: VoiceListPage(queue: q, tab: VoiceTab.all, now: () => DateTime(2026, 12, 5, 13, 10))));
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 50)));
    await t.pumpAndSettle();
    int loads() => s.asks.where((a) => a.startsWith('GET /v1/voice/commands') && !a.contains('ids=')).length;
    await t.runAsync(() => q.add(_rec(1), where: 'today', seconds: 3));
    expect(q.readingCount, 1);
    final before = loads();
    // The follow-up finds it read.
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 1700)));
    await t.pump();
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 50)));
    await t.pumpAndSettle();
    expect(q.readingCount, 0);
    expect(loads(), greaterThan(before), reason: 'read again: what it came to shows, not "Being read"');
    await t.pumpWidget(const SizedBox());
    q.dispose();
  });

  test('VF6: recordings left in the temporary folder are swept, nothing else', () async {
    final tmp = Directory.systemTemp.createTempSync('voicetmp');
    try {
      for (final n in ['command-1734567890123.m4a', 'voice-0192e2e0-0000-7000-8000-00000000a0a1.m4a', 'reading-42.m4a', 'photo.jpg', 'command-notes.txt']) {
        File('${tmp.path}/$n').writeAsStringSync('x');
      }
      expect(await voiceSweepTemp(dir: tmp), 3);
      expect(tmp.listSync().map((f) => f.uri.pathSegments.last).toList()..sort(), ['command-notes.txt', 'photo.jpg']);
    } finally {
      tmp.deleteSync(recursive: true);
    }
  });

  testWidgets('Today: "+3 waiting to send" until they are sent (§13)', (t) async {
    final s = _Server();
    final a = _auth(s)..me = Me.fromJson(Fixture('chats').json('/v1/me'));
    final q = VoiceQueue(a, retries: const [Duration(hours: 1)]);
    s.down = true;
    await t.runAsync(() async {
      for (final i in [1, 3, 4]) {
        await q.add(_rec(i), where: 'today', seconds: 3);
      }
    });
    s.down = false;
    final opened = <VoiceTab>[];
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: TodayTab(auth: a, onVoice: opened.add, voiceQueue: q, now: () => DateTime.utc(2026, 11, 12, 13))));
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 100)));
    await t.pumpAndSettle();
    await t.ensureVisible(find.text('Voice notes waiting to send'));
    expect(find.text('+3'), findsOneWidget);
    await t.tap(find.text('Voice notes waiting to send'));
    expect(opened, [VoiceTab.phone]);
    await t.runAsync(q.send);
    await t.pump();
    expect(find.text('Voice notes waiting to send'), findsNothing);
    await t.pumpWidget(const SizedBox());
    q.dispose();
  });

  // --- Settings (A4) ---

  testWidgets('Settings › Voice: Languages only for who may open it; the month only when given', (t) async {
    final s = _Server();
    s.settings = {...s.settings, 'can_languages': false}..remove('month');
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: VoiceSettingsPage(auth: _auth(s))));
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 50)));
    await t.pumpAndSettle();
    expect(find.text('Names I listen for'), findsOneWidget);
    expect(find.text('Languages'), findsNothing);
    expect(find.text('Voice minutes this month'), findsNothing);
    // Who does not manage the business reads how they stand, in words.
    expect(find.text('Those who manage the business change these.'), findsOneWidget);
    expect(find.text('On'), findsNWidgets(4));
    await _looks(t, 'voice-settings-staff');
    await t.pumpWidget(const SizedBox());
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

/// A screen reader's tap (its double tap): the semantics action, not a
/// finger, as TalkBack and VoiceOver send it.
/// Talk from the microphone's menu, as a screen reader does: the menu,
/// then Talk.
Future<void> _talk(WidgetTester t) async {
  await _readerTap(t, find.bySemanticsLabel('Voice'));
  await t.pump(const Duration(milliseconds: 600));
  await _readerTap(t, find.bySemanticsLabel('Talk'));
}

Future<void> _readerTap(WidgetTester t, Finder f) async {
  final node = t.getSemantics(f);
  node.owner!.performAction(node.id, SemanticsAction.tap);
  // The sheet comes up over the next frames.
  await t.pump();
  await t.pump(const Duration(milliseconds: 16));
}

/// A microphone the phone does not let Taskiem use.
class _NoMic extends _Mic {
  @override
  Future<bool> start() async => false;
}

/// A microphone whose loudness the test sets.
class _LoudMic extends _Mic {
  final levels = StreamController<double>.broadcast();
  @override
  Stream<double> get level => levels.stream;
}

/// A player that plays nothing: counts its plays.
/// The chat's microphone: whether [player] still played as it began.
class _MicAfter extends Recorder {
  _MicAfter(this.player);
  final AudioPlayer player;
  bool? heard;
  @override
  Future<bool> mayRecord() async => true;
  @override
  Future<String> place() async => '/tmp/voice.m4a';
  @override
  Future<void> begin(String path) async => heard = player.playing;
}

class _StandInPlayer implements AudioPlayer {
  int plays = 0;
  bool _on = false;
  final _state = StreamController<PlayerState>.broadcast();

  void also(List<_StandInPlayer> made) => made.add(this);

  @override
  Stream<Duration> get positionStream => const Stream.empty();
  @override
  Stream<Duration?> get durationStream => const Stream.empty();
  @override
  Stream<PlayerState> get playerStateStream => _state.stream;
  @override
  bool get playing => _on;
  @override
  Future<Duration?> setFilePath(String filePath, {Duration? initialPosition, bool preload = true, dynamic tag}) async => const Duration(seconds: 12);
  @override
  Future<void> play() async {
    plays++;
    _on = true;
  }

  @override
  Future<void> pause() async => _on = false;
  @override
  Future<void> dispose() async => _state.close();
  @override
  dynamic noSuchMethod(Invocation invocation) => super.noSuchMethod(invocation);
}
