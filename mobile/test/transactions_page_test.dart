// Transactions (docs/spec/transactions-page.md; the web's
// pages/Transactions.tsx), as a phone bank's list: every payment in and
// out, in one run with each row's day, in, out and net for what is shown; the
// search always in view and Filters beside it (when, in or out, status,
// account, matched), the filters on as chips with ✕ and Clear; more on a
// tap; Export as a PDF statement or a CSV of exactly what is shown; one
// transaction on its own page; and Money's own row to it.

import 'dart:convert';
import 'dart:typed_data';

import 'package:flutter/services.dart' show SystemChannels;
import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:taskiem/api/api.g.dart' show ListMoneyEntriesResponseEntriesItem, MoneyTotals;
import 'package:taskiem/app/auth.dart';
import 'package:taskiem/chat/attachments.dart' show handOffFile;
import 'package:taskiem/chat/chat_link_page.dart' show shareWords;
import 'package:taskiem/chat/wallet_page.dart' show WalletPage;
import 'package:taskiem/chat/transactions_page.dart';
import 'package:taskiem/chat/words.dart' show CardTone;
import 'package:taskiem/kit/mobile.dart' show TkMoneyRow;
import 'package:taskiem/main.dart';
import 'package:taskiem/theme/theme.dart';

import 'guidelines.dart';
import 'looks.dart';
import 'support.dart';

// Wednesday 25 November 2026, 10:00 in Lagos.
final _now = DateTime.utc(2026, 11, 25, 9);

Map<String, dynamic> _row(String id, {required String kind, required String direction, int? amount, String status = 'settled', String? channel, String? reference, required String when, String? description, String? vendor, String? towards, String? paidTo, String? paidInto, String? paidFor, bool toMatch = false, int? fee, int statuses = 1}) => {
  'id': id,
  'movement': id,
  'kind': kind,
  'direction': direction,
  'amount_kobo': ?amount,
  'fee_kobo': ?fee,
  'status': status,
  'channel': ?channel,
  'reference': ?reference,
  'when': when,
  'description': ?description,
  'vendor': ?vendor,
  'towards': ?towards,
  'paid_to': ?paidTo,
  'paid_into': ?paidInto,
  'paid_for': ?paidFor,
  'to_match': toMatch,
  'statuses': statuses,
};

final _first = [
  _row('E1', kind: 'payment', direction: 'in', amount: 2500000, fee: 37500, channel: 'paystack/main', reference: 'P-1', when: '2026-11-25T08:00:00Z', towards: 'invoice INV-0104'),
  _row('E2', kind: 'cash', direction: 'in', amount: 1234500, channel: 'cash', reference: 'Cash from Bisi', when: '2026-11-25T07:00:00Z', description: 'Cash from Bisi', toMatch: true),
  _row('E3', kind: 'expense', direction: 'out', amount: 345600, channel: 'cash', reference: 'x', when: '2026-11-24T15:00:00Z', description: 'Diesel', vendor: 'Total'),
];
final _second = [
  _row('E4', kind: 'payout', direction: 'out', amount: 4000000, status: 'reversed', channel: 'iswallet/taskiem', reference: 'T-1', when: '2026-11-20T10:00:00Z', statuses: 2),
];

