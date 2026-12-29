// Money put right on the phone, as on the web: a leak's close undone and
// what its money was asked on the card; a statement's lines read again; what
// cash in was; a fee and the accountant removed; an expense labelled after;
// a thing we have changed or taken off; room left for the bank's fee; an
// approval that is not theirs to decide.

import 'dart:convert';

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:taskiem/api/api.g.dart' show Me, ReceiveMoney, Thing;
import 'package:taskiem/api/transport.dart' show ApiError;
import 'package:taskiem/app/auth.dart';
import 'package:taskiem/chat/invoice_match.dart' show channelWords;
import 'package:taskiem/chat/leak_card.dart';
import 'package:taskiem/chat/money_in.dart';
import 'package:taskiem/chat/money_page.dart';
import 'package:taskiem/chat/money_week_card.dart' show AccountantRow;
import 'package:taskiem/chat/storefront_orders_page.dart' show howMatchedOrder, paymentSummary;
import 'package:taskiem/chat/things_page.dart';
import 'package:taskiem/chat/transactions_page.dart';
import 'package:taskiem/chat/withdraw.dart' show WithdrawPage;
import 'package:taskiem/kit/forms.dart' show errorWords;
import 'package:taskiem/kit/page.dart' show TkPageScreen;
import 'package:taskiem/main.dart';
import 'package:taskiem/theme/theme.dart';

import 'looks.dart';
import 'support.dart';
import 'things_fixture.dart';
import 'treat_fixture.dart';

final _now = DateTime.utc(2026, 11, 12, 13);

