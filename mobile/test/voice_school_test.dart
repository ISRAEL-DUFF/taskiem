// Voice for schools on the phone (docs/spec/voice.md §29, V4 A–C): the
// scores read aloud in parts, each part sent in order and kept through a
// failure; the register filling; doubts settled before Submit; Undo; Play;
// Discard; a draft reopened; voice answers opening the school's pages; a
// reminder held for Send; School's Needs you; the names a school sends;
// the microphone on School.

import 'dart:async';
import 'dart:convert';
import 'dart:typed_data';

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:taskiem/api/api.g.dart' show Me;
import 'package:taskiem/api/transport.dart';
import 'package:taskiem/app/auth.dart';
import 'package:taskiem/app/prefs.dart';
import 'package:taskiem/app/session.dart';
import 'package:taskiem/kit/sheet.dart' show TkCta;
import 'package:taskiem/main.dart';
import 'package:taskiem/school/results_pages.dart';
import 'package:taskiem/school/school_chasing.dart' show DebtorsPage;
import 'package:taskiem/school/school_clearance.dart' show ClearancePage;
import 'package:taskiem/school/school_money.dart' show PaymentsPage;
import 'package:taskiem/school/school_tab.dart';
import 'package:taskiem/school/score_reading.dart';
import 'package:taskiem/school/students_page.dart' show StudentPage, StudentsPage;
import 'package:taskiem/theme/theme.dart';
import 'package:taskiem/voice/voice_command.dart';
import 'package:taskiem/voice/voice_mic.dart' show VoiceMicButton, VoiceRecorder;
import 'package:taskiem/voice/voice_queue.dart';
import 'package:taskiem/voice/voice_settings.dart' show VoiceNamesPage;

import 'lock_test.dart' show FakeUnlocker;
import 'guidelines.dart';
import 'looks.dart';
import 'results_fixture.dart';
import 'school_fixture.dart';
import 'support.dart';

http.Response _j(Object b, [int s = 200]) => http.Response(jsonEncode(b), s, headers: {'content-type': 'application/json'});

typedef Sent = ({String method, String path, Object? body});

/// Today, 6 December 2026 at 10:50 in Lagos.
final _now = DateTime.utc(2026, 12, 6, 9, 50);

const _register = [('a', 'Amina Yusuf'), ('b', 'Bola Ade'), ('x', 'Chidinma Okafor'), ('k', 'Kelechi Umeh')];
const _assessments = [{'name': 'CA1', 'max': 10}, {'name': 'CA2', 'max': 10}, {'name': 'CA3', 'max': 10}, {'name': 'Exam', 'max': 70}];

/// A stand-in for the readings half of the server (V4 A), and SS 1 Science
/// as Mr Okon sees it: his Mathematics, CA1 in from a sheet.
class _School {
  final sent = <Sent>[];

  /// Each part's seq as it came, in order (failed ones too).
  final seqs = <int>[];

  /// Answers for the next part uploads, in turn: a status.
  final refuse = <int>[];

  /// Each part's audio fetched for Play.
  final played = <int>[];

  String state = 'draft';
  final values = <String, ({num? v, bool abs, String heard, bool doubt})>{};
  final doubts = <Map<String, dynamic>>[];
  final parts = <Map<String, dynamic>>[];
  bool submitted = false;
  bool undone = false;

  /// The reading's upload row: whether this person may play it, and undo it.
  bool playable = true;
  bool canUndo = false;

  /// A draft already begun (reopening it).
  void begun() {
    _part(1);
  }

  void _part(int seq) {
    if (parts.any((p) => p['seq'] == seq)) return;
    if (seq == 1) {
      parts.add({'seq': 1, 'seconds': 22, 'heard': 'Amina Yusuf eight Bola Ade twelve'});
      values['a'] = (v: 8, abs: false, heard: 'eight', doubt: false);
      values['b'] = (v: 12, abs: false, heard: 'twelve', doubt: true);
      doubts.add({
        'id': 'max-b', 'kind': 'over_max', 'student_id': 'b', 'title': 'Bola Ade: 12?', 'sub': 'CA2 is out of 10 · heard “twelve”',
        'choices': [{'label': '1.2', 'value': '1.2'}, {'label': '10', 'value': '10'}],
      });
    } else if (seq == 2) {
      parts.add({'seq': 2, 'seconds': 16, 'heard': 'Chidinma Okafor seven Chinedu six'});
      values['x'] = (v: 7, abs: false, heard: 'seven', doubt: false);
      doubts.add({
        'id': 'n1', 'kind': 'name', 'student_id': null, 'title': '“Chinedu”: not in SS 1 Science', 'sub': 'heard last · 6 · the one not said is Kelechi Umeh', 'value': 6,
        'choices': [{'label': 'Kelechi Umeh', 'value': 'k'}, {'label': 'Not in this class', 'value': 'none'}],
      });
    } else {
      parts.add({'seq': seq, 'seconds': 5, 'heard': ''});
    }
  }

  int get _scores => values.values.where((x) => x.v != null || x.abs).length;

