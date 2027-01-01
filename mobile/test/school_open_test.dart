// The school's pages and sheets in the open look (docs/spec/
// mobile-app-look.md, "The open look", "The school"): the School tab with
// something waiting, Debtors with two families chosen, one student with a
// plan, a promise and a family that says it paid, and each sheet.

import 'dart:convert';
import 'dart:typed_data';

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:taskiem/chat/chats.dart';
import 'package:taskiem/chat/money_page.dart' show pickStatement;
import 'package:taskiem/main.dart';
import 'package:taskiem/school/close_page.dart';
import 'package:taskiem/school/school_chasing.dart';
import 'package:taskiem/school/school_clearance.dart';
import 'package:taskiem/school/school_money.dart';
import 'package:taskiem/school/school_setup.dart';
import 'package:taskiem/school/school_tab.dart';
import 'package:taskiem/school/students_page.dart';
import 'package:taskiem/theme/theme.dart';

import 'guidelines.dart';
import 'looks.dart';
import 'school_fixture.dart';
import 'support.dart';

typedef _Sent = ({String method, String path, Object? body});

http.Response _j(Object b) => http.Response(jsonEncode(b), 200, headers: {'content-type': 'application/json'});

/// S1 cleared by hand, for the tests that ask.
bool held = false;

/// What the drawings hold beyond the shared stand-in.
Future<http.Response?> _more(http.Request r) async {
  if (r.method == 'POST' && r.url.path == '/v1/schools/students/import') {
    final body = jsonDecode(r.body) as Map<String, dynamic>;
    if ('${body['csv']}'.contains('Ngozi,')) return _j({'hash': 'h7', 'added': 2, 'updated': 1, 'students': [{}, {}, {}], 'families': [{'guardians': [{'name': 'Ngozi Eze'}], 'students': ['Ada Eze', 'Obi Eze'], 'existing': false}, {'guardians': [{'name': 'Musa Bello'}], 'students': ['Kamal Musa'], 'existing': true}]});
    return http.Response(jsonEncode({'error': 'Nothing was saved: 2 lines to fix.', 'total': 2, 'problems': [{'row': 3, 'why': 'No class called “JSS 9A”.'}, {'row': 7, 'why': 'The guardian’s phone number is not a Nigerian mobile number.'}]}), 422, headers: {'content-type': 'application/json'});
  }
  if (r.method == 'POST' && r.url.path == '/v1/schools/clearance-overrides/O/withdraw') return _j({});
  if (r.method != 'GET') return null;
  final p = r.url.path;
  if (held && p == '/v1/schools/students/S1/clearance') {
    return _j({'clearance': {'status': 'cleared', 'reason': 'override', 'balance_kobo': 9600000}, 'overrides': [{'id': 'O', 'reason': 'Scholarship letter coming', 'ends_on': '2026-12-04', 'in_force': true}]});
  }
  Future<Map<String, dynamic>> base() async => jsonDecode((await schoolServer(r))!.body) as Map<String, dynamic>;
  if (p == '/v1/schools/overview') {
    final o = await base();
    (o['overview'] as Map<String, dynamic>).addAll({
      'debtors_kobo': 748500000,
      'pass_through_kobo': 162000000,
      'pass_through': [{'body': 'WAEC', 'kobo': 126000000}, {'body': 'NECO', 'kobo': 36000000}],
    });
    return _j(o);
  }
  if (p == '/v1/schools/payments' && r.url.queryParameters['status'] == 'pending') {
    return _j({'postings': [{'id': 'P1', 'kind': 'cash_posting', 'status': 'pending', 'name': 'Amaka Obi', 'class': 'JSS 1A', 'amount_kobo': 5000000, 'requested_email': 'bisi@greenfield.ng', 'approver': 'Mrs Bello', 'yours': true}]});
  }
  if (p == '/v1/schools/debtors') {
    final o = await base();
    o['totals'] = {'not_due': {'students': 6, 'balance_kobo': 114000000}, '0_7': {'students': 12, 'balance_kobo': 160000000}, '7_14': {'students': 7, 'balance_kobo': 100000000}, '14_30': {'students': 4, 'balance_kobo': 38000000}, 'over_30': {'students': 3, 'balance_kobo': 20000000}};
    return _j(o);
  }
  if (p == '/v1/schools/students/S1/chasing') {
    return _j({'balance_kobo': 9600000, 'days_past_due': 12, 'bucket': '7_14',
      'plan': {'state': 'arrears', 'instalments': [{'amount_kobo': 4000000, 'due_on': '2026-11-06'}, {'amount_kobo': 4000000, 'due_on': '2026-11-27'}, {'amount_kobo': 4000000, 'due_on': '2026-12-11'}], 'paid_since_kobo': 4000000, 'next_due_on': '2026-11-27', 'next_amount_kobo': 4000000},
      'promises': [{'id': 'PR', 'promised_on': '2026-11-20', 'balance_kobo': 9600000, 'status': 'open', 'note': 'After salary'}],
      'reminders': [{'rung': 2, 'balance_kobo': 9600000, 'sent_on': '2026-11-14', 'channels': {'whatsapp': 1, 'sms': 1}}]});
  }
  if (p == '/v1/schools/plans') {
    return _j({'plans': [{'id': 'PL', 'student_id': 'S1', 'name': 'Amaka Obi', 'class': 'JSS 1A', 'status': 'requested', 'owed_kobo': 11400000, 'message': 'Please can we pay in three? My salary comes at month end.', 'created_at': '2026-11-17T07:12:00Z',
      'instalments': [{'amount_kobo': 3200000, 'due_on': '2026-11-27'}, {'amount_kobo': 3200000, 'due_on': '2026-12-11'}, {'amount_kobo': 3200000, 'due_on': '2027-01-08'}]}]});
  }
  if (p == '/v1/schools/claims') {
    return _j({'claims': [{'id': 'CL', 'student_id': 'S1', 'name': 'Amaka Obi', 'class': 'JSS 1A', 'status': 'open', 'amount_kobo': 3000000, 'how': 'transfer', 'paid_on': '2026-11-12', 'note': 'From my husband’s account', 'created_at': '2026-11-13T09:00:00Z', 'looks_like': []}]});
  }
  return null;
}

