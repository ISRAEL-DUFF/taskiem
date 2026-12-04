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
