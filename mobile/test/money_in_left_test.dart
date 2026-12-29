// Money in not for an invoice, phase 2's leftovers in the app (docs/spec/
// money-in-not-for-an-invoice.md, "As built: phase 2 leftovers (server)"):
// a sale with no invoice recorded as the sale it was (the items, how many,
// the price, the amount; one key per sale, kept for Try again only after no
// answer, 429 or the server failing), refusals in plain words, the sale To
// match offers with This is it, What it was showing the sale and Undo giving
// the stock back, a school's claims in To match with the money someone
// explained (Undo, Dismiss), every sale as a Transactions filter, and who
// said it by name.

import 'dart:convert';

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:taskiem/api/api.g.dart' show Me, MoneyExplanation;
import 'package:taskiem/api/transport.dart' show ApiError;
import 'package:taskiem/app/auth.dart';
import 'package:taskiem/chat/invoice_match.dart';
import 'package:taskiem/chat/money_in.dart';
import 'package:taskiem/chat/money_page.dart';
import 'package:taskiem/chat/transactions_page.dart';
import 'package:taskiem/main.dart';
import 'package:taskiem/school/claims.dart';
import 'package:taskiem/theme/theme.dart';

import 'guidelines.dart';
import 'looks.dart';
import 'money_in_fixture.dart';
import 'support.dart';

// Thursday 12 November 2026, 13:00 in Lagos.
final _now = DateTime.utc(2026, 11, 12, 12);

http.Response _ok(Object b, [int status = 200]) => http.Response(jsonEncode(b), status, headers: {'content-type': 'application/json'});
http.Response _refused(String code, [int status = 409]) => _ok({'error': 'refused: $code', 'code': code}, status);

Future<void> settle(WidgetTester t) async {
  for (var i = 0; i < 6; i++) {
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 30)));
    await t.pump();
  }
  await t.pump(const Duration(milliseconds: 400));
}

const _stock = {
  'keeps_stock': true,
  'items': [
    {'id': 'rice', 'name': 'Rice', 'unit': 'bag', 'price_kobo': 4500000, 'stock': 20, 'available': true},
    {'id': 'garri', 'name': 'Garri', 'unit': 'paint', 'price_kobo': 250000, 'stock': 8, 'available': true},
    {'id': 'nylon', 'name': 'Nylon bags', 'material': true, 'available': true},
  ],
};

final _sale = {'id': 'SL1', 'reference': 'S-7QX4KD', 'amount_kobo': 4000000, 'items': '2 bags Rice', 'sold_at': '2026-11-10T09:15:00Z'};

/// A sale explanation, as the server answers it.
Map<String, dynamic> saleExplanation({bool undone = false}) => {
  ...moneyInExplanation(id: 'X7', reason: 'sale', whatItWas: 'A sale with no invoice', amount: 3000000, note: null, by: 'U1'),
  'by_name': 'Ada Bursar',
  'sale': {'id': 'SL2', 'reference': 'S-9ZZ2', 'items': '2 bags Rice', 'undone_at': ?(undone ? '2026-11-11T09:30:00Z' : null)},
  if (undone) 'undone_by': 'U3',
  if (undone) 'undone_by_name': 'Tunde',
  if (undone) 'undone_at': '2026-11-11T09:30:00Z',
};

/// A claim with money someone explained near it.
Map<String, dynamic> claim({bool explained = true}) => {
  'id': 'C1',
  'family_id': 'F1',
  'student_id': 'ST1',
  'student': 'JSS1/004',
  'name': 'Chidi Okafor',
  'class': 'JSS 1A',
  'amount_kobo': 3000000,
  'paid_on': '2026-12-03',
  'how': 'transfer',
  'reference': 'GTB-551',
  'created_at': '2026-12-03T12:00:00Z',
  'explained': [
    if (explained)
      {
        ...moneyInExplanation(id: 'X8', reason: 'other', whatItWas: 'Donation', amount: 3000000, note: null, by: 'U2'),
        'by_name': 'Ada Bursar',
        'channel': 'paystack/main',
        'reference': 'TRF-12',
        'received_at': '2026-12-03T10:00:00Z',
        'entry_amount_kobo': 3000000,
      },
  ],
};

