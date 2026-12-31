// The School pages' review of 24 December 2026: each thing found wrong,
// kept right.

import 'dart:async';
import 'dart:convert';
import 'dart:typed_data';

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:taskiem/api/api.g.dart' show Me;
import 'package:taskiem/chat/approve.dart' show TkTextBox;
import 'package:taskiem/chat/chats.dart';
import 'package:taskiem/chat/money_page.dart' show pickStatement;
import 'package:taskiem/main.dart';
import 'package:taskiem/school/results_check.dart';
import 'package:taskiem/school/results_pages.dart';
import 'package:taskiem/school/results_setup.dart';
import 'package:taskiem/school/school_setup.dart';
import 'package:taskiem/school/school_tab.dart' show schoolSheet;
import 'package:taskiem/theme/theme.dart';

import 'results_fixture.dart';
import 'school_fixture.dart' show schoolServer;
import 'support.dart';

typedef _Sent = ({String method, String path, Object? body});

const _all = ['school.read', 'school.manage', 'school.approve', 'school.results.manage', 'school.results.approve'];
const _setup = '/v1/schools/results';

http.Response _j(Object b, [int status = 200]) => http.Response(jsonEncode(b), status, headers: {'content-type': 'application/json'});

Future<void> _settle(WidgetTester t) async {
  for (var i = 0; i < 6; i++) {
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 30)));
    await t.pump();
  }
  await t.pumpAndSettle();
}

/// Past the pause before a correction is worked out.
Future<void> _worked(WidgetTester t) async {
  await t.pump(const Duration(milliseconds: 800));
  await _settle(t);
}

