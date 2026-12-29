// Money (M8 part M; web Money.tsx, MoneyParts.tsx, lib/money.ts,
// lib/moneyChart.ts): the period, the figures, the bars, the exports; the
// leaks assigned and closed; a statement uploaded and its columns
// matched; cash and expenses; the fees.

import 'dart:convert';
import 'dart:typed_data';

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:taskiem/chat/attachments.dart' show handOffFile;
import 'package:taskiem/chat/chats.dart';
import 'package:taskiem/chat/money_page.dart';
import 'package:taskiem/chat/wallet_page.dart' show WalletPage;
import 'package:taskiem/main.dart';
import 'package:taskiem/theme/theme.dart';

import 'looks.dart';
import 'guidelines.dart';
import 'support.dart';
import 'things_fixture.dart' show spending;

// Thursday 12 November 2026, 13:00 in Lagos.
final _now = DateTime.utc(2026, 11, 12, 12);

final _summary = {
  'from': '2026-11-12',
  'to': '2026-11-12',
  'in_settled_kobo': 5000000,
  'in_pending_kobo': 100000,
  'out_settled_kobo': 1200000,
  'out_pending_kobo': 0,
  'fees_kobo': 75000,
  'fee_rate_bp': 150,
  'channels': [
    {
      'channel': 'paystack/main',
      'in_settled_kobo': 4000000,
      'in_pending_kobo': 100000,
      'out_settled_kobo': 0,
      'out_pending_kobo': 0,
      'fees_kobo': 75000,
      'fee_rate_bp': 150,
      'movements': 4,
    },
    {'channel': 'cash', 'in_settled_kobo': 1000000, 'in_pending_kobo': 0, 'out_settled_kobo': 1200000, 'out_pending_kobo': 0, 'fees_kobo': 0, 'movements': 2},
  ],
  'invoices_paid': 2,
  'invoices_paid_kobo': 3000000,
  'leaks_opened': 1,
  'leaks_opened_kobo': 50000,
  'leaks_open': 3,
  'leaks_open_kobo': 120000,
  'recovered_kobo': 0,
  'unit': 'hour',
  'buckets': [
    for (var h = 0; h < 3; h++)
      {'from': '2026-11-12T${(8 + h).toString().padLeft(2, '0')}:00:00Z', 'in_settled_kobo': 1000000 * h, 'out_settled_kobo': 0, 'payments': h},
  ],
  'riders': [
    {
      'rider_id': 'R1',
      'rider': 'Musa',
      'delivered': 4,
      'door_transfer_kobo': 850000,
      'cash_kobo': 300000,
      'remitted_kobo': 0,
      'owed_kobo': 300000,
      'fees_kobo': 400000,
      'rating': 4.5,
      'ratings': 2,
    },
  ],
};

