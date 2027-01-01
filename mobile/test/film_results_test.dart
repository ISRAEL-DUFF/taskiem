// The app's screens in "Results night" (video/ads/taskiem-results): JSS 2A of
// Bright Hill Academy, First term 2026/2027, the same figures from screen to
// screen, worked out by the app's own sums (figures/class_test.go.txt there).
//
//   read      Miss Ife's Mathematics, the exam read aloud at the speed of her
//             own recording (audio/miss-ife.mp3), one score over 70 asked
//             about, 47 typed, Submit
//   head      the head's check: the class worked out, what stands out, a
//             comment for Tobi, Approve, Publish
//
// Set up as the tests of each screen do. Skipped unless VIDEO_DIR is set:
//
//   TZ=Africa/Lagos VIDEO_RATIO=3 VIDEO_DIR=$W/films flutter test test/film_results_test.dart

import 'dart:async';
import 'dart:convert';
import 'dart:io';
import 'dart:math';

import 'package:flutter/foundation.dart';
import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:taskiem/api/api.g.dart' show Me;
import 'package:taskiem/main.dart';
import 'package:taskiem/school/results_pages.dart';
import 'package:taskiem/theme/theme.dart';
import 'package:taskiem/voice/voice_mic.dart' show VoiceRecorder;

import 'film.dart';
import 'support.dart';

const _long = Timeout(Duration(minutes: 25));
const _r = '/v1/schools/results';
const _c = '$_r/terms/t1/classes/c7';

http.Response _ok(Object? b, [int status = 200]) => http.Response.bytes(utf8.encode(jsonEncode(b)), status, headers: {'content-type': 'application/json; charset=utf-8'});

Map<String, dynamic> _figures(String name) => (jsonDecode(File('../video/ads/taskiem-results/figures/$name.json').readAsStringSync()) as Map).cast<String, dynamic>();

const _term = {'id': 't1', 'name': 'First term', 'session_id': 's', 'session': '2026/2027', 'current': true};
const _teachers = {
  'Agricultural Science': 'Mr Danjuma', 'Basic Science': 'Mrs Eze', 'Basic Technology': 'Mr Bassey', 'Civic Education': 'Mrs Lawal', 'Computer Studies': 'Mr Okoro',
  'English Language': 'Mr Coker', 'Home Economics': 'Mrs Peters', 'Mathematics': 'Miss Ife', 'Social Studies': 'Mrs Lawal',
};
const _on = {
  'Agricultural Science': '2026-12-08T10:00:00Z', 'Basic Science': '2026-12-09T09:12:00Z', 'Basic Technology': '2026-12-08T12:00:00Z', 'Civic Education': '2026-12-07T10:00:00Z',
  'Computer Studies': '2026-12-08T15:00:00Z', 'English Language': '2026-12-09T08:40:00Z', 'Home Economics': '2026-12-07T13:00:00Z', 'Mathematics': '2026-12-09T22:21:00Z', 'Social Studies': '2026-12-07T10:20:00Z',
};

/// Her own voice, as said in audio/miss-ife.mp3: seconds, start and end.
const _said = [
  (.21, 1.47), (1.67, 2.67), (3.83, 4.92), (5.26, 6.22), (7.14, 8.12), (8.48, 9.31), (10.18, 11.16), (11.47, 12.36), (13.22, 14.26), (14.56, 15.48),
  (16.34, 17.31), (17.62, 18.47), (19.30, 20.14), (20.44, 21.24), (22.06, 23.20), (23.47, 24.33), (25.15, 26.28), (26.54, 27.20), (27.99, 28.40),
];

const _ones = ['', 'one', 'two', 'three', 'four', 'five', 'six', 'seven', 'eight', 'nine'];
const _tens = ['', '', 'twenty', 'thirty', 'forty', 'fifty', 'sixty', 'seventy'];
String _words(int n) => n % 10 == 0 ? _tens[n ~/ 10] : '${_tens[n ~/ 10]}-${_ones[n % 10]}';

class _Mic implements VoiceRecorder {
  final levels = StreamController<double>.broadcast();
  @override
  Future<bool> start() async => true;
  @override
  Stream<void> get interrupted => const Stream.empty();
  @override
  Stream<double> get level => levels.stream;
  @override
  Future<Uint8List?> stop({required bool keep}) async => keep ? Uint8List.fromList(List.filled(64, 1)) : null;
  @override
  void dispose() => unawaited(levels.close());
}

