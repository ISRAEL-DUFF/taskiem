// The school's pages behind the School tab, drawn calm (docs/spec/
// mobile-app-look.md, "The look", "Simple pages"): clearance, payments and
// cash, receipts, classes and terms, one term, a term's invoices, account
// numbers and the school's settings, each with a Nigerian school's data.

import 'dart:convert';

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:taskiem/chat/chats.dart';
import 'package:taskiem/main.dart';
import 'package:taskiem/school/school_clearance.dart';
import 'package:taskiem/school/school_money.dart';
import 'package:taskiem/school/school_setup.dart';
import 'package:taskiem/theme/theme.dart';

import 'looks.dart';
import 'school_fixture.dart';
import 'support.dart';

http.Response _j(Object b) => http.Response(jsonEncode(b), 200, headers: {'content-type': 'application/json'});

Map<String, dynamic> _invoice(String id, String n, String adm, String c, String status, int total, int paid) => {
  'invoice_id': 'I$id', 'number': 'INV-04$id', 'status': status, 'term_id': 'T1', 'term': 'First term', 'student_id': 'S$id', 'admission_number': adm, 'name': n,
  'class_id': 'c0', 'class': c, 'total_kobo': total, 'paid_kobo': paid, 'due_kobo': total - paid, 'sent_at': '2026-09-08T08:00:00Z',
};

/// The term's invoices, as the server lists them.
Future<http.Response?> _more(http.Request r) async {
  if (r.method == 'GET' && r.url.path == '/v1/schools/terms/T1/invoices') {
    return _j({'revealed': true, 'invoices': [
      _invoice('12', 'Amaka Obi', 'JSS1A/014', 'JSS 1A', 'part_paid', 21000000, 11400000),
      _invoice('18', 'Bolu Ade', 'JSS1A/021', 'JSS 1A', 'paid', 21000000, 21000000),
      _invoice('22', 'Tolu Adeyemi', 'JSS2A/009', 'JSS 2A', 'overdue', 18450000, 0),
      _invoice('25', 'Kemi Bello', 'P4/027', 'Primary 4', 'sent', 15200000, 0),
      _invoice('31', 'Chidi Okafor', 'SS1B/007', 'SS 1B', 'draft', 19000000, 0),
    ]});
  }
  return null;
}

void main() {
  setUpAll(loadFonts);

  Future<void> open(WidgetTester t, Widget Function(ChatsData c) home) async {
    t.view.physicalSize = const Size(390, 1600);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
    final f = Fixture('chats');
    final chats = ChatsData(f.auth(also: (req) async => await _more(req) ?? await schoolServer(req)), now: () => f.at);
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: home(chats)));
    await settle(t);
  }

  testWidgets('clearance: cleared of all on top, who is not, and why', (t) async {
    await open(t, (c) => ClearancePage(auth: c.auth));
    expect(find.bySemanticsLabel('341 of 418 cleared'), findsOneWidget);
    await t.tap(find.text('Everyone'));
    await settle(t);
    expect(find.text('Tolu Adeyemi'), findsOneWidget);
    expect(find.text('Dami Ogun'), findsOneWidget);
    expect(find.text('By override · Primary 4'), findsOneWidget);
    expect(find.text('until 4 Dec'), findsOneWidget);
    expect(find.text('On a plan'), findsOneWidget);
    expect(find.text('Withdraw the clearance'), findsNothing, reason: 'on the student’s page');
    await looks(t, 'school-clearance');
  });

  testWidgets('payments and cash: waiting, posted and declined, as words', (t) async {
    await open(t, (c) => PaymentsPage(auth: c.auth));
    expect(find.textContaining('Amaka Obi'), findsWidgets);
    expect(find.text('Waiting · Cash · JSS 1A'), findsOneWidget);
    expect(find.text('Declined · No slip'), findsOneWidget);
    await looks(t, 'school-payments');
  });

  testWidgets('receipts: each with its amount and what is left', (t) async {
    await open(t, (c) => ReceiptsPage(auth: c.auth));
    expect(find.textContaining('R-00433'), findsOneWidget);
    await looks(t, 'school-receipts');
  });

  testWidgets('classes and terms, then one term', (t) async {
    await open(t, (c) => TermsPage(auth: c.auth));
    expect(find.text('First term'), findsNWidgets(2), reason: 'in the year, and over its fees and invoices');
    expect(find.text('JSS 1A'), findsOneWidget);
    await looks(t, 'school-terms');
    await t.tap(find.text('First term').first);
    await settle(t);
    expect(find.text('Invoices'), findsOneWidget);
    await looks(t, 'school-term');
  });

  testWidgets('a term’s invoices: billed and still due, each invoice', (t) async {
    await open(t, (c) => TermInvoicesPage(auth: c.auth, term: const {'id': 'T1', 'name': 'First term', 'state': 'current'}));
    expect(find.text('Tolu Adeyemi'), findsOneWidget);
    await looks(t, 'school-term-invoices');
  });

  testWidgets('account numbers: issued of all, who cannot yet', (t) async {
    await open(t, (c) => AccountNumbersPage(auth: c.auth));
    expect(find.bySemanticsLabel('402 of 418 issued'), findsOneWidget);
    await looks(t, 'school-account-numbers');
  });

  testWidgets('school settings: the second person, families, reminders', (t) async {
    await open(t, (c) => SchoolSettingsPage(auth: c.auth));
    expect(find.text('Cash at or above'), findsOneWidget);
    await looks(t, 'school-settings');
  });
}

Future<void> settle(WidgetTester t) async {
  for (var i = 0; i < 6; i++) {
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 30)));
    await t.pump();
  }
  await t.pumpAndSettle();
}