void main() {
  setUpAll(loadFonts);

  test('the period, in Lagos days; its words', () {
    expect(periodFor('today', _now), (from: '2026-11-12', to: '2026-11-12'));
    expect(periodFor('yesterday', _now), (from: '2026-11-11', to: '2026-11-11'));
    expect(periodFor('week', _now), (from: '2026-11-09', to: '2026-11-12'), reason: 'from Monday');
    expect(periodFor('month', _now), (from: '2026-11-01', to: '2026-11-12'));
    expect(periodFor('last_month', _now), (from: '2026-10-01', to: '2026-10-31'));
    expect(lagosDate(DateTime.utc(2026, 11, 12, 23, 30)), '2026-11-13', reason: 'Lagos is an hour ahead');
    expect(periodProblem((from: '2026-11-12', to: '2026-11-01')), 'The last day is on or after the first.');
    expect(periodProblem((from: '2026-02-30', to: '2026-03-01')), 'The first day does not look right.');
    expect(periodProblem((from: '2024-01-01', to: '2026-01-01')), 'A period is at most 400 days.');
    expect(periodWords((from: '2026-11-01', to: '2026-11-12')), '1 Nov 2026 to 12 Nov 2026');
    expect(feeRatePercent(150), '1.50%');
    expect(bucketLong('2026-11-12T13:00:00Z', 'hour', _now), '2 pm to 3 pm');
    expect(bucketLong('2026-11-12T00:00:00Z', 'day', _now), 'Today');
    expect(bucketLong('2026-11-09T00:00:00Z', 'day', _now), 'Monday 9 November');
    expect(
      riderDayLine((_summary['riders'] as List).first as Map<String, dynamic>),
      '4 delivered · ₦8,500 paid at the door · ₦3,000 cash · fees ₦4,000 · rated 4.5',
    );
  });

  test('what a period is set against, and the net against it', () {
    String at(String choice, [Period custom = (from: '', to: '')]) {
      final c = comparedWith(choice, periodFor(choice, _now, custom))!;
      return '${c.period.from} ${c.period.to} ${c.words}';
    }

    expect(at('today'), '2026-11-05 2026-11-05 last Thursday');
    expect(at('yesterday'), '2026-11-04 2026-11-04 last Wednesday');
    expect(at('week'), '2026-11-02 2026-11-05 last week, same days');
    expect(at('month'), '2026-10-01 2026-10-12 October, same days');
    expect(at('last_month'), '2026-09-01 2026-09-30 September');
    expect(at('custom', (from: '2026-11-03', to: '2026-11-05')), '2026-10-31 2026-11-02 the 3 days before');
    expect(comparedWith('month', periodFor('month', DateTime.utc(2026, 3, 31, 12)))!.period, (from: '2026-02-01', to: '2026-02-28'), reason: 'a shorter month: to its end');
    expect(comparedWith('custom', (from: '2026-11-05', to: '2026-11-01')), isNull);
    Map<String, dynamic> kept(int inK, int outK) => {'in_settled_kobo': inK, 'out_settled_kobo': outK};
    expect(netAgainst(kept(5000000, 1000000), kept(2000000, 500000), 'October, same days'), (words: '₦25,000 more than October, same days', up: true));
    expect(netAgainst(kept(1000000, 0), kept(3000000, 0), 'last Thursday'), (words: '₦20,000 less than last Thursday', up: false));
    expect(netAgainst(kept(1000000, 0), kept(1005000, 0), 'last Thursday'), (words: 'About the same as last Thursday', up: null));
    expect(netAgainst(kept(1000000, 0), kept(0, 0), 'last Thursday'), isNull, reason: 'nothing moved then');
    expect(netAgainst(kept(1000000, 0), null, 'last Thursday'), isNull);
    expect(netWords('month', periodFor('month', _now)), 'Net in November');
    expect(netWords('last_month', periodFor('last_month', _now)), 'Net in October');
    expect(netWords('week', periodFor('week', _now)), 'Net this week');
    expect(netWords('custom', (from: '2026-11-03', to: '2026-11-05')), startsWith('Net · '));
  });

  test('leaks, statements, entries and fees in words', () {
    expect(leakKindWords('rider_owes'), 'Cash a rider owes');
    expect(whoWords('system:matcher', const {}, null), 'Taskiem');
    expect(whoWords('U1', const {}, 'U1'), 'you');
    expect(closedLine({'status': 'recovered', 'recovered_kobo': 2000000, 'closed_by': 'U1'}, const {}, 'U1'), 'Recovered ₦20,000, closed by you');
    expect(closeProblem('', '', ''), 'Choose how it was closed.');
    expect(closeProblem('recovered', '', ''), 'Say how much was recovered.');
    expect(closeProblem('written_off', '', ''), isNull);
    expect(csvHeader('﻿"Trans Date",Narration,"Debit, NGN",Credit\n1,2,3,4'), ['Trans Date', 'Narration', 'Debit, NGN', 'Credit']);
    final f = columnsForm(['Trans Date', 'Narration', 'Debit', 'Credit', 'Balance'], null);
    expect((f['date'], f['description'], f['split'], f['in'], f['out'], f['balance']), ('Trans Date', 'Narration', true, 'Credit', 'Debit', 'Balance'));
    expect(columnsProblem(f), isNull);
    expect(columnsRequest(f), {'date': 'Trans Date', 'description': 'Narration', 'in': 'Credit', 'out': 'Debit', 'balance': 'Balance'});
    final d = columnsForm(['Date', 'Details', 'Amount', 'DR/CR'], null);
    expect((d['split'], d['type']), (false, 'DR/CR'));
    expect(columnsRequest(d), {'date': 'Date', 'description': 'Details', 'amount': 'Amount', 'type': 'DR/CR'});
    expect(
      addedLine({'added': 3, 'skipped': 0, 'in_lines': 2, 'out_lines': 1, 'in_kobo': 800000, 'out_kobo': 300000}),
      'Added 3 lines, skipped 0 already in the log. The file has ₦8,000 coming in (2 lines) and ₦3,000 going out (1 line).',
    );
    expect(uploadWords({'lines': 3, 'in_kobo': 800000, 'out_kobo': 300000, 'taken_out': 2}), '3 lines: ₦8,000 in, ₦3,000 out. 2 taken out, 1 still counted');
    expect(takenOutLine({'taken_out': 3, 'kept': 0}), '3 lines taken out.');
    expect(takenOutLine({'taken_out': 2, 'kept': 1}), startsWith('2 lines taken out. 1 line stays: it counts for an invoice'));
    expect(columnsProblem({...f, 'in': 'Debit'}), 'Each column can be used for one thing only.');
    expect(channelProblem('GTBank'), startsWith('The account is written in small letters'));
    expect(channelProblem('', optional: true), isNull);
    expect(addedLine({'added': 1, 'skipped': 3, 'waiting': 2}), 'Added 1 line, skipped 3 already in the log. 2 lines wait for you below.');
    expect(entryProblem(kind: 'expense', amount: '500', date: '2026-11-14', description: 'Diesel', now: _now), 'The date is in the future.');
    expect(entryProblem(kind: 'cash_in', amount: '500', date: '2026-11-12', description: 'Sales', channel: 'cash', now: _now), isNull);
    expect(percentToBp('1.5%'), 150);
    expect(percentToBp('101'), -1);
    expect(bpToPercent(150), '1.5');
    expect(bpToPercent(5), '0.05');
    expect(rateWords({'percent_bp': 150, 'flat_kobo': 10000, 'cap_kobo': 200000}), '1.5% + ₦100, at most ₦2,000');
    expect(feeProblem('paystack/main', '', '', ''), 'Give the percent, the flat fee, or both.');
  });

  Future<List<String>> open(WidgetTester t, Widget Function(ChatsData c) home, {Object? answer, Map<String, Object> gets = const {}, double height = 3200, Map<String, dynamic>? provider}) async {
    await t.pumpWidget(const SizedBox());
    t.view.physicalSize = Size(390, height);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
    final f = Fixture('chats');
    final sent = <String>[];
    http.Response ok(Object b, [int status = 200]) => http.Response(jsonEncode(b), status, headers: {'content-type': 'application/json'});
    final chats = ChatsData(
      f.auth(
        also: (req) async {
          final p = req.url.path;
          if (req.method == 'GET') {
            sent.add('GET $p ${req.url.query}');
            if (gets[p] case final Object g) return ok(g);
            return switch (p) {
              '/v1/money/summary' => ok(_summary),
              '/v1/money/spending' => ok(spending),
              '/v1/money/entries' => ok({
                'entries': [
                  // Recent on Money: the period's last few movements.
                  if (req.url.queryParameters['movements'] == 'true') ...[
                    {'id': 'M1', 'movement': 'M1', 'kind': 'payment', 'direction': 'in', 'amount_kobo': 2500000, 'status': 'settled', 'channel': 'paystack/main', 'when': '2026-11-12T08:00:00Z', 'to_match': false, 'statuses': 1},
                    {'id': 'M2', 'movement': 'M2', 'kind': 'expense', 'direction': 'out', 'amount_kobo': 345600, 'status': 'settled', 'channel': 'cash', 'when': '2026-11-11T15:00:00Z', 'description': 'Diesel', 'to_match': false, 'statuses': 1},
                  ],
                ],
                'totals': {'count': 0, 'in_settled_kobo': 0, 'in_pending_kobo': 0, 'out_settled_kobo': 0, 'out_pending_kobo': 0, 'fees_kobo': 0, 'other_currencies': 0},
                'channels': [],
              }),
              '/v1/money/settlements' => ok({
                'settlements': [
                  {'id': 'P1', 'channel': 'paystack/main', 'name': 'Paystack', 'payout_id': '3090024', 'status': 'paid', 'net_kobo': 9820000, 'taken_kobo': 0, 'currency': 'NGN', 'destination': 'bank', 'settled_at': '2026-11-11T00:00:00Z', 'late': false, 'payments': 4, 'unheard': 0},
                ],
                'more': false,
                'held': [
                  {'channel': 'paystack/main', 'name': 'Paystack', 'kobo': 4000000, 'payments': 4, 'since': '2026-11-12T08:00:00Z'},
                ],
                'sources': <Object>[],
              }),
              '/v1/money/unmatched' => ok({
                'payments': [
                  {'entry_id': 'E1', 'amount_kobo': 300000},
                ],
              }),
              '/v1/settings/receive-money' => ok(
                provider != null
                    ? {'on': false, 'available': provider['wallet']?['available'] ?? true, 'plan': true, 'default_owner_type': 'client_end_business', 'two_approvers_above_kobo': 0}
                    : {
                        'on': true,
                        'available': true,
                        'plan': true,
                        'default_owner_type': 'client_end_business',
                        'two_approvers_above_kobo': 0,
                        'account': {'account_number': '9900000001', 'bank_name': 'Wema Bank', 'account_name': 'Ada’s Kitchen'},
                      },
              ),
              '/v1/receive-money/balance' => ok({'available_kobo': 12534050, 'ledger_kobo': 12534050, 'currency': 'NGN', 'at': '2026-11-12T10:58:00Z'}),
              '/v1/saved/provider' => provider == null ? null : ok(provider),
              '/v1/money/exports/log' => http.Response('date,amount\n', 200, headers: {'content-type': 'text/csv'}),
              '/v1/money/leaks' => ok({
                'leaks': [
                  {
                    'id': 'K1',
                    'kind': 'fee',
                    'amount_kobo': 50000,
                    'detail': 'a fee of ₦500 above the agreed rate',
                    'status': 'open',
                    'opened_at': '2026-11-10T09:00:00Z',
                  },
                ],
                'totals': {'open': 1, 'open_kobo': 50000, 'recovered_kobo': 0},
              }),
              '/v1/money/statement-waiting' => ok({'lines': []}),
              '/v1/money/statement-format' => ok({'columns': null}),
              '/v1/money/fee-rates' => ok({
                'fee_rates': [
                  {'channel': 'paystack/main', 'percent_bp': 150, 'flat_kobo': 10000, 'cap_kobo': 200000},
                ],
              }),
              _ => null,
            };
          }
          sent.add('${req.method} $p ${req.body}');
          if (answer case final Object a) return a is http.Response ? a : ok(a);
          if (p == '/v1/money/fee-rates') return ok(jsonDecode(req.body) as Object);
          if (p == '/v1/money/entries') return ok({'entry_id': 'E9', 'created': true}, 201);
          return ok({'ok': true});
        },
      ),
      now: () => f.at,
    );
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: home(chats)));
    await settle(t);
    return sent;
  }

  testWidgets('the overview, over the Wallet: today’s figures, a bar pressed, a period chosen, a CSV shared', (t) async {
    final shared = <String>[];
    final was = handOffFile;
    handOffFile = (Uint8List bytes, String name, String type, Rect? from) async => shared.add('$name $type ${utf8.decode(bytes)}');
    addTearDown(() => handOffFile = was);
    final sent = await open(t, (c) => MoneyPage(auth: c.auth, now: () => _now));
    await settle(t); // the spending card reads after the period's money
    expect(find.text('Spending by label'), findsOneWidget);
    expect(find.text('Paid to your bank'), findsOneWidget);
    expect(find.text('Paystack still holds'), findsOneWidget);
    await looks(t, 'money');
    expect(sent.where((s) => s.startsWith('GET /v1/money/summary')).first, 'GET /v1/money/summary from=2026-11-12&to=2026-11-12');
    expect(find.text('₦50,000'), findsWidgets);
    expect(find.textContaining('₦1,000 more coming in'), findsOneWidget, reason: 'with the comparison, on one grey line');
    expect(find.text('₦38,000'), findsOneWidget, reason: 'the net');
    expect(find.text('Net today · money in less money out'), findsOneWidget, reason: 'once "Kept today"; what it is said with it, on one line (calm)');
    expect(find.bySemanticsLabel('Back to Wallet'), findsOneWidget, reason: 'pushed from the Wallet’s Money button');
    expect(find.textContaining('About the same as last Thursday'), findsOneWidget, reason: 'the same figures came back for 5 November');
    expect(find.text('9900 000 001'), findsNothing, reason: 'the wallet’s card is on the Wallet');
    expect(find.text('₦125,340.50'), findsNothing);
    expect(find.text('Transactions'), findsNothing, reason: 'the Wallet’s See all');
    expect(find.text('1 payment'), findsOneWidget);
    expect(find.text('Fees taken'), findsOneWidget);
    expect(find.text('₦750'), findsOneWidget);
    expect(find.text('at 1.50%'), findsOneWidget);
    expect(find.text('₦8,500 by transfer · ₦3,000 cash · fees ₦4,000 · rated 4.5'), findsOneWidget);
    expect(find.text('4 delivered'), findsOneWidget, reason: 'the count at the row’s end');
    expect(find.text('owes ₦3,000'), findsOneWidget);
    expect(sent, contains('GET /v1/money/spending from=2026-11-12&to=2026-11-12'));
    // The last bar that has begun is shown; another pressed.
    expect(find.text('11 am to noon: in ₦20,000 · out ₦0'), findsOneWidget);
    await t.tap(find.bySemanticsLabel(RegExp('^9 am to 10 am')));
    await t.pump();
    expect(find.text('9 am to 10 am: in ₦0 · out ₦0'), findsOneWidget);
    await t.tap(find.bySemanticsLabel('This week'));
    await settle(t);
    expect(sent, contains('GET /v1/money/summary from=2026-11-09&to=2026-11-12'));
    expect(sent, contains('GET /v1/money/summary from=2026-11-02&to=2026-11-05'), reason: 'set against last week, same days');
    // Under ⋮ (calm, as WhatsApp's head).
    await t.tap(find.bySemanticsLabel('More'));
    await t.pumpAndSettle();
    await t.tap(find.text('Download as a spreadsheet'));
    await t.pumpAndSettle();
    final size = t.view.physicalSize;
    t.view.physicalSize = const Size(390, 844);
    await looks(t, 'money-download');
    t.view.physicalSize = size;
    await t.pumpAndSettle();
    await t.tap(find.bySemanticsLabel(RegExp('^Download money log')));
    await settle(t);
    expect(shared.single, 'log-2026-11-09-to-2026-11-12.csv text/csv date,amount\n');
  });

  testWidgets('dates chosen: a bad one said, nothing asked', (t) async {
    final sent = await open(t, (c) => MoneyPage(auth: c.auth, now: () => _now));
    await t.ensureVisible(find.bySemanticsLabel('Pick dates'));
    await t.tap(find.bySemanticsLabel('Pick dates'));
    await settle(t);
    final asked = sent.where((s) => s.startsWith('GET /v1/money/summary')).length;
    await t.enterText(find.descendant(of: find.bySemanticsLabel(RegExp('^To')), matching: find.byType(EditableText)), '2026-10-01');
    await t.pump();
    expect(find.text('The last day is on or after the first.'), findsOneWidget);
    expect(sent.where((s) => s.startsWith('GET /v1/money/summary')).length, asked, reason: sent.join('\n'));
  });

  testWidgets('a leak assigned, then closed as recovered', (t) async {
    final sent = await open(t, (c) => MoneyLeaksPage(auth: c.auth));
    expect(find.text('A fee of ₦500 above the agreed rate.'), findsOneWidget);
    // Who has it, as a face: picked, then sent.
    await t.tap(find.bySemanticsLabel('Assign to: No one'));
    await t.pumpAndSettle();
    await t.tap(find.textContaining('Me ('));
    await settle(t);
    expect(sent.where((s) => !s.startsWith('GET')).last, startsWith('POST /v1/money/leaks/K1/assign {"member":"'));
    expect(find.text('Fee above the agreed rate assigned to you.'), findsOneWidget);
    await t.tap(find.bySemanticsLabel('Close: Fee above the agreed rate'));
    await t.pumpAndSettle();
    await t.tap(find.bySemanticsLabel('Close leak'));
    await t.pump();
    expect(find.text('Choose how it was closed.'), findsOneWidget);
    await t.tap(find.bySemanticsLabel(RegExp('^Recovered. The money came back')));
    await t.pump();
    await t.enterText(find.descendant(of: find.bySemanticsLabel(RegExp('^Amount recovered')), matching: find.byType(EditableText)), '500');
    await t.pump();
    await t.tap(find.bySemanticsLabel('Close leak'));
    await settle(t);
    expect(sent.where((s) => !s.startsWith('GET')).last, 'POST /v1/money/leaks/K1/close {"status":"recovered","recovered_kobo":50000}');
    expect(find.text('Fee above the agreed rate closed: recovered ₦500.'), findsOneWidget);
  });

  testWidgets('a statement refused for its columns: matched by hand, sent again', (t) async {
    final was = pickStatement;
    pickStatement = () async => (name: 'gtb.csv', bytes: Uint8List.fromList(utf8.encode('Trans Date,Narration,Debit,Credit\n2026-11-10,Diesel,5000,\n')));
    addTearDown(() => pickStatement = was);
    var tries = 0;
    final sent = <String>[];
    t.view.physicalSize = const Size(390, 3200);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
    // The server: the first try lacks columns; the second is added.
    final f = Fixture('chats');
    final chats = ChatsData(
      f.auth(
        also: (req) async {
          if (req.method == 'GET') {
            return http.Response(
              jsonEncode(req.url.path == '/v1/money/statement-format' ? {'columns': null} : {'lines': []}),
              200,
              headers: {'content-type': 'application/json'},
            );
          }
          sent.add('${req.method} ${req.url.path} ${req.body}');
          tries++;
          return tries == 1
              ? http.Response(
                  jsonEncode({
                    'code': 'statement_unreadable',
                    'error': 'the file has no column date',
                    'missing': ['date', 'amount'],
                  }),
                  422,
                  headers: {'content-type': 'application/json'},
                )
              : http.Response(
                  jsonEncode({'channel': 'gtbank/current', 'added': 1, 'skipped': 0, 'columns': {}}),
                  200,
                  headers: {'content-type': 'application/json'},
                );
        },
      ),
      now: () => f.at,
    );
    await t.pumpWidget(const SizedBox());
    await t.pumpWidget(
      TaskiemApp(
        mode: TkMode.light,
        home: MoneyStatementsPage(auth: chats.auth),
      ),
    );
    await settle(t);
    await t.enterText(find.descendant(of: find.bySemanticsLabel(RegExp('^Account')), matching: find.byType(EditableText)), 'gtbank/current');
    await t.tap(find.bySemanticsLabel('Statement file: none chosen'));
    await settle(t);
    await t.tap(find.bySemanticsLabel('Upload statement'));
    await settle(t);
    expect(find.text('The file has no column date'), findsOneWidget);
    expect(find.text('Match the columns'), findsOneWidget);
    expect(find.text('Credit'), findsOneWidget, reason: 'guessed from the names');
    await t.tap(find.bySemanticsLabel('Upload statement'));
    await settle(t);
    final body = jsonDecode(sent.last.substring('POST /v1/money/statements '.length)) as Map;
    expect(body['columns'], {'date': 'Trans Date', 'description': 'Narration', 'in': 'Credit', 'out': 'Debit'});
    expect(find.text('Added 1 line, skipped 0 already in the log.'), findsOneWidget);
  });

  testWidgets('a statement uploaded by mistake: taken out after asking', (t) async {
    final sent = await open(t, (c) => MoneyStatementsPage(auth: c.auth), height: 1100, answer: {'taken_out': 41, 'kept': 1}, gets: {
      '/v1/money/statements': {
        'statements': [
          {'id': 'U2', 'channel': 'gtbank/current', 'at': '2026-11-12T09:00:00Z', 'lines': 42, 'in_kobo': 51200000, 'out_kobo': 0, 'taken_out': 0},
          {'id': 'U1', 'channel': 'zenith/savings', 'at': '2026-11-02T09:00:00Z', 'lines': 12, 'in_kobo': 9000000, 'out_kobo': 4000000, 'taken_out': 12},
        ],
      },
    });
    expect(find.text('Statements you uploaded'), findsOneWidget);
    expect(find.textContaining('Taken out'), findsOneWidget);
    await t.pumpAndSettle();
    await looks(t, 'money-statement-uploads');
    await t.tap(find.bySemanticsLabel(RegExp('^Take out the statement of gtbank/current')));
    await t.pumpAndSettle();
    expect(find.text('Take this statement out?'), findsOneWidget);
    expect(sent.where((s) => !s.startsWith('GET')), isEmpty);
    await t.tap(find.text('Take it out'));
    await settle(t);
    expect(sent.where((s) => !s.startsWith('GET')).last, 'POST /v1/money/statements/U2/remove {}');
    expect(find.textContaining('41 lines taken out. 1 line stays'), findsOneWidget);
  });

  testWidgets('cash and expenses: an expense added once', (t) async {
    final sent = await open(t, (c) => MoneyEntriesPage(auth: c.auth, now: () => _now));
    await t.tap(find.bySemanticsLabel('Add to the money log'));
    await t.pump();
    expect(find.text('Give the amount.'), findsOneWidget);
    await t.enterText(find.descendant(of: find.bySemanticsLabel(RegExp(r'^How much')), matching: find.byType(EditableText)), '12000');
    await t.enterText(find.descendant(of: find.bySemanticsLabel(RegExp('^What it was for')), matching: find.byType(EditableText)), 'Diesel');
    await t.enterText(find.descendant(of: find.bySemanticsLabel(RegExp(r'^Vendor')), matching: find.byType(EditableText)), 'Total');
    await t.pump();
    await t.tap(find.bySemanticsLabel('Add to the money log'));
    await settle(t);
    expect(
      sent.where((s) => !s.startsWith('GET')).last,
      'POST /v1/money/entries {"kind":"expense","amount_kobo":1200000,"description":"Diesel","occurred_at":"2026-11-12","vendor":"Total"}',
    );
    expect(find.text('Expense of ₦12,000 added to the money log.'), findsOneWidget);
  });

  testWidgets('fees: one changed', (t) async {
    final sent = await open(t, (c) => MoneyFeesPage(auth: c.auth));
    expect(find.text('1.5% + ₦100'), findsOneWidget);
    await t.tap(find.bySemanticsLabel(RegExp('^Change the fee for paystack/main')));
    await t.pumpAndSettle();
    expect(find.text('Change the fee'), findsOneWidget);
    await t.enterText(find.descendant(of: find.bySemanticsLabel(RegExp('^Percent')), matching: find.byType(EditableText)), '1.25');
    await t.pump();
    await t.tap(find.bySemanticsLabel('Save fee'));
    await settle(t);
    expect(
      sent.where((s) => !s.startsWith('GET')).last,
      'PUT /v1/money/fee-rates {"channel":"paystack/main","percent_bp":125,"flat_kobo":10000,"cap_kobo":200000}',
    );
    expect(find.text('Fee for paystack/main saved: 1.25% + ₦100, at most ₦2,000.'), findsOneWidget);
  });

  // As the approved drawings (boards 17 to 19).
  Future<void> showLooks(WidgetTester t, String name) async {
    await t.pumpAndSettle();
    await looks(t, name);
  }

  Map<String, dynamic> leak(String id, String kind, int kobo, String detail, String at, {String to = '', String invoice = '', String status = 'open', int back = 0, String by = '', String closed = '', String note = ''}) => {
    'id': id,
    'kind': kind,
    'amount_kobo': kobo,
    'detail': detail,
    'status': status,
    'opened_at': at,
    if (to.isNotEmpty) 'assigned_to': to,
    if (invoice.isNotEmpty) 'invoice_id': invoice,
    if (kind == 'unmatched') 'entry_id': 'E1',
    if (back > 0) 'recovered_kobo': back,
    if (by.isNotEmpty) 'closed_by': by,
    if (closed.isNotEmpty) 'closed_at': closed,
    if (note.isNotEmpty) 'note': note,
  };

  testWidgets('leaks as drawn: open, closing one, not a leak, closed, none', (t) async {
    const totals = {'open': 3, 'open_kobo': 6140000, 'recovered_kobo': 12800000};
    const people = {
      'members': [
        {'user_id': 'U2', 'name': 'Tolu Ade', 'email': 't@x.ng', 'role': 'staff'},
      ],
    };
    await open(t, (c) => MoneyLeaksPage(auth: c.auth), height: 844, gets: {
      '/v1/members': people,
      '/v1/money/leaks': {
        'leaks': [
          leak('K1', 'unmatched', 2500000, '₦25,000 came in from Kemi Bello on 9 November, with no invoice for it', '2026-11-10T09:00:00Z'),
          leak('K2', 'overdue', 3200000, 'INV-0041 for Bola Catering is 12 days late', '2026-11-08T09:00:00Z', to: 'U2', invoice: 'I41'),
          leak('K3', 'fee', 440000, 'Paystack took 2.1% on 6 payments. You agreed 1.5%', '2026-11-07T09:00:00Z', to: 'U2'),
        ],
        'totals': totals,
      },
    });
    expect(find.text('₦61,400'), findsOneWidget);
    expect(find.text('See the invoice'), findsOneWidget);
    await showLooks(t, 'money-leaks');
    await t.tap(find.bySemanticsLabel(RegExp('^Close: Money')));
    await t.pumpAndSettle();
    await t.tap(find.bySemanticsLabel(RegExp('^Recovered. The money')));
    await t.pump();
    await t.enterText(find.descendant(of: find.bySemanticsLabel(RegExp('^Amount recovered')), matching: find.byType(EditableText)), '25000');
    await showLooks(t, 'money-leak-close');
    await t.tap(find.bySemanticsLabel(RegExp('^Not a leak. ')));
    await settle(t);
    expect(find.text('What it was'), findsOneWidget);
    expect(find.text('Written off'), findsNothing);
    await showLooks(t, 'money-leak-not');
    await t.tap(find.text('Something else happened'));
    await t.pumpAndSettle();
    expect(find.text('Written off'), findsOneWidget);

    await open(t, (c) => MoneyLeaksPage(auth: c.auth), height: 844, gets: {
      '/v1/members': people,
      '/v1/money/leaks': {
        'leaks': [
          leak('K4', 'overpaid', 500000, 'INV-0033 was paid ₦5,000 too much', '2026-11-03T09:00:00Z', status: 'recovered', back: 500000, by: 'U2', closed: '2026-11-04T09:00:00Z', note: 'they took it off the next order'),
          leak('K5', 'duplicate', 1200000, 'The same ₦12,000 is in the log twice', '2026-11-01T09:00:00Z', status: 'not_a_leak', by: 'U2', closed: '2026-11-02T09:00:00Z'),
        ],
        'totals': totals,
      },
    });
    await t.tap(find.text('Closed'));
    await settle(t);
    expect(find.textContaining('Recovered ₦5,000, closed by'), findsOneWidget);
    await showLooks(t, 'money-leaks-closed');
    await open(t, (c) => MoneyLeaksPage(auth: c.auth), height: 844, gets: {
      '/v1/money/leaks': {
        'leaks': <Object>[],
        'totals': {'open': 0, 'open_kobo': 0, 'recovered_kobo': 12800000},
      },
    });
    await showLooks(t, 'money-leaks-none');
  });

  testWidgets('cash, a statement and fees as drawn', (t) async {
    await open(t, (c) => MoneyEntriesPage(auth: c.auth, now: () => _now), height: 900);
    await t.enterText(find.descendant(of: find.bySemanticsLabel(RegExp(r'^How much')), matching: find.byType(EditableText)), '12000');
    await t.enterText(find.descendant(of: find.bySemanticsLabel(RegExp('^What it was for')), matching: find.byType(EditableText)), 'Diesel for the generator');
    FocusManager.instance.primaryFocus?.unfocus();
    await showLooks(t, 'money-cash');

    final was = pickStatement;
    pickStatement = () async => (name: 'november.csv', bytes: Uint8List.fromList(utf8.encode('Trans Date,Narration,Debit,Credit,Balance\n2026-11-10,Diesel,5000,,1\n2026-11-11,"Sales, day",,9000,2\n')));
    addTearDown(() => pickStatement = was);
    await open(t, (c) => MoneyStatementsPage(auth: c.auth), height: 844);
    await showLooks(t, 'money-statement');
    await t.enterText(find.descendant(of: find.bySemanticsLabel(RegExp('^Account')), matching: find.byType(EditableText)), 'gtbank/current');
    // The columns asked for before there is a file: matched once there is.
    await t.tap(find.text('Match columns myself'));
    await t.pump();
    expect(find.text('Match the columns'), findsNothing);
    await t.tap(find.bySemanticsLabel('Statement file: none chosen'));
    await settle(t);
    expect(find.text('2 lines · Change the file'), findsOneWidget);
    expect(find.text('Match the columns'), findsOneWidget);
    FocusManager.instance.primaryFocus?.unfocus();
    await t.pumpAndSettle();
    t.view.physicalSize = const Size(390, 1240);
    await showLooks(t, 'money-statement-columns');

    await open(t, (c) => MoneyStatementsPage(auth: c.auth), height: 1500, gets: {
      '/v1/money/statement-waiting': {
        'lines': [
          {
            'id': 'W1',
            'channel': 'gtbank/current',
            'amount_kobo': 20000000,
            'occurred_at': '2026-11-06T09:00:00Z',
            'description': 'To Zenith savings',
            'candidates': [
              {'entry_id': 'E1', 'amount_kobo': 20000000, 'occurred_at': '2026-11-06T09:00:00Z', 'description': 'Moved to savings'},
            ],
          },
          {
            'id': 'W2',
            'channel': 'gtbank/current',
            'amount_kobo': 5000000,
            'occurred_at': '2026-11-09T09:00:00Z',
            'candidates': [
              {'entry_id': 'E2', 'amount_kobo': 5000000, 'occurred_at': '2026-11-09T09:00:00Z'},
            ],
          },
        ],
      },
    });
    await showLooks(t, 'money-statement-confirm');

    await open(t, (c) => MoneyFeesPage(auth: c.auth), height: 844, gets: {
      '/v1/money/fee-rates': {
        'fee_rates': [
          {'channel': 'paystack/main', 'percent_bp': 150, 'flat_kobo': 10000, 'cap_kobo': 200000},
          {'channel': 'monnify/main', 'percent_bp': 0, 'flat_kobo': 5000},
        ],
      },
    });
    expect(find.text('₦50 each'), findsOneWidget);
    await showLooks(t, 'money-fees');
    await t.tap(find.bySemanticsLabel(RegExp('^Change the fee for paystack/main')));
    await showLooks(t, 'money-fee');
    await open(t, (c) => MoneyFeesPage(auth: c.auth), height: 844, gets: {'/v1/money/fee-rates': {'fee_rates': <Object>[]}});
    await showLooks(t, 'money-fees-none');
  });

  testWidgets('M8 fixes 17: Choose dates again starts from the period chosen, not the old dates', (t) async {
    await open(t, (c) => MoneyPage(auth: c.auth, now: () => _now));
    Future<void> pick() async {
      await t.ensureVisible(find.bySemanticsLabel('Pick dates'));
      await t.tap(find.bySemanticsLabel('Pick dates'));
      await settle(t);
    }

    await pick();
    await t.enterText(find.descendant(of: find.bySemanticsLabel(RegExp('^From')), matching: find.byType(EditableText)), '2026-10-01');
    await t.pump();
    await t.ensureVisible(find.bySemanticsLabel('This month'));
    await t.tap(find.bySemanticsLabel('This month'));
    await settle(t);
    await pick();
    final from = t.widget<EditableText>(find.descendant(of: find.bySemanticsLabel(RegExp('^From')), matching: find.byType(EditableText)));
    expect(from.controller.text, '2026-11-01', reason: 'this month’s first day, not 1 October');
  });

  testWidgets('M8 fixes 27, 28: names used before offered; the tab has no Back', (t) async {
    await open(t, (c) => MoneyPage(auth: c.auth, now: () => _now, tab: true));
    expect(find.bySemanticsLabel('Back'), findsNothing);
    await open(t, (c) => MoneyEntriesPage(auth: c.auth, now: () => _now));
    expect(find.text('Used before'), findsOneWidget);
    await t.tap(find.bySemanticsLabel('Use paystack/main'));
    await t.pump();
    expect(find.text('paystack/main'), findsWidgets);
  });

  testWidgets('no wallet: the Wallet tab offers an owner a Taskiem wallet at the top, or an account on the web', (t) async {
    const providers = [
      {'id': 'paystack', 'name': 'Paystack'},
      {'id': 'flutterwave', 'name': 'Flutterwave'},
    ];
    // The wallet offered: Open a wallet opens its sheet.
    await open(t, (c) => WalletPage(auth: c.auth, now: () => _now, tab: true), provider: {
      'connected': null,
      'owner': true,
      'wallet': {'available': true, 'plan': true},
      'providers': providers,
    });
    expect(find.text('Open a Taskiem wallet'), findsOneWidget);
    expect(find.bySemanticsLabel('I already have an account: Paystack, Flutterwave, on the web'), findsOneWidget);
    await looks(t, 'wallet-no-wallet');
    await t.tap(find.text('Open a wallet'));
    await settle(t);
    expect(find.text('Open a Taskiem wallet'), findsWidgets, reason: 'the wallet sheet opens');

    // Not offered on this Taskiem: connecting an account is the only way.
    await open(t, (c) => WalletPage(auth: c.auth, now: () => _now, tab: true), provider: {
      'connected': null,
      'owner': true,
      'wallet': {'available': false, 'plan': true},
      'providers': providers,
    });
    expect(find.text('No wallet yet'), findsOneWidget);
    expect(find.text('Open a wallet'), findsNothing);
    expect(find.text('Connect an account'), findsOneWidget);

    // Someone not an owner: who to ask, no buttons.
    await open(t, (c) => WalletPage(auth: c.auth, now: () => _now, tab: true), provider: {'connected': null, 'owner': false});
    expect(find.textContaining('Ask an owner'), findsOneWidget);
    expect(find.text('Connect an account'), findsNothing);
  });

  testWidgets('at large text on a small phone: nothing cut off, all pressable', (t) async {
    final f = Fixture('chats');
    http.Response ok(Object b) => http.Response(jsonEncode(b), 200, headers: {'content-type': 'application/json'});
    final chats = ChatsData(
      f.auth(
        also: (req) async => switch (req.url.path) {
          '/v1/money/summary' => ok(_summary),
          '/v1/money/unmatched' => ok({'payments': []}),
          '/v1/settings/receive-money' => ok({
            'on': true,
            'available': true,
            'plan': true,
            'default_owner_type': 'client_end_business',
            'two_approvers_above_kobo': 0,
            'account': {'account_number': '9900000001', 'bank_name': 'Wema Bank', 'account_name': 'Ada’s Kitchen'},
          }),
          '/v1/receive-money/balance' => ok({'available_kobo': 12534050, 'ledger_kobo': 12984050, 'currency': 'NGN', 'at': '2026-11-12T10:58:00Z'}),
          '/v1/money/leaks' => ok({
            'leaks': [
              {'id': 'K1', 'kind': 'overdue', 'amount_kobo': 50000, 'detail': 'overdue', 'status': 'open', 'opened_at': '2026-11-10T09:00:00Z'},
            ],
            'totals': {'open': 1, 'open_kobo': 50000, 'recovered_kobo': 0},
          }),
          '/v1/money/fee-rates' => ok({'fee_rates': []}),
          '/v1/money/statement-waiting' => ok({'lines': []}),
          _ => null,
        },
      ),
      now: () => f.at,
    );
    await expectLargeText(
      t,
      TaskiemApp(
        mode: TkMode.light,
        home: MoneyPage(auth: chats.auth, now: () => _now),
      ),
      drive: settle,
    );
    await expectLargeText(
      t,
      TaskiemApp(
        mode: TkMode.dark,
        home: MoneyLeaksPage(auth: chats.auth),
      ),
      drive: settle,
    );
    await expectLargeText(
      t,
      TaskiemApp(
        mode: TkMode.light,
        home: MoneyStatementsPage(auth: chats.auth),
      ),
      drive: settle,
    );
    await expectLargeText(
      t,
      TaskiemApp(
        mode: TkMode.light,
        home: MoneyEntriesPage(auth: chats.auth, now: () => _now),
      ),
      drive: settle,
    );
    await expectLargeText(
      t,
      TaskiemApp(
        mode: TkMode.dark,
        home: MoneyFeesPage(auth: chats.auth),
      ),
      drive: settle,
    );
  });

  testWidgets('See the figures: only the hours with money, a small table on a sheet; a day with none says so, with no chart', (t) async {
    const at = {8: (1250000, 0, 2), 9: (4500000, 500000, 5), 10: (0, 1850000, 1), 12: (12640000, 320000, 6)};
    Map<String, dynamic> day(bool some, {int by = 1}) => {
      ..._summary,
      'in_settled_kobo': some ? 18390000 * by : 0,
      'out_settled_kobo': some ? 2670000 * by : 0,
      'buckets': [
        for (var h = 0; h < 24; h++)
          {
            'from': DateTime.utc(2026, 11, 11, 23 + h).toIso8601String(),
            'in_settled_kobo': some ? (at[h]?.$1 ?? 0) * by : 0,
            'out_settled_kobo': some ? (at[h]?.$2 ?? 0) * by : 0,
            'payments': some ? at[h]?.$3 ?? 0 : 0,
          },
      ],
    };
    Future<void> see(Map<String, dynamic> s) async {
      await open(t, (c) => MoneyPage(auth: c.auth, now: () => _now), gets: {'/v1/money/summary': s}, height: 844);
      await settle(t);
    }

    await see(day(false));
    expect(find.text('No money in or out yet today'), findsOneWidget);
    expect(find.byType(MoneyBars), findsNothing);
    expect(find.text('See the figures'), findsNothing);

    await see(day(true));
    await t.ensureVisible(find.text('See the figures'));
    await t.pumpAndSettle();
    await t.tap(find.text('See the figures'));
    await t.pumpAndSettle();
    expect(find.text('Noon – 1 pm'), findsOneWidget);
    expect(find.text('9 am – 10 am'), findsOneWidget);
    expect(find.text('11 am – noon'), findsNothing, reason: 'nothing moved');
    expect(t.getTopLeft(find.text('Noon – 1 pm')).dy, lessThan(t.getTopLeft(find.text('9 am – 10 am')).dy), reason: 'the newest first');
    expect(find.bySemanticsLabel(RegExp('^9 am to 10 am, 5 payments: in ₦45,000, out ₦5,000')), findsOneWidget);
    expect(find.bySemanticsLabel(RegExp('^Total: in ₦183,900, out ₦26,700')), findsOneWidget);
    expect(find.text('No money moved in the other 10 hours so far.'), findsOneWidget);
    await looks(t, 'money-figures');

    // Billions: whole, under the hour.
    await see(day(true, by: 90000));
    await t.ensureVisible(find.text('See the figures'));
    await t.pumpAndSettle();
    await t.tap(find.text('See the figures'));
    await t.pumpAndSettle();
    expect(find.descendant(of: find.byType(MoneyFigures), matching: find.textContaining('In ₦16,551,000,000', findRichText: true)), findsOneWidget);
    await looks(t, 'money-figures-large');
    expect(t.takeException(), isNull);
  });

  test('the quiet hours in words', () {
    Map<String, dynamic> b(int h, int kobo) => {'from': DateTime.utc(2026, 11, 12, h).toIso8601String(), 'in_settled_kobo': kobo, 'out_settled_kobo': 0, 'payments': kobo > 0 ? 1 : 0};
    expect(quietWords([b(9, 100), b(10, 0), b(11, 0), b(14, 0)], 'hour', _now), 'No money moved in the other 2 hours so far.');
    expect(quietWords([b(9, 100), b(10, 0)], 'day', _now), 'No money moved in the other day.');
    expect(quietWords([b(9, 100)], 'hour', _now), '');
  });
}

Future<void> settle(WidgetTester t) async {
  for (var i = 0; i < 6; i++) {
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 30)));
    await t.pump();
  }
  await t.pump(const Duration(milliseconds: 800));
}
