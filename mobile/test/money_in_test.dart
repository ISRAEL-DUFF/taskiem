// Money in that is not for an invoice, in the app (docs/spec/
// money-in-not-for-an-invoice.md, phase 2): To match's headings Could be
// owed (with why) and Not explained yet; Not for an invoice… with the five
// reasons, the business's own words, Other… typed, a note and the amount;
// To send back with Sent back; a split's rest; the transaction's What it
// was with Undo; the Transactions filter; Money in by kind; a leak's Not a
// leak asking what the money was; refusals in plain words; and only those
// who may match money see the actions.

import 'dart:convert';

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:taskiem/api/api.g.dart' show Me;
import 'package:taskiem/api/transport.dart' show ApiError;
import 'package:taskiem/app/auth.dart';
import 'package:taskiem/chat/invoice_match.dart';
import 'package:taskiem/chat/money_in.dart';
import 'package:taskiem/chat/money_page.dart';
import 'package:taskiem/chat/transactions_page.dart';
import 'package:taskiem/main.dart';
import 'package:taskiem/theme/theme.dart';

import 'guidelines.dart';
import 'looks.dart';
import 'money_in_fixture.dart';
import 'support.dart';

// Thursday 12 November 2026, 13:00 in Lagos.
final _now = DateTime.utc(2026, 11, 12, 12);

final _base = {
  'from': '2026-11-12',
  'to': '2026-11-12',
  'in_settled_kobo': 0,
  'in_pending_kobo': 0,
  'out_settled_kobo': 3200000,
  'out_pending_kobo': 0,
  'fees_kobo': 75000,
  'channels': <Object>[],
  'invoices_paid': 2,
  'invoices_paid_kobo': 6000000,
  'leaks_opened': 0,
  'leaks_opened_kobo': 0,
  'leaks_open': 1,
  'leaks_open_kobo': 2500000,
  'recovered_kobo': 0,
  'unit': 'hour',
  'buckets': <Object>[],
};

final _leak = {
  'id': 'K1',
  'kind': 'unmatched',
  'entry_id': 'E2',
  'amount_kobo': 2500000,
  'detail': '₦25,000 came in on 11 Nov and matches no invoice yet. It could be for INV-0104 (the same amount is due).',
  'status': 'open',
  'opened_at': '2026-11-12T09:00:00Z',
};

http.Response _ok(Object b, [int status = 200]) => http.Response(jsonEncode(b), status, headers: {'content-type': 'application/json'});

/// A refusal as the server sends it.
http.Response refused(String code) => _ok({'error': 'refused: $code', 'code': code}, 409);

Future<void> settle(WidgetTester t) async {
  for (var i = 0; i < 6; i++) {
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 30)));
    await t.pump();
  }
  await t.pump(const Duration(milliseconds: 400));
}

/// The stand-in server: what each page reads, and what was sent. [answer]
/// answers what is sent (an explanation by default).
({Auth auth, List<String> sent}) signIn({
  List<String> permissions = const ['invoice.read', 'invoice.manage'],
  http.Response Function(http.Request req)? answer,
  bool explained = true,
  Map<String, dynamic> summary = const {},
  Map<String, Object>? twice,
}) {
  final f = Fixture('chats');
  final sent = <String>[];
  final auth = f.auth(
    also: (req) async {
      final p = req.url.path;
      if (req.method == 'GET') {
        sent.add('GET $p ${req.url.query}');
        return switch (p) {
          '/v1/money/suggestions' => _ok({'suggestions': [moneyInSuggestion()]}),
          '/v1/money/unmatched' => _ok({...moneyInUnmatched(), 'counted_twice': ?twice}),
          '/v1/invoices' => _ok({'invoices': <Object>[]}),
          '/v1/money/reasons' => _ok(moneyInReasons),
          '/v1/money/entries/E3' => _ok(moneyInTransaction(explained: explained)),
          '/v1/money/summary' => _ok({...moneyInSummary(_base), ...summary}),
          '/v1/money/spending' => _ok({'labels': <Object>[], 'total_kobo': 0}),
          '/v1/money/entries' => _ok({
            'entries': [
              {
                'id': 'E3',
                'movement': 'E3',
                'kind': 'account_credit',
                'direction': 'in',
                'amount_kobo': 4000000,
                'status': 'settled',
                'channel': 'iswallet/taskiem',
                'reference': 'From ADA O',
                'when': '2026-11-10T09:30:00Z',
                'to_match': false,
                'what_it_was': 'A loan: From Mama Bisi',
                'statuses': 1,
              },
            ],
            'totals': {'count': 1, 'in_settled_kobo': 4000000, 'in_pending_kobo': 0, 'out_settled_kobo': 0, 'out_pending_kobo': 0, 'fees_kobo': 0, 'other_currencies': 0},
            'channels': ['iswallet/taskiem'],
          }),
          '/v1/money/leaks' => _ok({
            'leaks': [_leak],
            'totals': {'open': 1, 'open_kobo': 2500000, 'recovered_kobo': 0},
          }),
          _ => null,
        };
      }
      sent.add('${req.method} $p ${req.body}');
      if (answer != null) return answer(req);
      if (p.endsWith('/explain')) {
        final b = jsonDecode(req.body) as Map<String, dynamic>;
        return _ok(moneyInExplanation(id: 'X5', reason: b['reason'] as String, whatItWas: b['reason'] == 'other' ? b['words'] as String : reasonLabel(b['reason'] as String), amount: (b['amount_kobo'] as int?) ?? 4000000, note: b['note'] as String?));
      }
      if (p.endsWith('/close') && req.body.contains('explain')) return _ok({..._leak, 'status': 'not_a_leak', 'explanation': moneyInExplanation(id: 'X6', reason: 'owner_money', whatItWas: "Owner's money", amount: 2500000, note: null)});
      return _ok({'ok': true});
    },
  );
  auth.me = Me.fromJson({...f.json('/v1/me'), 'permissions': permissions});
  return (auth: auth, sent: sent);
}

