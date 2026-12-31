// The school on the phone (the drawings' School tab, a student, money at
// the desk, chasing, the gate): what each screen shows from the server's
// answers and what it sends.

import 'dart:async';
import 'dart:convert';

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:taskiem/api/api.g.dart' show ChatAlert, GetChatBriefingResponse;
import 'package:taskiem/chat/alerts.dart';
import 'package:taskiem/chat/chats.dart';
import 'package:taskiem/kit/mobile.dart' show TkScreen;
import 'package:taskiem/kit/open_stock.dart' show TkCountBox;
import 'package:taskiem/main.dart';
import 'package:taskiem/school/close_page.dart';
import 'package:taskiem/school/school_chasing.dart';
import 'package:taskiem/school/school_clearance.dart';
import 'package:taskiem/school/school_money.dart';
import 'package:taskiem/school/school_setup.dart';
import 'package:taskiem/school/school_tab.dart';
import 'package:taskiem/school/school_words.dart';
import 'package:taskiem/school/students_page.dart';
import 'package:taskiem/theme/theme.dart';

import 'looks.dart';
import 'saved_stub.dart';
import 'school_fixture.dart';
import 'support.dart';

typedef Sent = ({String method, String path, Map<String, String> headers, Object? body});

http.Response _json(Object b, [int s = 200]) => http.Response(jsonEncode(b), s, headers: {'content-type': 'application/json'});