/// The readings half of the server, for her exam.
class _School {
  final Map<String, dynamic> before = _figures('maths-before'), after = _figures('maths-after');
  late final List<Map<String, dynamic>> register = [
    for (final s in after['students'] as List) (s as Map).cast<String, dynamic>(),
  ]..sort((a, b) => '${a['name']}'.compareTo('${b['name']}'));
  int exam(Map<String, dynamic> s) => (((s['subjects'] as List).first as Map)['scores'] as List)[3] as int;

  /// How far down the register each part went.
  final ends = <int>[];
  int heard = 0;
  int next = 0; // where the next part gets to
  bool settled = false, submitted = false;

  Map<String, dynamic> reading() => {
    'id': 'r1', 'term_id': 't1', 'term': 'First term 2026/2027', 'class_id': 'c7', 'class': 'JSS 2A', 'subject_id': 'm', 'subject': 'Mathematics',
    'assessment': 'Exam', 'max': 70, 'state': submitted ? 'submitted' : 'draft', 'saved_at': '2026-12-09T22:19:00Z', 'submitted_at': submitted ? '2026-12-09T22:21:00Z' : null,
    'upload_id': submitted ? 'u2' : null, 'by': {'id': 'u', 'name': 'Miss Ife'}, 'seconds': ends.length * 10,
    'parts': [for (final (i, _) in ends.indexed) {'seq': i + 1, 'seconds': 10, 'heard': ''}],
    'rows': [
      for (final (i, s) in register.indexed)
        {
          'student_id': s['student_id'], 'name': s['name'], 'absent': false,
          'value': i >= heard ? null : (s['name'] == 'Chidi Okafor' && !settled ? 74 : exam(s)),
          'heard': i >= heard ? '' : (s['name'] == 'Chidi Okafor' ? 'seventy-four' : _words(exam(s))),
          'doubt': i < heard && s['name'] == 'Chidi Okafor' && !settled,
        },
    ],
    'next_student_id': heard < register.length ? register[heard]['student_id'] : null,
    'doubts': [
      if (heard > 4 && !settled)
        {
          'id': 'max-chidi', 'kind': 'over_max', 'student_id': register[4]['student_id'], 'title': 'Chidi Okafor: 74?', 'sub': 'Exam is out of 70 · heard “seventy-four”',
          'choices': [{'label': '7.4', 'value': '7.4'}, {'label': '70', 'value': '70'}],
        },
    ],
    'can_submit': settled && !submitted, 'scores': heard,
  };

  Map<String, dynamic> klass() {
    Map<String, dynamic> a(String name, int max, bool inn, String at, String from) =>
        {'name': name, 'max': max, 'in': inn ? 40 : 0, 'of': 40, 'from': inn ? from : '', 'at': inn ? at : null, 'reading_id': null};
    return {
      'term': _term, 'class_id': 'c7', 'class': 'JSS 2A', 'students': 40, 'in': submitted ? 9 : 8, 'state': 'collecting', 'view': 'subjects', 'approval': null,
      'may_upload_class': false, 'may_edit_records': false, 'records': null, 'corrections': <Object>[], 'may_correct': false, 'may_head': false, 'may_approve': false, 'approve_blocked': '', 'may_publish': false,
      'subjects': [
        {
          'subject_id': 'm', 'name': 'Mathematics', 'teacher': {'user_id': 'u', 'name': 'Miss Ife'}, 'in': submitted, 'by': submitted ? 'Miss Ife' : '', 'at': submitted ? _on['Mathematics'] : null, 'in_class_sheet': false, 'may_upload': true,
          'assessments': [
            a('CA1', 10, true, '2026-10-09T15:00:00Z', 'voice'), a('CA2', 10, true, '2026-11-06T15:00:00Z', 'voice'), a('CA3', 10, true, '2026-11-27T15:00:00Z', 'voice'),
            a('Exam', 70, submitted, '2026-12-09T22:21:00Z', 'voice'),
          ],
        },
      ],
      'uploads': [
        if (submitted)
          {'id': 'u2', 'subject': 'Mathematics', 'subjects': ['Mathematics'], 'file_name': 'Exam, read aloud', 'by': 'Miss Ife', 'at': '2026-12-09T22:21:00Z', 'students': 40, 'changes': <Object>[], 'kind': 'voice', 'reading_id': 'r1',
            'seconds': 134, 'note': '', 'student': '', 'playable': true, 'can_undo': true},
      ],
      'results': submitted ? after : before,
    };
  }