void main() {
  setUpAll(loadFonts);

  Future<void> settle(WidgetTester t) async {
    for (var i = 0; i < 6; i++) {
      await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 30)));
      await t.pump();
    }
    await t.pumpAndSettle();
  }

  /// Opens [home]; answers [gets] by path, and anything sent with [write]'s
  /// or an empty object. Returns what was sent, GETs left out.
  Future<List<String>> open(
    WidgetTester t,
    Widget Function(Auth a) home, {
    Map<String, Object> gets = const {},
    Map<String, Object> answers = const {},
    List<String>? perms,
    double height = 1100,
  }) async {
    await t.pumpWidget(const SizedBox());
    t.view.physicalSize = Size(390, height);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
    final sent = <String>[];
    http.Response ok(Object b) => http.Response(jsonEncode(b), 200, headers: {'content-type': 'application/json'});
    final f = Fixture('chats');
    final auth = f.auth(
      also: (req) async {
        final p = req.url.path;
        if (req.method == 'GET') {
          if (gets[p] case final Object g) return ok(g);
          return thingsAnswers(req) ?? treatAnswers(req);
        }
        sent.add('${req.method} $p${req.url.query.isEmpty ? '' : '?${req.url.query}'} ${req.body}'.trim());
        return ok(answers['${req.method} $p'] ?? const <String, Object>{});
      },
    );
    if (perms != null) auth.me = Me.fromJson({...f.json('/v1/me'), 'permissions': perms});
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: home(auth)));
    await settle(t);
    return sent;
  }

  const reasons = {
    '/v1/money/reasons': {
      'payer': false,
      'reasons': [
        {'reason': 'owner_money', 'label': "Owner's money", 'meaning': 'x'},
        {'reason': 'loan', 'label': 'A loan', 'meaning': 'x'},
        {'reason': 'settlement', 'label': 'A payout of our sales', 'meaning': 'x'},
        {'reason': 'sale', 'label': 'A sale with no invoice', 'meaning': 'x'},
        {'reason': 'not_ours', 'label': 'Not ours: to send back', 'meaning': 'x'},
        {'reason': 'other', 'label': 'Other', 'meaning': 'x'},
      ],
      'words': <Object>[],
    },
  };

  Map<String, Object?> leak(Map<String, Object?> extra) => {
    'id': 'l1',
    'kind': 'unmatched',
    'entry_id': 'E1',
    'amount_kobo': 2500000,
    'detail': '₦25,000 came in from Kemi Bello on 9 November, with no invoice for it',
    'opened_at': '2026-11-10T09:00:00Z',
    'status': 'open',
    ...extra,
  };

  test('the words', () {
    expect(errorWords(ApiError(403, const {'error': 'requires invoice.read'})), 'You do not have access to this. An owner can give it to you, under Team.');
    expect(errorWords(ApiError(403, const {'error': 'That PIN is not right.'})), 'That PIN is not right.');
    expect(channelWords('moniepoint_pos/main'), 'Moniepoint POS (main)');
    expect(channelWords('iswallet/taskiem'), 'Taskiem wallet');
    expect(channelWords('opay'), 'OPay');
    expect(channelWords('gtbank/current'), 'Gtbank (current)');
    expect(explainedLine(const {'amount_kobo': 100000, 'what_it_was': 'A loan'}, left: 300000), '₦1,000 marked as A loan. The other ₦2,000 stays in To match. Undo it on the transaction’s page.');
    expect(explainedLine(const {'amount_kobo': 100000, 'what_it_was': 'A loan'}, left: 100000), '₦1,000 marked as A loan. Undo it on the transaction’s page.');
    expect([for (final r in cashReasons(null)) r.reason], ['owner_money', 'loan', 'own_transfer', 'sale', 'other']);
    expect(closeProblem('recovered', '26000', '', leakKobo: 2500000), 'The leak is ₦25,000: no more than that came back.');
    final closed = leak({'status': 'written_off', 'closed_at': '2026-11-12T09:00:00Z'});
    expect(closeUndoable(closed, _now), isTrue);
    expect(closeUndoable(closed, _now.add(const Duration(days: 1))), isFalse);
    expect(closeUndoable({...closed, 'status': 'resolved'}, _now), isFalse);
    expect(alsoInLine(const {'channel': 'gtb/main', 'also_in': 'gtbank/current', 'also_lines': 3}), startsWith('3 lines of this file are already under gtbank/current.'));
    expect(alsoInLine(const {'channel': 'gtb/main'}), '');
    expect(paymentSummary(const {'kind': 'order', 'payment': 'at_order', 'total_kobo': 750000, 'paid_kobo': 500000}), 'Pays when ordering · ₦5,000 paid, ₦2,500 still to pay');
    expect(howMatchedOrder('suggested', 'Ada Obi'), 'Suggested, confirmed by Ada Obi');
    expect(entryProblem(kind: 'expense', amount: '100', date: '2026-11-13', description: 'x', now: DateTime(2026, 11, 12)), 'The date is in the future.');
  });

  testWidgets('Leaks: one closed today is opened again', (t) async {
    final at = DateTime.now().toUtc().subtract(const Duration(hours: 2)).toIso8601String();
    final sent = await open(
      t,
      (a) => MoneyLeaksPage(auth: a),
      gets: {
        '/v1/money/leaks': {
          'leaks': [leak({'status': 'written_off', 'closed_at': at, 'closed_by': 'someone'}), leak({'id': 'l2', 'status': 'resolved', 'closed_at': at, 'closed_by': 'system:leaks'})],
          'totals': {'open': 0, 'open_kobo': 0, 'recovered_kobo': 0},
        },
      },
    );
    expect(find.text('Undo: open it again'), findsOneWidget, reason: 'one that closed by itself has none');
    await t.tap(find.text('Undo: open it again'));
    await settle(t);
    expect(sent, ['POST /v1/money/leaks/l1/reopen {}']);
    expect(find.textContaining('is open again.'), findsOneWidget);
  });

  testWidgets('the leak card in chat: Not a leak asks what the money was', (t) async {
    final sent = await open(
      t,
      (a) => TkPageScreen(
        title: 'Taskiem',
        children: [LeakChatCard(auth: a, card: LeakCardData.parse(jsonEncode({...leak({}), 'leak_id': 'l1', 'title': '₦25,000 with no invoice'}))!, now: () => _now)],
      ),
      gets: reasons,
      answers: {'POST /v1/money/leaks/l1/close': leak({'status': 'not_a_leak', 'closed_at': '2026-11-12T12:59:00Z', 'closed_by': 'x'})},
    );
    await t.tap(find.text('Not a leak'));
    await settle(t);
    expect(find.text('What was the money?'), findsOneWidget);
    expect(sent, isEmpty);
    await looks(t, 'leak-what-sheet');
    await t.tap(find.text('A loan'));
    await t.pump();
    await t.tap(find.text('Close the leak'));
    await settle(t);
    expect(sent, ['POST /v1/money/leaks/l1/close {"status":"not_a_leak","explain":{"reason":"loan"}}']);
    await t.pump(const Duration(seconds: 5));
  });

  testWidgets('a statement’s waiting line: which way, both accounts, and Undo', (t) async {
    final sent = await open(
      t,
      (a) => MoneyStatementsPage(auth: a),
      gets: {
        '/v1/money/statement-waiting': {
          'lines': [
            {
              'id': 'W1',
              'channel': 'gtbank/current',
              'direction': 'out',
              'amount_kobo': 200000,
              'occurred_at': '2026-11-10T00:00:00Z',
              'description': 'TRF TO MUSA',
              'candidates': [
                {'entry_id': 'E7', 'amount_kobo': 200000, 'occurred_at': '2026-11-10T09:00:00Z', 'description': 'Diesel', 'channel': 'cash'},
              ],
            },
          ],
        },
      },
      answers: {
        'POST /v1/money/statement-waiting/W1': {'entry_id': 'E7'},
      },
    );
    expect(find.text('Money out · gtbank/current · 10 Nov 2026'), findsOneWidget);
    await t.tap(find.text('Same money: Diesel, 10 Nov 2026, written down as cash'));
    await settle(t);
    expect(find.text('₦2,000 on 10 Nov 2026 is the same money: counted once.'), findsOneWidget);
    await looks(t, 'money-statement-same');
    await t.tap(find.text('Undo'));
    await settle(t);
    expect(sent, ['POST /v1/money/statement-waiting/W1 {"decision":"same","entry_id":"E7"}', 'POST /v1/money/entries/E7/ask-again {}']);
    expect(find.text('Undo'), findsNothing);
  });

  testWidgets('cash in: what the cash was is asked, and sent', (t) async {
    final sent = await open(t, (a) => MoneyEntriesPage(auth: a, now: () => _now), gets: reasons, height: 1500, answers: {'POST /v1/money/entries': {'entry_id': 'N1', 'created': true}});
    await t.tap(find.text('Cash in'));
    await settle(t);
    expect(find.text('What was the cash?'), findsOneWidget);
    expect(find.text('A payout of our sales'), findsNothing);
    await t.enterText(find.descendant(of: find.bySemanticsLabel(RegExp(r'^How much')), matching: find.byType(EditableText)), '5000');
    await t.enterText(find.descendant(of: find.bySemanticsLabel(RegExp('^What it was for')), matching: find.byType(EditableText)), 'Mama Bisi');
    await t.pump();
    await looks(t, 'money-cash-in');
    await t.ensureVisible(find.bySemanticsLabel('Add to the money log'));
    await t.tap(find.bySemanticsLabel('Add to the money log'));
    await t.pump();
    expect(find.text('Say what the cash was.'), findsOneWidget);
    await t.tap(find.text('A loan'));
    await t.pump();
    await t.ensureVisible(find.bySemanticsLabel('Add to the money log'));
    await t.tap(find.bySemanticsLabel('Add to the money log'));
    await settle(t);
    expect(sent.last, 'POST /v1/money/entries {"kind":"cash","direction":"in","amount_kobo":500000,"description":"Mama Bisi","occurred_at":"2026-11-12","explain":{"reason":"loan"}}');
  });

  testWidgets('a fee for an account nothing came through: said', (t) async {
    await open(
      t,
      (a) => MoneyFeesPage(auth: a),
      gets: {
        '/v1/money/fee-rates': {
          'fee_rates': [
            {'channel': 'paystack/main', 'percent_bp': 150, 'flat_kobo': 10000},
          ],
        },
      },
    );
    await t.tap(find.bySemanticsLabel('Add a fee'));
    await settle(t);
    await t.enterText(find.byType(EditableText).first, 'paystak/main');
    await t.pump();
    expect(find.textContaining('No money has come through paystak/main yet.'), findsOneWidget);
    await looks(t, 'money-fee-unknown');
  });

  testWidgets('a fee removed, asked first', (t) async {
    final sent = await open(
      t,
      (a) => MoneyFeesPage(auth: a),
      gets: {
        '/v1/money/fee-rates': {
          'fee_rates': [
            {'channel': 'paystack/main', 'percent_bp': 150, 'flat_kobo': 10000},
          ],
        },
      },
    );
    await t.tap(find.bySemanticsLabel(RegExp('^Change the fee for paystack/main')));
    await settle(t);
    await looks(t, 'money-fee-change');
    await t.tap(find.text('Remove this fee'));
    await settle(t);
    expect(sent, isEmpty);
    await t.tap(find.text('Remove'));
    await settle(t);
    expect(sent, ['DELETE /v1/money/fee-rates?channel=paystack%2Fmain']);
    expect(find.text('Fee for paystack/main removed.'), findsOneWidget);
  });

  testWidgets('the accountant removed, asked first', (t) async {
    final sent = await open(
      t,
      (a) => TkPageScreen(title: 'Money', children: [AccountantRow(auth: a)]),
      gets: {
        '/v1/money/accountant': {'saved': true, 'name': 'Bola', 'email': 'bola@example.com', 'files': ['statement']},
      },
    );
    await t.tap(find.text('Your accountant'));
    await settle(t);
    await looks(t, 'money-accountant-saved');
    await t.tap(find.text('Remove your accountant'));
    await settle(t);
    await t.tap(find.text('Remove'));
    await settle(t);
    expect(sent, ['DELETE /v1/money/accountant']);
    expect(find.text('Your accountant is removed'), findsOneWidget);
    await t.pump(const Duration(seconds: 5));
  });

  testWidgets('an expense labelled after it was written down', (t) async {
    final sent = await open(
      t,
      (a) => MoneyTransactionPage(auth: a, id: 'E3', now: () => _now),
      gets: {
        '/v1/money/entries/E3': {
          'revealed': false,
          'can_label': true,
          'ask_again': true,
          'removable': true,
          'entry': {
            'id': 'E3', 'movement': 'E3', 'kind': 'expense', 'direction': 'out', 'amount_kobo': 345600, 'status': 'settled', 'channel': 'cash', 'when': '2026-11-11T15:00:00Z',
            'description': 'Diesel', 'to_match': false, 'statuses': 1, 'recorded_at': '2026-11-11T15:00:00Z', 'source': 'entered', 'history': <Object>[], 'counts': <Object>[], //
          },
        },
      },
      answers: {
        'PUT /v1/money/entries/E3/label': {'label': 'Fuel'},
      },
    );
    await looks(t, 'transaction-put-right');
    expect(find.text('Bank line matched wrongly? Ask me again'), findsOneWidget);
    await t.tap(find.text('Give it a label'));
    await settle(t);
    await t.enterText(find.byType(EditableText).first, 'Fuel');
    await t.pump();
    await t.tap(find.text('Fuel').last);
    await settle(t);
    expect(sent, ['PUT /v1/money/entries/E3/label {"label":"Fuel"}']);
    expect(find.text('Now under Fuel'), findsOneWidget);
    await t.pump(const Duration(seconds: 5));
  });

  testWidgets('a thing we have: its name and cost changed, and taken off', (t) async {
    final byHand = thing('th-hand', 'Standing fan', cost: 4500000);
    final sent = await open(
      t,
      (a) => ThingPage(auth: a, thing: Thing.fromJson((jsonDecode(jsonEncode(byHand)) as Map).cast<String, dynamic>())),
      gets: {
        '/v1/things/th-hand': {'thing': byHand},
      },
      answers: {
        'PATCH /v1/things/th-hand': {'thing': byHand},
      },
      height: 1500,
    );
    await looks(t, 'thing-by-hand');
    await t.tap(find.bySemanticsLabel(RegExp('^What it cost: ₦45,000')));
    await settle(t);
    await t.enterText(find.byType(EditableText).first, '40000');
    await t.pump();
    await t.tap(find.text('Save'));
    await settle(t);
    expect(sent.last, 'PATCH /v1/things/th-hand {"cost_kobo":4000000}');
    await t.pump(const Duration(seconds: 5));
    await t.ensureVisible(find.text('Added by mistake? Take it off'));
    await t.tap(find.text('Added by mistake? Take it off'));
    await settle(t);
    await t.tap(find.text('Take it off'));
    await settle(t);
    expect(sent.last, 'DELETE /v1/things/th-hand');
    await t.pump(const Duration(seconds: 5));
  });

  testWidgets('Withdraw: All of it leaves room for the bank’s fee', (t) async {
    final setting = ReceiveMoney.fromJson(const {
      'on': true,
      'available': true,
      'plan': true,
      'default_owner_type': 'client_end_business',
      'two_approvers_above_kobo': 50000000,
      'withdraw_to': {'account_name': 'Ada Obi', 'account_number': '0123456789', 'bank_code': '058', 'bank_name': 'GTBank'},
      'sweep': {'mode': 'off', 'above_kobo': 0, 'keep_kobo': 0, 'fee_allowance_kobo': 10000, 'minimum_kobo': 100000},
    });
    await open(t, (a) => WithdrawPage(auth: a, setting: setting, available: 12534050), height: 900);
    expect(find.text('₦500,000 or more takes two owners’ OK; less, one owner’s.'), findsOneWidget);
    await t.tap(find.text('All of it'));
    await settle(t);
    expect(find.text('125,240.50'), findsOneWidget);
    expect(find.text('The bank’s fee comes on top. All of it leaves ₦100 in the wallet for it.'), findsOneWidget);
    await looks(t, 'withdraw-all');
  });
}
