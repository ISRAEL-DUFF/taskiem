// School results in the open look (docs/spec/mobile-app-look.md, "The
// school"): the set-up, its lists and sheets, each looked at
// and doing what it did.

import 'dart:convert';

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:taskiem/api/api.g.dart' show Me;
import 'package:taskiem/chat/chats.dart';
import 'package:taskiem/main.dart';
import 'package:taskiem/school/results_setup.dart';
import 'package:taskiem/school/results_words.dart';
import 'package:taskiem/theme/theme.dart';

import 'looks.dart';
import 'results_fixture.dart';
import 'support.dart';

typedef _Sent = ({String method, String path, Object? body});

const _all = ['school.read', 'school.manage', 'school.approve', 'school.results.manage', 'school.results.approve'];

void main() {
  setUpAll(loadFonts);

  Future<List<_Sent>> open(WidgetTester t, Widget Function(ChatsData c) home, {double height = 844}) async {
    t.view.physicalSize = Size(390, height);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
    final f = Fixture('chats');
    final sent = <_Sent>[];
    final auth = f.auth(also: (req) async {
      if (req.method != 'GET') sent.add((method: req.method, path: req.url.path, body: req.body.isEmpty ? null : jsonDecode(req.body)));
      return resultsServer(req);
    });
    auth.me = Me.fromJson({...auth.me!.toJson(), 'schools': true, 'permissions': _all});
    final chats = ChatsData(auth, now: () => f.at);
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: home(chats)));
    await _settle(t);
    return sent;
  }

  Future<void> tap(WidgetTester t, Finder f) async {
    await t.ensureVisible(f.first);
    await t.pump();
    await t.tap(f.first);
    await _settle(t);
  }

  test('grades typed by where each starts: the highest first, each up to the one above', () {
    final rows = scaleWhole([{'grade': 'C', 'from': '40'}, {'grade': 'A', 'from': '70'}, {'grade': 'F', 'from': '0'}]);
    expect([for (final r in rows) '${r['grade']} ${r['from']}-${r['to']}'], ['A 70-100', 'C 40-69', 'F 0-39']);
    expect(scaleProblem(rows, '40'), '');
    expect(scaleProblem(scaleWhole([{'grade': 'A', 'from': '70'}, {'grade': 'F', 'from': '10'}]), '40'), 'Totals 0 to 9 have no grade.');
    expect(scaleProblem(scaleWhole([{'grade': 'A', 'from': '70'}, {'grade': 'B', 'from': '70'}, {'grade': 'F', 'from': '0'}]), '40'), isNotEmpty, reason: 'two starting at one mark');
    expect(scaleProblem(scaleWhole([{'grade': 'A', 'from': '70'}, {'grade': 'B', 'from': ''}]), '40'), isNotEmpty);
  });

  testWidgets('the hold turned off: the families it messages said first, sent only once agreed', (t) async {
    final sent = await open(t, (c) => ResultsSetupPage(auth: c.auth));
    final hold = find.bySemanticsLabel('Hold results until fees are cleared');
    await tap(t, hold);
    expect(find.text('2 families are sent 3 held results at once, whatever they owe. 1 family can’t be reached. This can’t be undone.'), findsOneWidget);
    await tap(t, find.text('Keep holding'));
    expect(sent, isEmpty);
    await tap(t, hold);
    await tap(t, find.text('Send them'));
    expect((sent.single.body! as Map)['withhold'], isFalse);
    await t.pump(const Duration(seconds: 6));
  });

  testWidgets('assessments: one added, what they add up to said, saved whole', (t) async {
    final sent = await open(t, (c) => ResultsSetupPage(auth: c.auth));
    await tap(t, find.bySemanticsLabel('Change the assessments'));
    expect(find.text('They add up to 100'), findsOneWidget);
    await t.enterText(find.byType(EditableText).last, '60');
    await t.pump();
    FocusManager.instance.primaryFocus?.unfocus();
    await looks(t, 'results-setup-assessments');
    expect(find.text('The assessments add up to 90'), findsOneWidget);
    expect(find.text('The last one, Exam, is the exam: blank, the student is absent. Any other blank score counts as 0.'), findsOneWidget);
    await tap(t, find.text('Save the assessments'));
    expect(sent, isEmpty, reason: 'Save waits for 100');
    await tap(t, find.text('Add an assessment'));
    // Before the exam: the last one stays the exam, and it is said.
    await t.enterText(find.byType(EditableText).at(6), 'Project');
    await t.enterText(find.byType(EditableText).at(7), '10');
    await t.pump();
    await tap(t, find.text('Save the assessments'));
    final body = sent.single.body! as Map;
    expect(body['assessments'], [{'name': 'CA1', 'max': 10}, {'name': 'CA2', 'max': 10}, {'name': 'CA3', 'max': 10}, {'name': 'Project', 'max': 10}, {'name': 'Exam', 'max': 60}]);
    await t.pump(const Duration(seconds: 6));
  });

  testWidgets('scores are in: what this term uses, and the new set-up for it too, asked first', (t) async {
    setupInUse = {
      'term_id': 't1', 'term': 'First term', 'may_use': true, 'why': '',
      'differs': [
        {'what': 'Pass mark', 'term': '40', 'now': '50', 'keeps': false},
        {'what': 'Assessments', 'term': 'CA 30, Exam 70', 'now': 'CA 40, Exam 60', 'keeps': true},
      ],
    };
    addTearDown(() => setupInUse = null);
    final sent = await open(t, (c) => ResultsSetupPage(auth: c.auth));
    expect(find.text('What First term uses'), findsOneWidget);
    expect(find.text('40. From next term: 50'), findsOneWidget);
    await looks(t, 'results-setup-this-term');
    await tap(t, find.bySemanticsLabel('Use the new set-up for this term too'));
    expect(find.text('Pass mark: 40, becomes 50. Assessments stay as they are, as scores are in for them. Every class’s totals, grades and positions for the term are worked out again. No family is told.'), findsOneWidget);
    expect(sent, isEmpty);
    await tap(t, find.text('Use it this term'));
    expect(sent.single.path, '/v1/schools/results/setup/this-term');
    expect(find.text('What First term uses'), findsNothing);
    await t.pump(const Duration(seconds: 6));
  });

  testWidgets('a new session: every class with nothing set starts from the last one, asked first', (t) async {
    lastSession = {'session': '2026/2027', 'from': '2025/2026', 'classes': 3};
    addTearDown(() => lastSession = null);
    final sent = await open(t, (c) => ResultsSetupPage(auth: c.auth));
    await tap(t, find.text('Start from 2025/2026'));
    expect(find.text('3 classes with no subjects yet for 2026/2027 take the subjects, teachers and class teacher they had in 2025/2026. Each teacher is told in the app. You can change any class after.'), findsOneWidget);
    expect(sent, isEmpty);
    await tap(t, find.text('Start from last session'));
    expect(sent.single.path, '/v1/schools/results/subjects/from-last-session');
    expect(find.text('Start from 2025/2026'), findsNothing);
    await t.pump(const Duration(seconds: 6));
  });

  testWidgets('grades: only where each starts is typed; one removed, the rest run up to it', (t) async {
    final sent = await open(t, (c) => ResultsSetupPage(auth: c.auth));
    await tap(t, find.bySemanticsLabel('Change the grades'));
    await looks(t, 'results-setup-grades');
    expect(find.text('0 to 100 is covered'), findsOneWidget);
    await tap(t, find.bySemanticsLabel('Remove C'));
    await tap(t, find.text('Save the grades'));
    final body = sent.single.body! as Map;
    expect(body['scale'], [{'grade': 'A', 'word': 'Excellent', 'from': 70, 'to': 100}, {'grade': 'F', 'word': 'Fail', 'from': 0, 'to': 69}]);
    expect(body['pass_mark'], 40);
    await t.pump(const Duration(seconds: 6));
  });

  testWidgets('the head’s comments by average, and what teachers rate', (t) async {
    final sent = await open(t, (c) => ResultsSetupPage(auth: c.auth));
    await tap(t, find.bySemanticsLabel('Change the head’s comments by average'));
    await looks(t, 'results-setup-comments');
    await tap(t, find.text('Save the comments'));
    expect((sent.single.body! as Map)['comment_templates'], resultsSetup['setup']!['comment_templates']);
    await t.pump(const Duration(seconds: 6));
    await tap(t, find.bySemanticsLabel('Change what teachers rate'));
    await tap(t, find.bySemanticsLabel('Remove Neatness'));
    await looks(t, 'results-setup-ratings');
    await tap(t, find.text('Save what teachers rate'));
    expect((sent.last.body! as Map)['ratings'], ['Punctuality']);
    await t.pump(const Duration(seconds: 6));
  });

  testWidgets('a subject: taken off a class, the others in the class as they were', (t) async {
    final sent = await open(t, (c) => ResultsSetupPage(auth: c.auth));
    await tap(t, find.text('English Language'));
    await looks(t, 'results-setup-subject');
    await tap(t, find.text('SS 1 Science').last);
    await tap(t, find.text('Save'));
    expect(sent.first.path, endsWith('/subjects/e'));
    expect(sent.last.path, endsWith('/classes/c1/subjects'));
    expect(sent.last.body, {
      'class_teacher_user_id': 'u2',
      'subjects': [{'subject_id': 'm', 'teacher_user_id': 'u'}, {'subject_id': 'e', 'teacher_user_id': null}],
    });
    await t.pump(const Duration(seconds: 6));
  });

  testWidgets('the head teacher and the address, each its own sheet, saved together', (t) async {
    final sent = await open(t, (c) => ResultsSetupPage(auth: c.auth));
    await tap(t, find.bySemanticsLabel('Change the head teacher'));
    await looks(t, 'results-setup-head');
    await t.enterText(find.byType(EditableText).first, 'Mrs F. Adeyemi');
    await t.pump();
    await tap(t, find.text('Save'));
    expect(sent.single.body, {'address': '12 Allen Avenue, Ikeja', 'head_name': 'Mrs F. Adeyemi', 'head_title': 'Principal'});
    await t.pump(const Duration(seconds: 6));
    await tap(t, find.bySemanticsLabel('Change the address'));
    await looks(t, 'results-setup-address');
  });

  testWidgets('a class’s subjects: ticked, each with its teacher, saved whole', (t) async {
    final sent = await open(t, (c) => ClassSubjectsPage(auth: c.auth, classId: 'c1', label: 'SS 1 Science'));
    await looks(t, 'results-setup-class');
    await tap(t, find.text('English Language'));
    await tap(t, find.text('Pick a teacher'));
    await tap(t, find.text('Mrs Bello').last);
    await tap(t, find.text('Save'));
    expect(sent.single.body, {
      'class_teacher_user_id': 'u2',
      'subjects': [{'subject_id': 'm', 'teacher_user_id': 'u'}, {'subject_id': 'e', 'teacher_user_id': 'u2'}],
    });
    await t.pump(const Duration(seconds: 6));
  });
}

Future<void> _settle(WidgetTester t) async {
  for (var i = 0; i < 6; i++) {
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 30)));
    await t.pump();
  }
  await t.pumpAndSettle();
}