  Map<String, dynamic> reading() {
    final heardLast = _register.lastIndexWhere((s) => values.containsKey(s.$1));
    final next = _register.indexed.where((e) => e.$1 > heardLast && !values.containsKey(e.$2.$1)).map((e) => e.$2.$1).firstOrNull;
    return {
      'id': 'r1', 'term_id': 't1', 'term': 'First term 2026/2027', 'class_id': 'c7', 'class': 'SS 1 Science', 'subject_id': 'm', 'subject': 'Mathematics',
      'assessment': 'CA2', 'max': 10, 'state': state, 'saved_at': '2026-12-06T09:41:00Z', 'submitted_at': submitted ? '2026-12-06T09:44:00Z' : null,
      'upload_id': submitted ? 'u2' : null, 'by': {'id': 'u', 'name': 'Mr Okon'},
      'seconds': parts.fold<int>(0, (n, p) => n + (p['seconds'] as int)), 'parts': parts,
      'rows': [
        for (final (id, name) in _register)
          {'student_id': id, 'name': name, 'value': values[id]?.v, 'absent': values[id]?.abs ?? false, 'heard': values[id]?.heard ?? '', 'doubt': values[id]?.doubt ?? false},
      ],
      'next_student_id': next, 'doubts': doubts, 'can_submit': state == 'draft' && doubts.isEmpty && _scores > 0, 'scores': _scores,
    };
  }

  /// SS 1 Science's Mathematics as Mr Okon sees it.
  Map<String, dynamic> klass() {
    List<Object?> scores(String id, int ca1) => [ca1, if (submitted && !undone) values[id]?.v else null, null, null];
    final ca1 = {'a': 8, 'b': 9, 'x': 10, 'k': 9};
    final ca2 = submitted && !undone;
    final mine = {
      ...(subjectTeacherClass['subjects']! as List).first as Map<String, dynamic>,
      'assessments': [
        {'name': 'CA1', 'max': 10, 'in': 4, 'of': 4, 'from': 'sheet', 'at': '2026-12-01T09:00:00Z', 'reading_id': null},
        {'name': 'CA2', 'max': 10, 'in': ca2 ? 4 : 0, 'of': 4, 'from': ca2 ? 'voice' : '', 'at': ca2 ? '2026-12-06T09:44:00Z' : null, 'reading_id': state == 'draft' && parts.isNotEmpty ? 'r1' : null},
        {'name': 'CA3', 'max': 10, 'in': 0, 'of': 4, 'from': '', 'at': null, 'reading_id': null},
        {'name': 'Exam', 'max': 70, 'in': 0, 'of': 4, 'from': '', 'at': null, 'reading_id': null},
      ],
    };
    return {
      ...subjectTeacherClass, 'class_id': 'c7',
      'subjects': [mine, ...(subjectTeacherClass['subjects']! as List).skip(1)],
      'uploads': [
        if (submitted)
          {'id': 'u2', 'subject': 'Mathematics', 'subjects': ['Mathematics'], 'file_name': 'CA2, read aloud', 'by': 'Mr Okon', 'at': '2026-12-06T09:44:00Z', 'students': 4,
            'changes': <Object>[], 'kind': 'voice', 'reading_id': 'r1', 'seconds': 38, 'note': '', 'student': '', 'playable': playable, 'can_undo': canUndo && !undone},
        {'id': 'u1', 'subject': 'Mathematics', 'subjects': ['Mathematics'], 'file_name': 'SS1 Maths.xlsx', 'by': 'Mr Okon', 'at': '2026-12-01T09:00:00Z', 'students': 4,
          'changes': [{'subject': 'Mathematics', 'changed': 4, 'new': true}], 'kind': 'sheet', 'note': '', 'student': ''},
      ],
      'results': {
        'assessments': _assessments, 'pass_mark': 40, 'positions': false, 'average': null,
        'subjects': [{'subject_id': 'm', 'name': 'Mathematics', 'students': 0, 'average': null, 'highest': null, 'lowest': null, 'passed': 0}],
        'students': [
          for (final (id, name) in _register)
            {
              'student_id': id, 'name': name, 'admission_number': 'SS1/$id', 'grades': <Object>[], 'missed_exam': <String>[],
              'subjects': [{'subject_id': 'm', 'name': 'Mathematics', 'scores': scores(id, ca1[id]!), 'total': null, 'grade': '', 'word': '', 'passed': null, 'missed_exam': false, 'counted': true, 'position': 0}],
            },
        ],
      },
    };
  }

