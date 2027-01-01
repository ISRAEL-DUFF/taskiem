// School results in the open look (docs/spec/mobile-app-look.md, "The
// school"): the sheets and pages behind a class's results, each looked at
// and doing what it did.

import 'dart:async';
import 'dart:convert';
import 'dart:typed_data';

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:taskiem/api/api.g.dart' show Me;
import 'package:taskiem/chat/chats.dart';
import 'package:taskiem/main.dart';
import 'package:taskiem/school/results_check.dart';
import 'package:taskiem/school/results_pages.dart';
import 'package:taskiem/school/results_sheets.dart';
import 'package:taskiem/theme/theme.dart';

import 'looks.dart';
import 'results_fixture.dart';
import 'support.dart';

typedef _Sent = ({String method, String path, Object? body});

const _all = ['school.read', 'school.manage', 'school.approve', 'school.results.manage', 'school.results.approve'];
const _c1 = '/v1/schools/results/terms/t1/classes/c1';

void main() {
  setUpAll(loadFonts);

  Future<List<_Sent>> open(WidgetTester t, Widget Function(ChatsData c) home, {double height = 844, Future<void>? hold}) async {
    t.view.physicalSize = Size(390, height);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
    final f = Fixture('chats');
    final sent = <_Sent>[];
    final auth = f.auth(also: (req) async {
      if (req.method != 'GET') sent.add((method: req.method, path: req.url.path, body: req.body.isEmpty ? null : jsonDecode(req.body)));
      if (req.method == 'PUT') await hold;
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

  testWidgets('comments and attendance: who is done, one student’s sheet, on to the next', (t) async {
    final sent = await open(t, (c) => RecordsPage(auth: c.auth, path: _c1));
    await looks(t, 'results-records');
    await tap(t, find.text('Change'));
    await looks(t, 'results-days-open');
    await tap(t, find.text('Cancel'));
    await tap(t, find.text('Amina Yusuf'));
    await looks(t, 'results-record-sheet');
    // A rating tapped, the days one fewer, then the next student.
    await tap(t, find.bySemanticsLabel('Neatness 3, Good'));
    await tap(t, find.text('Save, and next: Kelechi'));
    final body = sent.last.body! as Map;
    expect(body['days_present'], 58);
    expect(body['ratings'], {'Neatness': 3, 'Punctuality': 5});
    expect(body.containsKey('days_open'), isFalse, reason: 'set for the class already');
    expect(find.text('Kelechi Umeh'), findsNWidgets(2), reason: 'the next one’s sheet, over the list');
    await t.pump(const Duration(seconds: 6));
  });

  testWidgets('a record’s sheet put away while it saves: said, and the next student is not opened', (t) async {
    final wait = Completer<void>();
    await open(t, (c) => RecordsPage(auth: c.auth, path: _c1), hold: wait.future);
    await tap(t, find.text('Amina Yusuf'));
    await t.ensureVisible(find.text('Save, and next: Kelechi'));
    await t.pump();
    await t.tap(find.text('Save, and next: Kelechi'));
    await t.pump();
    await t.tapAt(const Offset(10, 10));
    await _settle(t);
    expect(find.text('Saving…'), findsNothing);
    wait.complete();
    await _settle(t);
    expect(find.textContaining('’s record saved'), findsOneWidget);
    expect(find.text('Kelechi Umeh'), findsOneWidget, reason: 'on the list only');
    await t.pump(const Duration(seconds: 6));
  });

  testWidgets('days present left blank is sent as not known, never 0', (t) async {
    final sent = await open(t, (c) => RecordsPage(auth: c.auth, path: _c1));
    await tap(t, find.text('Amina Yusuf'));
    await t.enterText(find.byType(EditableText).first, '');
    await t.pump();
    expect(find.text('of 62 · not given yet'), findsOneWidget);
    await tap(t, find.text('Save and close'));
    expect((sent.last.body! as Map)['days_present'], isNull);
    await t.pump(const Duration(seconds: 6));
  });

  testWidgets('more days present than the school opened: said, and Save waits', (t) async {
    final sent = await open(t, (c) => RecordsPage(auth: c.auth, path: _c1));
    await tap(t, find.text('Amina Yusuf'));
    await t.enterText(find.byType(EditableText).first, '63');
    await t.pump();
    await tap(t, find.text('Save and close'));
    expect(sent.where((x) => ((x.body as Map?)?['days_present'] as int? ?? 0) > 62), isEmpty);
    await t.pump(const Duration(seconds: 6));
  });

  testWidgets('the head’s comments: written, from the templates', (t) async {
    await open(t, (c) => HeadCommentsPage(auth: c.auth, path: _c1));
    await looks(t, 'results-head-comments');
  });

  testWidgets('a score changed: now beside what it should be, every score of the subject sent', (t) async {
    final sent = await open(t, (c) => StudentResultPage(auth: c.auth, term: 't1', cls: 'c1', student: 'a'));
    await tap(t, find.text('Change a score'));
    await t.enterText(find.byType(EditableText).first, '54');
    await t.pump();
    await calm(t);
    await looks(t, 'results-score');
    await tap(t, find.text('Another score'));
    await t.enterText(find.byType(EditableText).last, '99');
    await t.pump();
    expect(find.text('From 0 to 10, or blank'), findsOneWidget);
    await calm(t);
    await looks(t, 'results-score-two');
    await tap(t, find.text('Leave CA3 as it is'));
    await tap(t, find.text('Change the score'));
    expect(sent.last.path, endsWith('/students/a/scores'));
    expect(sent.last.body, {'subject_id': 'm', 'scores': [8, 9, 10, 54]});
    await t.pump(const Duration(seconds: 6));
  });

  testWidgets('approving: the class in three figures, what locks; sent', (t) async {
    final sent = await open(t, (c) => ClassResultsPage(auth: c.auth, term: 't1', cls: 'c1', title: 'SS 1 Science'));
    await tap(t, find.text('Approve'));
    await looks(t, 'results-approve');
    await t.tap(find.text('Approve').last);
    await _settle(t);
    expect(sent.single.path, endsWith('/c1/approve'));
    await t.pump(const Duration(seconds: 6));
  });

  testWidgets('sending back: with why', (t) async {
    final sent = await open(t, (c) => ClassResultsPage(auth: c.auth, term: 't1', cls: 'c3', title: 'JSS 1B'));
    await looks(t, 'results-approved');
    await tap(t, find.bySemanticsLabel('More'));
    await tap(t, find.text('Send back'));
    await t.enterText(find.byType(EditableText).last, 'The Mathematics exam column is one row down.');
    await t.pump();
    await calm(t);
    await looks(t, 'results-send-back');
    await tap(t, find.text('Send it back'));
    expect(sent.single.body, {'reason': 'The Mathematics exam column is one row down.'});
    await t.pump(const Duration(seconds: 6));
  });

  testWidgets('a correction decided: as it is and as it would be; declined with why not', (t) async {
    final sent = await open(t, (c) => ClassResultsPage(auth: c.auth, term: 't1', cls: 'c2', title: 'JSS 1A'));
    await tap(t, find.text('Decide'));
    await looks(t, 'results-decide');
    await tap(t, find.text('Decline'));
    await t.enterText(find.byType(EditableText).last, 'The script says 45.');
    await t.pump();
    await calm(t);
    await looks(t, 'results-decline');
    await tap(t, find.text('Decline the correction'));
    // The check it opens with changes nothing.
    expect(sent.first.body, {'decision': 'check', 'reason': ''});
    expect(sent.last.body, {'decision': 'decline', 'reason': 'The script says 45.'});
    expect(sent, hasLength(2));
    await t.pump(const Duration(seconds: 6));
  });

  testWidgets('a correction approved: the cards and families said before, and after', (t) async {
    final sent = await open(t, (c) => ClassResultsPage(auth: c.auth, term: 't1', cls: 'c2', title: 'JSS 1A'));
    await tap(t, find.text('Decide'));
    expect(find.text('2 new report cards are made, and 1 family is messaged at once, as its child’s own result changes. The head’s comment stays as it is: read it again beside the new average. This can’t be undone.'), findsOneWidget);
    await tap(t, find.text('Approve the correction'));
    expect([for (final s in sent) (s.body! as Map)['decision']], ['check', 'approve']);
    expect(find.text('Correction approved: 2 new report cards, 1 family messaged'), findsOneWidget);
    await t.pump(const Duration(seconds: 6));
  });

  testWidgets('asking for a correction: what it changes worked out by itself, then asked with its check', (t) async {
    final sent = await open(t, (c) => CorrectionPage(auth: c.auth, c: publishedClass), height: 1100);
    expect(sent, isEmpty);
    await t.enterText(find.byType(EditableText).first, '54');
    await t.enterText(find.byType(EditableText).last, 'Added up wrongly on the script');
    await t.pump(const Duration(milliseconds: 800));
    await _settle(t);
    await calm(t);
    await looks(t, 'results-correction');
    expect(sent, hasLength(1));
    expect((sent.single.body! as Map).containsKey('confirm'), isFalse, reason: 'only checked');
    await tap(t, find.text('Ask for the correction').last);
    expect(sent, hasLength(2));
    expect((sent.last.body! as Map)['confirm'], 'k9');
    await t.pump(const Duration(seconds: 6));
  });

  testWidgets('families: held with what is owed, not reached, sent once cleared', (t) async {
    await open(t, (c) => FamiliesPage(auth: c.auth, path: '/v1/schools/results/terms/t1/classes/c2'));
    await looks(t, 'results-families');
    expect(find.text('₦45,000'), findsOneWidget);
    await tap(t, find.textContaining('Sent once cleared'));
    expect(find.text('Amina Yusuf'), findsOneWidget);
  });

  testWidgets('a sheet with things to fix: each one, where and why, nothing saved', (t) async {
    sheetProblems = true;
    addTearDown(() => sheetProblems = false);
    await open(t, (c) => SheetPlanPage(auth: c.auth, c: readyClass, subject: 'm', file: _file));
    await looks(t, 'results-sheet-problems');
    expect(find.text('Choose the fixed file'), findsOneWidget);
    expect(find.text('Add the subject to SS 1 Science'), findsOneWidget);
  });

  testWidgets('a sheet shared to Taskiem: the file, where it goes', (t) async {
    await open(t, (c) => SharedSheetPage(auth: c.auth, file: _file, from: 'WhatsApp'));
    await looks(t, 'results-sheet-shared');
  });

  testWidgets('a sheet shared, then changed for another: its class and subject read from the new name', (t) async {
    final was = pickResultsSheet;
    addTearDown(() => pickResultsSheet = was);
    var name = 'JSS 1B English Language.xlsx';
    pickResultsSheet = () async => (name: name, bytes: _file.bytes);
    await open(t, (c) => SharedSheetPage(auth: c.auth, file: _file, from: 'WhatsApp'));
    expect(find.text('SS 1 Science'), findsOneWidget);
    expect(find.text('Mathematics'), findsOneWidget);
    await tap(t, find.bySemanticsLabel('Choose another file'));
    await tap(t, find.text('Files'));
    expect(find.text('JSS 1B'), findsOneWidget);
    expect(find.text('Mathematics'), findsNothing, reason: 'the first file’s subject');
    // A name that says nothing leaves both to be chosen.
    name = 'scan-004.xlsx';
    await tap(t, find.bySemanticsLabel('Choose another file'));
    await tap(t, find.text('Files'));
    expect(find.text('JSS 1B'), findsNothing);
    expect(find.text('Choose'), findsOneWidget);
  });
}

final PickedSheet _file = (name: 'SS 1 Science Mathematics.xlsx', bytes: Uint8List.fromList(List.filled(18000, 1)));

/// The box typed in left, so its caret and handle are not in the picture.
Future<void> calm(WidgetTester t) async {
  FocusManager.instance.primaryFocus?.unfocus();
  await t.pumpAndSettle();
}

Future<void> _settle(WidgetTester t) async {
  for (var i = 0; i < 6; i++) {
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 30)));
    await t.pump();
  }
  await t.pumpAndSettle();
}