  Future<http.Response?> answer(http.Request req) async {
    final p = req.url.path, m = req.method;
    if (p == _c && m == 'GET') return _ok(klass());
    if (p == '$_c/readings' && m == 'POST') return _ok(reading());
    if (p == '$_r/readings/r1' && m == 'GET') return _ok(reading());
    if (p == '$_r/readings/r1/parts' && m == 'POST') {
      final next = this.next;
      await Future<void>.delayed(const Duration(milliseconds: 600));
      heard = next;
      ends.add(next);
      return _ok(reading());
    }
    if (p == '$_r/readings/r1/doubts/max-chidi') {
      expect((jsonDecode(req.body) as Map)['value'], '47');
      settled = true;
      return _ok(reading());
    }
    if (p == '$_r/readings/r1/submit') {
      submitted = true;
      return _ok(reading());
    }
    return null;
  }
}

Future<void> _show(WidgetTester t, Widget home) async {
  t.view.physicalSize = const Size(390, 844);
  t.view.devicePixelRatio = 1;
  addTearDown(t.view.reset);
  await t.pumpWidget(const SizedBox());
  await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: home));
  for (var i = 0; i < 8; i++) {
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 40)));
    await t.pump(const Duration(milliseconds: 50));
  }
  await t.pump(const Duration(milliseconds: 600));
}