  Future<http.Response?> answer(http.Request req) async {
    final p = req.url.path;
    final m = req.method;
    if (m != 'GET') sent.add((method: m, path: p, body: req.body.isEmpty || req.headers['content-type']?.startsWith('multipart') == true ? null : jsonDecode(req.body)));
    if (p == '/v1/schools/results/terms/t1/classes/c7' && m == 'GET') return _j(klass());
    if (p == '/v1/schools/results/terms/t1/classes/c7/readings' && m == 'POST') return _j(reading());
    if (p == '/v1/schools/results/readings/r1' && m == 'GET') return _j(reading());
    if (p == '/v1/schools/results/readings/r1' && m == 'DELETE') return http.Response('', 204);
    if (p == '/v1/schools/results/readings/r1/parts' && m == 'POST') {
      final seq = int.parse(RegExp(r'name="seq"\r\n\r\n(\d+)').firstMatch(latin1.decode(req.bodyBytes))!.group(1)!);
      seqs.add(seq);
      if (refuse.isNotEmpty) {
        final s = refuse.removeAt(0);
        return _j({'error': s == 429 ? 'Over this month’s voice allowance' : 'Not now'}, s);
      }
      _part(seq);
      return _j(reading());
    }
    final audio = RegExp(r'^/v1/schools/results/readings/r1/parts/(\d+)/audio$').firstMatch(p);
    if (audio != null) {
      played.add(int.parse(audio.group(1)!));
      return http.Response.bytes([1, 2, 3], 200, headers: {'content-type': 'audio/mp4'});
    }
    final doubt = RegExp(r'^/v1/schools/results/readings/r1/doubts/([\w-]+)$').firstMatch(p);
    if (doubt != null) {
      final d = doubts.firstWhere((x) => x['id'] == doubt.group(1));
      final v = (jsonDecode(req.body) as Map)['value'] as String;
      doubts.remove(d);
      if (d['kind'] == 'over_max') {
        values[d['student_id'] as String] = (v: num.parse(v), abs: false, heard: 'twelve', doubt: false);
      } else if (v != 'none') {
        values[v] = (v: d['value'] as num, abs: false, heard: 'Chinedu', doubt: false);
      }
      return _j(reading());
    }
    final row = RegExp(r'^/v1/schools/results/readings/r1/rows/(\w+)$').firstMatch(p);
    if (row != null) {
      final b = jsonDecode(req.body) as Map;
      final id = row.group(1)!;
      values[id] = b['absent'] == true ? (v: null, abs: true, heard: '', doubt: false) : (v: b['value'] as num?, abs: false, heard: '', doubt: false);
      return _j(reading());
    }
    if (p == '/v1/schools/results/readings/r1/submit') {
      if (doubts.isNotEmpty) return _j({'error': 'Settle what is in doubt first'}, 409);
      submitted = true;
      state = 'submitted';
      return _j(reading());
    }
    if (p == '/v1/schools/results/readings/r1/undo') {
      undone = true;
      state = 'undone';
      return _j(reading());
    }
    return null;
  }
}

/// A microphone the test speaks into: its sound levels, given by the test.
class _Mic implements VoiceRecorder {
  _Mic(this.n);
  final int n;
  final levels = StreamController<double>.broadcast();
  bool stopped = false;
  @override
  Future<bool> start() async => true;
  @override
  Stream<void> get interrupted => const Stream.empty();
  @override
  Stream<double> get level => levels.stream;
  @override
  Future<Uint8List?> stop({required bool keep}) async {
    stopped = true;
    return keep ? Uint8List.fromList(List.filled(64, n)) : null;
  }

  @override
  void dispose() => unawaited(levels.close());
}

/// A player that plays nothing: what it was given, in order.
class _Sound implements ReadingSound {
  _Sound(this.heard);
  final List<List<int>> heard;
  @override
  Future<void> play(List<int> bytes) async => heard.add(bytes);
  @override
  Future<void> stop() async {}
}

Future<void> _go(WidgetTester t, [int n = 6]) async {
  for (var i = 0; i < n; i++) {
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 20)));
    await t.pump(const Duration(milliseconds: 50));
  }
}

/// [seconds] of a teacher speaking into [mic], then [quiet] seconds of quiet.
Future<void> _speak(WidgetTester t, _Mic mic, {required double seconds, double quiet = 0}) async {
  for (var i = 0; i < (seconds * 4).round(); i++) {
    mic.levels.add(0.6);
    await t.pump(readingTick);
  }
  for (var i = 0; i < (quiet * 4).round(); i++) {
    mic.levels.add(0.05);
    await t.pump(readingTick);
  }
}