void main() {
  setUpAll(loadFonts);

  Future<List<_Sent>> open(WidgetTester t, Widget Function(ChatsData c) home, {double height = 844, List<Map<String, dynamic>>? jobs}) async {
    t.view.physicalSize = Size(390, height);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
    final f = Fixture('chats');
    final sent = <_Sent>[];
    final chats = ChatsData(
      f.auth(also: (req) async {
        if (req.method != 'GET') sent.add((method: req.method, path: req.url.path, body: req.body.isEmpty ? null : jsonDecode(req.body)));
        if (jobs != null && req.url.path == '/v1/schools/accounts/jobs') return _j({'jobs': jobs});
        if (jobs != null && req.url.path.startsWith('/v1/schools/accounts/jobs/')) return _j({'job': jobs.first});
        return await _more(req) ?? await schoolServer(req);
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

  testWidgets('the School tab: what needs you, collected for others, owed by debtors on its own when it differs', (t) async {
    await open(t, (c) => SchoolTab(auth: c.auth), height: 2000);
    await looks(t, 'school-full');
    expect(find.text('Amaka Obi, ₦50,000 · Mrs Bello approves'), findsOneWidget);
    expect(find.text('₦1,620,000 in all'), findsOneWidget);
    expect(find.text('WAEC'), findsOneWidget);
    expect(find.text('Owed by debtors'), findsOneWidget);
    await tap(t, find.bySemanticsLabel('Over 30: 3 students').first);
    expect(find.byType(DebtorsPage), findsOneWidget);
    expect(t.widget<DebtorsPage>(find.byType(DebtorsPage)).bucket, 'over_30');
  });

  testWidgets('debtors: two families chosen, what will be sent at the foot, the sheet', (t) async {
    await open(t, (c) => DebtorsPage(auth: c.auth));
    expect(find.text('₦3,180,000 overdue'), findsOneWidget);
    await tap(t, find.bySemanticsLabel('Choose Tolu Adeyemi'));
    await tap(t, find.bySemanticsLabel('Choose Kemi Bello'));
    expect(find.text('Reminder 3, final'), findsOneWidget);
    await looks(t, 'school-debtors-chosen');
    await tap(t, find.text('Send'));
    await looks(t, 'school-remind');
  });

  testWidgets('one student: the green, the account number, family, fees, chasing, clearance, what the family says', (t) async {
    await open(t, (c) => StudentPage(auth: c.auth, id: 'S1'), height: 2000);
    await looks(t, 'school-student');
    expect(find.text('₦114,000 paid'), findsOneWidget);
    expect(find.text('INV-0412'), findsOneWidget);
    expect(find.text('₦40,000 due Fri 27 Nov · 1 of 3 paid'), findsOneWidget);
    expect(find.text('Class history'), findsOneWidget);
    await expectPressable(t);
  });

  testWidgets('one student’s sheets: a payment, a promise, a plan, options, discounts, dismiss, more', (t) async {
    final sent = await open(t, (c) => StudentPage(auth: c.auth, id: 'S1', now: () => DateTime(2026, 11, 17, 10)));
    Future<void> sheet(Finder f, String name, {Future<void> Function()? then}) async {
      await tap(t, f);
      await then?.call();
      await looks(t, name);
      await expectPressable(t);
      Navigator.of(t.element(find.byType(EditableText).evaluate().isEmpty ? find.byType(Text).last : find.byType(EditableText).last)).pop();
      await settle(t);
    }

    await sheet(find.text('Record cash'), 'school-cash', then: () async {
      await t.enterText(find.byType(EditableText).first, '50000');
      await t.pump();
      expect(find.text('A second person approves this'), findsOneWidget);
    });
    await sheet(find.text('A promise'), 'school-promise');
    await sheet(find.text('Look'), 'school-plan');
    await sheet(find.text('Optional items'), 'school-options');
    await sheet(find.text('Discounts'), 'school-discounts');
    await sheet(find.bySemanticsLabel('Dismiss the claim of ₦30,000').first, 'school-dismiss');
    await t.drag(find.byType(Scrollable).first, const Offset(0, 2000));
    await settle(t);
    await sheet(find.bySemanticsLabel('More for Amaka Obi'), 'school-more');
    await tap(t, find.bySemanticsLabel('More for Amaka Obi'));
    await sheet(find.text('Correct the details'), 'school-correct-student');
    expect(sent.where((s) => s.path != '/v1/schools/accounts/issue'), isEmpty, reason: 'looking sends nothing');
  });

  testWidgets('a plan declined needs its note, said in the sheet', (t) async {
    final sent = await open(t, (c) => StudentPage(auth: c.auth, id: 'S1'));
    await tap(t, find.text('Look'));
    await tap(t, find.text('Decline'));
    expect(find.textContaining('write the family why'), findsOneWidget);
    expect(sent, isEmpty);
    await t.enterText(find.byType(EditableText), 'Two parts at most this term');
    await tap(t, find.text('Decline'));
    expect(sent.single.body, {'decision': 'declined', 'note': 'Two parts at most this term'});
    await t.pump(const Duration(seconds: 6));
  });

  testWidgets('a student added: the class picked, the guardian, sent as typed', (t) async {
    final sent = await open(t, (c) => StudentsPage(auth: c.auth));
    await looks(t, 'school-students');
    await tap(t, find.bySemanticsLabel('Add a student'));
    await looks(t, 'school-add-student');
    // The first box is the page's own search, behind the sheet.
    await t.enterText(find.byType(EditableText).at(1), 'Zara Bello');
    await t.enterText(find.byType(EditableText).at(2), 'JSS1A/090');
    await tap(t, find.text('JSS 1A'));
    await looks(t, 'school-class-pick');
    await tap(t, find.text('JSS 1B').last);
    await tap(t, find.text('Add the student'));
    expect(sent.single.body, {'name': 'Zara Bello', 'admission_number': 'JSS1A/090', 'class_id': 'c1'});
    await t.pump(const Duration(seconds: 6));
  });

  testWidgets('payments: one waiting opens as a receipt to approve; declined with a reason', (t) async {
    final sent = await open(t, (c) => PaymentsPage(auth: c.auth));
    await tap(t, find.text('Amaka Obi'));
    await looks(t, 'school-approve');
    expect(find.text('You are the second person'), findsOneWidget);
    await expectPressable(t);
    await tap(t, find.text('Decline'));
    await looks(t, 'school-decline');
    expect(sent, isEmpty, reason: 'the reason first');
    await t.enterText(find.byType(EditableText), 'No slip');
    await tap(t, find.text('Decline it'));
    expect(sent.single.path, '/v1/schools/approvals/P1');
    expect(sent.single.body, {'decision': 'declined', 'reason': 'No slip'});
    await t.pump(const Duration(seconds: 6));
  });

  testWidgets('payments: one decided opens on who recorded it, who decided, when and why', (t) async {
    final sent = await open(t, (c) => PaymentsPage(auth: c.auth));
    await tap(t, find.text('Dami Ogun'));
    expect(find.text('bisi@greenfield.ng'), findsOneWidget);
    expect(find.text('Declined by'), findsOneWidget);
    expect(find.text('Mrs Bello'), findsOneWidget);
    expect(find.text('Why declined'), findsOneWidget);
    expect(find.text('no slip'), findsOneWidget);
    expect(find.text('Decline'), findsNothing);
    await looks(t, 'school-payment-declined');
    await expectPressable(t);
    await tap(t, find.bySemanticsLabel('Close'));
    await tap(t, find.text('Efe Martins'));
    expect(find.descendant(of: find.byType(SchoolPaymentSheet), matching: find.text('Posted')), findsOneWidget);
    expect(find.text('Approved by'), findsOneWidget);
    expect(find.text('R-00431'), findsOneWidget);
    await looks(t, 'school-payment-posted');
    await tap(t, find.text('Open the student’s page'));
    expect(find.byType(StudentPage), findsOneWidget);
    expect(find.byType(SchoolPaymentSheet), findsNothing);
    expect(sent.where((s) => s.path != '/v1/schools/accounts/issue'), isEmpty);
  });

  testWidgets('a clearance given by hand is withdrawn on the student’s page, asked first', (t) async {
    held = true;
    addTearDown(() => held = false);
    final sent = await open(t, (c) => StudentPage(auth: c.auth, id: 'S1'), height: 2400);
    final withdraw = find.text('Withdraw the clearance');
    expect(find.textContaining('Scholarship letter coming'), findsOneWidget);
    await looks(t, 'school-student-cleared');
    await expectPressable(t);
    await tap(t, withdraw);
    await tap(t, find.text('Keep it'));
    expect(sent.where((s) => s.path.endsWith('/withdraw')), isEmpty);
    await tap(t, withdraw);
    held = false;
    await tap(t, find.text('Withdraw it'));
    expect(sent.where((s) => s.path.endsWith('/withdraw')).single.path, '/v1/schools/clearance-overrides/O/withdraw');
    expect(withdraw, findsNothing, reason: 'read again');
    await t.pump(const Duration(seconds: 6));
  });

  testWidgets('clear by override: the reason, and the end of the term unless a day is chosen', (t) async {
    final sent = await open(t, (c) => StudentPage(auth: c.auth, id: 'S1'), height: 2400);
    await tap(t, find.text('Clear'));
    t.view.physicalSize = const Size(390, 844);
    await settle(t);
    await t.enterText(find.byType(EditableText), 'Scholarship letter coming');
    await t.pump();
    await looks(t, 'school-override');
    await tap(t, find.text('Clear them'));
    expect(sent.single.body, {'reason': 'Scholarship letter coming'});
    expect(find.text('Amaka Obi is cleared'), findsOneWidget);
    await t.pump(const Duration(seconds: 6));
  });

  testWidgets('the gate: names to tap, the answer the whole screen, then who was checked', (t) async {
    await open(t, (c) => GateScreen(auth: c.auth, now: () => DateTime.utc(2026, 11, 17, 7, 42)));
    await t.enterText(find.byType(EditableText), 'ama');
    await t.pump(const Duration(milliseconds: 400));
    await settle(t);
    await looks(t, 'school-gate-names');
    await tap(t, find.text('Kamal Musa'));
    await looks(t, 'school-gate-bursar');
    await tap(t, find.text('Check another child'));
    await t.enterText(find.byType(EditableText), 'ama');
    await t.pump(const Duration(milliseconds: 400));
    await settle(t);
    await tap(t, find.text('Amaka Obi'));
    await looks(t, 'school-gate-cleared');
    await t.binding.handlePopRoute();
    await settle(t);
    expect(find.text('Just checked'), findsOneWidget, reason: 'back checks another child, it does not leave the gate');
    await looks(t, 'school-gate');
    await expectPressable(t);
  });

  testWidgets('the gate with no network says so, and waits', (t) async {
    t.view.physicalSize = const Size(390, 844);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
    final f = Fixture('chats');
    final chats = ChatsData(f.auth(also: (req) async => req.url.path.startsWith('/v1/gate/') ? throw http.ClientException('offline') : await schoolServer(req)), now: () => f.at);
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: GateScreen(auth: chats.auth, onSignOut: () {})));
    await settle(t);
    await t.enterText(find.byType(EditableText), 'ama');
    await t.pump(const Duration(milliseconds: 400));
    await settle(t);
    expect(find.text('You’re offline'), findsOneWidget);
    expect(find.text('Sign out'), findsOneWidget);
    await looks(t, 'school-gate-offline');
  });

  testWidgets('the day’s close: what does not reconcile, each thing to fix, how the rest was matched', (t) async {
    await open(t, (c) => CloseDayPage(auth: c.auth, day: '2026-11-16'), height: 1200);
    await looks(t, 'school-close');
    expect(find.text('Close yesterday now'), findsOneWidget);
    await expectPressable(t);
  });

  testWidgets('terms: adding one, the next of the year, its days to choose', (t) async {
    final sent = await open(t, (c) => TermsPage(auth: c.auth));
    await tap(t, find.bySemanticsLabel('Add a class, term or session'));
    await looks(t, 'school-add');
    await tap(t, find.text('A class'));
    await t.enterText(find.byType(EditableText).at(0), 'JSS 1');
    await t.enterText(find.byType(EditableText).at(1), 'C');
    await t.pump();
    await looks(t, 'school-add-class');
    await tap(t, find.text('Add JSS 1C'));
    expect((sent.single.body! as Map)['arm'], 'C');
    expect(find.text('JSS 1C added'), findsOneWidget);
    await t.pump(const Duration(seconds: 6));
    await settle(t);
    await tap(t, find.bySemanticsLabel('Add a class, term or session'));
    await tap(t, find.text('A term'));
    await looks(t, 'school-add-term');
  });

  testWidgets('a session added: its name, sent as typed', (t) async {
    final sent = await open(t, (c) => TermsPage(auth: c.auth));
    await tap(t, find.bySemanticsLabel('Add a class, term or session'));
    await tap(t, find.text('A session'));
    // It offers the year now; typed over, so the picture is the same next year.
    await t.enterText(find.byType(EditableText).first, '2027/2028');
    await t.pump();
    FocusManager.instance.primaryFocus?.unfocus();
    await looks(t, 'school-add-session');
    await tap(t, find.textContaining(RegExp('^Add .*2027/2028')).last);
    expect('${sent.single.body}', contains('2027/2028'));
    await t.pump(const Duration(seconds: 6));
  });

  testWidgets('students from a file: what to fix, or what saving does; saved with the plan it showed', (t) async {
    final was = pickStatement;
    addTearDown(() => pickStatement = was);
    var file = 'Name,Class\nTolu,JSS 9A\n';
    pickStatement = () async => (name: 'students.csv', bytes: Uint8List.fromList(utf8.encode(file)));
    final sent = await open(t, (c) => _Sheet(child: ImportStudentsPage(auth: c.auth)));
    await tap(t, find.text('Open'));
    await looks(t, 'school-import');
    await tap(t, find.text('Choose the CSV file'));
    expect(find.text('Line 3'), findsOneWidget);
    expect(find.text('Nothing was saved: 2 lines to fix.'), findsOneWidget);
    await looks(t, 'school-import-problems');
    file = 'Name,Class\nNgozi,JSS 1A\n';
    await tap(t, find.text('Change'));
    await looks(t, 'school-import-plan');
    await expectPressable(t);
    await tap(t, find.text('Save 3 students'));
    expect((sent.last.body! as Map)['confirm'], 'h7');
    expect(find.text('2 added, 1 updated'), findsOneWidget);
    await t.pump(const Duration(seconds: 6));
  });

  testWidgets('account numbers being issued: how far, and Issue waits', (t) async {
    await open(t, (c) => AccountNumbersPage(auth: c.auth), jobs: [{'id': 'J1', 'status': 'running', 'total': 40, 'issued': 26, 'failed': 1, 'pending': 13}]);
    expect(find.text('Issuing now: 26 of 40'), findsOneWidget);
    expect(find.textContaining(RegExp('^Issue [0-9]+ account')), findsNothing);
    await looks(t, 'school-accounts-running');
    await t.pumpWidget(const SizedBox());
  });

  testWidgets('a term’s days changed: what else it holds is left as it is', (t) async {
    final sent = await open(t, (c) => TermsPage(auth: c.auth), height: 1200);
    await tap(t, find.text('Second term'));
    await tap(t, find.text('Change'));
    await looks(t, 'school-change-term');
    await tap(t, find.text('Save'));
    expect(sent.single.path, '/v1/schools/terms/T2');
    expect(sent.single.body, {'name': 'Second term', 'starts_on': '2027-01-11', 'ends_on': '2027-04-09', 'fees_due_on': '2027-01-25'});
    expect(find.text('Classes and terms'), findsOneWidget, reason: 'back at the terms, read again');
    await t.pump(const Duration(seconds: 6));
  });

  testWidgets('a class’s fees: an item changed on its sheet, and asked before it is lost', (t) async {
    final sent = await open(t, (c) => ClassFeesPage(auth: c.auth, term: const {'id': 'T1', 'name': 'First term', 'state': 'current'}), height: 1100);
    await looks(t, 'school-fees');
    await expectPressable(t);
    await tap(t, find.text('Bus, Ikeja route'));
    await looks(t, 'school-fee-item');
    await tap(t, find.text('Remove this item'));
    expect(find.text('Bus, Ikeja route'), findsNothing);
    await tap(t, find.text('JSS 1B'));
    expect(find.text('Leave JSS 1A’s changes?'), findsOneWidget);
    await tap(t, find.text('Stay'));
    await t.binding.handlePopRoute();
    await settle(t);
    expect(find.text('Leave JSS 1A’s changes?'), findsOneWidget, reason: 'back asks too');
    await tap(t, find.text('Stay'));
    await tap(t, find.text('Save JSS 1A’s fees'));
    expect(((sent.single.body! as Map)['items'] as List).length, 4);
    await t.pump(const Duration(seconds: 6));
  });

  testWidgets('invoice the term: what it will do, who is not in it, then sent', (t) async {
    final sent = await open(t, (c) => TermsPage(auth: c.auth), height: 1100);
    await tap(t, find.text('First term').first);
    await tap(t, find.text('Invoice the term'));
    await looks(t, 'school-invoice-term');
    sent.clear();
    // A discount that waits leaves its student out, unless ticked.
    await tap(t, find.text('Kunle Bakare'));
    expect(sent.single.body, {'anyway': ['N3']});
    sent.clear();
    await tap(t, find.text('Keep as drafts'));
    expect(find.text('The term’s 2 other drafts stay drafts.'), findsOneWidget);
    await tap(t, find.text('Invoice 6 as drafts'));
    expect(sent.single.body, {'confirm': 'h', 'anyway': ['N3'], 'send': false});
    await t.pump(const Duration(seconds: 6));
  });

  testWidgets('promotion: one chosen to repeat, sent with it', (t) async {
    final sent = await open(t, (c) => PromotionPage(auth: c.auth, session: const {'id': 'SE', 'label': '2026/2027'}));
    await tap(t, find.text('Bolu Ade'));
    await looks(t, 'school-promotion-choice');
    await tap(t, find.text('Repeat'));
    await looks(t, 'school-promotion');
    await expectPressable(t);
    await tap(t, find.text('Promote 2026/2027…'));
    await tap(t, find.text('Promote'));
    expect(sent.single.body, {'exceptions': {'S2': 'repeat'}});
    await t.pump(const Duration(seconds: 6));
  });

  testWidgets('school settings: an amount and a reminder’s words, back to the default ones', (t) async {
    final sent = await open(t, (c) => SchoolSettingsPage(auth: c.auth), height: 1300);
    await looks(t, 'school-settings-full');
    await tap(t, find.text('Cash at or above'));
    await looks(t, 'school-amount');
    await t.enterText(find.byType(EditableText), '25,000');
    await t.pump();
    await tap(t, find.text('Save'));
    expect((sent.last.body! as Map)['cash_threshold_naira'], 25000);
    await t.pump(const Duration(seconds: 6));
    await settle(t);
    await tap(t, find.text('2 Firmer'));
    await looks(t, 'school-wording');
    await tap(t, find.text('Use the default words'));
    expect(((sent.last.body! as Map)['reminder_wording'] as Map)['2'], '');
    await t.pump(const Duration(seconds: 6));
  });
}

Future<void> settle(WidgetTester t) async {
  for (var i = 0; i < 6; i++) {
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 20)));
    await t.pump(const Duration(milliseconds: 120));
  }
}

/// A button that opens [child] as the app opens a sheet.
class _Sheet extends StatelessWidget {
  const _Sheet({required this.child});
  final Widget child;

  @override
  Widget build(BuildContext context) => Center(child: GestureDetector(onTap: () => schoolSheet(context, child), child: const Text('Open')));
}
