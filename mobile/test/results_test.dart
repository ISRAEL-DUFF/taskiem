// School results on the phone (docs/spec/school-results.md, R9): the
// term's classes, one class, one student, a sheet uploaded and saved, and
// the set-up, from the server's answers; what each sends.

import 'dart:convert';
import 'dart:typed_data';

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:taskiem/api/api.g.dart' show Me;
import 'package:taskiem/chat/chats.dart';
import 'package:taskiem/main.dart';
import 'package:taskiem/school/results_check.dart' show HeadCommentsPage, RecordsPage;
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
    expect(assessmentsProblem([{'name': 'Continuous assessment one', 'max': '30'}, {'name': 'Exam', 'max': '70'}]), contains('up to 20 letters'));
    expect(examWords([{'name': 'CA'}, {'name': 'Exam'}], 'absent'), 'The last one, Exam, is the exam: blank, the student is absent. Any other blank score counts as 0.');
    expect(examWords([{'name': 'Exam'}], 'zero'), 'The last one, Exam, is the exam: blank, it counts as 0.');
    // A blank exam nobody has read yet is not a missed one.
    const two = [{'name': 'CA', 'max': 30}, {'name': 'Exam', 'max': 70}];
    expect(scoresLine({'scores': [8, null], 'exam_waiting': true}, two), 'CA 8 · Exam not in yet');
    expect(scoresLine({'scores': [8, null]}, two), 'CA 8 · Exam ABS');
    expect(uploadTitle({'kind': 'edit', 'subject': 'Mathematics', 'note': 'Read aloud undone'}), 'Mathematics · read aloud undone');
    expect(uploadChanges([{'changed': 12, 'new': true}, {'changed': 0}]), '12 scores changed · 1 new subject');
    expect(absentWords('Mathematics', 'zero'), 'Mathematics: absent, and it counts as 0');
    expect(scaleProblem([{'grade': 'A', 'from': '70', 'to': '100'}, {'grade': 'F', 'from': '0', 'to': '60'}], '40'), 'Totals 61 to 69 have no grade.');
    expect(templatesProblem([{'from': '0', 'to': '60', 'text': 'a'}, {'from': '50', 'to': '100', 'text': 'b'}]), contains('overlaps'));
    expect(sessionLine({'averages': [null, 64.1, 67.9]}, ['First term', 'Second term', 'Third term']), 'Second 64.1 · Third 67.9 · joined in Second term');
    // Families told are those reached, of all told (the web's "Families told").
    final told = familiesTold({'sent': 1, 'held': 2, 'released': 1, 'nobody': 1});
    expect((told.told, told.of), (3, 4));
    // A correction says its grade and the move in the class.
    final change = {'subject': 'Mathematics', 'scores': [{'assessment': 'Exam', 'was': 45, 'now': 54}], 'was_total': 72, 'now_total': 81, 'was_grade': 'B', 'now_grade': 'A', 'was_position': 2, 'now_position': 1, 'now_tied': true};
    expect(changeAndMove(change), 'Mathematics: Exam 45 → 54 · grade B → A · moves from 2nd to 1st (tied)');
    expect(cardLine({'reason': 'correction', 'made_at': '2026-12-03T11:02:00Z', 'position': 3, 'of': 4, 'average': 43.0}), 'Made 3 Dec, after a correction was approved · 3rd of 4 · 43.0 average');
    expect(rolesAddedLine(['exam_officer', 'head_teacher']), 'Exam officer and Head teacher are now roles you can give people under Members.');
    final held = studentFamilyWords({'state': 'held', 'balance_kobo': 4500000, 'nobody': false, 'told_at': '2026-12-02T09:00:00Z', 'channels': {'whatsapp': 1}}, 'Kelechi', (k) => '₦${k ~/ 100}');
    expect(held.sub, '₦45000 is left to pay for the term. The family was told on 2 Dec, on WhatsApp, to see the bursar.');
    expect(held.more, contains('clear Kelechi by override'));
  });

  Future<List<Sent>> open(WidgetTester t, Widget Function(ChatsData c) home, {List<String> perms = const ['school.read', 'school.manage', 'school.results.manage', 'school.results.approve'], bool teaches = false, bool voice = true}) async {
    t.view.physicalSize = const Size(390, 2400);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
    final f = Fixture('chats');
    final sent = <Sent>[];
    final auth = f.auth(also: (req) async {
      if (req.method != 'GET') sent.add((method: req.method, path: req.url.path, body: req.body.isEmpty ? null : jsonDecode(req.body)));
      if (req.url.path == '/v1/voice/settings') return http.Response(jsonEncode({'on': voice, 'available': true}), 200, headers: {'content-type': 'application/json'});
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
    expect(find.textContaining('of 5 classes published'), findsOneWidget);
    expect(find.text('To publish · 30 students'), findsOneWidget, reason: 'who approved it is on its page');
    expect(find.text('Needs a look'), findsOneWidget);
    expect(find.text('SS 1 Science'), findsOneWidget);
    expect(find.text('JSS 2A'), findsOneWidget);
    await t.tap(find.text('Collecting 2'));
    await t.pump();
    expect(find.text('SS 1 Science'), findsNothing);
    expect(find.text('Primary 4'), findsOneWidget);
    await t.tap(find.text('Publish 1 approved class'));
    await settle(t);
    expect(find.textContaining('28 families are messaged at once.'), findsOneWidget);
    await t.tap(find.text('Publish').last);
    await settle(t);
    expect(sent.where((s) => s.method == 'POST' && s.path == '/v1/schools/results/terms/t1/publish'), hasLength(1));
    await t.pump(const Duration(seconds: 6));
  });

  testWidgets('a class ready to check: the average, the subjects, Approve', (t) async {
    final sent = await open(t, (c) => ClassResultsPage(auth: c.auth, term: 't1', cls: 'c1', title: 'SS 1 Science'));
    await looks(t, 'results-class');
    expect(find.text('Chidinma Okafor'), findsWidgets, reason: 'the top, and in Students');
    expect(find.text('Mathematics'), findsWidgets);
    expect(find.text('3 of 3 subjects in · 1 passed all · 1 missed an exam'), findsOneWidget);
    expect(find.text('What stands out'), findsOneWidget);
    expect(find.text('4 of 4 failed · pass mark 40'), findsOneWidget);
    expect(find.text('Missed the Mathematics exam'), findsOneWidget);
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
    // Told: those reached of all told, never counting the unreached.
    expect(find.text('3 of 4'), findsOneWidget);
    expect(find.text('See them'), findsOneWidget);
    expect(find.textContaining('grade B → A · moves from 2nd to 1st'), findsNothing, reason: 'the change shows in Decide');
    await t.tap(find.text('Decide'));
    await settle(t);
    expect(find.text('B · 2nd'), findsOneWidget);
    expect(find.text('A · 1st (tied)'), findsOneWidget);
    expect(find.textContaining('Exam 45 → 54'), findsOneWidget);
    await t.tap(find.text('Decline').last);
    await settle(t);
    expect(find.text('0 of 500'), findsOneWidget);
    Navigator.of(t.element(find.text('Decide'))).pop();
    await settle(t);
    expect(find.text('Decide'), findsOneWidget);
    expect(find.text('Send back'), findsNothing);
    expect(find.text('Preview a card'), findsNothing);
    expect(find.textContaining('Held'), findsWidgets);
  });

  testWidgets('a class still collecting: sent back, what is not in, what is', (t) async {
    await open(t, (c) => ClassResultsPage(auth: c.auth, term: 't1', cls: 'c4', title: 'JSS 2A', said: 'approve JSS 2 results'));
    await looks(t, 'results-collecting');
    expect(find.text('3 subjects are not in yet, so it can’t be approved.'), findsOneWidget);
    expect(find.text('“Check the Mathematics exam column.”'), findsOneWidget);
    expect(find.text('Not in yet'), findsOneWidget);
    expect(find.text('Mr Okon · CA3 and Exam missing'), findsOneWidget);
    expect(find.text('Subjects in'), findsOneWidget);
    expect(find.text('Approve'), findsNothing);
  });

  testWidgets('the whole session: its averages, a subject’s too, promotion', (t) async {
    await open(t, (c) => ClassResultsPage(auth: c.auth, term: 't1', cls: 'c6', title: 'JSS 1A'));
    expect(find.text('Families'), findsOneWidget, reason: 'this term first');
    await t.tap(find.text('The session'));
    await settle(t);
    await looks(t, 'results-session');
    expect(find.textContaining('session average'), findsOneWidget);
    expect(find.text('First 76.0 · Second 78.1 · Third 81.7'), findsOneWidget);
    expect(find.text('Second 40.0 · Third 41.7 · joined in Second term'), findsOneWidget);
    expect(find.textContaining('64.2 this term'), findsOneWidget);
    expect(find.text('Promote the classes'), findsOneWidget);
  });

  testWidgets('one student: the average, the subjects, the record', (t) async {
    await open(t, (c) => StudentResultPage(auth: c.auth, term: 't1', cls: 'c1', student: 'a'));
    await looks(t, 'results-student');
    expect(find.text('Amina Yusuf'), findsWidgets);
    expect(find.textContaining('72.4'), findsWidgets);
    expect(find.text('“A careful, steady worker.”'), findsOneWidget);
    expect(find.text('Mrs Bello, class teacher'), findsOneWidget);
    expect(find.text('A 70 to 100 · B 0 to 69 · pass mark 40, the small line on each bar'), findsOneWidget);
    expect(find.bySemanticsLabel('Neatness, 4 of 5'), findsOneWidget);
    expect(find.text('Report card'), findsNothing, reason: 'no card made yet');
  });

  testWidgets('a held student: ABS explained, the template, the cards, Clear', (t) async {
    final sent = await open(t, (c) => StudentResultPage(auth: c.auth, term: 't1', cls: 'c1', student: 'k'), perms: const ['school.read', 'school.approve', 'school.results.approve']);
    await looks(t, 'results-student-held');
    expect(find.text('Absent'), findsOneWidget);
    expect(find.textContaining('Mathematics is left out of this term’s average'), findsOneWidget);
    expect(find.text('“Keep working hard.”'), findsOneWidget);
    expect(find.text('The head, from the template'), findsOneWidget);
    expect(find.textContaining('Current · made'), findsOneWidget);
    expect(find.text('Replaced on 3 Dec · checks say so'), findsOneWidget, reason: 'one short line');
    expect(find.textContaining('₦45,000 left to pay · told 2 Dec'), findsOneWidget);
    expect(find.text('Report card'), findsWidgets, reason: 'a current card');
    expect(find.text('Held for fees'), findsOneWidget);
    expect(find.text('Change a score'), findsNothing);
    await t.tap(find.text('Clear them'));
    await settle(t);
    expect(find.textContaining('Kelechi'), findsWidgets);
    expect(sent, isEmpty);
  });

  testWidgets('a sheet with its exam column blank: the exam is not in yet, and nobody is absent', (t) async {
    final was = pickResultsSheet;
    addTearDown(() => pickResultsSheet = was);
    addTearDown(() => sheetPlanToo = {});
    sheetPlanToo = {'absent': <Object>[], 'blank': <Object>[], 'exam_blank': ['Mathematics']};
    pickResultsSheet = () async => (name: 'SS1 Maths.xlsx', bytes: Uint8List.fromList(utf8.encode('x')));
    await open(t, (c) => ClassResultsPage(auth: c.auth, term: 't1', cls: 'c1', title: 'SS 1 Science'));
    await t.tap(find.text('Upload a sheet').first);
    await settle(t);
    await t.tap(find.text('Mathematics').hitTestable().last);
    await settle(t);
    await t.tap(find.text('Files'));
    await settle(t);
    expect(find.text('No exam scores yet'), findsOneWidget);
    expect(find.textContaining('Mathematics: the exam column is blank'), findsOneWidget);
    expect(find.text('Missed the exam'), findsNothing);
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
    // A blank before the exam counts as 0, and what the sheet brings in
    // besides the scores is said.
    expect(find.text('Mathematics, before the exam: it counts as 0'), findsOneWidget);
    expect(find.text('Days present'), findsOneWidget);
    expect(find.text('3 added, 1 replaced · a blank cell leaves what is saved'), findsOneWidget);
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
    // Read the scores beside the sheet's links (voice.md §29, drawing 5).
    expect(find.text('Read the scores aloud'), findsOneWidget);
    expect(find.text('Upload a sheet'), findsOneWidget);
    expect(find.text('What stands out'), findsNothing);
  });

  testWidgets('voice off for the school: a sheet, and reading aloud said to be off', (t) async {
    await open(t, (c) => ClassResultsPage(auth: c.auth, term: 't1', cls: 'c9', title: 'SS 1 Science'), perms: const [], teaches: true, voice: false);
    expect(find.text('Read the scores aloud'), findsNothing);
    expect(find.text('Upload a sheet'), findsOneWidget);
    expect(find.text('Reading scores aloud needs voice on for the school, in Settings › Voice.'), findsOneWidget);
  });

  testWidgets('a subject teacher once approved: their scores still show, nothing to upload', (t) async {
    await open(t, (c) => ClassResultsPage(auth: c.auth, term: 't1', cls: 'c8', title: 'SS 1 Science'), perms: const [], teaches: true);
    expect(find.textContaining('You aren’t named'), findsNothing);
    expect(find.textContaining('CA1 8'), findsWidgets);
    expect(find.text('Upload a sheet'), findsNothing);
    expect(find.textContaining('Read the scores'), findsNothing, reason: 'sheets closed: nothing to read');
    expect(find.text('Download template'), findsNothing);
  });

  testWidgets('the class’s days open: changed for everyone on the records page', (t) async {
    final sent = await open(t, (c) => RecordsPage(auth: c.auth, path: '/v1/schools/results/terms/t1/classes/c1'));
    expect(find.text('Days the school opened'), findsOneWidget);
    await t.tap(find.text('Change'));
    await settle(t);
    await t.enterText(find.byType(EditableText).first, '64');
    await t.pump();
    await t.tap(find.text('Save'));
    await settle(t);
    final body = sent.singleWhere((s) => s.method == 'PUT' && s.path.endsWith('/c1/records')).body! as Map;
    expect(body, {'days_open': 64, 'students': <Object>[]});
    await t.pump(const Duration(seconds: 6));
  });

  testWidgets('a set-up never saved: said so, and ties hidden with positions off', (t) async {
    setupSaved = false;
    addTearDown(() => setupSaved = true);
    await open(t, (c) => ResultsSetupPage(auth: c.auth));
    expect(find.text('The usual Nigerian school settings'), findsOneWidget);
    expect(find.text('Next term begins'), findsOneWidget);
    expect(find.text('When two students tie'), findsOneWidget);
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

  testWidgets('the head’s comments: leaving with some typed asks first', (t) async {
    final sent = await open(t, (c) => HeadCommentsPage(auth: c.auth, path: '/v1/schools/results/terms/t1/classes/c1'));
    await t.enterText(find.byType(EditableText).first, 'A fine term.');
    await t.pump();
    await t.binding.handlePopRoute();
    await settle(t);
    expect(find.text('Leave without saving?'), findsOneWidget);
    expect(find.text('1 comment you typed is not saved yet, and will be lost.'), findsOneWidget);
    await t.tap(find.text('Keep typing'));
    await settle(t);
    expect(find.text('Save 1 change'), findsOneWidget, reason: 'still here, still typed');
    expect(sent, isEmpty);
  });

  testWidgets('the head’s comments down the class: rows, one box open, Next, Use the template, Save', (t) async {
    final sent = await open(t, (c) => HeadCommentsPage(auth: c.auth, path: '/v1/schools/results/terms/t1/classes/c1'));
    final boxes = find.byType(EditableText);
    String typed() => t.widget<EditableText>(boxes).controller.text;
    // One box: the first student with no comment typed; the others are rows.
    expect(boxes, findsOneWidget);
    expect(find.text('SS 1 Science'), findsOneWidget);
    expect(find.textContaining('of 3 written'), findsOneWidget);
    expect(find.text('78.6'), findsOneWidget);
    expect(find.text('Class teacher: “Good”'), findsOneWidget, reason: 'the open one’s');
    expect(find.text('0 of 500'), findsOneWidget);
    expect(find.text('Amina Yusuf'), findsOneWidget);
    expect(find.text('“Well done.”'), findsOneWidget, reason: 'her comment, in her row');
    expect(find.text('72.4'), findsOneWidget);
    expect(find.text('From the template: “A fair term. Aim higher.”'), findsOneWidget, reason: 'Kelechi’s row');
    expect(find.text('Use the template'), findsOneWidget);
    // Typed, then Next: the next student's box, focused; the draft kept in a row.
    await t.enterText(boxes, 'A fine term.');
    await t.pump();
    await t.tap(find.text('Next: Amina'));
    await t.pump();
    expect(find.text('Next: Kelechi'), findsOneWidget, reason: 'Amina’s box');
    expect(typed(), 'Well done.');
    expect(t.widget<EditableText>(boxes).focusNode.hasFocus, isTrue, reason: 'ready to type or say the next one');
    expect(find.text('Chidinma Okafor'), findsOneWidget);
    expect(find.text('“A fine term.”'), findsOneWidget, reason: 'the draft, in her row');
    // Use the template: Amina's comment cleared, and on to Kelechi.
    await t.tap(find.text('Use the template'));
    await t.pump();
    expect(find.text('Class teacher: “Tries hard”'), findsOneWidget);
    expect(find.text('Done'), findsOneWidget, reason: 'the last student');
    expect(find.text('Save 2 changes'), findsOneWidget);
    // Over 500 (words typed by voice go in whole): Save waits.
    t.widget<EditableText>(boxes).controller.text = 'A good term. ' * 40;
    await t.pump();
    final save = find.ancestor(of: find.text('Save 3 changes'), matching: find.byWidgetPredicate((w) => w is Semantics && w.properties.button == true));
    expect(t.widget<Semantics>(save.first).properties.enabled, isFalse);
    t.widget<EditableText>(boxes).controller.text = 'Aim higher.';
    await t.pump();
    expect(t.widget<Semantics>(save.first).properties.enabled, isTrue);
    // Done closes the box; tapping a row opens it again, the draft still there.
    await t.tap(find.text('Done'));
    await t.pump();
    expect(boxes, findsNothing);
    expect(find.text('“Aim higher.”'), findsOneWidget);
    await t.tap(find.text('Chidinma Okafor'));
    await t.pump();
    expect(typed(), 'A fine term.');
    await t.tap(find.text('Save 3 changes'));
    await settle(t);
    final body = sent.singleWhere((s) => s.path.endsWith('/head-comments')).body! as Map;
    expect(body['students'], [
      {'student_id': 'x', 'comment': 'A fine term.'},
      {'student_id': 'a', 'comment': ''},
      {'student_id': 'k', 'comment': 'Aim higher.'},
    ]);
    await t.pump(const Duration(seconds: 6));
  });

  testWidgets('a teacher only: their classes, waiting for them', (t) async {
    await open(t, (c) => ResultsPage(auth: c.auth, tab: true), perms: const [], teaches: true);
    // Waiting for you: only the class whose sheet is theirs to bring in.
    expect(find.text('Waiting for you'), findsOneWidget);
    expect(find.text('Your sheet · Mathematics · 30 students'), findsOneWidget);
    expect(find.text('Results set-up'), findsNothing);
    expect(find.textContaining('To check'), findsNothing, reason: 'only those who check are given what to check');
  });

  testWidgets('a bursar before any class is published: said so, with no set-up offered', (t) async {
    final was = resultsClasses['classes'];
    resultsClasses['classes'] = <Object>[];
    addTearDown(() => resultsClasses['classes'] = was!);
    await open(t, (c) => ResultsPage(auth: c.auth), perms: const ['school.read', 'school.manage']);
    expect(find.text('No class’s results are published for this term yet.'), findsOneWidget);
    await t.tap(find.bySemanticsLabel('More'));
    await settle(t);
    expect(find.text('Another term'), findsOneWidget);
    expect(find.text('Results set-up'), findsNothing);
  });

  testWidgets('a teacher with no class this term: the empty list, not an error', (t) async {
    refuseClasses = true;
    addTearDown(() => refuseClasses = false);
    await open(t, (c) => ResultsPage(auth: c.auth, tab: true), perms: const [], teaches: true);
    expect(find.text('You aren’t named a teacher of any class this term.'), findsOneWidget);
    expect(find.text('Couldn’t load this'), findsNothing);
  });
}

Future<void> settle(WidgetTester t) async {
  for (var i = 0; i < 6; i++) {
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 30)));
    await t.pump();
  }
  await t.pumpAndSettle();
}