// Payments out as Taskiem made them, and long words from the bank.
final _paid = [
  _row('P0', kind: 'fee', direction: 'out', amount: 1000, channel: 'iswallet/taskiem', when: '2026-11-24T20:26:00Z', description: 'Fee: Paid ISRAEL DUFF SATURDAY ₦3,000 (refund) · Opay ••5485'),
  _row('P1', kind: 'payout', direction: 'out', amount: 300000, channel: 'iswallet/taskiem', reference: 'PAY-9', when: '2026-11-24T20:26:00Z', description: 'Taskiem: a refund', paidTo: 'Israel Duff Saturday', paidInto: 'Opay ••5485', paidFor: 'Refund'),
  _row('P2', kind: 'payout', direction: 'out', amount: 300000, status: 'failed', channel: 'iswallet/taskiem', reference: 'PAY-8', when: '2026-11-24T16:04:00Z', paidTo: 'Israel Duff Saturday', paidInto: 'Opay ••5485', paidFor: 'Refund'),
  _row('P3', kind: 'payout', direction: 'out', amount: 20000, channel: 'iswallet/taskiem', reference: 'PAY-7', when: '2026-11-24T09:42:00Z', paidTo: 'MTN ••4821', paidFor: 'Airtime'),
  _row('P4', kind: 'account_credit', direction: 'in', amount: 2500000, channel: 'iswallet/taskiem', reference: 'T-7', when: '2026-11-23T11:15:00Z', description: 'From Kemi Stores Nigeria Ltd'),
  _row('P5', kind: 'payment', direction: 'in', amount: 1234500, channel: 'paystack/main', reference: 'P-7', when: '2026-11-23T10:02:00Z', description: 'TRF FROM CHIDI OKAFOR FOR JOLLOF RICE', toMatch: true),
  _row('P6', kind: 'payout', direction: 'out', amount: 4500000, status: 'pending', channel: 'iswallet/taskiem', reference: 'PAY-6', when: '2026-11-22T08:10:00Z', paidTo: 'Oluwaseun Adebayo-Williams Global Ventures', paidInto: 'GTBank ••9012', paidFor: 'Stock'),
  _row('P7', kind: 'payout', direction: 'out', amount: 1500000, channel: 'paystack/main', reference: 'TRF-1', when: '2026-11-21T08:10:00Z'),
];

final _totals = {
  'count': 4,
  'in_settled_kobo': 3734500,
  'in_pending_kobo': 0,
  'out_settled_kobo': 345600,
  'out_pending_kobo': 50000,
  'fees_kobo': 37500,
  'other_currencies': 0,
};

final _detail = {
  'revealed': false,
  'payer': 'B•••',
  'payer_account': '••6789',
  'entry': {
    ..._first.first,
    'recorded_at': '2026-11-25T08:00:02Z',
    'source': 'event',
    'history': [
      {'status': 'pending', 'kind': 'payment', 'amount_kobo': 2500000, 'at': '2026-11-25T08:00:02Z', 'source': 'event'},
      {'status': 'settled', 'kind': 'payment', 'amount_kobo': 2500000, 'at': '2026-11-25T08:05:00Z', 'source': 'event'},
    ],
    'counts': [
      {'what': 'invoice', 'id': 'I1', 'number': 'INV-0104', 'amount_kobo': 2500000},
    ],
  },
};