void main() {
  setUpAll(loadFonts);

  Future<List<_Sent>> open(WidgetTester t, Widget Function(ChatsData c) home, {double height = 1400, List<String> may = _all, Future<http.Response?> Function(http.Request r)? first}) async {
    t.view.physicalSize = Size(390, height);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
    final f = Fixture('chats');
    final sent = <_Sent>[];
    final auth = f.auth(also: (req) async {
      sent.add((method: req.method, path: req.url.path, body: req.body.isEmpty ? null : jsonDecode(req.body)));
      return await first?.call(req) ?? await resultsServer(req) ?? await schoolServer(req);
    });
    auth.me = Me.fromJson({...auth.me!.toJson(), 'schools': true, 'permissions': may});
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

  List<_Sent> writes(List<_Sent> sent) => [for (final x in sent) if (x.method != 'GET') x];

  Future<void> quiet(WidgetTester t) => t.pump(const Duration(seconds: 6));

  testWidgets('account numbers, for someone who only looks: how the last issuing went, and nothing asked for that they may not have', (t) async {
    final sent = await open(t, (c) => AccountNumbersPage(auth: c.auth), may: const ['school.read'], first: (r) async => r.url.path == '/v1/schools/accounts/jobs' ? _j({'jobs': [{'id': 'J', 'status': 'done', 'total': 418, 'issued': 402, 'failed': 16, 'pending': 0}]}) : null);
    expect(writes(sent), isEmpty);
    expect(find.text('402 of 418'), findsOneWidget);
    expect(find.textContaining('Each student’s number is on their page'), findsOneWidget);
  });

  testWidgets('a corrected sheet with one change names whose it is', (t) async {
    final k = {...(publishedClass['corrections']! as List).first as Map<String, dynamic>, 'kind': 'sheet', 'student': '', 'subject': '', 'file_name': 'x.xlsx'};
    await open(t, (c) => ClassResultsPage(auth: c.auth, term: 't1', cls: 'c2', title: 'JSS 1A'), first: (r) async => r.url.path.endsWith('/classes/c2') ? _j({...publishedClass, 'corrections': [k]}) : null);
    final before = find.text('Amina Yusuf').evaluate().length;
    await tap(t, find.text('Decide'));
    expect(find.text('What it changes'), findsOneWidget);
    expect(find.text('Amina Yusuf').evaluate().length, greaterThan(before));
  });

  testWidgets('the head teacher saved, then the address at once: neither undoes the other', (t) async {
    var cards = <String, Object?>{'address': '12 Allen Avenue, Ikeja', 'head_name': 'Mrs N. Eze', 'head_title': 'Principal', 'signature': false, 'look': {'name': 'Greenfield', 'color': '', 'logo': false}, 'next_term': ''};
    // The page is still reading the classes again when the second is saved.
    final gate = Completer<void>();
    var slow = false;
    final sent = await open(t, (c) => ResultsSetupPage(auth: c.auth), height: 3000, first: (r) async {
      if (r.url.path == '$_setup/cards/setup') {
        if (r.method == 'PUT') cards = {...cards, ...jsonDecode(r.body) as Map<String, dynamic>};
        return _j(cards);
      }
      if (slow && r.method == 'GET' && r.url.path.endsWith('/subjects')) await gate.future;
      return null;
    });
    slow = true;
    await tap(t, find.bySemanticsLabel('Change the head teacher'));
    await t.enterText(find.byType(EditableText).first, 'Mrs New');
    await t.pump();
    await tap(t, find.text('Save'));
    await quiet(t);
    await tap(t, find.bySemanticsLabel('Change the address'));
    await t.enterText(find.byType(EditableText).first, '14 Allen Avenue');
    await t.pump();
    await tap(t, find.text('Save'));
    expect(writes(sent).last.body, {'address': '14 Allen Avenue', 'head_name': 'Mrs New', 'head_title': 'Principal'});
    gate.complete();
    await _settle(t);
    await quiet(t);
  });

  testWidgets('a score typed with a comma is six and a half, never sixty-five', (t) async {
    final sent = await open(t, (c) => StudentResultPage(auth: c.auth, term: 't1', cls: 'c1', student: 'a'));
    await tap(t, find.text('Change a score'));
    final box = find.byType(EditableText).first;
    await t.enterText(box, '6,');
    expect(t.widget<EditableText>(box).controller.text, '6,');
    await t.enterText(box, '6,5');
    await t.pump();
    expect(t.widget<TkTextBox>(find.byType(TkTextBox).first).money, isFalse);
    await tap(t, find.text('Change the score'));
    expect((writes(sent).last.body! as Map)['scores'], contains(6.5));
    await quiet(t);
  });

  testWidgets('a subject unticked by mistake and ticked again keeps its teacher', (t) async {
    final sent = await open(t, (c) => ClassSubjectsPage(auth: c.auth, classId: 'c1', label: 'SS 1 Science'));
    await tap(t, find.text('Mathematics'));
    await tap(t, find.text('Mathematics'));
    await tap(t, find.text('Save'));
    expect((writes(sent).single.body! as Map)['subjects'], contains(equals({'subject_id': 'm', 'teacher_user_id': 'u'})));
    await quiet(t);
  });

  testWidgets('a class still collecting, by the session: each student once', (t) async {
    await open(
      t,
      (c) => ClassResultsPage(auth: c.auth, term: 't1', cls: 'c4', title: 'JSS 2A'),
      height: 4000,
      first: (r) async => r.url.path.endsWith('/classes/c4') ? _j({...collectingClass, 'term': {...resultsTerm, 'name': 'Third term'}, 'session': sessionClass['session']}) : null,
    );
    await tap(t, find.text('The session'));
    expect(find.text('Amina Yusuf'), findsOneWidget);
  });

  testWidgets('a correction that could not be worked out is tried again; why is typed without working it out again', (t) async {
    var down = true;
    final sent = await open(t, (c) => CorrectionPage(auth: c.auth, c: publishedClass), first: (r) async => r.method == 'POST' && down ? _j({'error': 'Down'}, 500) : null);
    await t.enterText(find.byType(EditableText).first, '54');
    await _worked(t);
    expect(writes(sent), hasLength(1));
    expect(find.text('Try again'), findsOneWidget);
    down = false;
    await tap(t, find.text('Try again'));
    expect(writes(sent), hasLength(2));
    expect(find.text('What it changes'), findsOneWidget);
    // No reason yet: worked out, but not to be asked for.
    await tap(t, find.text('Ask for the correction').last);
    expect(writes(sent), hasLength(2));
    await t.enterText(find.byType(EditableText).last, 'Added up wrongly');
    await _worked(t);
    await t.enterText(find.byType(EditableText).last, 'Added up wrongly on the script');
    await _worked(t);
    expect(writes(sent), hasLength(2), reason: 'why changes nothing of what it does');
    expect(find.text('What it changes'), findsOneWidget);
    await tap(t, find.text('Ask for the correction').last);
    expect((writes(sent).last.body! as Map)['confirm'], 'k9');
    expect((writes(sent).last.body! as Map)['reason'], 'Added up wrongly on the script');
    await quiet(t);
  });

  testWidgets('a correction refused as out of date is worked out again before it is asked for', (t) async {
    final sent = await open(
      t,
      (c) => CorrectionPage(auth: c.auth, c: publishedClass),
      first: (r) async => r.method == 'POST' && r.body.contains('"confirm"') ? _j({'error': 'The correction is not the one checked: check it again before asking.'}, 409) : null,
    );
    await t.enterText(find.byType(EditableText).first, '54');
    await t.enterText(find.byType(EditableText).last, 'Added up wrongly');
    await _worked(t);
    await tap(t, find.text('Ask for the correction').last);
    expect(find.textContaining('not the one checked'), findsOneWidget);
    await tap(t, find.text('Try again'));
    expect((writes(sent).last.body! as Map).containsKey('confirm'), isFalse);
    expect(find.text('Ask for the correction'), findsWidgets);
  });

  testWidgets('a subject whose name is saved but not its class: the page reads it again', (t) async {
    var reads = 0;
    await open(t, (c) => ResultsSetupPage(auth: c.auth), height: 3000, first: (r) async {
      if (r.method == 'GET' && r.url.path == '$_setup/subjects') reads++;
      return r.method == 'PUT' && r.url.path.endsWith('/classes/c1/subjects') ? _j({'error': 'Down'}, 500) : null;
    });
    await tap(t, find.text('English Language'));
    await t.enterText(find.byType(EditableText).first, 'English');
    await t.pump();
    await tap(t, find.text('SS 1 Science').last);
    await tap(t, find.text('Save'));
    final before = reads;
    await t.tapAt(const Offset(195, 40));
    await _settle(t);
    expect(reads, before + 1);
    await quiet(t);
  });

  testWidgets('a subject the class was given meanwhile keeps the teacher it was given', (t) async {
    var given = false;
    final sent = await open(t, (c) => ResultsSetupPage(auth: c.auth), height: 3000, first: (r) async {
      if (given && r.method == 'GET' && r.url.path.endsWith('/classes/c1/subjects')) {
        return _j({'session': '2026/2027', 'session_id': 's1', 'class_teacher': null, 'subjects': [{'subject_id': 'e', 'name': 'English Language', 'teacher': {'user_id': 'u2', 'name': 'Mrs Bello'}}]});
      }
      return null;
    });
    await tap(t, find.text('English Language'));
    await tap(t, find.text('SS 1 Science').last);
    given = true;
    await tap(t, find.text('Save'));
    expect(writes(sent).where((x) => x.path.endsWith('/classes/c1/subjects')), isEmpty);
    await quiet(t);
  });

  Map<String, Object> invoice(String who, String status, int total, int paid, int due) => {'invoice_id': who, 'number': 'INV-$who', 'status': status, 'name': who, 'class': 'JSS 1A', 'student_id': 'S1', 'total_kobo': total, 'paid_kobo': paid, 'due_kobo': due};
  const term = {'id': 'T1', 'name': 'First term', 'state': 'current'};

  testWidgets('a term’s invoices: a void one is not money paid', (t) async {
    await open(t, (c) => TermInvoicesPage(auth: c.auth, term: term), first: (r) async => r.url.path.endsWith('/T1/invoices') ? _j({'invoices': [invoice('Ada', 'part_paid', 10000000, 4000000, 6000000), invoice('Obi', 'void', 5000000, 0, 0)]}) : null);
    expect(find.text('1 invoice'), findsOneWidget);
    expect(find.text('₦40,000'), findsOneWidget, reason: 'Paid');
    expect(find.text('Void'), findsOneWidget, reason: 'still in the list');
  });

  testWidgets('a term’s invoices: filtered before all of them came, the green still fills', (t) async {
    final first = Completer<void>();
    await open(t, (c) => TermInvoicesPage(auth: c.auth, term: term), first: (r) async {
      if (!r.url.path.endsWith('/T1/invoices')) return null;
      if (r.url.queryParameters['status'] == 'overdue') return _j({'invoices': [invoice('Ada', 'overdue', 10000000, 4000000, 6000000)]});
      await first.future;
      return _j({'invoices': [invoice('Ada', 'overdue', 10000000, 4000000, 6000000), invoice('Obi', 'paid', 5000000, 5000000, 0)]});
    });
    await tap(t, find.text('Overdue'));
    first.complete();
    await _settle(t);
    expect(find.text('2 invoices'), findsOneWidget);
    expect(find.text('Ada'), findsOneWidget);
    expect(find.text('Obi'), findsNothing, reason: 'the list stays the filter’s');
  });

  testWidgets('students from a file: another file chosen, the last one’s failure goes', (t) async {
    final was = pickStatement;
    addTearDown(() => pickStatement = was);
    pickStatement = () async => (name: 'students.csv', bytes: Uint8List.fromList(utf8.encode('Name,Class\nNgozi,JSS 1A\n')));
    await open(t, (c) => Builder(builder: (context) => Center(child: GestureDetector(onTap: () => schoolSheet(context, ImportStudentsPage(auth: c.auth)), child: const Text('Open')))), first: (r) async {
      if (!r.url.path.endsWith('/students/import')) return null;
      if (r.body.contains('"confirm"')) return _j({'error': 'The list changed since you checked it.'}, 409);
      return _j({'hash': 'h', 'added': 2, 'updated': 0, 'students': [{}, {}], 'families': <Object>[]});
    });
    await tap(t, find.text('Open'));
    await tap(t, find.text('Choose the CSV file'));
    await tap(t, find.text('Save 2 students'));
    expect(find.text('The list changed since you checked it.'), findsOneWidget);
    await tap(t, find.text('Change'));
    expect(find.text('The list changed since you checked it.'), findsNothing);
    expect(find.text('Save 2 students'), findsOneWidget);
  });
}
