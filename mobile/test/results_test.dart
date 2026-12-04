// School results on the phone (docs/spec/school-results.md, R9): the
// term's classes, one class, one student, a sheet uploaded and saved, and
// the set-up, from the server's answers; what each sends.

import 'dart:convert';
import 'dart:typed_data';

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:taskiem/api/api.g.dart' show Me;
import 'package:taskiem/chat/chats.dart';
import 'package:taskiem/main.dart';
import 'package:taskiem/school/results_check.dart' show HeadCommentsPage;
import 'package:taskiem/school/results_pages.dart';
import 'package:taskiem/school/results_setup.dart';
import 'package:taskiem/school/results_sheets.dart';
import 'package:taskiem/school/results_words.dart';
import 'package:taskiem/theme/theme.dart';

import 'looks.dart';
import 'results_fixture.dart';
import 'support.dart';

typedef Sent = ({String method, String path, Object? body});

void main() {
  setUpAll(loadFonts);

  test('the words: a class state, a sheet, a score', () {
    expect(classState({'state': 'ready'}).todo, isTrue);
    expect(classState({'state': 'published', 'corrections': 0}).todo, isFalse);
    expect(isSheetName('SS1 Maths.xlsx'), isTrue);
    expect(isSheetName('scores.CSV'), isTrue);
    expect(isSheetName('photo.jpg'), isFalse);
    expect(scoreOf('8', 10).ok, isTrue);
    expect(scoreOf('11', 10).ok, isFalse, reason: 'over the assessment’s most');
    expect(ordinal(1), '1st');
    expect(ordinal(12), '12th');
    expect(ordinal(23), '23rd');
    expect(scoreOf('NaN', 70).ok, isFalse);
    expect(scoreOf('0x1F', 70).ok, isFalse);
    expect(scoreOf('45,5', 70).v, 45.5);
    expect(assessmentsProblem([{'name': 'CA', 'max': '30'}, {'name': 'Exam', 'max': '60'}]), contains('add up to 90'));
    expect(assessmentsProblem([{'name': 'CA', 'max': '30'}, {'name': 'Exam', 'max': '70'}]), '');
    expect(scaleProblem([{'grade': 'A', 'from': '70', 'to': '100'}, {'grade': 'F', 'from': '0', 'to': '60'}], '40'), 'Totals 61 to 69 have no grade.');
    expect(templatesProblem([{'from': '0', 'to': '60', 'text': 'a'}, {'from': '50', 'to': '100', 'text': 'b'}]), contains('overlaps'));
    expect(sessionLine({'averages': [null, 64.1, 67.9]}, ['First term', 'Second term', 'Third term']), 'Second 64.1 · Third 67.9 · joined in Second term');
  });

  Future<List<Sent>> open(WidgetTester t, Widget Function(ChatsData c) home, {List<String> perms = const ['school.read', 'school.manage', 'school.results.manage', 'school.results.approve'], bool teaches = false}) async {
    t.view.physicalSize = const Size(390, 2400);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
    final f = Fixture('chats');
    final sent = <Sent>[];
    final auth = f.auth(also: (req) async {
      if (req.method != 'GET') sent.add((method: req.method, path: req.url.path, body: req.body.isEmpty ? null : jsonDecode(req.body)));
      return resultsServer(req);
    });
    auth.me = Me.fromJson({...auth.me!.toJson(), 'schools': true, 'teaches': teaches, 'permissions': perms});
    final chats = ChatsData(auth, now: () => f.at);
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: home(chats)));
    await settle(t);
    return sent;
  }

  testWidgets('the term: published so far, what needs a look, the classes', (t) async {
    final sent = await open(t, (c) => ResultsPage(auth: c.auth));
    await looks(t, 'results');
    expect(find.text('1 of 5 published'), findsOneWidget);
    expect(find.text('Needs a look'), findsOneWidget);
    expect(find.text('SS 1 Science'), findsOneWidget);
    expect(find.text('JSS 2A'), findsOneWidget);
    await t.tap(find.text('Collecting 2'));
    await t.pump();
    expect(find.text('SS 1 Science'), findsNothing);
    expect(find.text('Primary 4'), findsOneWidget);
    await t.tap(find.text('Publish 1 approved class'));
    await settle(t);
    await t.tap(find.text('Publish').last);
    await settle(t);
    expect(sent.where((s) => s.method == 'POST' && s.path == '/v1/schools/results/terms/t1/publish'), hasLength(1));
    await t.pump(const Duration(seconds: 6));
  });

  testWidgets('a class ready to check: the average, the subjects, Approve', (t) async {
    final sent = await open(t, (c) => ClassResultsPage(auth: c.auth, term: 't1', cls: 'c1', title: 'SS 1 Science'));
    await looks(t, 'results-class');
    expect(find.text('Chidinma Okafor'), findsOneWidget);
    expect(find.text('Mathematics'), findsWidgets);
    expect(find.text('What stands out'), findsOneWidget);
    expect(find.text('4 of 4 failed · class average 35.0 · pass mark 40'), findsOneWidget);
    expect(find.text('Missed the Mathematics exam · marked ABS'), findsOneWidget);
    expect(find.text('Preview a card'), findsNothing, reason: 'only once approved');
    expect(find.text('Approve'), findsOneWidget);
    await t.tap(find.text('Approve'));
    await settle(t);
    expect(find.text('Approve SS 1 Science?'), findsOneWidget);
    await t.tap(find.text('Approve').last);
    await settle(t);
    expect(sent.where((s) => s.path == '/v1/schools/results/terms/t1/classes/c1/approve'), hasLength(1));
    await t.pump(const Duration(seconds: 6));
  });

  testWidgets('a published class: the correction to decide, the families held', (t) async {
    await open(t, (c) => ClassResultsPage(auth: c.auth, term: 't1', cls: 'c2', title: 'JSS 1A'));
    await looks(t, 'results-published');
    expect(find.textContaining('Amina Yusuf'), findsWidgets);
    expect(find.text('Decide'), findsOneWidget);
    expect(find.text('Send back'), findsNothing);
    expect(find.text('Preview a card'), findsNothing);
    expect(find.textContaining('Held'), findsWidgets);
  });

  testWidgets('one student: the average, the subjects, the record', (t) async {
    await open(t, (c) => StudentResultPage(auth: c.auth, term: 't1', cls: 'c1', student: 'a'));
    await looks(t, 'results-student');
    expect(find.text('Amina Yusuf'), findsWidgets);
    expect(find.textContaining('72.4'), findsWidgets);
    expect(find.text('A careful, steady worker.'), findsOneWidget);
  });

  testWidgets('a sheet: checked, the plan shown, then saved with its check', (t) async {
    final was = pickResultsSheet;
    addTearDown(() => pickResultsSheet = was);
    pickResultsSheet = () async => (name: 'SS1 Maths.xlsx', bytes: Uint8List.fromList(utf8.encode('x')));
    final sent = await open(t, (c) => ClassResultsPage(auth: c.auth, term: 't1', cls: 'c1', title: 'SS 1 Science'));
    await t.tap(find.text('Upload a sheet').first);
    await settle(t);
    await t.tap(find.text('Mathematics').hitTestable().last);
    await settle(t);
    await t.tap(find.text('Files'));
    await settle(t);
    await looks(t, 'results-sheet-plan');
    final posts = sent.where((s) => s.path.endsWith('/sheets')).toList();
    expect(posts, hasLength(1));
    expect((posts.single.body! as Map)['file_name'], 'SS1 Maths.xlsx');
    expect((posts.single.body! as Map).containsKey('confirm'), isFalse);
    await t.tap(find.textContaining('Save').last);
    await settle(t);
    final saved = sent.where((s) => s.path.endsWith('/sheets')).last.body! as Map;
    expect(saved['confirm'], 'h1');
    await t.pump(const Duration(seconds: 6));
  });

  testWidgets('a sheet shared to Taskiem: the class guessed from its name', (t) async {
    await open(t, (c) => SharedSheetPage(auth: c.auth, file: (name: 'SS 1 Science Mathematics.xlsx', bytes: Uint8List.fromList(utf8.encode('x'))), from: 'WhatsApp'));
    expect(find.text('SS 1 Science'), findsWidgets);
    expect(find.text('Check the sheet'), findsOneWidget);
  });

  testWidgets('the set-up: assessments, grades, rules, subjects, report cards', (t) async {
    await open(t, (c) => ResultsSetupPage(auth: c.auth));
    await looks(t, 'results-setup');
    expect(find.textContaining('CA1'), findsWidgets);
    expect(find.text('Mathematics'), findsWidgets);
    expect(find.textContaining('Mrs Adeyemi'), findsWidgets);
  });

  testWidgets('a subject teacher: their subject’s scores only, no class figures, no CSV', (t) async {
    await open(t, (c) => ClassResultsPage(auth: c.auth, term: 't1', cls: 'c9', title: 'SS 1 Science'), perms: const [], teaches: true);
    await looks(t, 'results-teacher');
    expect(find.textContaining('Mathematics'), findsWidgets);
    expect(find.text('No scores yet'), findsNothing, reason: 'each student shows their Mathematics scores');
    expect(find.textContaining('CA1 8'), findsWidgets);
    expect(find.text('Upload again'), findsOneWidget);
    expect(find.text('What stands out'), findsNothing);
  });

  testWidgets('an approved class: Send back and Preview for the approver', (t) async {
    await open(t, (c) => ClassResultsPage(auth: c.auth, term: 't1', cls: 'c3', title: 'JSS 1B'));
    expect(find.text('Publish'), findsOneWidget);
    expect(find.text('Preview a card'), findsOneWidget);
    await t.tap(find.bySemanticsLabel('More'));
    await settle(t);
    expect(find.text('Send back'), findsOneWidget);
  });

  testWidgets('the head’s comments: templates are hints, not typed', (t) async {
    final sent = await open(t, (c) => HeadCommentsPage(auth: c.auth, path: '/v1/schools/results/terms/t1/classes/c1'));
    expect(find.text('Save'), findsOneWidget, reason: 'nothing changed yet');
    await t.enterText(find.byType(EditableText).first, 'A fine term.');
    await t.pump();
    await t.tap(find.text('Save 1 change'));
    await settle(t);
    final body = sent.singleWhere((s) => s.path.endsWith('/head-comments')).body! as Map;
    expect(body['students'], [{'student_id': 'x', 'comment': 'A fine term.'}]);
    await t.pump(const Duration(seconds: 6));
  });

  testWidgets('a teacher only: their classes, waiting for them', (t) async {
    await open(t, (c) => ResultsPage(auth: c.auth, tab: true), perms: const [], teaches: true);
    expect(find.text('Waiting for you'), findsOneWidget);
    expect(find.text('Results set-up'), findsNothing);
  });
}

Future<void> settle(WidgetTester t) async {
  for (var i = 0; i < 6; i++) {
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 30)));
    await t.pump();
  }
  await t.pumpAndSettle();
}