void main() {
  setUpAll(loadFonts);

  test('the words: when a part is cut, what holds Submit, when it was', () {
    expect(readingCutNow(part: const Duration(seconds: 5), quiet: const Duration(seconds: 1), heard: true), isFalse, reason: 'under 8 s: never at a pause');
    expect(readingCutNow(part: const Duration(seconds: 9), quiet: const Duration(milliseconds: 750), heard: true), isTrue, reason: 'a pause after 8 s');
    expect(readingCutNow(part: const Duration(seconds: 9), quiet: const Duration(milliseconds: 250), heard: true), isFalse, reason: 'still talking');
    expect(readingCutNow(part: const Duration(seconds: 9), quiet: const Duration(seconds: 2), heard: false), isFalse, reason: 'nothing said yet');
    expect(readingCutNow(part: const Duration(seconds: 55), quiet: Duration.zero, heard: true), isTrue, reason: 'at 55 s, talking or not');
    expect(readingWaitsWords(2), startsWith('Submit waits until both are settled.'));
    expect(readingWaitsWords(3), startsWith('Submit waits until all 3 are settled.'));
    expect(readingWhen('2026-12-06T09:44:00Z', _now), 'today 10:44');
    expect(readingWhen('2026-12-01T09:00:00Z', _now), '1 Dec');
    expect(readingValue({'value': 12, 'doubt': true}), '12?');
    expect(readingValue({'value': null, 'absent': true}), 'ABS');
  });

  test('parts are sent in order; one that fails is kept and tried again before the ones after it', () async {
    final s = _School();
    final a = Auth(
      transport: Transport(base: 'http://localhost', token: 'fixture', client: MockClient((req) async => await s.answer(req) ?? _j({}, 404))),
      store: SessionStore(MemoryKeyStore(), describe: () async => (name: 'Test phone', platform: 'android')),
    );
    a.state = AuthState.signedIn;
    final out = ReadingOutbox(a, retries: const [Duration(milliseconds: 20)], retryEvery: const Duration(milliseconds: 20));
    final heard = <Reading>[];
    final dropped = <ReadingDropped>[];
    out.heard.stream.listen(heard.add);
    out.dropped.stream.listen(dropped.add);
    // The first part fails (the server's fault): it stays, and 2 and 3 wait behind it.
    s.refuse.addAll([500, 500, 500]);
    await out.add('r1', 1, Uint8List.fromList([1]), seconds: 22);
    await out.add('r1', 2, Uint8List.fromList([2]), seconds: 16);
    await out.add('r1', 3, Uint8List.fromList([3]), seconds: 5);
    expect(s.parts, isEmpty);
    expect(out.waitingFor('r1').map((v) => v.json['seq']), [1, 2, 3], reason: 'kept on the phone, in order');
    expect(a.voiceKept, hasLength(3), reason: 'kept as voice recordings are');
    expect(VoiceQueue(a).waiting, isEmpty, reason: 'the voice queue leaves them to their own outbox');
    await Future<void>.delayed(const Duration(milliseconds: 150));
    expect(out.waiting, isEmpty);
    expect(s.parts.map((p) => p['seq']), [1, 2, 3], reason: 'taken in the order read');
    expect(s.seqs.first, 1);
    expect(s.seqs.where((x) => x > 1).toList(), [2, 3], reason: 'none sent ahead of the one that failed');
    expect(heard.last.scores, 3, reason: 'each answer fills the register');
    // Over the allowance (429): kept for later. Too big (413): let go, and said.
    s.refuse.addAll([429, 413]);
    await out.add('r1', 4, Uint8List.fromList([4]), seconds: 5);
    expect(out.waitingFor('r1'), hasLength(1));
    await Future<void>.delayed(const Duration(milliseconds: 100));
    expect(out.waitingFor('r1'), isEmpty);
    expect(dropped.single.seq, 4);
    out.stop();
  });

  Future<(_School, List<_Mic>)> openSubject(WidgetTester t, {bool begun = false, double width = 390, void Function(_School s)? before}) async {
    t.view.physicalSize = Size(width, 1600);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
    final s = _School();
    if (begun) s.begun();
    before?.call(s);
    final mics = <_Mic>[];
    final auth = Fixture('chats').auth(also: (req) async => await s.answer(req) ?? await resultsServer(req));
    auth.me = Me.fromJson({...auth.me!.toJson(), 'schools': true, 'teaches': true, 'permissions': const <String>[]});
    await t.pumpWidget(
      TaskiemApp(
        mode: TkMode.light,
        home: ClassResultsPage(
          auth: auth,
          term: 't1',
          cls: 'c7',
          title: 'SS 1 Science',
          now: () => _now,
          recorder: () {
            final m = _Mic(mics.length + 1);
            mics.add(m);
            return m;
          },
        ),
      ),
    );
    await _go(t);
    await t.pump(const Duration(seconds: 1));
    return (s, mics);
  }

  TkCta cta(WidgetTester t, String label) => t.widget<TkCta>(find.widgetWithText(TkCta, label));

  testWidgets('a subject read aloud: parts cut and sent in order, the register filling, doubts settled, Submit, Undo', (t) async {
    final (s, mics) = await openSubject(t);
    // The subject's page (drawing 5): Scores in, Read CA2 aloud, the sheet's links.
    expect(find.text('Scores in'), findsOneWidget);
    expect(find.text('4 of 4 · from a sheet, 1 Dec'), findsOneWidget);
    expect(find.text('None yet'), findsNWidgets(3));
    expect(find.text('Read CA2 aloud'), findsOneWidget, reason: 'the first with none yet');
    expect(find.text('Upload a sheet'), findsOneWidget);
    expect(find.text('Download template'), findsOneWidget);
    await looks(t, 'voice-school-subject');
    // Another assessment's row offers it instead.
    await t.tap(find.text('CA3'));
    await t.pump();
    expect(find.text('Read CA3 aloud'), findsOneWidget);
    await t.tap(find.text('CA2'));
    await t.pump();
    await t.tap(find.textContaining(RegExp(r'^Read .* aloud$')));
    await _go(t);
    expect(s.sent.where((x) => x.path.endsWith('/c7/readings')).single.body, {'subject_id': 'm', 'assessment': 'CA2'});
    expect(find.text('CA2 · Mathematics'), findsOneWidget);
    expect(find.text('SS 1 Science · out of 10 · listening'), findsOneWidget);
    expect(mics, hasLength(1));
    // Nine seconds of names and scores, then a pause: the part is cut, the next begins at once.
    await _speak(t, mics.last, seconds: 9, quiet: 1);
    await _go(t);
    expect(mics, hasLength(2), reason: 'recording goes on in a new part');
    expect(mics.first.stopped, isTrue);
    expect(s.seqs, [1]);
    expect(find.text('Heard “eight”'), findsOneWidget, reason: 'the register fills from the answer');
    expect(find.text('Heard “twelve”'), findsOneWidget);
    expect(find.text('Next'), findsOneWidget);
    expect(find.text('2 of 4'), findsOneWidget);
    await _speak(t, mics.last, seconds: 0.5);
    await looks(t, 'voice-school-reading');
    // Done: the last part goes, then the check (drawing 7).
    await t.tap(find.bySemanticsLabel('Done'));
    await _go(t, 10);
    expect(s.seqs, [1, 2], reason: 'each part with its seq, in order');
    expect(find.text('Look at these'), findsOneWidget);
    expect(find.text('Bola Ade: 12?'), findsOneWidget);
    expect(find.text('“Chinedu”: not in SS 1 Science'), findsOneWidget);
    expect(find.text('12?'), findsOneWidget);
    expect(find.text('6?'), findsOneWidget, reason: 'the name in doubt shown on the one not said');
    expect(cta(t, 'Settle 2 to submit').onTap, isNull, reason: 'Submit waits while anything is in doubt, and says so');
    await looks(t, 'voice-school-check');
    // Settled by a tap each.
    await t.tap(find.text('10'));
    await _go(t);
    expect(s.sent.where((x) => x.path.endsWith('/doubts/max-b')).single.body, {'value': '10'});
    expect(cta(t, 'Settle 1 to submit').onTap, isNull, reason: 'one still in doubt');
    await t.tap(find.text('Kelechi Umeh').first);
    await _go(t);
    expect(s.sent.where((x) => x.path.endsWith('/doubts/n1')).single.body, {'value': 'k'});
    expect(find.text('Look at these'), findsNothing);
    expect(cta(t, 'Submit 4 scores').onTap, isNotNull);
    await t.tap(find.text('Submit 4 scores'));
    await _go(t, 10);
    // Back on the subject: the quiet line with Undo, CA2 in, the reading under Uploads.
    expect(find.text('CA2 in: 4 scores, read aloud'), findsOneWidget);
    expect(find.text('4 of 4 · read aloud, today 10:44'), findsOneWidget);
    expect(find.text('CA2, read aloud'), findsOneWidget);
    expect(find.text('Mr Okon · today 10:44 · 0:38'), findsOneWidget);
    await looks(t, 'voice-school-subject-after');
    await t.tap(find.text('Undo'));
    await _go(t);
    expect(s.sent.where((x) => x.path.endsWith('/r1/undo')), hasLength(1));
    expect(find.text('CA2 in: 4 scores, read aloud'), findsNothing);
    await t.pump(const Duration(seconds: 11));
  });

  testWidgets('a draft begun opens to its check: a row typed or marked absent, Play it in order, Discard asks first', (t) async {
    final (s, mics) = await openSubject(t, begun: true);
    final was = readingSound;
    final heard = <List<int>>[];
    readingSound = () => _Sound(heard);
    addTearDown(() => readingSound = was);
    expect(find.text('None yet · your draft read aloud'), findsOneWidget, reason: 'the open draft on Scores in');
    await t.tap(find.textContaining(RegExp(r'^Read .* aloud$')));
    await _go(t, 10);
    expect(find.text('Look at these'), findsOneWidget, reason: 'the open draft, not a new recording');
    expect(mics, isEmpty);
    // A row tapped: a score typed.
    await t.tap(find.text('Amina Yusuf'));
    await _go(t);
    await t.enterText(find.byType(EditableText).first, '7.5');
    await t.pump();
    await t.tap(find.text('Save'));
    await _go(t);
    expect(s.sent.where((x) => x.path.endsWith('/rows/a')).last.body, {'value': 7.5});
    // Or marked absent.
    await t.tap(find.text('Amina Yusuf'));
    await _go(t);
    await t.tap(find.text('Mark absent'));
    await _go(t);
    expect(s.sent.where((x) => x.path.endsWith('/rows/a')).last.body, {'absent': true});
    expect(find.text('Absent'), findsOneWidget);
    // Type it, for a score over the top mark.
    await t.tap(find.text('Type it'));
    await _go(t);
    await t.enterText(find.byType(EditableText).first, '11');
    await t.pump();
    expect(find.text('A number from 0 to 10'), findsOneWidget);
    await t.enterText(find.byType(EditableText).first, '1.5');
    await t.pump();
    expect(find.text('Heard “twelve”'), findsWidgets);
    FocusManager.instance.primaryFocus?.unfocus();
    await t.pump();
    await looks(t, 'voice-school-score');
    await t.tap(find.text('Save'));
    await _go(t);
    expect(s.sent.where((x) => x.path.endsWith('/doubts/max-b')).single.body, {'value': '1.5'});
    // Read on: more parts into the same draft, after those it has.
    await t.tap(find.bySemanticsLabel('Read on, into this draft'));
    await _go(t);
    expect(mics, hasLength(1), reason: 'Read on records into the same draft');
    await _speak(t, mics.last, seconds: 2);
    await t.tap(find.bySemanticsLabel('Done'));
    await _go(t, 10);
    expect(s.seqs, [2], reason: 'read on goes after the parts the draft has');
    expect(find.text('“Chinedu”: not in SS 1 Science'), findsOneWidget, reason: 'its answer is in the check');
    // Play it: the parts in order.
    await t.tap(find.text('Play it'));
    await _go(t, 10);
    expect(s.played, [1, 2]);
    expect(heard, hasLength(2));
    // Discard: asked first.
    await t.tap(find.bySemanticsLabel('More'));
    await _go(t);
    await t.tap(find.text('Discard the draft'));
    await _go(t);
    expect(find.text('Discard the draft?'), findsOneWidget);
    expect(s.sent.where((x) => x.method == 'DELETE'), isEmpty);
    await t.tap(find.text('Discard draft'));
    await _go(t);
    expect(s.sent.where((x) => x.method == 'DELETE' && x.path.endsWith('/readings/r1')), hasLength(1));
    expect(find.text('Scores in'), findsOneWidget, reason: 'back on the subject');
    await t.pump(const Duration(seconds: 6));
  });

  testWidgets('large text: the subject, the reading and the check cut nothing off, and all can be pressed', (t) async {
    t.platformDispatcher.textScaleFactorTestValue = 2;
    addTearDown(t.platformDispatcher.clearTextScaleFactorTestValue);
    final (s, mics) = await openSubject(t, width: 360);
    await expectPressable(t);
    await t.tap(find.textContaining(RegExp(r'^Read .* aloud$')));
    await _go(t);
    await _speak(t, mics.last, seconds: 9, quiet: 1);
    await _go(t);
    expect(s.seqs, [1]);
    await expectPressable(t);
    await t.tap(find.bySemanticsLabel('Done'));
    await _go(t, 10);
    expect(find.text('Look at these'), findsOneWidget);
    await expectPressable(t);
    await t.pump(const Duration(seconds: 6));
  });

  // V4-5: Play only for those the server says may hear it.
  testWidgets('a reading’s upload row: Play only when playable', (t) async {
    final (s, _) = await openSubject(t, before: (s) => (s.submitted = true, s.state = 'submitted', s.playable = false));
    expect(find.text('CA2, read aloud'), findsOneWidget);
    expect(find.text('Mr Okon · today 10:44 · 0:38'), findsOneWidget, reason: 'no Play');
    await t.tap(find.text('CA2, read aloud'));
    await _go(t);
    expect(s.played, isEmpty);
    await t.pump(const Duration(seconds: 6));
  });

  // V4 gap 8: Undo on the row while the server says it may be undone.
  testWidgets('a reading’s upload row: Undo while can_undo, asked first, long after Submit', (t) async {
    final (s, _) = await openSubject(t, before: (s) => (s.submitted = true, s.state = 'submitted', s.canUndo = true));
    expect(find.text('Mr Okon · today 10:44 · 0:38'), findsOneWidget);
    await looks(t, 'voice-school-subject-undo');
    await t.tap(find.bySemanticsLabel('Undo CA2, read aloud'));
    await _go(t);
    expect(find.text('Undo CA2?'), findsOneWidget);
    expect(s.sent.where((x) => x.path.endsWith('/r1/undo')), isEmpty, reason: 'asked first');
    await t.tap(find.text('Undo scores'));
    await _go(t);
    expect(s.sent.where((x) => x.path.endsWith('/r1/undo')), hasLength(1));
    expect(find.bySemanticsLabel('Undo CA2, read aloud'), findsNothing, reason: 'undone: the row reads again');
    await t.pump(const Duration(seconds: 6));
  });

  // --- Voice answers, the held reminder, Needs you, names ---

  Map<String, dynamic> cmd(String id, String state, {Map<String, dynamic>? extra}) => {
    'id': id, 'said_at': '2026-12-06T09:12:00Z', 'state': state, 'words': '', 'line': '', 'reason': '', 'where': 'school', 'seconds': 3,
    'by': {'id': 'u', 'name': 'Mr Adebayo'}, 'can_undo': false, 'can_sort': true, 'has_recording': false, 'twice': false, 'twice_seen': false, ...?extra,
  };

  final reminder = cmd('v2', 'held', extra: {
    'action': 'school.reminders.send',
    'words': 'send a reminder to the Okafors',
    'line': 'Reminder to the Okafors ready, not sent',
    'reminder': {
      'to': 'the Okafors', 'guardian': {'name': 'Mrs Okafor', 'via': 'WhatsApp'},
      'students': [{'name': 'Tolu Okafor', 'class': 'JSS 2A'}, {'name': 'Dayo Okafor', 'class': 'JSS 2B'}], 'owed_kobo': 18450000,
      'message': 'Good morning. This is Bright Future School. Tolu (JSS 2A) and Dayo (JSS 2B) owe ₦184,500 for first term fees. Pay into 0123456789 (Wema) or see the family page: brightfuture.taskiem.ng/f/okafor',
    },
  });

  Future<List<Sent>> openVoice(WidgetTester t, Widget Function(Auth a) home, {List<Map<String, dynamic>> commands = const [], Map<String, dynamic>? names}) async {
    t.view.physicalSize = const Size(390, 1400);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
    final sent = <Sent>[];
    final auth = Fixture('chats').auth(also: (req) async {
      final p = req.url.path;
      if (req.method != 'GET' || p.startsWith('/v1/schools') || p.startsWith('/v1/voice')) sent.add((method: req.method, path: '$p${req.url.query.isEmpty ? '' : '?${req.url.query}'}', body: null));
      if (p == '/v1/voice/commands' && req.method == 'GET') return _j({'commands': commands, 'to_sort': commands.length});
      if (p.startsWith('/v1/voice/commands/') && req.method == 'POST') return _j({...commands.first, 'state': 'sent', 'line': 'Reminder sent to Mrs Okafor'});
      if (p == '/v1/voice/names' && names != null) return _j(names);
      if (p == '/v1/schools/payments' && req.url.queryParameters['status'] == 'pending') {
        return _j({'postings': [{'id': 'P9', 'kind': 'cash_posting', 'status': 'pending', 'name': 'Ada Obi', 'class': 'JSS 2A', 'amount_kobo': 12000000, 'details': {'how': 'cash'}, 'yours': true, 'approver': 'Mrs Bello', 'requested_at': '2026-12-06T09:12:00Z'}]});
      }
      return await resultsServer(req) ?? await schoolServer(req);
    });
    auth.me = Me.fromJson({...auth.me!.toJson(), 'schools': true, 'permissions': const ['school.read', 'school.manage', 'school.results.approve']});
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: home(auth)));
    await _go(t);
    await t.pump(const Duration(seconds: 1));
    return sent;
  }

  testWidgets('voice answers open the school’s pages: Debtors on a class, a student, Payments, Results to check', (t) async {
    Map<String, dynamic> asked(String see, String query, List<String> lines) => cmd('v1', 'answered', extra: {
      'words': 'who still owes in JSS2', 'answer': {'figure': '₦1,240,000', 'lines': lines, 'see': see, 'see_query': query},
    });
    final sent = await openVoice(t, (a) => VoiceCommandPage(auth: a, command: VoiceCommand(asked('school_debtors', 'class=c2', ['owed in JSS 2 by 9 students · 4 overdue', 'See all 9 in Debtors'])), now: () => _now));
    expect(find.text('See all 9 in Debtors'), findsOneWidget, reason: 'its line is its button');
    await t.tap(find.text('See all 9 in Debtors'));
    await _go(t);
    expect(find.byType(DebtorsPage), findsOneWidget);
    expect(sent.where((s) => s.path.startsWith('/v1/schools/debtors') && s.path.contains('class=c2')), isNotEmpty, reason: 'filtered by the class');

    for (final (see, query, page) in [
      ('school_students', 'class=c2', StudentsPage),
      ('school_clearance', 'class=c2', ClearancePage),
      ('school_student', 'id=S1', StudentPage),
      ('school_payments', '', PaymentsPage),
      ('school_results', 'tab=to_check', ResultsPage),
      ('school_results', 'class=c1&term=t1', ClassResultsPage),
    ]) {
      await t.pumpWidget(const SizedBox());
      await openVoice(t, (a) => VoiceCommandPage(auth: a, command: VoiceCommand(asked(see, query, const ['2 classes to check first'])), now: () => _now));
      await t.tap(find.byType(TkCta));
      await _go(t);
      expect(find.byType(page), findsOneWidget, reason: '$see $query');
    }
    await t.pump(const Duration(seconds: 6));
  });

  // V4-2: a level's debtors, every arm of it.
  testWidgets('a voice answer on a level opens Debtors filtered by the level', (t) async {
    final sent = await openVoice(t, (a) => VoiceCommandPage(auth: a, command: VoiceCommand(cmd('v1', 'answered', extra: {
      'words': 'who still owes in JSS 2', 'answer': {'figure': '₦1,240,000', 'lines': ['owed in JSS 2 by 9 students', 'See all 9 in Debtors'], 'see': 'school_debtors', 'see_query': 'level=JSS 2'},
    })), now: () => _now));
    await t.tap(find.text('See all 9 in Debtors'));
    await _go(t);
    expect(find.byType(DebtorsPage), findsOneWidget);
    final asked = sent.where((s) => s.path.startsWith('/v1/schools/debtors')).toList();
    expect(asked, isNotEmpty);
    expect(Uri.parse(asked.first.path).queryParameters['level'], 'JSS 2');
    expect(Uri.parse(asked.first.path).queryParameters.containsKey('class'), isFalse);
    expect(find.text('JSS 2'), findsWidgets, reason: 'the level’s pill, chosen');
    await looks(t, 'debtors-level');
    await t.pump(const Duration(seconds: 6));
  });

  // V4 gap 7: the class the head's words opened says what was said.
  testWidgets('the class opened by the head’s words: You said “…” over it', (t) async {
    await openVoice(t, (a) => VoiceCommandPage(auth: a, command: VoiceCommand(cmd('v1', 'answered', extra: {
      'words': 'approve JSS 1 results', 'answer': {'figure': '', 'lines': ['Here is JSS 1A to check'], 'see': 'school_results', 'see_query': 'class=c1&term=t1'},
    })), now: () => _now));
    await t.tap(find.byType(TkCta));
    await _go(t);
    expect(find.byType(ClassResultsPage), findsOneWidget);
    expect(find.text('You said “approve JSS 1 results”'), findsOneWidget);
    await looks(t, 'class-you-said');
    await t.pump(const Duration(seconds: 6));
  });

  testWidgets('a reminder said by voice is held as drawn: to the guardian, the children, the message, Send', (t) async {
    final sent = await openVoice(t, (a) => VoiceCommandPage(auth: a, command: VoiceCommand(reminder), now: () => _now), commands: [reminder]);
    expect(find.text('Reminder'), findsOneWidget);
    expect(find.textContaining(RegExp(r'^.+, \d\d:12')), findsOneWidget, reason: 'when it was said');
    expect(find.text('To the Okafors'), findsOneWidget);
    expect(find.text('Mrs Okafor'), findsOneWidget);
    expect(find.text('By WhatsApp · the family’s guardian'), findsOneWidget);
    expect(find.text('2 children'), findsOneWidget);
    expect(find.text('Tolu, JSS 2A · Dayo, JSS 2B'), findsOneWidget);
    expect(find.text('₦184,500'), findsOneWidget);
    expect(find.textContaining('Good morning. This is Bright Future School.'), findsOneWidget);
    expect(find.text('Don’t send'), findsOneWidget);
    expect(find.text('Change what I heard'), findsOneWidget);
    await looks(t, 'voice-school-reminder');
    await expectPressable(t);
    await t.tap(find.text('Send'));
    await _go(t);
    expect(sent.where((s) => s.method == 'POST' && s.path == '/v1/voice/commands/v2/send'), hasLength(1));
    await t.pump(const Duration(seconds: 6));
  });

  testWidgets('a reminder to several families says how many, never only the first one’s guardian', (t) async {
    final many = Map<String, dynamic>.of(reminder);
    many['reminder'] = {
      'to': 'the whole school', 'guardian': {'name': 'Mrs Okafor', 'via': 'WhatsApp'}, 'families': 3, 'owed_kobo': 120000000,
      'students': [for (var i = 1; i <= 8; i++) {'name': 'Student$i Obi', 'class': 'JSS 2A'}], 'message': 'Good morning.',
    };
    await openVoice(t, (a) => VoiceCommandPage(auth: a, command: VoiceCommand(many), now: () => _now), commands: [many]);
    expect(find.text('3 families'), findsOneWidget);
    expect(find.text('To the whole school · each gets its own message'), findsOneWidget);
    expect(find.textContaining('the family’s guardian'), findsNothing);
    expect(find.text('What it says to Mrs Okafor'), findsOneWidget);
    expect(find.text('8 children'), findsOneWidget);
    expect(find.textContaining('and 2 more'), findsOneWidget);
    expect(find.textContaining('Student7'), findsNothing);
    await t.pump(const Duration(seconds: 6));
  });

  testWidgets('School’s Needs you: cash waiting for a second person, a reminder not sent', (t) async {
    await openVoice(t, (a) => SchoolTab(auth: a), commands: [reminder]);
    expect(find.text('Needs you'), findsOneWidget);
    expect(find.text('1 cash payment waiting'), findsOneWidget);
    expect(find.text('Ada Obi, ₦120,000 · Mrs Bello approves'), findsOneWidget);
    expect(find.text('1 reminder not sent'), findsOneWidget);
    expect(find.text('The Okafors · 2 children'), findsOneWidget);
    await snap(t, 'school-needs-you');
    await t.tap(find.text('1 reminder not sent'));
    await _go(t);
    expect(find.text('To the Okafors'), findsOneWidget, reason: 'opens to Send');
    await t.pump(const Duration(seconds: 6));
  });

  testWidgets('several reminders not sent: a list, each opening to Send', (t) async {
    final two = {...reminder, 'id': 'v3'};
    await openVoice(t, (a) => SchoolTab(auth: a), commands: [reminder, two]);
    await t.tap(find.text('2 reminders not sent'));
    await _go(t);
    expect(find.text('Reminders not sent'), findsOneWidget);
    await looks(t, 'voice-school-reminders');
    await t.tap(find.text('To the Okafors').first);
    await _go(t);
    expect(find.text('Send'), findsOneWidget);
    await t.pump(const Duration(seconds: 6));
  });

  testWidgets('Names I listen for, for a school: its words sent, students’ names never', (t) async {
    await openVoice(
      t,
      (a) => VoiceNamesPage(auth: a),
      names: {
        'products': <String>[], 'products_count': 0, 'people': <String>[], 'people_count': 0,
        'school_words': ['CA1', 'CA2', 'CA3', 'Exam', 'JSS 1A', 'JSS 2B', 'SS 1 Science', 'school fees', 'bus fees', for (var i = 0; i < 12; i++) 'Class $i'],
        'students_never_sent': true,
      },
    );
    expect(find.text('School words'), findsOneWidget);
    expect(find.text('Sent with each voice note.'), findsOneWidget);
    expect(find.text('SS 1 Science'), findsOneWidget);
    expect(find.text('+12'), findsOneWidget);
    expect(find.text('Students’ and families’ names'), findsOneWidget);
    expect(find.text('No list of them is sent'), findsOneWidget);
    expect(find.text('One I can’t place is asked'), findsOneWidget);
    expect(find.text('Over the column’s top mark is asked'), findsOneWidget);
    expect(find.text('Customers’ and suppliers’ names'), findsNothing);
    await looks(t, 'voice-school-names');
    await expectPressable(t);
  });

  testWidgets('the microphone on School, and on a teacher’s Results tab: said there, where is school', (t) async {
    Future<void> openApp(List<String> perms, {bool teaches = false}) async {
      t.view.physicalSize = const Size(390, 844);
      t.view.devicePixelRatio = 1;
      addTearDown(t.view.reset);
      final auth = Fixture('chats').auth(also: (req) async {
        if (req.url.path == '/v1/voice/settings') return _j({'on': true, 'available': true});
        return await resultsServer(req) ?? await schoolServer(req);
      });
      auth.me = Me.fromJson({...auth.me!.toJson(), 'schools': true, 'teaches': teaches, 'permissions': perms});
      final prefs = await t.runAsync(() async {
        final p = Prefs(MemoryKeyStore());
        await p.load();
        return p;
      });
      await t.pumpWidget(TaskiemApp(auth: auth, unlocker: FakeUnlocker(), prefs: prefs));
      await _go(t, 10);
    }

    await openApp(const ['school.read', 'school.manage']);
    await t.tap(find.text('School').last);
    await _go(t);
    expect(find.byType(SchoolTab), findsOneWidget);
    expect(t.widget<VoiceMicButton>(find.byType(VoiceMicButton)).where(), 'school');
    await t.pumpWidget(const SizedBox());
    await _go(t);

    await openApp(const [], teaches: true);
    await t.tap(find.text('Results').last);
    await _go(t);
    expect(find.byType(ResultsPage), findsOneWidget);
    expect(t.widget<VoiceMicButton>(find.byType(VoiceMicButton)).where(), 'school');
    await t.pumpWidget(const SizedBox());
    await _go(t);
  });
}