void main() {
  setUpAll(loadFonts);

  testWidgets('film: results read', (t) async {
    final s = _School();
    expect(s.register[4]['name'], 'Chidi Okafor');
    expect(s.register.last['name'], 'Zainab Yusuf');
    final mics = <_Mic>[];
    final auth = Fixture('chats').auth(also: s.answer);
    auth.me = Me.fromJson({...auth.me!.toJson(), 'schools': true, 'teaches': true, 'permissions': const <String>[]});
    await _show(t, ClassResultsPage(auth: auth, term: 't1', cls: 'c7', title: 'JSS 2A', now: () => DateTime.utc(2026, 12, 9, 22, 19), recorder: () {
      final m = _Mic();
      mics.add(m);
      return m;
    }));
    final f = Film.start(t, 'results-read');
    await f.settle();
    final rng = Random(4);
    // [seconds] of her recording from [from]: the sound as she says it.
    Future<void> speak(double from, double to) async {
      for (var x = from; x < to - .001; x += 1 / fps) {
        final on = _said.any((w) => x >= w.$1 && x < w.$2);
        if (((x - from) * fps).round().isEven) mics.last.levels.add(on ? .42 + rng.nextDouble() * .5 : .03 + rng.nextDouble() * .05);
        await f.play(1 / fps);
      }
    }

    final list = find.byType(Scrollable).first;
    f.say('subject');
    await f.play(1.4);
    await f.tap(find.text('Read Exam aloud'));
    f.say('open');
    await f.play(1.1);
    expect(find.text('Exam · Mathematics'), findsOneWidget);
    expect(find.text('JSS 2A · out of 70 · listening'), findsOneWidget);
    // Three names to a part, as her pauses fall.
    s.next = 3;
    f.say('voice');
    await speak(.21, 11.6);
    expect(s.heard, 3);
    expect(find.text('Heard “sixty-one”'), findsOneWidget);
    s.next = 6;
    await speak(11.6, 16.0);
    await speak(16.0, 20.6);
    expect(s.heard, 6);
    // The rest of the class, far quicker than she reads it.
    f.say('fast');
    var after = 0;
    for (var i = 0; after < 10; i++) {
      s.next = min(38, s.heard + 3);
      final k = s.heard == 38 ? 1 : 4;
      if (s.heard == 38) after++;
      for (var j = 0; j < k; j++) {
        mics.last.levels.add((i * 4 + j) % 13 < 9 ? .42 + rng.nextDouble() * .5 : .03);
        await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 1)));
        await t.pump(const Duration(milliseconds: 220));
      }
      if (i > 4 && (i.isEven || s.heard == 38)) await t.drag(list, Offset(0, s.heard == 38 ? -84 : -52), warnIfMissed: false);
      await f.play(1 / fps);
    }
    s.next = 40;
    f.say('last');
    // Zainab's score ends the part: Tobi's and hers come in as she says "Done".
    await speak(21.4, 27.2);
    expect(s.heard, 38);
    await speak(27.2, 29.5);
    expect(s.heard, 40);
    expect(find.text('Heard “fifty-eight”'), findsOneWidget);
    await f.tap(find.bySemanticsLabel('Done'));
    f.say('check');
    await f.play(.2);
    await f.settle();
    await f.play(3.2);
    expect(find.text('Chidi Okafor: 74?'), findsOneWidget);
    expect(find.text('Settle 1 to submit'), findsOneWidget);
    await f.tap(find.text('Type it'));
    f.say('type');
    await f.keyboard(true);
    await f.play(1.0);
    await f.type(find.byType(EditableText).first, '47', perKey: .4);
    await f.play(1.0);
    await f.tap(find.text('Save'));
    f.say('settled');
    await f.settle();
    await f.play(2.2);
    await f.tap(find.text('Submit 40 scores'));
    f.say('submitted');
    await f.play(.2);
    await f.settle();
    expect(find.text('Exam in: 40 scores, read aloud'), findsOneWidget);
    await f.play(4);
    await f.finish();
    await t.pump(const Duration(seconds: 11));
  }, skip: !filming, timeout: _long);

  testWidgets('film: results head', (t) async {
    final results = _figures('class');
    final students = [for (final s in results['students'] as List) (s as Map).cast<String, dynamic>()];
    var state = 'ready';
    var tobi = '';
    Map<String, dynamic>? approval() => state == 'ready'
        ? null
        : {'state': state, 'approved_by': 'Mrs Fashola', 'approved_at': '2026-12-11T13:40:00Z', 'published_by': state == 'published' ? 'Mrs Fashola' : '', 'published_at': state == 'published' ? '2026-12-11T14:05:00Z' : null, 'sent_back_by': '', 'sent_back_at': null, 'sent_back_reason': ''};
    String template(num a) => a >= 70 ? 'An excellent term. Keep it up.' : (a >= 60 ? 'A very good term. Well done.' : (a >= 50 ? 'A good term. Aim higher.' : 'A fair term. More effort next term.'));
    Map<String, dynamic> klass() => {
      'term': _term, 'class_id': 'c7', 'class': 'JSS 2A', 'students': 40, 'in': 9, 'state': state, 'view': 'class', 'approval': approval(),
      'may_upload_class': true, 'may_edit_records': state == 'ready', 'records': {'students': 40, 'days': 40, 'comments': 40, 'ratings': 40, 'done': 40, 'traits': 4, 'head': tobi.isEmpty ? 2 : 3},
      'corrections': <Object>[], 'may_correct': false, 'may_head': state == 'ready', 'may_approve': state == 'ready', 'approve_blocked': '', 'may_publish': state == 'approved',
      if (state == 'approved') 'families_plan': {'withhold': true, 'get': 40, 'held': 0, 'nobody': 0, 'nobody_names': <String>[]},
      'subjects': [
        for (final (i, e) in _teachers.entries.indexed)
          {'subject_id': ((results['subjects'] as List)[i] as Map)['subject_id'], 'name': e.key, 'teacher': {'user_id': 'u$i', 'name': e.value}, 'in': true, 'by': e.value, 'at': _on[e.key], 'in_class_sheet': false, 'may_upload': state == 'ready'},
      ],
      'uploads': <Object>[], 'results': results,
    };
    Map<String, dynamic> row(String id, String name, String st, int n, {int inn = 9, List<String> waiting = const []}) =>
        {'class_id': id, 'class': name, 'students': n, 'subjects': 9, 'in': inn, 'waiting': waiting, 'yours': <String>[], 'state': st, 'approval': null, 'corrections': 0};
    final auth = Fixture('chats').auth(also: (req) async {
      final p = req.url.path, m = req.method;
      if (!p.startsWith(_r)) return null;
      if (m == 'PUT' && p == '$_c/head-comments') {
        tobi = '${(((jsonDecode(req.body) as Map)['students'] as List).single as Map)['comment']}';
        return _ok({});
      }
      if (m == 'POST' && p == '$_c/approve') {
        state = 'approved';
        return _ok(klass());
      }
      if (m == 'POST' && p == '$_r/terms/t1/publish') {
        state = 'published';
        return _ok({});
      }
      if (p == _c) return _ok(klass());
      if (p == '$_c/records') {
        return _ok({
          'term': _term, 'class_id': 'c7', 'class': 'JSS 2A', 'class_teacher': 'Miss Ife', 'traits': ['Punctuality', 'Neatness', 'Honesty', 'Teamwork'], 'days_open': 62, 'may_edit': true, 'may_head': true, 'state': state,
          'filled': klass()['records'], 'templates': <Object>[],
          'students': [
            for (final s in students)
              {
                'student_id': s['student_id'], 'name': s['name'], 'admission_number': s['admission_number'], 'average': s['average'], 'position': s['position'], 'days_present': 60,
                'comment': s['name'] == 'Tobi Adeyemi' ? 'Tobi works hard and asks good questions.' : 'A pleasure to teach.', 'ratings': {'Punctuality': 5}, 'done': true,
                'head_comment': s['name'] == 'Zainab Yusuf' ? 'First in class. We are proud of you, Zainab.' : (s['name'] == 'Bisi Alade' ? 'A splendid term, Bisi.' : (s['name'] == 'Tobi Adeyemi' ? tobi : '')),
                'head_template': template(s['average'] as num),
              },
          ],
        });
      }
      if (p == '$_r/classes') {
        return _ok({
          'term': _term, 'terms': [_term], 'approved': state == 'approved' ? 1 : 0, 'may_publish': true,
          'classes': [row('c5', 'JSS 1A', 'published', 38), row('c6', 'JSS 1B', 'published', 36), row('c7', 'JSS 2A', state, 40), row('c8', 'JSS 2B', 'published', 39), row('c9', 'JSS 3A', 'collecting', 37, inn: 8, waiting: ['Basic Technology'])],
        });
      }
      return null;
    });
    auth.me = Me.fromJson({...auth.me!.toJson(), 'schools': true, 'permissions': ['school.read', 'school.manage', 'school.results.manage', 'school.results.approve']});
    await _show(t, ResultsPage(auth: auth));
    final f = Film.start(t, 'results-head');
    await f.settle();
    // The page's own list (a search box scrolls too, sideways).
    Finder at() => find.byWidgetPredicate((w) => w is Scrollable && w.axisDirection == AxisDirection.down && w.restorationId == null && w.controller?.debugLabel != 'field').hitTestable();

    f.say('classes');
    await f.play(1.6);
    await f.tap(find.text('JSS 2A').first);
    await f.play(.1);
    await f.settle();
    f.say('class');
    await f.play(2.6);
    expect(find.text('What stands out'), findsOneWidget);
    f.say('stands');
    await f.drag(at().first, const Offset(0, -330), seconds: .8);
    await f.play(4.5);
    f.say('students');
    await f.drag(at().first, const Offset(0, -250), seconds: .7);
    await f.play(3);
    // Forty students down to the foot of the page: not in the film.
    f.say('cut');
    for (var i = 0; i < 40 && find.text('Write').hitTestable().evaluate().isEmpty; i++) {
      await t.drag(at().first, const Offset(0, -400), warnIfMissed: false);
      await f.settle(1);
    }
    f.say('foot');
    await f.play(1.4);
    await f.tap(find.text('Write'));
    await f.play(.1);
    await f.settle();
    f.say('comments');
    await f.play(1.4);
    expect(find.text('Tobi Adeyemi'), findsOneWidget);
    await f.tap(find.byType(EditableText).last);
    await f.keyboard(true, kind: 'text');
    await f.play(.3);
    f.say('writes');
    await f.type(find.byType(EditableText).last, 'Well done, Tobi. Your Mathematics is a joy to see.', perKey: .067);
    await f.play(1.8);
    f.say('saves');
    await f.tap(find.text('Save 1 change'));
    await f.play(.1);
    await f.settle();
    await f.play(1);
    expect(tobi, startsWith('Well done, Tobi'));
    f.say('approve');
    await f.tap(find.text('Approve').last);
    await f.play(2.4);
    expect(find.text('Approve JSS 2A?'), findsOneWidget);
    await f.tap(find.text('Approve').last);
    f.say('approved');
    await f.play(.1);
    await f.settle();
    await f.play(2.2);
    await f.tap(find.bySemanticsLabel(RegExp('^Back')).last);
    await f.play(.1);
    await f.settle();
    f.say('publish');
    await f.play(1.4);
    await f.tap(find.text('Publish 1 approved class'));
    await f.play(1.6);
    await f.tap(find.text('Publish').last);
    f.say('published');
    await f.play(.1);
    await f.settle();
    await f.play(3);
    expect(state, 'published');
    await f.finish();
    await t.pump(const Duration(seconds: 11));
  }, skip: !filming, timeout: _long);
}