Future<({Auth auth, List<String> sent})> open(
  WidgetTester t,
  Widget Function(Auth a) home, {
  List<String> permissions = const ['invoice.read', 'invoice.manage'],
  http.Response Function(http.Request req)? answer,
  bool explained = true,
  double height = 3200,
  Map<String, dynamic> summary = const {},
  Map<String, Object>? twice,
}) async {
  await t.pumpWidget(const SizedBox());
  t.view.physicalSize = Size(390, height);
  t.view.devicePixelRatio = 1;
  addTearDown(t.view.reset);
  final s = signIn(permissions: permissions, answer: answer, explained: explained, summary: summary, twice: twice);
  await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: home(s.auth)));
  await settle(t);
  return s;
}

List<String> posts(List<String> sent) => [for (final s in sent) if (!s.startsWith('GET')) s];

Future<void> tapRow(WidgetTester t, String title) async {
  final f = find.text(title).last;
  await t.ensureVisible(f);
  await t.pump();
  await t.tap(f);
  await t.pump();
}

void main() {
  setUpAll(loadFonts);
  setUp(() => matchClock = () => _now);

  test('the words: reasons, refusals, what was said, what is sent', () {
    expect(reasonLabel('own_transfer'), 'From our own account');
    final r = reasonsFrom(moneyInReasons);
    expect(r.reasons.first.label, 'Owner’s money', reason: 'the server’s apostrophe, as the app writes it');
    expect(r.words.map((w) => w.words), ['POS settlement', 'Money back from a supplier'], reason: 'most used first, as the server gives them');
    expect(reasonsFrom(const {}).reasons, offeredReasons);
    expect(offeredReasons.map((r) => r.reason), isNot(contains('settlement')), reason: 'only when the server offers it');
    expect(reasonLabel('settlement'), 'A payout of our sales');
    String refusal(String code) => explainRefusal(ApiError(409, {'error': 'x', 'code': code}));
    expect(refusal('nothing_left'), 'Nothing is left of this payment to explain: it is already matched or explained.');
    expect(refusal('reversed'), 'This money went back or failed, so there is nothing to explain.');
    expect(refusal('not_settled'), startsWith('This money is still on its way.'));
    expect(refusal('customer_credit'), startsWith('This is a customer’s credit'));
    expect(refusal('not_money_in'), 'Only money that came in can be explained.');
    expect(refusal('too_much'), startsWith('That is more than is left'));
    expect(refusal('undone'), 'That was already undone.');
    expect(refusal('sent_back'), startsWith('This money was already sent back'));
    expect(refusal('not_to_send_back'), startsWith('Only money marked Not ours'));
    expect(refusal('not_a_payout'), 'That is not a payout or refund of this business.');
    expect(refusal('not_yet'), startsWith('Treating a payer’s money'));
    expect(refusal('other'), 'x', reason: 'a code the app does not know: the server’s words');
    expect(explainedLine(moneyInExplanation()), '₦40,000 marked as A loan: From Mama Bisi. Undo it on the transaction’s page.');

    final d = ExplainDraft(left: 4000000);
    expect(d.problem(), 'Choose what the money was.');
    d.pick('other', typing: true);
    expect(d.problem(), 'Say what it was, in a few words.');
    d.other.text = 'Grant from LSETF';
    expect(d.problem(), isNull);
    expect(d.body(), {'reason': 'other', 'words': 'Grant from LSETF'}, reason: 'all that is left: no amount sent');
    d.amount.text = '50,000';
    expect(d.problem(), 'That is more than the ₦40,000 left of this payment.');
    d.amount.text = '15,000';
    d.note.text = ' from the grant ';
    expect(d.body(), {'reason': 'other', 'words': 'Grant from LSETF', 'note': 'from the grant', 'amount_kobo': 1500000});
    d.pick('loan');
    expect(d.body(withAmount: false), {'reason': 'loan', 'note': 'from the grant'}, reason: 'no words on a reason but Other');
    d.pick('unknown');
    expect((d.says, d.problem()), (false, null));
    d.dispose();
  });

  testWidgets('To match: Could be owed with why, Not explained yet, To send back', (t) async {
    await open(t, (a) => InvoiceMatchPage(auth: a));
    expect(find.text('Could be owed'), findsOneWidget);
    expect(find.text('It could be for INV-0104 (the same amount is due).'), findsOneWidget);
    expect(find.text('Not explained yet'), findsOneWidget);
    expect(find.text('No invoice suggested'), findsNothing);
    expect(find.text('To send back'), findsOneWidget);
    expect(find.text('Not for an invoice'), findsNWidgets(3), reason: 'each payment, the suggested one too');
    expect(t.getTopLeft(find.text('Could be owed')).dy, lessThan(t.getTopLeft(find.text('Not explained yet')).dy));
    expect(t.getTopLeft(find.text('Not explained yet')).dy, lessThan(t.getTopLeft(find.text('To send back')).dy));
    await looks(t, 'money-in-to-match');
  });

  testWidgets('Not for an invoice…: a reason with a note and part of the amount', (t) async {
    final s = await open(t, (a) => InvoiceMatchPage(auth: a));
    await t.tap(find.bySemanticsLabel(RegExp('^Not for an invoice: ₦40,000')));
    await settle(t);
    expect(find.text('₦40,000 left · Transfer into an account'), findsOneWidget);
    for (final w in ['Owner’s money', 'A loan', 'From our own account', 'A sale with no invoice', 'Not ours: to send back', 'POS settlement', 'Other…']) {
      expect(find.text(w), findsOneWidget, reason: w);
    }
    expect(find.text('Put in by the owner or a partner'), findsOneWidget, reason: 'each reason with its meaning');
    expect(find.textContaining('Always treat'), findsNothing, reason: 'phase 4');
    expect(t.getTopLeft(find.text('POS settlement')).dy, lessThan(t.getTopLeft(find.text('Money back from a supplier')).dy), reason: 'most used first');
    await looks(t, 'money-in-sheet');
    await t.tap(find.text('Save'));
    await t.pump();
    expect(find.text('Choose what the money was.'), findsOneWidget);
    await tapRow(t, 'A loan');
    await t.enterText(find.descendant(of: find.bySemanticsLabel(RegExp('^Note')), matching: find.byType(EditableText)), 'From Mama Bisi');
    await t.enterText(find.descendant(of: find.bySemanticsLabel(RegExp('^Amount')), matching: find.byType(EditableText)), '15,000');
    await t.pump();
    await t.tap(find.text('Save'));
    await settle(t);
    expect(posts(s.sent).single, 'POST /v1/money/entries/E3/explain {"reason":"loan","note":"From Mama Bisi","amount_kobo":1500000}');
    expect(find.text('₦15,000 marked as A loan. The other ₦25,000 stays in To match. Undo it on the transaction’s page.'), findsOneWidget);
    expect(s.sent.where((x) => x.startsWith('GET /v1/money/unmatched')).length, 2, reason: 'To match read again');
  });

  testWidgets('Not for an invoice…: a word of their own, and Other… typed', (t) async {
    final s = await open(t, (a) => InvoiceMatchPage(auth: a));
    await t.tap(find.bySemanticsLabel(RegExp('^Not for an invoice: ₦40,000')));
    await settle(t);
    await tapRow(t, 'POS settlement');
    await t.tap(find.text('Save'));
    await settle(t);
    expect(posts(s.sent).last, 'POST /v1/money/entries/E3/explain {"reason":"other","words":"POS settlement"}');

    await t.tap(find.bySemanticsLabel(RegExp('^Not for an invoice: ₦40,000')));
    await settle(t);
    await tapRow(t, 'Other…');
    await t.tap(find.text('Save'));
    await t.pump();
    expect(find.text('Say what it was, in a few words.'), findsOneWidget);
    final box = find.descendant(of: find.bySemanticsLabel(RegExp('^What it was')), matching: find.byType(EditableText));
    await t.enterText(box, 'Grant from LSETF');
    await t.pump();
    expect(find.text('16/60'), findsOneWidget);
    await t.tap(find.text('Save'));
    await settle(t);
    expect(posts(s.sent).last, 'POST /v1/money/entries/E3/explain {"reason":"other","words":"Grant from LSETF"}');
    expect(find.text('₦40,000 marked as Grant from LSETF. Undo it on the transaction’s page.'), findsOneWidget);
  });

  testWidgets('refused: said in plain words, the sheet stays', (t) async {
    await open(t, (a) => InvoiceMatchPage(auth: a), answer: (_) => refused('too_much'));
    await t.tap(find.bySemanticsLabel(RegExp('^Not for an invoice: ₦40,000')));
    await settle(t);
    await tapRow(t, 'Owner’s money');
    await t.tap(find.text('Save'));
    await settle(t);
    expect(find.text('That is more than is left of this payment. Make the amount smaller.'), findsOneWidget);
    expect(find.text('Save'), findsOneWidget, reason: 'still open');
  });

  testWidgets('To send back: Sent back by the payout found, or from the bank; Undo', (t) async {
    final s = await open(t, (a) => InvoiceMatchPage(auth: a));
    await t.ensureVisible(find.bySemanticsLabel('Sent back: ₦15,000'));
    await t.tap(find.bySemanticsLabel('Sent back: ₦15,000'));
    await settle(t);
    expect(find.text('The payout Taskiem found'), findsOneWidget);
    await looks(t, 'money-in-sent-back');
    await t.tap(find.text('Mark as sent back'));
    await settle(t);
    expect(posts(s.sent).last, 'POST /v1/money/explanations/X9/sent-back {"payout":"P5"}');
    expect(find.text('₦15,000 marked as sent back.'), findsOneWidget);

    await t.ensureVisible(find.bySemanticsLabel('Sent back: ₦15,000'));
    await t.tap(find.bySemanticsLabel('Sent back: ₦15,000'));
    await settle(t);
    await tapRow(t, 'Sent from my bank');
    await t.enterText(find.descendant(of: find.bySemanticsLabel(RegExp('^Note')), matching: find.byType(EditableText)), 'GTBank, 4 Dec');
    await t.tap(find.text('Mark as sent back'));
    await settle(t);
    expect(posts(s.sent).last, 'POST /v1/money/explanations/X9/sent-back {"note":"GTBank, 4 Dec"}');

    await t.ensureVisible(find.bySemanticsLabel('Undo: not ours, ₦15,000'));
    await t.tap(find.bySemanticsLabel('Undo: not ours, ₦15,000'));
    await settle(t);
    expect(posts(s.sent).last, 'POST /v1/money/explanations/X9/undo {}');
    expect(find.text('₦15,000 is back in To match.'), findsOneWidget);
    await t.pump(const Duration(seconds: 4));
  });

  testWidgets('sent back refused: not a payout, in plain words', (t) async {
    await open(t, (a) => InvoiceMatchPage(auth: a), answer: (_) => refused('not_a_payout'));
    await t.ensureVisible(find.bySemanticsLabel('Sent back: ₦15,000'));
    await t.tap(find.bySemanticsLabel('Sent back: ₦15,000'));
    await settle(t);
    await t.tap(find.text('Mark as sent back'));
    await settle(t);
    expect(find.text('That is not a payout or refund of this business.'), findsOneWidget);
  });

  testWidgets('a split’s last row: the rest is not for an invoice, with a reason', (t) async {
    final s = await open(
      t,
      (a) => InvoiceMatchPage(auth: a),
      answer: (_) => _ok({
        'parts': [
          {'target': 'invoice:INV-0001', 'amount_kobo': 2000000},
        ],
        'left_kobo': 0,
        'credit_kobo': 0,
        'rest': moneyInExplanation(reason: 'owner_money', whatItWas: "Owner's money", amount: 1000000, note: null),
      }),
    );
    // The suggestion's own split, offered across the customer's invoices.
    await t.pumpWidget(const SizedBox());
    final split = {
      ...moneyInSuggestion(),
      'split': {
        'parts': [
          {'number': 'INV-0001', 'due_kobo': 2000000, 'amount_kobo': 2000000},
        ],
        'credit_kobo': 0,
        'over': true,
      },
    };
    final f = Fixture('chats');
    final sent = <String>[];
    final auth = f.auth(
      also: (req) async {
        if (req.method == 'GET') {
          return switch (req.url.path) {
            '/v1/money/suggestions' => _ok({'suggestions': [split]}),
            '/v1/money/unmatched' => _ok(moneyInUnmatched(sendBack: false)),
            '/v1/invoices' => _ok({'invoices': <Object>[]}),
            '/v1/money/reasons' => _ok(moneyInReasons),
            _ => null,
          };
        }
        sent.add('${req.method} ${req.url.path} ${req.body}');
        return _ok({
          'parts': [
            {'target': 'invoice:INV-0001', 'amount_kobo': 2000000},
          ],
          'left_kobo': 0,
          'credit_kobo': 0,
          'rest': moneyInExplanation(reason: 'owner_money', whatItWas: "Owner's money", amount: 1000000, note: null),
        });
      },
    );
    expect(s.sent, isNotEmpty);
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: InvoiceMatchPage(auth: auth)));
    await settle(t);
    await t.tap(find.text('Split it'));
    await settle(t);
    expect(find.text('₦10,000 not counted towards these invoices.'), findsOneWidget);
    await tapRow(t, 'The rest is not for an invoice (₦10,000)');
    await settle(t);
    await t.tap(find.bySemanticsLabel('Match INV-0001 in parts'));
    await t.pump();
    expect(find.text('Choose what the money was.'), findsOneWidget);
    await tapRow(t, 'Owner’s money');
    await t.ensureVisible(find.bySemanticsLabel('Match INV-0001 in parts'));
    await t.tap(find.bySemanticsLabel('Match INV-0001 in parts'));
    await settle(t);
    expect(sent.single, 'POST /v1/money/suggestions/S1/confirm {"parts":[{"invoice":"INV-0001","amount_kobo":2000000}],"credit_rest":false,"rest":{"reason":"owner_money"}}');
    expect(find.text('Matched in parts: INV-0001 ₦20,000. ₦10,000 marked as Owner’s money.'), findsOneWidget);
  });

  testWidgets('split by hand: the rest not for an invoice', (t) async {
    final s = await open(
      t,
      (a) => InvoiceMatchPage(auth: a),
      answer: (_) => _ok({'parts': <Object>[], 'left_kobo': 0, 'credit_kobo': 0}),
    );
    // An invoice to split across.
    await t.pumpWidget(const SizedBox());
    final f = Fixture('chats');
    final sent = <String>[];
    final auth = f.auth(
      also: (req) async {
        if (req.method == 'GET') {
          return switch (req.url.path) {
            '/v1/money/suggestions' => _ok({'suggestions': <Object>[]}),
            '/v1/money/unmatched' => _ok(moneyInUnmatched(sendBack: false)),
            '/v1/invoices' => _ok({
              'invoices': [
                {'id': 'I-INV-0003', 'number': 'INV-0003', 'status': 'sent', 'due_kobo': 1500000, 'customer': {'name': 'Chidi'}},
              ],
            }),
            '/v1/money/reasons' => _ok(moneyInReasons),
            _ => null,
          };
        }
        sent.add('${req.method} ${req.url.path} ${req.body}');
        return _ok({
          'parts': [
            {'target': 'invoice:INV-0003', 'amount_kobo': 1500000},
          ],
          'left_kobo': 0,
          'credit_kobo': 0,
          'rest': moneyInExplanation(reason: 'loan', whatItWas: 'A loan', amount: 2500000, note: null),
        });
      },
    );
    expect(s.sent, isNotEmpty);
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: InvoiceMatchPage(auth: auth)));
    await settle(t);
    await t.tap(find.text('Another invoice').last);
    await settle(t);
    await t.ensureVisible(find.textContaining('Split by hand across several…'));
    await t.tap(find.textContaining('Split by hand across several…'));
    await t.pump();
    await t.tap(find.text('INV-0003 · ₦15,000 due · Chidi').last);
    await t.pump();
    await t.enterText(find.descendant(of: find.bySemanticsLabel(RegExp('^Part for INV-0003')), matching: find.byType(EditableText)), '15,000');
    await t.pump();
    await tapRow(t, 'The rest is not for an invoice (₦25,000)');
    await settle(t);
    await tapRow(t, 'A loan');
    expect(find.text('₦25,000: not for an invoice.'), findsOneWidget);
    await t.ensureVisible(find.bySemanticsLabel('Match these parts'));
    await t.tap(find.bySemanticsLabel('Match these parts'));
    await settle(t);
    expect(sent.single, 'POST /v1/money/entries/E3/match {"parts":[{"invoice":"I-INV-0003","amount_kobo":1500000}],"rest":{"reason":"loan"}}');
    expect(find.text('Matched in parts: INV-0003 ₦15,000. ₦25,000 marked as A loan.'), findsOneWidget);
  });

  testWidgets('without invoice.manage: seen, not said', (t) async {
    await open(t, (a) => InvoiceMatchPage(auth: a), permissions: const ['invoice.read']);
    expect(find.text('Could be owed'), findsOneWidget);
    expect(find.text('To send back'), findsOneWidget);
    expect(find.text('Not for an invoice'), findsNothing);
    expect(find.text('Sent back'), findsNothing);
    expect(find.text('Undo'), findsNothing);
  });

  testWidgets('the transaction: What it was, who said it and when, Undo; one undone says so', (t) async {
    final s = await open(t, (a) => MoneyTransactionPage(auth: a, id: 'E3', now: () => _now), height: 1700);
    expect(find.text('What it was'), findsOneWidget);
    expect(find.text('A loan'), findsOneWidget);
    expect(find.textContaining('From Mama Bisi · Said by a member, 11 Nov 2026, 10:00'), findsOneWidget);
    expect(find.text('Undone'), findsOneWidget, reason: 'the owner’s money said before, undone');
    expect(find.text('What it paid for'), findsNothing, reason: 'nothing matched; What it was stands for it');
    expect(find.text('Not for an invoice'), findsOneWidget, reason: 'its state among the details');
    await looks(t, 'money-in-transaction');
    expect(find.bySemanticsLabel('Undo: Owner’s money'), findsNothing, reason: 'undone already');
    await t.tap(find.bySemanticsLabel('Undo: A loan: From Mama Bisi'));
    await settle(t);
    expect(posts(s.sent).single, 'POST /v1/money/explanations/X1/undo {}');
    expect(find.text('Undone: the money is back in To match.'), findsOneWidget);
    expect(s.sent.where((x) => x.startsWith('GET /v1/money/entries/E3')).length, 2, reason: 'read again');
    await t.pump(const Duration(seconds: 4));
  });

  testWidgets('the transaction: Undo refused, in plain words; none without invoice.manage', (t) async {
    await open(t, (a) => MoneyTransactionPage(auth: a, id: 'E3', now: () => _now), height: 1700, answer: (_) => refused('sent_back'));
    await t.tap(find.bySemanticsLabel('Undo: A loan: From Mama Bisi'));
    await settle(t);
    expect(find.text('This money was already sent back, so that cannot be changed.'), findsOneWidget);
    await t.pump(const Duration(seconds: 4));
    await open(t, (a) => MoneyTransactionPage(auth: a, id: 'E3', now: () => _now), height: 1700, permissions: const ['invoice.read']);
    expect(find.text('A loan'), findsOneWidget);
    expect(find.text('Undo'), findsNothing);
  });

  testWidgets('the transaction to match: Not for an invoice… from its callout', (t) async {
    final s = await open(t, (a) => MoneyTransactionPage(auth: a, id: 'E3', now: () => _now), height: 1700, explained: false);
    expect(find.text('Not matched yet'), findsWidgets);
    await t.tap(find.text('Not for an invoice…'));
    await settle(t);
    await tapRow(t, 'From our own account');
    await t.tap(find.text('Save'));
    await settle(t);
    expect(posts(s.sent).single, 'POST /v1/money/entries/E3/explain {"reason":"own_transfer"}');
    expect(find.text('₦40,000 marked as From our own account. Undo it on the transaction’s page.'), findsOneWidget);
    await t.pump(const Duration(seconds: 4));
    await open(t, (a) => MoneyTransactionPage(auth: a, id: 'E3', now: () => _now), height: 1700, explained: false, permissions: const ['invoice.read']);
    expect(find.text('Not for an invoice…'), findsNothing);
  });

  testWidgets('Transactions: a row says what it was; the filters gain Not for an invoice and a reason', (t) async {
    final s = await open(t, (a) => MoneyTransactionsPage(auth: a, now: () => _now), height: 1600);
    expect(find.textContaining('A loan: From Mama Bisi'), findsOneWidget);
    await t.tap(find.bySemanticsLabel('Filters: all transactions'));
    await t.pumpAndSettle();
    Finder inSheet(String label) => find.descendant(of: find.byType(TxFilterSheet), matching: find.bySemanticsLabel(label));
    await t.ensureVisible(inSheet('Not for an invoice'));
    await t.tap(inSheet('Not for an invoice'));
    await t.ensureVisible(find.descendant(of: find.byType(TxFilterSheet), matching: find.text('Anything')));
    await t.tap(find.descendant(of: find.byType(TxFilterSheet), matching: find.text('Anything')));
    await t.pumpAndSettle();
    await t.tap(find.text('A loan'));
    await settle(t);
    await t.tap(find.textContaining(RegExp(r'^Show .*transactions?$')));
    await settle(t);
    expect(s.sent.where((x) => x.startsWith('GET /v1/money/entries ')).last, 'GET /v1/money/entries movements=true&matched=explained&reason=loan');
    expect(find.bySemanticsLabel('Remove Not for an invoice'), findsOneWidget);
    expect(find.bySemanticsLabel('Remove A loan'), findsOneWidget);
    final f = const TxFilter().copy(matched: 'explained', reason: 'other');
    expect(f.chipsAt(_now), [('matched', 'Not for an invoice'), ('reason', 'Other')]);
    expect(f.without('reason').reason, '');
  });

  testWidgets('reconciliation R0: payouts and cash given out stand apart; a terminal is named', (t) async {
    final s = await open(
      t,
      (a) => MoneyPage(auth: a, now: () => _now),
      summary: {
        'payouts_kobo': 11940000,
        'withdrawn_kobo': 2000000,
        'terminals': [
          {'channel': 'moniepoint_pos/shop', 'terminal': 'P260302358597', 'sales_kobo': 7000000, 'sales': 2, 'withdrawn_kobo': 0, 'withdrawals': 0, 'fees_kobo': 35000},
          {'channel': 'moniepoint_pos/shop', 'terminal': 'P260302358611', 'name': 'Counter 2', 'sales_kobo': 3000000, 'sales': 1, 'withdrawn_kobo': 2000000, 'withdrawals': 1, 'fees_kobo': 25000},
        ],
      },
    );
    await settle(t);
    expect(find.text('Moved, not money in'), findsOneWidget);
    expect(find.text('₦119,400'), findsOneWidget);
    expect(find.text('1 sale · ₦20,000 given out'), findsOneWidget);
    await t.ensureVisible(find.text('Moved, not money in'));
    await t.pump();
    await looks(t, 'money-moved-terminals');
    await t.tap(find.text('P260302358597'));
    await settle(t);
    await t.enterText(find.byType(EditableText).last, ' Counter 1 ');
    await t.pump();
    await looks(t, 'money-name-terminal');
    await t.tap(find.text('Save'));
    await settle(t);
    expect(posts(s.sent).single, 'PUT /v1/money/terminals {"channel":"moniepoint_pos/shop","terminal":"P260302358597","name":"Counter 1"}');
    await t.tap(find.text('Payouts of your sales'));
    await settle(t);
    expect(s.sent.where((x) => x.startsWith('GET /v1/money/entries ')).last, contains('reason=settlement'));
  });

  testWidgets('reconciliation R0: Money leads to To match, which asks once about payouts counted twice', (t) async {
    final twice = <String, Object>{'count': 2, 'amount_kobo': 11940000, 'words': ['POS settlement']};
    var s = await open(t, (a) => MoneyPage(auth: a, now: () => _now), twice: twice);
    await settle(t);
    await t.tap(find.text('Counted twice?'));
    await settle(t);
    expect(find.text('Yes, count it once'), findsOneWidget);
    s = await open(t, (a) => InvoiceMatchPage(auth: a), twice: twice);
    expect(find.text('Counted twice?'), findsOneWidget);
    expect(find.text('“POS settlement”'), findsOneWidget);
    await looks(t, 'money-counted-twice');
    await t.tap(find.text('Yes, count it once'));
    await settle(t);
    expect(posts(s.sent).single, 'POST /v1/money/settlements/review {"payouts":true}');
    expect(find.text('₦119,400 is no longer counted twice.'), findsOneWidget);
    s = await open(t, (a) => InvoiceMatchPage(auth: a), twice: twice, permissions: const ['invoice.read']);
    expect(find.text('Counted twice?'), findsOneWidget);
    expect(find.text('Yes, count it once'), findsNothing);
  });

  testWidgets('Money in by kind: Income, each kind opening Transactions narrowed, Not explained yet To match', (t) async {
    final s = await open(t, (a) => MoneyPage(auth: a, now: () => _now));
    await settle(t);
    expect(find.text('Money in by kind'), findsOneWidget);
    expect(find.text('Income'), findsOneWidget);
    expect(find.text('₦115,000'), findsOneWidget);
    expect(find.text('POS settlement, Money back from a supplier'), findsOneWidget, reason: 'Other, its most used words by name');
    expect(find.text('Customers’ credit'), findsNothing, reason: 'none this period');
    expect(find.text('2 payments in To match'), findsOneWidget);
    await t.ensureVisible(find.text('Money in by kind'));
    await t.pump();
    await looks(t, 'money-in-by-kind');
    await t.tap(find.text('Loans'));
    await settle(t);
    expect(s.sent.where((x) => x.startsWith('GET /v1/money/entries ')).last, 'GET /v1/money/entries movements=true&direction=in&from=2026-11-12&to=2026-11-12&reason=loan');
    expect(find.text('Transactions'), findsOneWidget);
    await t.tap(find.bySemanticsLabel('Back to Money'));
    await settle(t);
    await t.ensureVisible(find.text('Not explained yet'));
    await t.tap(find.text('Not explained yet'));
    await settle(t);
    expect(find.text('To match'), findsWidgets);
    expect(find.text('Could be owed'), findsOneWidget);
  });

  testWidgets('a leak about money in: Not a leak asks what it was; I don’t know yet as before', (t) async {
    final s = await open(t, (a) => MoneyLeaksPage(auth: a));
    await t.tap(find.bySemanticsLabel(RegExp('^Close: ')));
    await settle(t);
    await t.tap(find.bySemanticsLabel(RegExp('^Not a leak')));
    await settle(t);
    expect(find.text('I don’t know yet'), findsOneWidget);
    expect(find.text('Owner’s money'), findsOneWidget);
    await t.tap(find.text('Close leak'));
    await settle(t);
    expect(posts(s.sent).single, 'POST /v1/money/leaks/K1/close {"status":"not_a_leak"}', reason: 'I don’t know yet: closed, the money left in To match');

    await t.tap(find.bySemanticsLabel(RegExp('^Close: ')));
    await settle(t);
    await t.tap(find.bySemanticsLabel(RegExp('^Not a leak')));
    await settle(t);
    await tapRow(t, 'Owner’s money');
    await t.tap(find.text('Close leak'));
    await settle(t);
    expect(posts(s.sent).last, 'POST /v1/money/leaks/K1/close {"status":"not_a_leak","explain":{"reason":"owner_money"}}');
    expect(find.textContaining('closed as not a leak. ₦25,000 marked as Owner’s money.'), findsOneWidget);
  });

  testWidgets('a leak closed with a reason refused: in plain words', (t) async {
    await open(t, (a) => MoneyLeaksPage(auth: a), answer: (_) => refused('nothing_left'));
    await t.tap(find.bySemanticsLabel(RegExp('^Close: ')));
    await settle(t);
    await t.tap(find.bySemanticsLabel(RegExp('^Not a leak')));
    await settle(t);
    await tapRow(t, 'A loan');
    await t.tap(find.text('Close leak'));
    await settle(t);
    expect(find.text('Nothing is left of this payment to explain: it is already matched or explained.'), findsWidgets);
  });

  testWidgets('at large text on a small phone: nothing cut off, all pressable', (t) async {
    final s = signIn();
    await expectLargeText(t, TaskiemApp(mode: TkMode.light, home: InvoiceMatchPage(auth: s.auth)), drive: settle);
    await expectLargeText(
      t,
      TaskiemApp(mode: TkMode.dark, home: InvoiceMatchPage(auth: s.auth)),
      drive: (t) async {
        await settle(t);
        await t.ensureVisible(find.bySemanticsLabel(RegExp('^Not for an invoice: ₦40,000')));
        await t.pump();
        await t.tap(find.bySemanticsLabel(RegExp('^Not for an invoice: ₦40,000')));
        await settle(t);
      },
    );
    await expectLargeText(t, TaskiemApp(mode: TkMode.light, home: MoneyTransactionPage(auth: s.auth, id: 'E3', now: () => _now)), drive: settle);
    await expectLargeText(t, TaskiemApp(mode: TkMode.dark, home: MoneyPage(auth: s.auth, now: () => _now)), drive: settle);
    // The leaks page itself; the reasons at large text are the sheet's, above.
    await expectLargeText(t, TaskiemApp(mode: TkMode.light, home: MoneyLeaksPage(auth: s.auth)), drive: settle);
  });
}