void main() {
  setUpAll(loadFonts);

  test('the words: how late, which reminder, a hidden name', () {
    expect(rungFor(3), 1);
    expect(rungFor(12), 2);
    expect(rungFor(41), 3);
    expect(lateWords(1), '1 day late');
    expect(lateWords(41), '41 days late');
    expect(lateWords(0), 'not yet due');
    expect(nameOr({'name': 'A•••a O••', 'admission_number': 'JSS1A/014'}), 'JSS1A/014', reason: 'a masked name gives way to the admission number');
    expect(nameOr({'name': 'Amaka Obi', 'admission_number': 'JSS1A/014'}), 'Amaka Obi');
    expect(studentLine({'admission_number': 'JSS1A/014', 'class': 'JSS 1A'}), 'JSS1A/014 · JSS 1A');
  });

  Future<List<Sent>> open(WidgetTester t, Widget Function(ChatsData c) home, {Future<http.Response?> Function(http.Request r)? also}) async {
    t.view.physicalSize = const Size(390, 2400);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
    final f = Fixture('chats');
    final sent = <Sent>[];
    final chats = ChatsData(
      f.auth(also: (req) async {
        if (req.method != 'GET') sent.add((method: req.method, path: req.url.path, headers: req.headers, body: req.body.isEmpty ? null : jsonDecode(req.body)));
        return await also?.call(req) ?? await schoolServer(req);
      }),
      now: () => f.at,
    );
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: home(chats)));
    await settle(t);
    return sent;
  }

  testWidgets('the School tab: the term, what came in, what is owed, where to go', (t) async {
    await open(t, (c) => SchoolTab(auth: c.auth));
    await looks(t, 'school');
    expect(find.text('First term · 2026/2027'), findsOneWidget);
    expect(find.text('₦18,420,000'), findsOneWidget);
    expect(find.text('Tolu Adeyemi'), findsOneWidget, reason: 'owing the most');
    expect(find.text('Debtors and reminders'), findsOneWidget);
    await t.tap(find.text('Debtors and reminders'));
    await settle(t);
    await looks(t, 'school-debtors');
    expect(find.text('Debtors'), findsWidgets);
    expect(find.text('Kemi Bello'), findsOneWidget);
  });

  testWidgets('one student: what is owed, their account; cash recorded once with a key', (t) async {
    final sent = await open(t, (c) => StudentPage(auth: c.auth, id: 'S1'));
    expect(find.text('Amaka Obi'), findsWidgets);
    expect(find.text('₦96,000'), findsWidgets);
    expect(find.text('9012 345 678'), findsOneWidget);
    await t.tap(find.text('Record cash'));
    await settle(t);
    expect(find.text('Record a payment'), findsOneWidget);
    await t.enterText(find.byType(EditableText).first, '50000');
    await t.pump();
    await t.tap(find.text('Post the payment'));
    await settle(t);
    final post = sent.singleWhere((s) => s.path == '/v1/schools/payments');
    expect(post.headers['Idempotency-Key'] ?? post.headers['idempotency-key'], isNotEmpty);
    final body = post.body! as Map<String, dynamic>;
    expect(body['student'], 'S1');
    expect(body['amount_kobo'], 5000000);
    expect(body['how'], 'cash');
    await t.pump(const Duration(seconds: 6));
  });

  testWidgets('cash corrected after an answer that was lost: never recorded twice, and what the server posted is said', (t) async {
    final keys = <String?>[];
    await open(t, (c) => StudentPage(auth: c.auth, id: 'S1'), also: (r) async {
      if (r.method != 'POST' || r.url.path != '/v1/schools/payments') return null;
      keys.add(r.headers['Idempotency-Key'] ?? r.headers['idempotency-key']);
      if (keys.length < 3) return _json({'error': 'no answer'}, 504);
      return keys.length == 3
          ? _json({'error': 'this payment was already recorded as ₦50,000'}, 409)
          : _json({'posting': {'status': 'posted', 'amount_kobo': 499900}}, 201);
    });
    await t.tap(find.text('Record cash'));
    await settle(t);
    await t.enterText(find.byType(EditableText).first, '50000');
    await t.pump();
    await t.tap(find.text('Post the payment'));
    await settle(t);
    await t.tap(find.text('Post the payment'));
    await settle(t);
    await t.enterText(find.byType(EditableText).first, '5000');
    await t.pump();
    await t.tap(find.text('Post the payment'));
    await settle(t);
    expect(keys, hasLength(3));
    expect(keys[1], keys[0], reason: 'the same payment tried again');
    expect(keys[2], keys[0], reason: 'the first may be recorded: the server says so, and records no second');
    expect(find.textContaining('already recorded as ₦50,000'), findsOneWidget);
    await t.tap(find.text('Post the payment'));
    await settle(t);
    expect(keys[3], isNot(keys[0]), reason: 'told, and posted all the same: another payment');
    expect(find.text('Posted ₦4,999 towards their fees'), findsOneWidget);
    await t.pump(const Duration(seconds: 6));
  });

  testWidgets('one student whose balance and account did not load: said, never “nothing to pay”; tried again', (t) async {
    var down = true;
    await open(t, (c) => StudentPage(auth: c.auth, id: 'S1'), also: (r) async {
      final p = r.url.path;
      return down && (p.endsWith('/chasing') || p.endsWith('/accounts') || p.endsWith('/discounts')) ? _json({'error': 'The server is busy.'}, 503) : null;
    });
    expect(find.text('Nothing to pay'), findsNothing);
    expect(find.text('₦0'), findsNothing);
    expect(find.text('What is left to pay did not load'), findsOneWidget);
    expect(find.text('Not issued yet'), findsNothing);
    expect(find.text('Issue'), findsNothing);
    expect(find.text('Discounts'), findsNothing);
    expect(find.text('Tuition'), findsOneWidget, reason: 'what did load is there');
    down = false;
    await t.tap(find.text('Try again'));
    await settle(t);
    expect(find.text('₦96,000'), findsWidgets);
    expect(find.text('9012 345 678'), findsOneWidget);
    expect(find.text('What is left to pay did not load'), findsNothing);
  });

  testWidgets('a discount refused after its sheet is closed: said on the page', (t) async {
    final wait = Completer<void>();
    await open(t, (c) => StudentPage(auth: c.auth, id: 'S1'), also: (r) async {
      if (r.method != 'POST' || !r.url.path.endsWith('/discounts')) return null;
      await wait.future;
      return _json({'error': 'That discount was refused.'}, 422);
    });
    await t.tap(find.text('Discounts'));
    await settle(t);
    final boxes = find.byType(EditableText);
    await t.enterText(boxes.at(0), '20');
    await t.enterText(boxes.at(1), 'Bursary');
    await t.pump();
    await t.tap(find.text('Give the discount'));
    await t.pump();
    await t.tap(find.text('Close'));
    await settle(t);
    expect(find.text('Give the discount'), findsNothing);
    wait.complete();
    await settle(t);
    expect(find.text('That discount was refused.'), findsOneWidget);
    await t.pump(const Duration(seconds: 6));
  });

  testWidgets('a request decided after its sheet is put away: a refusal is said, a yes reads the page again', (t) async {
    var wait = Completer<void>();
    var refuse = true;
    var reads = 0;
    await open(t, (c) => PaymentsPage(auth: c.auth), also: (r) async {
      if (r.method == 'GET' && r.url.path == '/v1/schools/payments') reads++;
      if (r.method != 'POST' || !r.url.path.startsWith('/v1/schools/approvals/')) return null;
      await wait.future;
      return refuse ? _json({'error': 'Someone decided it already.'}, 409) : _json({'request': {}});
    });
    Future<void> approveAndLeave() async {
      await t.tap(find.text('Amaka Obi'));
      await settle(t);
      await t.tap(find.text('Approve ₦50,000'));
      await t.pump();
      await t.tap(find.bySemanticsLabel('Close').last);
      await settle(t);
      expect(find.text('Approve ₦50,000'), findsNothing);
    }

    await approveAndLeave();
    wait.complete();
    await settle(t);
    expect(find.text('Someone decided it already.'), findsOneWidget);
    await t.pump(const Duration(seconds: 6));

    refuse = false;
    wait = Completer<void>();
    final before = reads;
    await approveAndLeave();
    wait.complete();
    await settle(t);
    expect(reads, before + 1);
    expect(t.takeException(), isNull);
  });

  testWidgets('payments: an answer that comes late does not take the place of the filter chosen since', (t) async {
    final late = Completer<void>();
    await open(t, (c) => PaymentsPage(auth: c.auth), also: (r) async {
      if (r.url.path != '/v1/schools/payments') return null;
      final posted = r.url.queryParameters['status'] == 'posted';
      if (posted) await late.future;
      return _json({'postings': [if (posted) {'id': 'x', 'name': 'Efe Martins', 'kind': 'cash_posting', 'status': 'posted', 'amount_kobo': 100, 'requested_at': '2026-11-20T10:00:00Z', 'details': <String, Object>{}}]});
    });
    await t.tap(find.text('Posted').first);
    await t.pump(const Duration(milliseconds: 100));
    await t.tap(find.text('Waiting').first);
    await t.pump(const Duration(milliseconds: 100));
    late.complete();
    await settle(t);
    expect(find.text('Efe Martins'), findsNothing);
    expect(find.text('Nothing waiting for a second person.'), findsOneWidget);
  });

  testWidgets('receipts: as many as the server gives, and that there may be more', (t) async {
    String? limit;
    await open(t, (c) => ReceiptsPage(auth: c.auth), also: (r) async {
      if (r.url.path != '/v1/schools/receipts') return null;
      limit = r.url.queryParameters['limit'];
      return _json({'receipts': [for (var i = 0; i < 500; i++) {'id': 'R$i', 'number': 'R-$i', 'amount_kobo': 100, 'name': 'Efe Martins', 'how': 'cash', 'paid_at': '2026-11-16T10:00:00Z', 'balance_after_kobo': 0}]});
    });
    expect(limit, '500');
    expect(find.textContaining('These are the latest 500.', skipOffstage: false), findsOneWidget);
  });

  testWidgets('a receipt sent to the family again: asked first, with a key; why when nobody got it', (t) async {
    var limited = true;
    final sent = await open(t, (c) => ReceiptsPage(auth: c.auth), also: (r) async {
      if (r.url.path == '/v1/schools/receipts/R1/send') return _json(limited ? {'number': 'R-1', 'channels': {}, 'expires_at': '2027-01-01T00:00:00Z', 'nobody': true, 'limited': true} : {'number': 'R-1', 'channels': {'sms': 1}, 'expires_at': '2027-01-01T00:00:00Z'});
      if (r.url.path != '/v1/schools/receipts') return null;
      return _json({'receipts': [
        {'id': 'R1', 'number': 'R-1', 'amount_kobo': 100, 'name': 'Efe Martins', 'how': 'cash', 'paid_at': '2026-11-16T00:00:00Z', 'balance_after_kobo': 0},
        {'id': 'R2', 'number': 'R-2', 'amount_kobo': 100, 'name': 'Efe Martins', 'how': 'cash', 'paid_at': '2026-11-16T10:00:00Z', 'balance_after_kobo': 0, 'voided': true},
      ]});
    });
    expect(find.text('16 Nov'), findsOneWidget, reason: 'the day alone was given: no hour is made up');
    expect(find.bySemanticsLabel(RegExp('^Receipt R-2.*voided: open its PDF')), findsOneWidget, reason: 'a voided one is not sent again');
    Future<void> again() async {
      await t.tap(find.bySemanticsLabel(RegExp('^Receipt R-1, ')));
      await settle(t);
      await t.tap(find.text('Send the receipt again'));
      await settle(t);
    }

    await again();
    expect(find.text('Send receipt R-1 again?'), findsOneWidget);
    expect(sent, isEmpty, reason: 'asked first');
    await t.tap(find.text('Send it'));
    await settle(t);
    expect(sent.single.path, '/v1/schools/receipts/R1/send');
    expect(sent.single.headers['Idempotency-Key'] ?? sent.single.headers['idempotency-key'], isNotEmpty);
    expect(find.textContaining('Send it again after the hour'), findsOneWidget);
    await t.pump(const Duration(seconds: 6));
    limited = false;
    await again();
    await t.tap(find.text('Send it'));
    await settle(t);
    expect(find.text('The receipt is sent to the family'), findsOneWidget);
    await t.pump(const Duration(seconds: 6));
  });

  testWidgets('payments: one undone since says so; families not sent receipts, said with the way to turn it on', (t) async {
    await open(t, (c) => PaymentsPage(auth: c.auth), also: (r) async => r.method != 'GET' || r.url.path != '/v1/schools/payments'
        ? null
        : _json({'receipts_go_out': false, 'postings': [
            {'id': 'P1', 'kind': 'cash_posting', 'status': 'posted', 'name': 'Amaka Obi', 'class': 'JSS 1A', 'amount_kobo': 500000, 'undone_kobo': 500000, 'details': {'how': 'cash'}, 'requested_at': '2026-11-16T10:00:00Z'},
          ]}));
    expect(find.text('Families are not being sent receipts'), findsOneWidget);
    expect(find.textContaining('Undone', findRichText: true), findsOneWidget);
    await t.tap(find.textContaining('Amaka Obi'));
    await settle(t);
    expect(find.text('Undone: it no longer counts towards the fees'), findsOneWidget);
  });

  testWidgets('a student: claims answered, with what the family was told; a new account number after the connection changed', (t) async {
    final sent = await open(t, (c) => StudentPage(auth: c.auth, id: 'S1'), also: (r) async {
      if (r.url.path == '/v1/schools/claims') {
        return _json({'claims': [
          {'id': 'C1', 'status': 'dismissed', 'amount_kobo': 3000000, 'how': 'cash', 'paid_on': '2026-11-12', 'resolution_reason': 'No cash that day', 'family_note': 'No cash that day'},
          {'id': 'C2', 'status': 'matched', 'amount_kobo': 200000, 'how': 'transfer', 'paid_on': '2026-11-10'},
        ]});
      }
      if (r.method == 'GET' && r.url.path == '/v1/schools/students/S1/accounts') {
        return _json({'issuing_connection': 'paystack/main', 'accounts': [{'connection': 'iswallet/main', 'status': 'issued', 'account_number': '9012345678', 'bank_name': 'Wema Bank', 'account_name': 'Greenfield Sch/Amaka Obi'}]});
      }
      return null;
    });
    expect(find.text('The family says it paid'), findsNothing, reason: 'nothing is open');
    expect(find.text('₦30,000 in cash'), findsOneWidget);
    expect(find.textContaining('the family was told: No cash that day'), findsOneWidget);
    expect(find.text('Found'), findsOneWidget);
    expect(find.text('9012 345 678'), findsOneWidget, reason: 'the old number still works');
    expect(find.text('Their new account number'), findsOneWidget);
    await t.tap(find.bySemanticsLabel('Issue the account number'));
    await settle(t);
    expect(sent.single.path, '/v1/schools/students/S1/account');
    await t.pump(const Duration(seconds: 6));
  });

  testWidgets('an account number through a payments account that asks for a parent’s BVN or NIN: asked first, as on the web', (t) async {
    final sent = await open(t, (c) => StudentPage(auth: c.auth, id: 'S1'), also: (r) async {
      if (r.method == 'GET' && r.url.path == '/v1/schools/students/S1/accounts') return _json({'issuing_connection': 'flutterwave/main', 'accounts': <Object>[]});
      if (r.url.path == '/v1/settings/schools') return _json({'issuers': [{'connection': 'flutterwave/main', 'needs_bvn': true}]});
      return null;
    });
    await t.tap(find.bySemanticsLabel('Issue the account number'));
    await settle(t);
    expect(find.text('A parent’s BVN or NIN'), findsOneWidget);
    expect(sent, isEmpty);
    await t.tap(find.text('Issue the account number'));
    await settle(t);
    expect(find.text('Give a parent’s BVN or NIN.'), findsOneWidget);
    await snap(t, 'parent-id');
    await t.enterText(find.byType(EditableText).first, '22212345678');
    await t.tap(find.text('Issue the account number'));
    await settle(t);
    expect(sent.single.path, '/v1/schools/students/S1/account');
    expect(sent.single.body, {'bvn': '22212345678'});
    await t.pump(const Duration(seconds: 6));
  });

  testWidgets('students: the classes did not load; asked for again before one is added, and by the filter', (t) async {
    var down = true;
    await open(t, (c) => StudentsPage(auth: c.auth), also: (r) async => down && r.url.path == '/v1/schools/classes' ? _json({'error': 'The server is busy.'}, 503) : null);
    await t.tap(find.bySemanticsLabel('Add a student'));
    await settle(t);
    expect(find.text('The classes did not load. The server is busy.'), findsOneWidget);
    expect(find.text('Add the student'), findsNothing);
    await t.pump(const Duration(seconds: 6));
    down = false;
    await t.tap(find.text('All classes'));
    await settle(t);
    expect(find.text('JSS 2A'), findsWidgets);
  });

  testWidgets('fees: not loaded, tried again; no amount typed while they are saved is lost', (t) async {
    var down = true;
    final wait = Completer<void>();
    await open(t, (c) => ClassFeesPage(auth: c.auth, term: const {'id': 'T1', 'name': 'First term', 'state': 'current'}), also: (r) async {
      if (r.method == 'PUT') {
        await wait.future;
        return _json({'drafts_updated': 0});
      }
      return down && r.url.path.endsWith('/fees') ? _json({'error': 'The server is busy.'}, 503) : null;
    });
    expect(find.text('Couldn’t load the fees'), findsOneWidget);
    down = false;
    await t.tap(find.text('Try again'));
    await settle(t);
    await t.enterText(find.byType(EditableText).first, '160,000');
    await t.pump();
    await t.tap(find.text('Save JSS 1A’s fees'));
    await t.pump();
    expect(t.widgetList<TkCountBox>(find.byType(TkCountBox)).any((b) => b.enabled), isFalse, reason: 'shut while they are saved');
    wait.complete();
    await settle(t);
    expect(t.widgetList<TkCountBox>(find.byType(TkCountBox)).every((b) => b.enabled), isTrue);
    await t.pump(const Duration(seconds: 6));
  });

  testWidgets('debtors: two chosen, the reminder their lateness calls for', (t) async {
    final sent = await open(t, (c) => DebtorsPage(auth: c.auth));
    await t.tap(find.bySemanticsLabel('Choose Tolu Adeyemi'));
    await t.tap(find.bySemanticsLabel('Choose Kemi Bello'));
    await t.pump();
    expect(find.text('2 students chosen'), findsOneWidget);
    await t.tap(find.text('Send'));
    await settle(t);
    // Asked first what it will do: the words, and who is left out and why.
    expect(find.text('Left out'), findsOneWidget);
    expect(find.text('a promise to pay by 27 Nov 2026'), findsOneWidget);
    await t.tap(find.text('Send to 1 family'));
    await settle(t);
    final post = sent.singleWhere((s) => s.path == '/v1/schools/reminders');
    final body = post.body! as Map<String, dynamic>;
    expect(body['students'], ['S2', 'S3']);
    expect(body['rung'], 3, reason: 'the latest of them is 41 days late');
    await t.pump(const Duration(seconds: 6));
  });

  testWidgets('the gate: a name, then Cleared; never an amount', (t) async {
    await open(t, (c) => GateScreen(auth: c.auth, onSignOut: () {}));
    await t.enterText(find.byType(EditableText), 'ama');
    await t.pump(const Duration(milliseconds: 400));
    await settle(t);
    await t.tap(find.text('Amaka Obi'));
    await settle(t);
    expect(find.text('Cleared'), findsOneWidget);
    expect(find.bySemanticsLabel('Cleared. Come in. Amaka Obi, JSS 1A'), findsOneWidget);
    await t.tap(find.text('Check another child'));
    await settle(t);
    expect(find.text('Check another child'), findsNothing);
    expect(find.text('Amaka Obi'), findsWidgets, reason: 'in the list just checked');
    expect(find.text('Just checked'), findsOneWidget);
  });

  testWidgets('the gate will not show an answer carrying an amount', (t) async {
    await open(
      t,
      (c) => GateScreen(auth: c.auth, onSignOut: () {}),
      also: (r) async => r.url.path == '/v1/gate/students/S1'
          ? http.Response(jsonEncode({'student_id': 'S1', 'name': 'Amaka Obi', 'class': 'JSS 1A', 'status': 'cleared', 'balance_kobo': 9600000}), 200, headers: {'content-type': 'application/json'})
          : null,
    );
    await t.enterText(find.byType(EditableText), 'ama');
    await t.pump(const Duration(milliseconds: 400));
    await settle(t);
    await t.tap(find.text('Amaka Obi'));
    await settle(t);
    expect(find.text('Cleared'), findsNothing);
    expect(find.textContaining('₦'), findsNothing);
  });

  testWidgets('the day’s close: each thing to fix in words, with Fix it', (t) async {
    await open(t, (c) => CloseDayPage(auth: c.auth, day: '2026-11-16'));
    expect(find.text('Does not reconcile'), findsWidgets, reason: 'the label over the figure, and the line');
    expect(find.text('Transfer from ADEBAYO O.'), findsOneWidget);
    expect(find.text('Not matched · no student’s account; ref 118204'), findsOneWidget);
    expect(find.text('Cash for JSS1A/014'), findsOneWidget);
    expect(find.text('Waits for a second person · asked by Bisi at 15:40'), findsOneWidget);
    expect(find.text('Fix it'), findsWidgets);
  });

  test('the close’s sentences as the server writes them: a name and a line, nothing lost', () {
    expect(closeItemWords('pending', '₦20,000 posted for JSS1A/014 (cash) waits for a second person since 2 Jan'), ('Cash for JSS1A/014', 'Waits for a second person since 2 Jan'));
    expect(closeItemWords('pending', 'a discount of ₦5,000 for JSS1A/014 waits for a second person'), ('Discount for JSS1A/014', 'Waits for a second person'));
    expect(closeItemWords('claims', 'the family of JSS1A/014 says it paid ₦30,000 by transfer on Thu 12 Nov; the money is not found yet'), ('The family of JSS1A/014 says it paid', 'By transfer on Thu 12 Nov · the money is not found yet'));
    expect(closeItemWords('pending', '₦20,000 posted for JSS1A/014 (cash) waits for a second person since 2 Jan', money: false).$1, '₦20,000 posted for JSS1A/014 (cash) waits for a second person since 2 Jan', reason: 'no amount beside it: whole');
    expect(closeItemWords('problem_list', 'receipt R-1 (JSS1A/014, ₦5) is still valid although its payment was reversed'), ('Receipt R-1 (JSS1A/014, ₦5) is still valid although its payment was reversed', 'Does not reconcile'));
  });

  testWidgets('students: the list and its count', (t) async {
    await open(t, (c) => StudentsPage(auth: c.auth));
    expect(find.text('418 students'), findsOneWidget);
    expect(find.text('Dami Ogun'), findsOneWidget);
    expect(find.text('Withdrawn'), findsWidgets);
  });

  testWidgets('a student added: the guardian’s phone from a saved person', (t) async {
    final stub = SavedStub(mine: [savedThing('M1', 'mine', 'person', 'mrs-ogun', 'Mrs Ogun', '••4567', {'phone': '08031234567', 'email': 'ogun@example.com'})]);
    await open(t, (c) => StudentsPage(auth: c.auth), also: (r) async => stub.answer(r));
    await t.tap(find.bySemanticsLabel('Add a student'));
    await settle(t);
    await t.tap(find.bySemanticsLabel('Pick a saved phone number for the guardian'));
    await settle(t);
    expect(find.text('Saved phone numbers'), findsOneWidget);
    await t.tap(find.text('Mrs Ogun'));
    await settle(t);
    expect(find.text('08031234567'), findsOneWidget);
    expect(find.text('ogun@example.com'), findsNothing, reason: 'the phone only');
  });

  testWidgets('in the Taskiem chat: the school’s briefing, and cash waiting for this person', (t) async {
    final sent = await open(
      t,
      (c) => TkScreen(title: 'Taskiem', children: [
        BriefingCard(briefing: GetChatBriefingResponse.fromJson(schoolBriefing), auth: c.auth),
        AlertCards(alerts: [ChatAlert.fromJson(schoolApprovalAlert)], auth: c.auth, now: DateTime.utc(2026, 11, 17, 6, 5)),
      ]),
    );
    expect(find.text('Fees collected yesterday'), findsOneWidget);
    expect(find.text('₦612,000'), findsOneWidget);
    expect(find.text('71% of First term’s fees in · the close reconciles'), findsOneWidget);
    expect(find.text('341 of 418'), findsOneWidget);
    expect(find.text('Bisi asks: cash for JSS1A/014'), findsOneWidget);
    expect(find.text('₦50,000'), findsWidgets);
    await t.tap(find.text('Approve').last);
    await settle(t);
    expect(find.text('You are the second person'), findsOneWidget);
    await t.tap(find.text('Approve ₦50,000'));
    await settle(t);
    final post = sent.singleWhere((s) => s.path == '/v1/schools/approvals/P1');
    expect((post.body! as Map<String, dynamic>)['decision'], 'approved');
    await t.pump(const Duration(seconds: 2));
  });

  testWidgets('a payment plan approved in fewer parts: the same total, on the family’s days', (t) async {
    final sent = await open(
      t,
      (c) => PlanSheet(auth: c.auth, plan: const {
        'id': 'PL', 'name': 'Tolu Adeyemi', 'class': 'JSS 2A', 'created_at': '2026-11-17T07:12:00Z',
        'instalments': [{'amount_kobo': 6150000, 'due_on': '2026-11-27'}, {'amount_kobo': 6150000, 'due_on': '2026-12-11'}, {'amount_kobo': 6150000, 'due_on': '2027-01-08'}],
      }),
    );
    expect(find.text('by Fri 11 Dec'), findsOneWidget);
    await t.tap(find.bySemanticsLabel(RegExp(r'^2$')).first);
    await t.pump();
    expect(find.text('₦92,250'), findsNWidgets(2));
    expect(find.text('by Fri 11 Dec'), findsNothing, reason: 'two parts: the first day and the last');
    await t.tap(find.text('Approve the plan'));
    await settle(t);
    final body = sent.singleWhere((s) => s.path == '/v1/schools/plans/PL').body! as Map<String, dynamic>;
    expect(body['decision'], 'approved');
    expect(body['instalments'], [{'amount_kobo': 9225000, 'due_on': '2026-11-27'}, {'amount_kobo': 9225000, 'due_on': '2027-01-08'}]);
    await t.pump(const Duration(seconds: 6));
  });

  testWidgets('a class’s fees: the classes across the top, an amount changed and saved', (t) async {
    final sent = await open(t, (c) => ClassFeesPage(auth: c.auth, term: const {'id': 'T1', 'name': 'First term', 'state': 'current'}));
    expect(find.text('Fees for First term'), findsOneWidget);
    expect(find.text('Collected for WAEC'), findsOneWidget);
    expect(find.text('Every student pays'), findsOneWidget);
    expect(find.text('₦190,000'), findsNWidgets(2), reason: 'under the class’s name, and what the items come to');
    expect(find.text('₦15,000 of it is for WAEC'), findsOneWidget);
    expect(find.text('₦35,000 more is optional'), findsOneWidget);
    await t.enterText(find.byType(EditableText).first, '160,000');
    await t.pump();
    await t.tap(find.text('Save JSS 1A’s fees'));
    await settle(t);
    final put = sent.singleWhere((s) => s.path == '/v1/schools/terms/T1/fees/c0');
    final items = (put.body! as Map<String, dynamic>)['items'] as List;
    expect(items.first, {'name': 'Tuition', 'amount_kobo': 16000000, 'kind': 'required'});
    expect(items.last, {'name': 'WAEC registration', 'amount_kobo': 1500000, 'kind': 'required', 'pass_through_for': 'WAEC'});
    await t.pump(const Duration(seconds: 6));
  });

  testWidgets('promotion: each class and where it goes, and the exceptions', (t) async {
    await open(t, (c) => PromotionPage(auth: c.auth, session: const {'id': 'SE', 'label': '2026/2027'}));
    expect(find.bySemanticsLabel('JSS 1A to JSS 2A, 32 students'), findsOneWidget);
    expect(find.bySemanticsLabel('SS 3A to Graduate, 24 students'), findsOneWidget);
    expect(find.text('Exceptions'), findsOneWidget);
    expect(find.textContaining('At the end of 2026/2027'), findsOneWidget);
  });
}

Future<void> settle(WidgetTester t) async {
  for (var i = 0; i < 6; i++) {
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 30)));
    await t.pump();
  }
  await t.pumpAndSettle();
}