void main() {
  setUpAll(loadFonts);

  Future<void> settle(WidgetTester t) async {
    for (var i = 0; i < 6; i++) {
      await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 30)));
      await t.pump();
    }
    await t.pumpAndSettle();
  }

  test('the words of a row, the totals, the days and the filters', () {
    final e1 = ListMoneyEntriesResponseEntriesItem.fromJson(_first[0]);
    final e2 = ListMoneyEntriesResponseEntriesItem.fromJson(_first[1]);
    final e3 = ListMoneyEntriesResponseEntriesItem.fromJson(_first[2]);
    final e4 = ListMoneyEntriesResponseEntriesItem.fromJson(_second[0]);
    expect(txTitle(description: e1.description, vendor: e1.vendor, kind: e1.kind), 'Payment');
    expect(txTitle(description: null, vendor: 'Total', kind: 'expense'), 'Total');
    expect(txAmount(amountKobo: 2500000, direction: 'in'), '+₦25,000');
    expect(txAmount(amountKobo: 345600, direction: 'out'), '−₦3,456');
    expect(txAmount(amountKobo: 5000, direction: 'in', currency: 'USD'), '+USD 50.00');
    expect(txAmount(amountKobo: null, direction: 'in'), 'No amount');
    expect(signedNaira(-120000), '−₦1,200');
    expect(signedNaira(0), '₦0');
    expect(txSub(e1, _now), 'Today 09:00 · Paystack (main) · P-1 · invoice INV-0104');
    // The row's one line; found by its reference, the reference shows.
    expect(txLine(e1, _now), 'Today 09:00 · Paystack');
    expect(txLine(e1, _now, q: 'p-1'), 'Today 09:00 · P-1 · Paystack');
    expect(txLine(e1, _now, q: '0104'), 'Today 09:00 · invoice INV-0104 · Paystack');
    expect(txSub(e2, _now), 'Today 08:00 · Cash · To match', reason: 'its words are its title; the kind and the account the same');
    expect(txSub(e3, _now), 'Yesterday 16:00 · Expense · Cash · x');
    // Who a payout paid and what for; the Taskiem wallet left to its page.
    ListMoneyEntriesResponseEntriesItem of(Map<String, dynamic> j) => ListMoneyEntriesResponseEntriesItem.fromJson(j);
    final paid = of(_row('P1', kind: 'payout', direction: 'out', amount: 300000, channel: 'iswallet/taskiem', reference: 'PAY-9', when: '2026-11-25T08:00:00Z', description: 'Taskiem: a refund', paidTo: 'Israel Duff Saturday', paidFor: 'Refund'));
    expect(txTitle(description: paid.description, vendor: paid.vendor, paidTo: paid.paidTo, kind: paid.kind), 'Israel Duff Saturday');
    expect(txLine(paid, _now), 'Today 09:00 · Refund');
    expect(txSub(paid, _now), 'Today 09:00 · Refund · Paid out · Taskiem wallet · PAY-9');
    expect(txLine(e4, _now), '20 Nov 11:00 · Taskiem wallet', reason: 'nothing else to say of it');
    expect(txLine(of(_row('A1', kind: 'account_credit', direction: 'in', amount: 1, channel: 'iswallet/taskiem', when: '2026-11-25T08:00:00Z', vendor: 'Kemi Stores')), _now), 'Today 09:00 · Transfer in');
    expect(txLine(of(_row('A2', kind: 'payment', direction: 'in', amount: 1, channel: 'paystack/main', when: '2026-11-25T08:00:00Z', vendor: 'Kemi Stores')), _now), 'Today 09:00 · Paystack');
    // Taskiem's own references never show; a payments account's do.
    for (final r in ['entered:87a17496', 'sale:k', 'posting:p', 'chat:n', 'tnt:x', 'purchase:y', 'thing-sale:z', 'withdraw:w']) {
      expect(shownReference(r), '', reason: r);
    }
    for (final r in ['P-1', 'T1234567890']) {
      expect(shownReference(r), r);
    }
    expect(whereWords('iswallet/taskiem'), 'Taskiem wallet');
    expect(txMoneyStatus('settled'), (word: 'Successful', tone: CardTone.lime));
    expect(txMoneyStatus('pending'), (word: 'Pending', tone: CardTone.warn));
    expect(txMoneyStatus('failed'), (word: 'Failed', tone: CardTone.danger));
    expect(txMoneyStatus(e4.status), (word: 'Reversed', tone: CardTone.plain));
    expect(txStatus(status: 'settled', toMatch: true, direction: 'in'), (word: 'To match', tone: CardTone.warn));
    expect(txStatus(status: 'settled', toMatch: false, towards: 'invoice X', direction: 'in'), (word: 'Matched', tone: CardTone.lime));
    expect(txStatus(status: 'settled', toMatch: false, direction: 'in'), (word: 'Not matched', tone: CardTone.plain));
    expect(txStatus(status: 'pending', toMatch: false, direction: 'out'), (word: 'Pending', tone: CardTone.warn));
    final days = txByDay([e1, e2, e3, e4], _now);
    expect([for (final g in days) '${g.day} ${g.rows.length}'], ['Today 2', 'Yesterday 1', '20 Nov 2026 1']);
    expect([for (final g in days) txNet(g.rows)], [3734500, -345600, 0], reason: 'a reversed payout is in no net');
    final totals = MoneyTotals.fromJson(_totals);
    final s = txSummary(totals);
    expect((s.inWords, s.outWords, s.net, s.outLine, s.netLine), ('+₦37,345', '−₦3,456', '+₦33,889', '₦375 in fees', '4 transactions'));
    expect(txAsideLine(totals), '₦500 out still pending');

    // The filters: all time to start; each one a chip; the query shared by
    // the list and the export.
    const f = TxFilter();
    expect(f.periodWordsAt(_now), 'All time');
    expect(f.periodAt(_now), isNull);
    expect(f.chipsAt(_now), isEmpty);
    expect(f.queryAt(_now), isEmpty);
    final g = f.copy(period: 'month', direction: 'out', status: 'pending', channel: 'iswallet/taskiem', matched: 'no', q: ' bisi ');
    expect(g.chipsAt(_now), [('period', 'This month'), ('direction', 'Money out'), ('status', 'Pending'), ('channel', 'Taskiem wallet'), ('matched', 'Not matched')]);
    expect(g.queryAt(_now), {'from': '2026-11-01', 'to': '2026-11-25', 'direction': 'out', 'status': 'pending', 'channel': 'iswallet/taskiem', 'matched': 'no', 'q': 'bisi'});
    expect(g.without('status').status, '');
    expect(g.without('period').period, 'all');
    expect(g.cleared().queryAt(_now), {'q': 'bisi'}, reason: 'Clear all in the sheet keeps the words in the box');
    expect(f.copy(period: 'custom', custom: (from: '2026-11-05', to: '2026-11-01')).problemAt(_now), 'The last day is on or after the first.');
    expect(f.narrowed, isFalse);
    expect(f.copy(q: '4,500').narrowed, isTrue);
    expect(txPeriodFrom('today', (from: '2026-11-25', to: '2026-11-25')), (period: 'today', custom: null));
    expect(txPeriodFrom('yesterday', (from: '2026-11-24', to: '2026-11-24')), (period: 'custom', custom: (from: '2026-11-24', to: '2026-11-24')));
  });

  Auth signIn(List<String> sent, {bool empty = false, bool paid = false}) {
    final f = Fixture('chats');
    http.Response ok(Object b) => http.Response(jsonEncode(b), 200, headers: {'content-type': 'application/json'});
    final auth = f.auth(
      also: (req) async {
        final p = req.url.path;
        if (req.method == 'POST' && p == '/v1/money/sales/S1/undo') {
          sent.add('POST $p');
          return ok({'sale': 'S1', 'entry_id': 'E9'});
        }
        if (req.method == 'POST' && p == '/v1/money/entries/E3/remove') {
          sent.add('POST $p');
          return ok({'entry_id': 'E3', 'removed': true});
        }
        if (req.method != 'GET') return null;
        sent.add('GET $p ${req.url.query}');
        final q = req.url.queryParameters;
        if (p == '/v1/money/entries' && q['movements'] == 'true') {
          if (paid) return ok({'entries': _paid, 'totals': {..._totals, 'count': 8, 'in_settled_kobo': 3734500, 'out_settled_kobo': 10037492}, 'channels': ['iswallet/taskiem', 'paystack/main']});
          if (q['cursor'] == 'c1') return ok({'entries': _second});
          if (empty) return ok({'entries': [], 'totals': {..._totals, 'count': 0}, 'channels': ['cash']});
          final rows = [
            for (final r in _first)
              if ((q['direction'] == null || r['direction'] == q['direction']) && (q['q'] == null || jsonEncode(r).toLowerCase().contains(q['q']!.toLowerCase()))) r,
          ];
          return ok({'entries': rows, if (rows.length == _first.length) 'next': 'c1', 'totals': _totals, 'channels': ['cash', 'iswallet/taskiem', 'paystack/main']});
        }
        if (p == '/v1/money/entries/P1') return ok({'revealed': false, 'entry': {..._paid[1], 'category': 'refund', 'recorded_at': '2026-11-24T20:26:00Z', 'source': 'event', 'history': [], 'counts': []}});
        if (p == '/v1/money/entries/E2') return ok({'revealed': false, 'entry': {..._first[1], 'recorded_at': '2026-11-25T07:00:00Z', 'source': 'entered', 'history': [], 'counts': []}});
        // An expense written down, until it is taken out.
        if (p == '/v1/money/entries/E3') {
          final out = sent.any((s) => s.startsWith('POST'));
          return ok({'revealed': false, 'removable': !out, 'entry': {..._first[2], if (out) 'status': 'reversed', 'recorded_at': '2026-11-24T15:00:00Z', 'source': 'entered', 'history': [], 'counts': []}});
        }
        // Matched to a sale, until it is undone.
        if (p == '/v1/money/entries/E9') {
          return ok({'revealed': false, 'entry': {..._first[1], 'to_match': false, 'recorded_at': '2026-11-25T07:00:00Z', 'source': 'event', 'history': [], 'counts': [
            if (!sent.any((s) => s.startsWith('POST'))) {'what': 'sale', 'id': 'S1', 'number': 'S-7QX4KD', 'amount_kobo': 1234500, 'can_undo': true},
          ]}});
        }
        if (p.startsWith('/v1/money/entries/')) return ok(q['reveal'] == 'true' ? {..._detail, 'revealed': true, 'payer': 'Bola Ade', 'payer_account': '0123456789'} : _detail);
        if (p == '/v1/money/exports/log') return http.Response(q['format'] == 'pdf' ? '%PDF-1.4' : 'date,amount\n', 200, headers: {'content-type': q['format'] == 'pdf' ? 'application/pdf' : 'text/csv'});
        if (p == '/v1/money/summary') return ok({'in_settled_kobo': 0, 'in_pending_kobo': 0, 'out_settled_kobo': 0, 'out_pending_kobo': 0, 'fees_kobo': 0, 'channels': [], 'invoices_paid': 0, 'invoices_paid_kobo': 0, 'leaks_opened': 0, 'leaks_opened_kobo': 0, 'leaks_open': 0, 'leaks_open_kobo': 0, 'recovered_kobo': 0, 'unit': 'hour', 'buckets': []});
        return null;
      },
    );
    return auth;
  }

  Future<List<String>> open(WidgetTester t, Widget Function(Auth a) home, {double height = 1600, TkMode mode = TkMode.light, bool empty = false, bool paid = false}) async {
    await t.pumpWidget(const SizedBox());
    t.view.physicalSize = Size(390, height);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
    final sent = <String>[];
    final auth = signIn(sent, empty: empty, paid: paid);
    await t.pumpWidget(TaskiemApp(mode: mode, home: home(auth)));
    await settle(t);
    return sent;
  }

  List<String> lists(List<String> sent) => [for (final s in sent) if (s.startsWith('GET /v1/money/entries ')) s.substring('GET /v1/money/entries '.length)];

  testWidgets('the list: everything in one run, each row with its day, in, out and net; more on a tap', (t) async {
    final sent = await open(t, (a) => MoneyTransactionsPage(auth: a, now: () => _now));
    expect(lists(sent).first, 'movements=true', reason: 'all time, as a bank’s list opens');
    expect(find.text('₦37,345'), findsOneWidget, reason: 'money in, on the panel');
    expect(find.text('₦3,456'), findsOneWidget, reason: 'money out, on the panel');
    expect(find.text('−₦3,456'), findsWidgets, reason: 'Diesel');
    expect(find.text('Net +₦33,889 · 4 transactions'), findsOneWidget, reason: 'the net');
    expect(find.text('₦500 out still pending'), findsOneWidget);
    // No day headings: each row says its own day.
    expect(find.text('Today'), findsNothing);
    expect(find.text('Yesterday'), findsNothing);
    expect(find.textContaining('Today 09:00'), findsOneWidget);
    expect(find.textContaining('Yesterday 16:00'), findsOneWidget);
    expect(find.text('Cash from Bisi'), findsOneWidget);
    expect(find.text('+₦12,345'), findsOneWidget);
    expect(find.text('Successful'), findsWidgets);
    expect(find.textContaining('To match'), findsOneWidget);
    expect(find.bySemanticsLabel('Search transactions'), findsOneWidget);
    expect(find.bySemanticsLabel('Filters: all transactions'), findsOneWidget);
    await looks(t, 'transactions');
    await snap(t, 'transactions');

    await t.ensureVisible(find.text('Show more'));
    await t.tap(find.text('Show more'));
    await settle(t);
    expect(lists(sent).last, 'movements=true&cursor=c1');
    expect(find.text('Paid out'), findsOneWidget);
    expect(find.text('Reversed · Taskiem wallet', findRichText: true), findsOneWidget);
    expect(find.text('Show more'), findsNothing);
    expect(find.text('That is everything.'), findsOneWidget);
  });

  testWidgets('every row two lines: who was paid and what for, the state first, a failed one its amount; one payment has the rest', (t) async {
    await open(t, (a) => MoneyTransactionsPage(auth: a, now: () => _now), height: 1100, paid: true);
    final rows = find.byType(TkMoneyRow);
    expect(rows, findsNWidgets(8));
    expect({for (var i = 0; i < 8; i++) t.getSize(rows.at(i)).height}, hasLength(1), reason: 'every row as tall as the next');
    for (final (line, n) in [('Fee', 1), ('Refund', 1), ('Failed · Refund', 1), ('Airtime', 1), ('Transfer in', 1), ('To match · Paystack', 1), ('Pending · Stock', 1), ('Paystack', 1)]) {
      expect(find.text(line, findRichText: true), findsNWidgets(n), reason: line);
    }
    expect(find.text('Israel Duff Saturday'), findsNWidgets(2));
    expect(find.text('−₦3,000'), findsNWidgets(2), reason: 'the failed one says what was to be paid');
    expect(find.text('No amount'), findsNothing);
    expect(find.textContaining('Taskiem wallet', findRichText: true), findsNothing);
    // Money in and Money out in one size.
    expect({for (final f in ['₦37,345', '₦100,374.92']) t.widget<Text>(find.text(f)).style!.fontSize}, hasLength(1));
    await looks(t, 'transactions-paid');

    await t.tap(find.text('Israel Duff Saturday').first);
    await settle(t);
    for (final s in ['What for', 'Refund', 'Israel Duff Saturday · Opay ••5485', 'Taskiem wallet', 'Taskiem: a refund']) {
      expect(find.text(s), findsOneWidget, reason: s);
    }
    expect(find.text('Label'), findsNothing, reason: 'said as What for');
    await looks(t, 'transaction-paid');
  });

  testWidgets('Filters: a date, in or out, a status and an account applied; chips with ✕; a search; Clear', (t) async {
    final sent = await open(t, (a) => MoneyTransactionsPage(auth: a, now: () => _now));
    await t.tap(find.bySemanticsLabel('Filters: all transactions'));
    await t.pumpAndSettle();
    expect(find.textContaining(RegExp(r'^\d+ transactions$')), findsOneWidget);
    Finder inSheet(String label) => find.descendant(of: find.byType(TxFilterSheet), matching: find.bySemanticsLabel(label));
    await t.tap(inSheet('This month'));
    await t.tap(inSheet('Money out'));
    await t.tap(inSheet('Pending'));
    await t.pump();
    expect(find.textContaining('3 on'), findsOneWidget);
    await t.ensureVisible(inSheet('Account'));
    await t.tap(find.descendant(of: find.byType(TxFilterSheet), matching: find.text('Every account')));
    await t.pumpAndSettle();
    await t.tap(find.text('Taskiem wallet').last);
    await settle(t);
    await looks(t, 'transactions-filters');
    await t.tap(find.textContaining(RegExp(r'^Show .*transactions?$')));
    await settle(t);
    expect(lists(sent).last, 'movements=true&direction=out&channel=iswallet%2Ftaskiem&from=2026-11-01&to=2026-11-25&status=pending');
    expect(find.bySemanticsLabel('Filters, 4 on'), findsOneWidget);
    for (final chip in ['This month', 'Money out', 'Pending', 'Taskiem wallet']) {
      expect(find.bySemanticsLabel('Remove $chip'), findsOneWidget, reason: chip);
    }
    expect(find.text('Diesel'), findsOneWidget);
    expect(find.text('Cash from Bisi'), findsNothing);

    // A chip's ✕ takes it off.
    await t.tap(find.bySemanticsLabel('Remove Money out'));
    await settle(t);
    expect(lists(sent).last, 'movements=true&channel=iswallet%2Ftaskiem&from=2026-11-01&to=2026-11-25&status=pending');

    // The search, kept as the filters change.
    await t.enterText(find.descendant(of: find.bySemanticsLabel(RegExp('Search transactions')), matching: find.byType(EditableText)), 'bisi');
    await t.pump(const Duration(milliseconds: 400));
    await settle(t);
    expect(lists(sent).last, endsWith('&q=bisi'));
    expect(find.text('Cash from Bisi'), findsOneWidget);

    // Clear: everything, the words too.
    await t.tap(find.bySemanticsLabel('Clear the search and filters'));
    await settle(t);
    expect(lists(sent).last, 'movements=true');
    expect(find.bySemanticsLabel('Filters: all transactions'), findsOneWidget);
  });

  testWidgets('Export: a PDF statement or a CSV of what the filters show, shared', (t) async {
    final shared = <String>[];
    final was = handOffFile;
    handOffFile = (Uint8List bytes, String name, String type, Rect? from) async => shared.add('$name $type');
    addTearDown(() => handOffFile = was);
    final sent = await open(t, (a) => MoneyTransactionsPage(auth: a, channel: 'iswallet/taskiem', now: () => _now));
    await t.tap(find.bySemanticsLabel('Export these transactions'));
    await t.pumpAndSettle();
    expect(find.text('Only what the filters show'), findsOneWidget);
    expect(find.text('Taskiem wallet'), findsWidgets);
    await looks(t, 'transactions-export');
    await t.tap(find.text('Share the statement'));
    await settle(t);
    expect(sent.last, 'GET /v1/money/exports/log from=2026-11-01&to=2026-11-25&channel=iswallet%2Ftaskiem&format=pdf', reason: 'this month for all time; the filters kept');
    expect(shared.last, 'statement-2026-11-01-to-2026-11-25.pdf application/pdf');

    await t.tap(find.bySemanticsLabel('Export these transactions'));
    await t.pumpAndSettle();
    await t.tap(find.descendant(of: find.byType(TxExportSheet), matching: find.bySemanticsLabel('Last month')));
    await t.tap(find.text('CSV spreadsheet'));
    await t.pump();
    await t.tap(find.text('Share the CSV'));
    await settle(t);
    expect(sent.last, 'GET /v1/money/exports/log from=2026-10-01&to=2026-10-31&channel=iswallet%2Ftaskiem');
    expect(shared.last, 'transactions-2026-10-01-to-2026-10-31.csv text/csv');
  });

  testWidgets('nothing found: the filters named, Clear filters', (t) async {
    final sent = await open(t, (a) => MoneyTransactionsPage(auth: a, period: 'last_month', channel: 'cash', now: () => _now), empty: true);
    expect(find.text('No transactions match'), findsOneWidget);
    expect(find.text('Last month · Cash'), findsOneWidget);
    expect(find.text('MONEY IN'), findsNothing, reason: 'no sums of nothing');
    await t.tap(find.text('Clear filters'));
    await settle(t);
    expect(lists(sent).last, 'movements=true');
  });

  testWidgets('one transaction: its amount and status, details, Copy reference and Share receipt, what it paid for, what happened', (t) async {
    String? copied;
    t.binding.defaultBinaryMessenger.setMockMethodCallHandler(SystemChannels.platform, (call) async {
      if (call.method == 'Clipboard.setData') copied = (call.arguments as Map)['text'] as String;
      return null;
    });
    final words = <String>[];
    final was = shareWords;
    shareWords = (w) async => words.add(w);
    addTearDown(() => shareWords = was);
    final sent = await open(t, (a) => MoneyTransactionPage(auth: a, id: 'E1', now: () => _now), height: 1500);
    expect(sent.first, 'GET /v1/money/entries/E1 ');
    expect(find.text('+₦25,000'), findsOneWidget);
    expect(find.text('Successful · 25 Nov 2026, 09:00', findRichText: true), findsOneWidget, reason: 'its state and when, on one line');
    expect(find.text('P-1'), findsOneWidget);
    expect(find.text('B••• · ••6789'), findsOneWidget);
    expect(find.text('₦375'), findsOneWidget);
    expect(find.text('Invoice INV-0104'), findsNWidgets(2), reason: 'what it is matched to, and what it paid for');
    expect(find.text('What happened'), findsOneWidget);
    expect(find.textContaining('Told by the payments account'), findsOneWidget, reason: 'how Taskiem heard of it, a step in What happened');
    await looks(t, 'transaction');
    await snap(t, 'transaction');
    await t.tap(find.bySemanticsLabel('Copy reference'));
    await t.pump();
    expect(copied, 'P-1');
    expect(find.text('Reference copied'), findsOneWidget);
    await t.pump(const Duration(seconds: 4));
    await t.tap(find.text('Share receipt'));
    await t.pump();
    expect(words.single, startsWith('Money in: +₦25,000\nPayment\nSuccessful\n25 Nov 2026, 09:00\nReference: P-1\nPaystack (main)'));
    await t.ensureVisible(find.bySemanticsLabel(RegExp('^Show who paid')));
    await t.tap(find.bySemanticsLabel(RegExp('^Show who paid')));
    await settle(t);
    expect(sent.last, 'GET /v1/money/entries/E1 reveal=true');
    expect(find.text('Bola Ade · 0123456789'), findsOneWidget);
    expect(find.bySemanticsLabel(RegExp('^Show who paid')), findsNothing);
  });

  testWidgets('matched to a sale it did not pay: Undo asks, then both wait again', (t) async {
    final sent = await open(t, (a) => MoneyTransactionPage(auth: a, id: 'E9', now: () => _now), height: 1100);
    expect(find.text('Sale S-7QX4KD'), findsOneWidget);
    await looks(t, 'transaction-sale');
    await t.tap(find.bySemanticsLabel('Undo: this money did not pay sale S-7QX4KD'));
    await t.pumpAndSettle();
    expect(find.text('Undo sale S-7QX4KD?'), findsOneWidget);
    expect(sent.where((s) => s.startsWith('POST')), isEmpty);
    await t.tap(find.text('Undo the match'));
    await settle(t);
    expect(sent.where((s) => s.startsWith('POST')), ['POST /v1/money/sales/S1/undo']);
    expect(find.text('Sale S-7QX4KD waits for its money again'), findsOneWidget);
    expect(find.text('Sale S-7QX4KD'), findsNothing, reason: 'read again');
    await t.pump(const Duration(seconds: 5));
  });

  testWidgets('an expense with a slip in it: taken out after asking, then written again, put right', (t) async {
    final sent = await open(t, (a) => MoneyTransactionPage(auth: a, id: 'E3', now: () => _now), height: 1100);
    await looks(t, 'transaction-expense');
    await t.tap(find.text('Added by mistake? Take it out'));
    await t.pumpAndSettle();
    expect(find.text('Take this money out?'), findsOneWidget);
    expect(sent.where((s) => s.startsWith('POST')), isEmpty);
    await t.tap(find.text('Take it out'));
    await settle(t);
    expect(sent.where((s) => s.startsWith('POST')), ['POST /v1/money/entries/E3/remove']);
    expect(find.text('Added by mistake? Take it out'), findsNothing);
    await t.pump(const Duration(seconds: 5));
    await looks(t, 'transaction-taken-out');
    await t.tap(find.text('Write it again, put right'));
    await settle(t);
    expect(find.text('Cash and expenses'), findsOneWidget);
    expect(find.text('3456'), findsOneWidget, reason: 'its amount, to put right');
  });

  testWidgets('one not matched yet: Match is its button, Share receipt in words at the foot', (t) async {
    await open(t, (a) => MoneyTransactionPage(auth: a, id: 'E2', now: () => _now), height: 1100);
    expect(find.text('Not matched yet'), findsOneWidget);
    expect(find.bySemanticsLabel('Match it to an invoice or order'), findsOneWidget);
    expect(find.bySemanticsLabel('Not for an invoice: say what it was'), findsOneWidget);
    expect(find.bySemanticsLabel('Share receipt'), findsOneWidget);
    await looks(t, 'transaction-to-match');
    await expectPressable(t);
  });

  testWidgets('the Wallet tab: See all is every transaction', (t) async {
    final sent = await open(t, (a) => WalletPage(auth: a, now: () => _now, tab: true), height: 3200);
    await t.tap(find.bySemanticsLabel('See all transactions'));
    await settle(t);
    expect(lists(sent).last, 'movements=true');
    expect(find.text('Cash from Bisi'), findsOneWidget);
  });

  testWidgets('at large text on a small phone: nothing cut off, all pressable', (t) async {
    final auth = signIn([]);
    await expectLargeText(t, TaskiemApp(mode: TkMode.light, home: MoneyTransactionsPage(auth: auth, now: () => _now)), drive: settle);
    await expectLargeText(
      t,
      TaskiemApp(mode: TkMode.dark, home: MoneyTransactionsPage(auth: auth, now: () => _now)),
      drive: (t) async {
        await settle(t);
        await t.tap(find.bySemanticsLabel('Filters: all transactions'));
        await t.pumpAndSettle();
      },
    );
    await expectLargeText(t, TaskiemApp(mode: TkMode.dark, home: MoneyTransactionPage(auth: auth, id: 'E1', now: () => _now)), drive: settle);
  });
}
