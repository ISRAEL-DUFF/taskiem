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

  testWidgets('assessments: one added, what they add up to said, saved whole', (t) async {
    final sent = await open(t, (c) => ResultsSetupPage(auth: c.auth));
    await tap(t, find.bySemanticsLabel('Change the assessments'));
    expect(find.text('They add up to 100'), findsOneWidget);
    await t.enterText(find.byType(EditableText).last, '60');
    await t.pump();
    FocusManager.instance.primaryFocus?.unfocus();
    await looks(t, 'results-setup-assessments');
    expect(find.text('The assessments add up to 90'), findsOneWidget);
    await tap(t, find.text('Save the assessments'));
    expect(sent, isEmpty, reason: 'Save waits for 100');
    await tap(t, find.text('Add an assessment'));
    await t.enterText(find.byType(EditableText).at(8), 'Project');
    await t.enterText(find.byType(EditableText).at(9), '10');
    await t.pump();
    await tap(t, find.text('Save the assessments'));
    final body = sent.single.body! as Map;
    expect(body['assessments'], [{'name': 'CA1', 'max': 10}, {'name': 'CA2', 'max': 10}, {'name': 'CA3', 'max': 10}, {'name': 'Exam', 'max': 60}, {'name': 'Project', 'max': 10}]);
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