typedef Sent = ({String line, Map<String, String> headers});

({Auth auth, List<Sent> sent}) signIn({
  List<String> permissions = const ['invoice.read', 'invoice.manage', 'table.edit', 'school.manage', 'school.read'],
  http.Response Function(http.Request req)? answer,
  Map<String, dynamic> Function()? unmatched,
  Map<String, dynamic> Function()? transaction,
}) {
  final f = Fixture('chats');
  final sent = <Sent>[];
  final auth = f.auth(
    also: (req) async {
      final p = req.url.path;
      if (req.method == 'GET') {
        sent.add((line: 'GET $p ${req.url.query}', headers: req.headers));
        return switch (p) {
          '/v1/money/suggestions' => _ok({'suggestions': <Object>[]}),
          '/v1/money/unmatched' => _ok(unmatched?.call() ?? moneyInUnmatched(sendBack: false)),
          '/v1/invoices' => _ok({'invoices': <Object>[]}),
          '/v1/money/reasons' => _ok(moneyInReasons),
          '/v1/stock' => _ok(_stock),
          '/v1/money/entries/E3' => _ok(transaction?.call() ?? moneyInTransaction()),
          '/v1/money/summary' => _ok(moneyInSummary({'from': '2026-11-12', 'to': '2026-11-12', 'in_pending_kobo': 0, 'out_settled_kobo': 0, 'out_pending_kobo': 0, 'fees_kobo': 0, 'channels': <Object>[], 'invoices_paid': 0, 'invoices_paid_kobo': 0, 'leaks_opened': 0, 'leaks_opened_kobo': 0, 'leaks_open': 0, 'leaks_open_kobo': 0, 'recovered_kobo': 0, 'unit': 'hour', 'buckets': <Object>[]})),
          '/v1/money/spending' => _ok({'labels': <Object>[], 'total_kobo': 0}),
          '/v1/money/entries' => _ok({
            'entries': <Object>[],
            'totals': {'count': 0, 'in_settled_kobo': 0, 'in_pending_kobo': 0, 'out_settled_kobo': 0, 'out_pending_kobo': 0, 'fees_kobo': 0, 'other_currencies': 0},
            'channels': ['iswallet/taskiem'],
          }),
          _ => null,
        };
      }
      sent.add((line: '${req.method} $p ${req.body}', headers: req.headers));
      if (answer != null) return answer(req);
      if (p.endsWith('/sale')) {
        final b = jsonDecode(req.body) as Map<String, dynamic>;
        if (b['sale_id'] != null) return _ok({'sale': _sale});
        return _ok({'explanation': {...saleExplanation(), 'amount_kobo': b['amount_kobo']}, 'sale': {'id': 'SL2', 'reference': 'S-9ZZ2'}}, 201);
      }
      return _ok({'ok': true});
    },
  );
  auth.me = Me.fromJson({...f.json('/v1/me'), 'permissions': permissions});
  return (auth: auth, sent: sent);
}

Future<({Auth auth, List<Sent> sent})> open(
  WidgetTester t,
  Widget Function(Auth a) home, {
  List<String> permissions = const ['invoice.read', 'invoice.manage', 'table.edit', 'school.manage', 'school.read'],
  http.Response Function(http.Request req)? answer,
  Map<String, dynamic> Function()? unmatched,
  Map<String, dynamic> Function()? transaction,
  double height = 3200,
}) async {
  await t.pumpWidget(const SizedBox());
  t.view.physicalSize = Size(390, height);
  t.view.devicePixelRatio = 1;
  addTearDown(t.view.reset);
  final s = signIn(permissions: permissions, answer: answer, unmatched: unmatched, transaction: transaction);
  await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: home(s.auth)));
  await settle(t);
  return s;
}

List<Sent> posts(List<Sent> sent) => [for (final s in sent) if (!s.line.startsWith('GET')) s];

Future<void> tapRow(WidgetTester t, String title) async {
  final f = find.text(title).last;
  await t.ensureVisible(f);
  await t.pump();
  await t.tap(f);
  await t.pump();
}

Finder field(String label) => find.descendant(of: find.bySemanticsLabel(RegExp('^$label')), matching: find.byType(EditableText));

