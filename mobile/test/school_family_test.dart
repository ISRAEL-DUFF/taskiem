// A family changed by hand, a term that skips one, and promotion on the
// phone (docs/schools.md "Families", "Classes, sessions and terms").

import 'dart:convert';

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:taskiem/api/api.g.dart' show Me;
import 'package:taskiem/app/auth.dart';
import 'package:taskiem/chat/chats.dart';
import 'package:taskiem/main.dart';
import 'package:taskiem/kit/open.dart' show TkOpen;
import 'package:taskiem/school/close_page.dart';
import 'package:taskiem/school/school_clearance.dart' show ClearancePage;
import 'package:taskiem/school/school_setup.dart';
import 'package:taskiem/school/school_tab.dart';
import 'package:taskiem/school/school_words.dart';
import 'package:taskiem/school/students_page.dart';
import 'package:taskiem/theme/theme.dart';

import 'guidelines.dart';
import 'school_fixture.dart';
import 'support.dart';

typedef _Sent = ({String method, String path, Object? body});

http.Response _j(Object b, [int s = 200]) => http.Response(jsonEncode(b), s, headers: {'content-type': 'application/json'});

void main() {
  setUpAll(loadFonts);

  Future<List<_Sent>> open(WidgetTester t, Widget Function(ChatsData c) home, {Future<http.Response?> Function(http.Request)? more}) async {
    t.view.physicalSize = const Size(390, 1600);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
    final f = Fixture('chats');
    final sent = <_Sent>[];
    final chats = ChatsData(
      f.auth(also: (req) async {
        if (req.method != 'GET') sent.add((method: req.method, path: req.url.path, body: req.body.isEmpty ? null : jsonDecode(req.body)));
        return await more?.call(req) ?? await schoolServer(req);
      }),
      now: () => f.at,
    );
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: home(chats)));
    await settle(t);
    return sent;
  }

  Future<void> tap(WidgetTester t, Finder f) async {
    await t.ensureVisible(f);
    await t.pump();
    await t.tap(f);
    await settle(t);
  }

  Future<void> gone(WidgetTester t) async {
    await t.pump(const Duration(seconds: 6));
    await settle(t);
  }

  testWidgets('a guardian’s phone changed: what the family gets after, only what changed is sent', (t) async {
    final sent = await open(t, (c) => StudentPage(auth: c.auth, id: 'S1'));
    await tap(t, find.bySemanticsLabel('Change Ngozi Obi'));
    // The phone is hidden: the box is empty and says what empty keeps.
    expect(find.text('Empty keeps 0803 ••• 4412'), findsOneWidget);
    await t.enterText(find.byType(EditableText).at(1), '08030000001');
    await t.pump();
    expect(find.textContaining('nothing more to the old one'), findsOneWidget);
    await expectPressable(t);
    await tap(t, find.text('Save'));
    expect(sent.single.method, 'PUT');
    expect(sent.single.path, '/v1/schools/families/F1/guardians/G1');
    expect(sent.single.body, {'phone': '08030000001'});
    await gone(t);
  });

  testWidgets('a guardian removed, asked first with what stops; the links sent stopped', (t) async {
    final sent = await open(t, (c) => StudentPage(auth: c.auth, id: 'S1'), more: (r) async => r.url.path.endsWith('/links/stop') ? _j({'stopped': 2}) : null);
    await tap(t, find.bySemanticsLabel('Change Ngozi Obi'));
    await tap(t, find.text('Remove from the family'));
    expect(find.textContaining('nobody gets its messages until you add one'), findsOneWidget);
    expect(sent, isEmpty);
    await tap(t, find.text('Remove'));
    expect((sent.single.method, sent.single.path), ('DELETE', '/v1/schools/families/F1/guardians/G1'));
    await gone(t);
    await tap(t, find.bySemanticsLabel('Stop the links sent'));
    expect(sent, hasLength(1));
    await tap(t, find.text('Stop the links'));
    expect(sent.last.path, '/v1/schools/families/F1/links/stop');
    expect(find.text('2 links stopped'), findsOneWidget);
    await gone(t);
  });

  testWidgets('a child with no family joins a sister’s, found by admission number', (t) async {
    final sent = await open(t, (c) => StudentPage(auth: c.auth, id: 'S1'), more: (r) async {
      if (r.method != 'GET') return null;
      if (r.url.path == '/v1/schools/students/S1') return _j({'student': {...schoolAmaka, 'family_id': null, 'family': null}});
      if (r.url.path == '/v1/schools/students') return _j({'students': [{'id': 'S9', 'admission_number': 'SS1B/019', 'family_id': 'F1'}]});
      if (r.url.path == '/v1/schools/families/F1') return _j({'family': schoolAmaka['family']});
      return null;
    });
    expect(find.text('Nobody gets messages about this child yet'), findsOneWidget);
    await tap(t, find.text('Join a brother’s or sister’s family'));
    await t.enterText(find.byType(EditableText), 'ss1b/019');
    await t.pump();
    await tap(t, find.text('Find the family'));
    expect(find.text('Ngozi Obi'), findsOneWidget);
    await tap(t, find.text('Join this family'));
    expect((sent.single.method, sent.single.path), ('PATCH', '/v1/schools/students/S1'));
    expect(sent.single.body, {'family_id': 'F1'});
    await gone(t);
  });

  testWidgets('a change of status is asked first', (t) async {
    final sent = await open(t, (c) => StudentPage(auth: c.auth, id: 'S1'));
    await tap(t, find.bySemanticsLabel('More for Amaka Obi'));
    await tap(t, find.text('Change the status'));
    await tap(t, find.text('Withdrawn'));
    expect(find.text('Mark Amaka Obi as withdrawn?'), findsOneWidget);
    expect(sent, isEmpty);
    await tap(t, find.text('Mark as withdrawn'));
    expect(sent.single.body, {'status': 'withdrawn'});
    await gone(t);
  });

  testWidgets('a student’s name corrected: only what changed is sent', (t) async {
    final sent = await open(t, (c) => StudentPage(auth: c.auth, id: 'S1'));
    await tap(t, find.bySemanticsLabel('More for Amaka Obi'));
    await tap(t, find.text('Correct the details'));
    await expectPressable(t);
    // Nothing changed yet: Save waits.
    await tap(t, find.text('Save'));
    expect(sent, isEmpty);
    await t.enterText(find.byType(EditableText).first, 'Amaka Obi-Eze');
    await t.pump();
    await tap(t, find.text('Save'));
    expect((sent.single.method, sent.single.path), ('PATCH', '/v1/schools/students/S1'));
    expect(sent.single.body, {'name': 'Amaka Obi-Eze'});
    await gone(t);
  });

  testWidgets('who may not see names: the search says why a name finds nobody, and a correction never shows the name', (t) async {
    Auth hide(Auth a) {
      a.me = Me.fromJson({...a.me!.toJson(), 'permissions': a.me!.permissions.where((x) => x != 'pii.reveal').toList()});
      return a;
    }

    await open(t, (c) => StudentsPage(auth: hide(c.auth)), more: (r) async => r.url.path == '/v1/schools/students' ? _j({'students': const <Object>[], 'total': 0}) : null);
    expect(find.text('Admission number'), findsOneWidget, reason: 'the search box asks only for what it can find');
    await t.enterText(find.byType(EditableText).first, 'amaka');
    await gone(t);
    expect(find.textContaining('Names are hidden from you, so a name finds nobody'), findsOneWidget);

    final sent = await open(t, (c) => TkOpen(child: CorrectStudentSheet(auth: hide(c.auth), student: const {'id': 'S1', 'admission_number': 'JSS1A/014', 'name': 'A•••'})));
    expect(find.text('Hidden from you. Leave it empty to keep it.'), findsOneWidget);
    expect(t.widget<EditableText>(find.byType(EditableText).first).controller.text, '');
    await t.enterText(find.byType(EditableText).at(1), 'JSS1A/041');
    await t.pump();
    await tap(t, find.text('Save'));
    expect(sent.single.body, {'admission_number': 'JSS1A/041'});
  });

  testWidgets('a term not started is removed, asked first with what goes', (t) async {
    final sent = await open(t, (c) => TermsPage(auth: c.auth));
    await tap(t, find.text('Second term'));
    await tap(t, find.text('Change'));
    await tap(t, find.text('Remove the term'));
    expect(find.textContaining('The fees set for it are lost with it'), findsOneWidget);
    expect(sent, isEmpty);
    await tap(t, find.text('Remove'));
    expect((sent.single.method, sent.single.path), ('DELETE', '/v1/schools/terms/T2'));
    await gone(t);
  });

  testWidgets('a class’s fees: no item of ₦0, and none at all is asked first', (t) async {
    final sent = await open(t, (c) => ClassFeesPage(auth: c.auth, term: const {'id': 'T1', 'name': 'First term', 'state': 'current'}));
    await t.enterText(find.byType(EditableText).first, '0');
    await t.pump();
    await tap(t, find.text('Save JSS 1A’s fees'));
    expect(find.text('Tuition needs an amount.'), findsOneWidget);
    expect(sent, isEmpty);
    // What every student pays, all gone.
    final everyones = find.bySemanticsLabel(RegExp('every student pays it.*: change'));
    while (everyones.evaluate().isNotEmpty) {
      await tap(t, everyones.first);
      await tap(t, find.text('Remove this item'));
    }
    await tap(t, find.text('Save JSS 1A’s fees'));
    expect(find.text('Save JSS 1A with only optional items?'), findsOneWidget);
    await tap(t, find.text('Keep editing'));
    expect(sent, isEmpty);
    await tap(t, find.text('Save JSS 1A’s fees'));
    await tap(t, find.text('Save it so'));
    expect([for (final i in (sent.single.body! as Map)['items'] as List) (i as Map)['kind']], everyElement('optional'));
    await gone(t);
  });

  testWidgets('yesterday’s close shown: a day is closed once, so nothing to press', (t) async {
    final yesterday = dayKey(DateTime.now().toUtc().add(const Duration(hours: 1)).subtract(const Duration(days: 1)));
    await open(t, (c) => CloseDayPage(auth: c.auth, day: yesterday), more: (r) async {
      if (!r.url.path.startsWith('/v1/schools/closes/')) return null;
      final c = jsonDecode((await schoolServer(r))!.body) as Map<String, dynamic>;
      (c['close'] as Map)['day'] = yesterday;
      return _j(c);
    });
    expect(find.textContaining('Close yesterday'), findsNothing);
  });

  testWidgets('the clearance list shared for a teacher asks for it without amounts', (t) async {
    Uri? asked;
    await open(t, (c) => ClearancePage(auth: c.auth), more: (r) async {
      if (r.url.queryParameters['format'] != 'csv') return null;
      asked = r.url;
      return _j({'error': 'not now'}, 500);
    });
    await tap(t, find.bySemanticsLabel('Share as a spreadsheet'));
    await tap(t, find.text('Without amounts'));
    expect(asked?.queryParameters['amounts'], 'false');
    await gone(t);
  });

  testWidgets('nobody reached with the link: why, and the link to copy', (t) async {
    await open(t, (c) => StudentPage(auth: c.auth, id: 'S1'), more: (r) async => r.url.path.endsWith('/link') ? _j({'link': 'https://example.com/f/x', 'nobody': true}) : null);
    await tap(t, find.bySemanticsLabel('Send the family page link'));
    expect(find.text('No guardian could be reached'), findsOneWidget);
    expect(find.textContaining('no phone on file'), findsOneWidget);
    expect(find.text('Copy the link'), findsOneWidget);
  });

  testWidgets('starting a term that skips one names it and says when it begins', (t) async {
    final sent = await open(t, (c) => TermsPage(auth: c.auth));
    await tap(t, find.bySemanticsLabel('Start Third term'));
    expect(find.text('Start Third term and skip Second term 2026/2027?'), findsOneWidget);
    expect(find.textContaining('can never be started after this'), findsOneWidget);
    expect(find.textContaining('First term 2026/2027 becomes past'), findsOneWidget);
    expect(sent, isEmpty);
    await tap(t, find.text('Skip and start'));
    expect(sent.single.path, '/v1/schools/terms/T3/start');
    await gone(t);
  });

  testWidgets('a class renamed; one with no student can be removed', (t) async {
    final sent = await open(t, (c) => TermsPage(auth: c.auth), more: (r) async => r.method == 'GET' && r.url.path == '/v1/schools/classes'
        ? _j({'classes': [{'id': 'c0', 'name': 'JSS 1', 'arm': 'A', 'label': 'JSS 1 A', 'order': 7, 'students': 3}, {'id': 'c1', 'name': 'JS 2', 'arm': '', 'label': 'JS 2', 'order': 8, 'students': 0}]})
        : null);
    await tap(t, find.bySemanticsLabel('Change JSS 1 A'));
    expect(find.text('Remove the class'), findsNothing);
    await t.enterText(find.byType(EditableText).first, 'JSS One');
    await t.pump();
    await tap(t, find.text('Save'));
    expect(sent.single.body, {'name': 'JSS One', 'arm': 'A', 'order': 7});
    await gone(t);
    await tap(t, find.bySemanticsLabel('Change JS 2'));
    await tap(t, find.text('Remove the class'));
    await tap(t, find.text('Remove'));
    expect((sent.last.method, sent.last.path), ('DELETE', '/v1/schools/classes/c1'));
    await gone(t);
  });

  testWidgets('a term with no session yet: said, no form', (t) async {
    await open(t, (c) => TermsPage(auth: c.auth), more: (r) async => r.method == 'GET' && r.url.path == '/v1/schools/sessions' ? _j({'sessions': []}) : null);
    await tap(t, find.bySemanticsLabel('Add a class, term or session'));
    await tap(t, find.text('A term'));
    expect(find.textContaining('Add a session first'), findsOneWidget);
    expect(find.text('Add the term'), findsNothing);
    await gone(t);
  });

  testWidgets('promotion too early says why; once done, who moved', (t) async {
    var done = false;
    Future<http.Response?> more(http.Request r) async {
      if (!r.url.path.endsWith('/promotion')) return null;
      final p = jsonDecode((await schoolServer(http.Request('GET', r.url)))!.body) as Map<String, dynamic>;
      return _j({...p, 'done': done, if (done) 'promoted_at': '2027-07-24T10:00:00Z', if (!done) 'not_yet': 'the last term of 2026/2027 has not started, so it is too early to promote'});
    }

    await open(t, (c) => PromotionPage(auth: c.auth, session: const {'id': 'SE', 'label': '2026/2027'}), more: more);
    expect(find.textContaining('The last term of 2026/2027 has not started'), findsOneWidget);
    expect(find.text('Promote 2026/2027…'), findsNothing);
    done = true;
    await t.pumpWidget(const SizedBox());
    await open(t, (c) => PromotionPage(auth: c.auth, session: const {'id': 'SE', 'label': '2026/2027'}), more: more);
    expect(find.text('Who moved'), findsOneWidget);
    expect(find.text('To JSS 2A'), findsOneWidget);
  });

  testWidgets('no term yet: the School tab says the way on; no fees yet is not Cleared', (t) async {
    await open(t, (c) => SchoolTab(auth: c.auth), more: (r) async => r.url.path == '/v1/schools/overview' ? _j({'error': 'conflict: no term is running yet'}, 409) : null);
    expect(find.textContaining('No term is running yet'), findsOneWidget);
    await tap(t, find.text('Set up the terms'));
    expect(find.text('Classes and terms'), findsOneWidget);
  });

  testWidgets('a close taken by a person names them', (t) async {
    await open(t, (c) => CloseDayPage(auth: c.auth, day: '2026-11-16'), more: (r) async {
      if (r.method != 'GET' || !r.url.path.startsWith('/v1/schools/closes/')) return null;
      final c = jsonDecode((await schoolServer(r))!.body) as Map<String, dynamic>;
      (c['close'] as Map)['ran_by'] = '01a2cc1f';
      return _j({...c, 'ran_by_name': 'Bisi Ade'});
    });
    expect(find.textContaining('by Bisi Ade'), findsOneWidget);
  });

  testWidgets('turning Schools off is asked, with what stops and the workflows that use it', (t) async {
    final sent = await open(t, (c) => SchoolSettingsPage(auth: c.auth), more: (r) async => r.url.path == '/v1/settings/areas' && (jsonDecode(r.body) as Map)['confirm'] != true
        ? _j({'error': 'x', 'affected': [{'workflow': 'Remind parents', 'step': 'Send', 'environment': 'prod'}]}, 409)
        : null);
    await tap(t, find.bySemanticsLabel('Schools').last);
    expect(find.text('Turn off Schools?'), findsOneWidget);
    expect(find.textContaining('daily close stops'), findsOneWidget);
    expect(sent, isEmpty);
    await tap(t, find.text('Turn off'));
    expect(find.textContaining('Remind parents (Send)'), findsOneWidget);
    await tap(t, find.text('Turn off anyway'));
    expect(sent.last.body, {'areas': {'schools': false}, 'confirm': true});
    await gone(t);
  });

  test('the words', () {
    expect(nextClassOrder([{'order': 7}, {'order': 7}]), 8);
    expect(nextClassOrder(const []), 1);
    expect(nextSessionLabel(const [], now: DateTime(2027, 3)), '2026/2027');
    expect(nextSessionLabel(const [], now: DateTime(2026, 9)), '2026/2027');
    expect(nextSessionLabel([{'label': '2026/2027'}], now: DateTime(2027, 3)), '2027/2028');
    expect(clearanceWord('cleared', 'no_fees'), 'No fees yet');
    expect(clearanceWord('cleared', 'paid'), 'Cleared');
    expect(promotionWords({'promote': 2, 'repeat': 1, 'graduate': 1}), '2 move up, 1 repeats, 1 graduates');
  });
}

Future<void> settle(WidgetTester t) async {
  for (var i = 0; i < 6; i++) {
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 30)));
    await t.pump();
  }
  await t.pumpAndSettle();
}