/// Not for an invoice… on E3 (₦40,000 left), A sale with no invoice,
/// Record what was sold, two bags of Rice at ₦15,000.
Future<void> recordRice(WidgetTester t) async {
  await t.tap(find.bySemanticsLabel(RegExp('^Not for an invoice: ₦40,000')));
  await settle(t);
  await tapRow(t, 'A sale with no invoice');
  await tapRow(t, 'Record what was sold');
  await settle(t);
  await tapRow(t, 'Add what was sold');
  await settle(t);
  expect(find.text('Nylon bags'), findsNothing, reason: 'a material is not sold');
  await tapRow(t, 'Rice');
  await settle(t);
  await t.enterText(field('How many').first, '2');
  await t.enterText(field('Price each').first, '15,000');
  await t.pump();
}

void main() {
  setUpAll(loadFonts);
  setUp(() => matchClock = () => _now);

  test('the words: refusals, names, the sale, the claim', () {
    String refusal(String code) => explainRefusal(ApiError(409, {'error': 'x', 'code': code}));
    expect(refusal('stock_off'), startsWith('Stock is off for this business'));
    expect(refusal('key_used'), startsWith('That was sent before for other money.'));
    expect(refusal('sale_not_waiting'), startsWith('That sale was paid or matched meanwhile'));
    expect(refusal('not_free'), startsWith('This money cannot pay that sale'));
    expect(whoDid('U1', null), 'a member', reason: 'no name: the old words');
    expect(whoDid('U1', null, name: 'Ada Bursar'), 'Ada Bursar');
    expect(whoDid('U1', 'U1', name: 'Ada Bursar'), 'you');
    expect(whoDid('system:recognise', null), 'Taskiem');
    final x = MoneyExplanation.fromJson(saleExplanation(undone: true));
    expect(explanationLine(x), 'Sale S-9ZZ2: 2 bags Rice · Said by Ada Bursar, 11 Nov 2026, 10:00 · undone by Tunde, 11 Nov 2026, 10:30, the stock back');
    final sent = MoneyExplanation.fromJson({
      ...moneyInExplanation(reason: 'not_ours', whatItWas: 'Not ours', note: null),
      'sent_back': {'at': '2026-11-11T11:00:00Z', 'by': 'U4', 'by_name': 'Bisi'},
    });
    expect(explanationLine(sent), endsWith('sent back by Bisi 11 Nov 2026, 12:00'));
    expect(soldLine({'explanation': saleExplanation(), 'sale': {}}), '₦30,000 recorded as sale S-9ZZ2: 2 bags Rice. Undo it on the transaction’s page.');
    expect(offeredSaleLine(_sale), '2 bags Rice · recorded at 10:15');
    final c = claim();
    expect(claimLine(c), 'Chidi Okafor, JSS1/004 · JSS 1A · paid on Thu 3 Dec · ref GTB-551');
    expect(claimLine(c, student: false), 'paid on Thu 3 Dec · ref GTB-551');
    final e = (c['explained'] as List).first as Map<String, dynamic>;
    expect(explainedTitle(e), 'Maybe this: ₦30,000 on 3 Dec');
    expect(claimExplainedLine(e), 'Marked as Donation by Ada Bursar · Paystack (main) · TRF-12');
    expect(claimExplainedLine({...e, 'by_name': null}), startsWith('Marked as Donation by a member'));
  });

  testWidgets('Record it as a sale: the items, how many, the price; the amount follows; sent with a key', (t) async {
    final s = await open(t, (a) => InvoiceMatchPage(auth: a));
    await recordRice(t);
    expect(find.text('2 things · ₦30,000'), findsOneWidget, reason: 'the total from the lines');
    expect(find.text('The items come to ₦30,000 · ₦40,000 left'), findsOneWidget);
    FocusManager.instance.primaryFocus?.unfocus();
    await t.pump();
    await looks(t, 'money-in-sale');
    await t.tap(find.text('Record the sale'));
    await settle(t);
    final p = posts(s.sent).single;
    expect(p.line, 'POST /v1/money/entries/E3/sale {"lines":[{"item_id":"rice","quantity":2,"price_kobo":1500000}],"amount_kobo":3000000}');
    expect(p.headers['idempotency-key'] ?? p.headers['Idempotency-Key'], startsWith('sale-'));
    expect(find.text('₦30,000 recorded as sale S-9ZZ2: 2 bags Rice. The other ₦10,000 stays in To match. Undo it on the transaction’s page.'), findsOneWidget);
  });

  testWidgets('Record it as a sale: part of the money, a note; nothing added refused before sending', (t) async {
    final s = await open(t, (a) => InvoiceMatchPage(auth: a));
    await t.tap(find.bySemanticsLabel(RegExp('^Not for an invoice: ₦40,000')));
    await settle(t);
    await tapRow(t, 'A sale with no invoice');
    await tapRow(t, 'Record what was sold');
    await settle(t);
    await t.tap(find.text('Record the sale'));
    await t.pump();
    expect(find.text('Add what was sold.'), findsOneWidget);
    await tapRow(t, 'Add what was sold');
    await settle(t);
    await tapRow(t, 'Garri');
    await settle(t);
    expect(find.text('₦2,500'), findsNothing);
    await t.enterText(field('Amount'), '2,000');
    await t.enterText(field('Note'), 'Paid less, an old customer');
    await t.pump();
    await t.ensureVisible(find.text('Record the sale'));
    await t.tap(find.text('Record the sale'));
    await settle(t);
    expect(posts(s.sent).single.line, 'POST /v1/money/entries/E3/sale {"lines":[{"item_id":"garri","quantity":1,"price_kobo":250000}],"amount_kobo":200000,"note":"Paid less, an old customer"}');
  });

  testWidgets('Record it as a sale: Try again keeps the key after no answer, a new one after a refusal', (t) async {
    final answers = [_refused('busy', 503), _refused('too_many', 429), _refused('key_used'), _ok({'explanation': saleExplanation(), 'sale': {}}, 201)];
    final s = await open(t, (a) => InvoiceMatchPage(auth: a), answer: (_) => answers.removeAt(0));
    await recordRice(t);
    String key(Sent x) => x.headers['idempotency-key'] ?? x.headers['Idempotency-Key'] ?? '';
    await t.tap(find.text('Record the sale'));
    await settle(t);
    expect(find.text('Try again'), findsOneWidget);
    await t.tap(find.text('Try again'));
    await settle(t);
    expect(find.text('Try again'), findsOneWidget);
    await t.tap(find.text('Try again'));
    await settle(t);
    expect(find.text('That was sent before for other money. Try again: it goes as a new sale.'), findsOneWidget);
    expect(find.text('Record the sale'), findsOneWidget, reason: 'refused: no longer Try again');
    await t.tap(find.text('Record the sale'));
    await settle(t);
    final keys = [for (final x in posts(s.sent)) key(x)];
    expect(keys.length, 4);
    expect(keys[1], keys[0], reason: 'no answer (503): the same key');
    expect(keys[2], keys[0], reason: '429: the same key');
    expect(keys[3], isNot(keys[0]), reason: 'refused: a new key');
  });

  testWidgets('Record it as a sale: refusals in plain words; without table.edit only the reason', (t) async {
    await open(t, (a) => InvoiceMatchPage(auth: a), answer: (_) => _refused('stock_off'));
    await recordRice(t);
    await t.tap(find.text('Record the sale'));
    await settle(t);
    expect(find.text('Stock is off for this business, or no stock is kept yet. Say it was a sale without the items.'), findsOneWidget);

    final s = await open(t, (a) => InvoiceMatchPage(auth: a), permissions: const ['invoice.read', 'invoice.manage']);
    await t.tap(find.bySemanticsLabel(RegExp('^Not for an invoice: ₦40,000')));
    await settle(t);
    await tapRow(t, 'A sale with no invoice');
    expect(find.text('Record what was sold'), findsNothing);
    await t.tap(find.text('Save'));
    await settle(t);
    expect(posts(s.sent).single.line, 'POST /v1/money/entries/E3/explain {"reason":"sale"}');
  });

  testWidgets('To match offers a sale waiting for its money: This is it', (t) async {
    Map<String, dynamic> unmatched() {
      final u = moneyInUnmatched(sendBack: false);
      ((u['payments'] as List)[1] as Map<String, dynamic>)['offered_sale'] = _sale;
      return u;
    }

    final s = await open(t, (a) => InvoiceMatchPage(auth: a), unmatched: unmatched);
    // In the soft box under the payment (the review, 22 December 2026).
    final sale = find.textContaining('2 bags Rice · recorded at 10:15');
    expect(sale, findsOneWidget);
    await t.ensureVisible(sale);
    await t.pump();
    await looks(t, 'money-in-offered-sale');
    await t.tap(find.bySemanticsLabel('This is it: this money paid sale S-7QX4KD'));
    await settle(t);
    final p = posts(s.sent).single;
    expect(p.line, 'POST /v1/money/entries/E3/sale {"sale_id":"SL1"}');
    expect(p.headers['idempotency-key'] ?? p.headers['Idempotency-Key'], startsWith('sale-'));
    expect(find.text('₦40,000 matched to sale S-7QX4KD.'), findsOneWidget);

    await open(t, (a) => InvoiceMatchPage(auth: a), unmatched: unmatched, answer: (_) => _refused('sale_not_waiting'));
    await t.ensureVisible(find.bySemanticsLabel('This is it: this money paid sale S-7QX4KD'));
    await t.tap(find.bySemanticsLabel('This is it: this money paid sale S-7QX4KD'));
    await settle(t);
    expect(find.text('That sale was paid or matched meanwhile: it is not waiting for its money any more.'), findsOneWidget);

    await open(t, (a) => InvoiceMatchPage(auth: a), unmatched: unmatched, permissions: const ['invoice.read']);
    expect(find.textContaining('May be for sale S-7QX4KD', findRichText: true), findsOneWidget);
    expect(find.text('This is it'), findsNothing);
  });

  testWidgets('the transaction: What it was shows the sale and who said it; Undo says the stock comes back', (t) async {
    Map<String, dynamic> tx() => {...moneyInTransaction(), 'explanations': [saleExplanation(), {...moneyInExplanation(id: 'X0', reason: 'owner_money', whatItWas: "Owner's money", note: null, by: 'U2', undone: true), 'by_name': 'Bisi', 'undone_by_name': 'Tunde'}]};
    final s = await open(t, (a) => MoneyTransactionPage(auth: a, id: 'E3', now: () => _now), height: 1700, transaction: tx);
    expect(find.textContaining('Sale S-9ZZ2: 2 bags Rice · Said by Ada Bursar, 11 Nov 2026, 10:00'), findsOneWidget);
    expect(find.textContaining('Said by Bisi, 11 Nov 2026, 10:00 · undone by Tunde'), findsOneWidget);
    expect(find.textContaining('a member'), findsNothing);
    await looks(t, 'money-in-sale-transaction');
    await t.tap(find.bySemanticsLabel('Undo sale S-9ZZ2: the stock comes back'));
    await settle(t);
    expect(find.text('Undo sale S-9ZZ2?'), findsOneWidget);
    expect(find.textContaining('comes back into your stock'), findsOneWidget);
    await t.tap(find.text('Undo the sale').last);
    await settle(t);
    expect(posts(s.sent).single.line, 'POST /v1/money/explanations/X7/undo {}');
    expect(find.text('Undone: the money is back in To match and the stock is back.'), findsOneWidget);
    await t.pump(const Duration(seconds: 4));
  });

  testWidgets('a school’s claims in To match: the money someone explained, Undo, Dismiss', (t) async {
    final s = await open(t, (a) => InvoiceMatchPage(auth: a), unmatched: () => {...moneyInUnmatched(sendBack: false), 'claims': [claim()]});
    expect(find.text('Families say they paid'), findsOneWidget);
    expect(find.text('₦30,000 by transfer'), findsOneWidget);
    expect(find.text('Maybe this: ₦30,000 on 3 Dec'), findsOneWidget);
    expect(find.text('Marked as Donation by Ada Bursar · Paystack (main) · TRF-12'), findsOneWidget);
    expect(find.textContaining('on the web'), findsNothing);
    await t.ensureVisible(find.text('Families say they paid'));
    await t.pump();
    await looks(t, 'money-in-claims');
    await t.ensureVisible(find.bySemanticsLabel(RegExp('^Undo: Donation, ₦30,000')));
    await t.tap(find.bySemanticsLabel(RegExp('^Undo: Donation, ₦30,000')));
    await settle(t);
    expect(posts(s.sent).single.line, 'POST /v1/money/explanations/X8/undo {}');
    expect(find.text('₦30,000 is back in To match: match it to the student’s fees.'), findsOneWidget);
    await t.pump(const Duration(seconds: 4));

    await t.ensureVisible(find.bySemanticsLabel('Dismiss the claim of ₦30,000'));
    await t.tap(find.bySemanticsLabel('Dismiss the claim of ₦30,000'));
    await settle(t);
    await t.enterText(field('Why'), 'No such payment at GTBank');
    await t.pump();
    await t.tap(find.text('Dismiss it'));
    await settle(t);
    expect(posts(s.sent).last.line, 'POST /v1/schools/claims/C1/resolve {"reason":"No such payment at GTBank"}');
    expect(find.text('The claim of ₦30,000 is dismissed.'), findsOneWidget);
  });

  testWidgets('claims: Undo only with invoice.manage, Dismiss only with school.manage', (t) async {
    await open(t, (a) => InvoiceMatchPage(auth: a), permissions: const ['invoice.read', 'school.read'], unmatched: () => {...moneyInUnmatched(sendBack: false), 'claims': [claim()]});
    expect(find.text('Maybe this: ₦30,000 on 3 Dec'), findsOneWidget);
    expect(find.text('Undo'), findsNothing);
    expect(find.text('Dismiss'), findsNothing);
    await open(t, (a) => InvoiceMatchPage(auth: a), permissions: const ['invoice.read', 'invoice.manage'], unmatched: () => {...moneyInUnmatched(sendBack: false), 'claims': [claim()]});
    expect(find.text('Undo'), findsOneWidget);
    expect(find.text('Dismiss'), findsNothing);
  });

  testWidgets('Sales: Money in by kind opens every sale; the filters gain Sales', (t) async {
    final s = await open(t, (a) => MoneyPage(auth: a, now: () => _now));
    await t.ensureVisible(find.text('Sales'));
    await t.tap(find.text('Sales'));
    await settle(t);
    final gets = [for (final x in s.sent) if (x.line.startsWith('GET /v1/money/entries ')) x.line];
    expect(gets.last, 'GET /v1/money/entries movements=true&direction=in&from=2026-11-12&to=2026-11-12&sales=all');
    expect(find.bySemanticsLabel('Remove Sales'), findsOneWidget);

    await open(t, (a) => MoneyTransactionsPage(auth: a, now: () => _now), height: 1600);
    await t.tap(find.bySemanticsLabel('Filters: all transactions'));
    await t.pumpAndSettle();
    final only = find.descendant(of: find.byType(TxFilterSheet), matching: find.bySemanticsLabel('Sales only'));
    await t.ensureVisible(only);
    await t.tap(only);
    await t.pump();
    await t.tap(find.textContaining(RegExp(r'^Show .*transactions?$')));
    await settle(t);
    expect(find.bySemanticsLabel('Remove Sales'), findsOneWidget);
    final f = const TxFilter().copy(sales: 'all');
    expect(f.chipsAt(_now), [('sales', 'Sales')]);
    expect(f.queryAt(_now), {'sales': 'all'});
    expect(f.without('sales').sales, '');
  });

  testWidgets('at large text on a small phone: the sale form and the claims, nothing cut off', (t) async {
    final s = signIn(unmatched: () => {...moneyInUnmatched(sendBack: false), 'claims': [claim()]});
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
        await tapRow(t, 'A sale with no invoice');
        await tapRow(t, 'Record what was sold');
        await settle(t);
        await tapRow(t, 'Add what was sold');
        await settle(t);
        await tapRow(t, 'Rice');
        await settle(t);
      },
    );
    final x = signIn(transaction: () => {...moneyInTransaction(), 'explanations': [saleExplanation()]});
    await expectLargeText(t, TaskiemApp(mode: TkMode.light, home: MoneyTransactionPage(auth: x.auth, id: 'E3', now: () => _now)), drive: settle);
  });
}
