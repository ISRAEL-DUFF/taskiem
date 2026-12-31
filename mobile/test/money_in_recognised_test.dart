// Money in not for an invoice, phase 4 in the app (docs/spec/money-in-not-
// for-an-invoice.md, "As built: phase 4 (server)" and "(app)"): what
// Taskiem recognises a payment in To match as, with Yes (explained as
// recognised, a paired payout sent) and No (hidden, nothing sent); Always
// treat money from this payer as this, an owner's, and its refusal in
// plain words; Recognised by Taskiem on the transaction's page, the rule
// offered to stop after Undo; and Money that is not for an invoice in
// Money's settings: the switch, our accounts, payers' rules and the
// business's own words, each by permission.

import 'dart:convert';
import 'dart:ui' show Tristate;

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:taskiem/api/api.g.dart' show Me, MoneyExplanation;
import 'package:taskiem/api/transport.dart' show ApiError;
import 'package:taskiem/app/auth.dart';
import 'package:taskiem/chat/invoice_match.dart';
import 'package:taskiem/chat/money_in.dart';
import 'package:taskiem/chat/money_in_settings.dart';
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

http.Response _ok(Object b, [int status = 200]) => http.Response(jsonEncode(b), status, headers: {'content-type': 'application/json'});
http.Response _refused(String code, [int status = 409]) => _ok({'error': 'refused: $code', 'code': code}, status);

Future<void> settle(WidgetTester t) async {
  for (var i = 0; i < 6; i++) {
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 30)));
    await t.pump();
  }
  await t.pump(const Duration(milliseconds: 400));
}

/// To match: E3 recognised as the owner's money, E2 (could be owed) as
/// from our own account, paired with a payout.
Map<String, dynamic> recognisedUnmatched() {
  final u = moneyInUnmatched(sendBack: false);
  final p = (u['payments'] as List).cast<Map<String, dynamic>>();
  p[1]['recognised'] = {'reason': 'owner_money', 'what_it_was': "Owner's money", 'why': "From the owner's own wallet on You"};
  p[0]['recognised'] = {
    'reason': 'own_transfer',
    'note': 'GTBank',
    'what_it_was': 'From our own account: GTBank',
    'why': 'The same amount as the ₦25,000 sent to our own account on 9 Nov',
    'paired_payout': 'P5',
  };
  return u;
}

/// An explanation a payer's rule made, still marking money, paired with
/// nothing; and one recognised from our own account, paired with P5.
Map<String, dynamic> ruleExplanation({bool open = true}) => {
  ...moneyInExplanation(id: 'X5', reason: 'loan', whatItWas: 'A loan: From Mama Bisi', note: 'From Mama Bisi', by: 'system:rule'),
  'how': 'rule',
  'by_name': 'Taskiem',
  'why': 'You said to always treat money from this payer as a loan',
  'rule_id': 'R1',
  'rule_open': open,
};

Map<String, dynamic> pairedExplanation() => {
  ...moneyInExplanation(id: 'X6', reason: 'own_transfer', whatItWas: 'From our own account', note: null, by: 'system:recognised', amount: 2000000),
  'how': 'recognised',
  'by_name': 'Taskiem',
  'why': 'The same amount as the ₦20,000 sent to our own account on 5 Nov',
  'paired_payout': 'P5',
};

Map<String, dynamic> rule({String id = 'R1', bool stopped = false}) => {
  'id': id,
  'reason': 'loan',
  'note': 'From Mama Bisi',
  'what_it_was': 'A loan: From Mama Bisi',
  'by': 'account',
  'payer': 'M•••',
  'payer_account': '••4445',
  'times': 3,
  'created_by': 'U1',
  'created_by_name': 'Ada',
  'created_at': '2026-11-05T10:00:00Z',
  if (stopped) 'stopped_at': '2026-11-08T10:00:00Z',
  if (stopped) 'stopped_by': 'U2',
  if (stopped) 'stopped_by_name': 'Bisi',
};

/// The settings page's stand-in state.
class Book {
  bool recognise = true;
  final accounts = <Map<String, dynamic>>[
    {'id': 'A1', 'name': 'ADA FOODS LTD', 'title': 'GTBank main', 'bank_name': 'GTBank', 'account': '••6789', 'ours': true, 'marked_by': 'U1', 'marked_by_name': 'Ada', 'marked_at': '2026-11-01T10:00:00Z'},
    {'id': 'A2', 'name': 'Ada Obi', 'title': 'Access savings', 'bank_name': 'Access Bank', 'account': '••1234', 'ours': false},
  ];
  final rules = [rule(), rule(id: 'R0', stopped: true)];
  final words = <Map<String, dynamic>>[
    {'words': 'POS settlement', 'uses': 6, 'last_used_at': '2026-11-11T10:00:00Z', 'hidden': false},
    {'words': 'Money back from a supplier', 'uses': 1, 'last_used_at': '2026-11-02T10:00:00Z', 'hidden': true},
  ];
}

typedef Sent = ({String line, Map<String, String> headers});

({Auth auth, List<Sent> sent}) signIn({
  List<String> permissions = const ['invoice.read', 'invoice.manage', 'saved.manage'],
  bool owner = true,
  http.Response Function(http.Request req)? answer,
  Map<String, dynamic> Function()? unmatched,
  Map<String, dynamic> Function()? transaction,
  Book? book,
}) {
  final f = Fixture('chats');
  final sent = <Sent>[];
  final b = book ?? Book();
  final auth = f.auth(
    also: (req) async {
      final p = req.url.path;
      if (req.method == 'GET') {
        sent.add((line: 'GET $p ${req.url.query}', headers: req.headers));
        return switch (p) {
          '/v1/money/suggestions' => _ok({'suggestions': <Object>[]}),
          '/v1/money/unmatched' => _ok(unmatched?.call() ?? recognisedUnmatched()),
          '/v1/invoices' => _ok({'invoices': <Object>[]}),
          '/v1/money/reasons' => _ok(moneyInReasons),
          '/v1/money/entries/E3' => _ok(transaction?.call() ?? moneyInTransaction(explained: false)),
          '/v1/money/entries/P5' => _ok({
            'revealed': false,
            'entry': {
              'id': 'P5', 'movement': 'P5', 'kind': 'payout', 'direction': 'out', 'amount_kobo': 2000000, 'status': 'settled', 'statuses': 1, 'channel': 'iswallet/taskiem', 'reference': 'PO-5',
              'when': '2026-11-05T09:30:00Z', 'recorded_at': '2026-11-05T09:30:02Z', 'source': 'event', 'to_match': false, 'history': <Object>[], 'counts': <Object>[],
            },
            'explanations': <Object>[],
          }),
          '/v1/money/settings' => _ok({'recognise': b.recognise}),
          '/v1/money/own-accounts' => _ok({'withdrawal': {'bank_name': 'Moniepoint', 'account': '••3334'}, 'accounts': b.accounts}),
          '/v1/money/in-rules' => _ok({'rules': [for (final r in b.rules) if (req.url.queryParameters['stopped'] == 'true' || r['stopped_at'] == null) r], 'revealed': false}),
          '/v1/money/words' => _ok({'words': b.words}),
          _ => null,
        };
      }
      sent.add((line: '${req.method} $p ${req.body}', headers: req.headers));
      if (answer != null) return answer(req);
      final body = req.body.isEmpty ? const <String, dynamic>{} : jsonDecode(req.body) as Map<String, dynamic>;
      switch ('${req.method} $p') {
        case 'PUT /v1/money/settings':
          b.recognise = body['recognise'] as bool;
          return _ok({'recognise': b.recognise});
        case 'PUT /v1/money/words':
          return _ok({...b.words.firstWhere((w) => w['words'] == body['words']), 'hidden': body['hidden']});
        case 'DELETE /v1/money/in-rules/R1':
          final r = b.rules.firstWhere((r) => r['id'] == 'R1');
          r['stopped_at'] = '2026-11-12T12:00:00Z';
          r['stopped_by_name'] = 'Ada';
          return _ok(r);
      }
      if (req.method == 'PUT' && p.startsWith('/v1/money/own-accounts/')) {
        final a = b.accounts.firstWhere((a) => a['id'] == p.split('/').last);
        a['ours'] = body['ours'];
        return _ok(a);
      }
      if (p.endsWith('/explain')) {
        final x = moneyInExplanation(reason: body['reason'] as String, whatItWas: body['reason'] == 'owner_money' ? "Owner's money" : 'A loan: From Mama Bisi');
        return _ok({...x, if (body['always'] == true) 'rule': rule(id: 'R9')}, 201);
      }
      return _ok({'ok': true});
    },
  );
  auth.me = Me.fromJson({...f.json('/v1/me'), 'permissions': permissions, 'roles': owner ? ['owner'] : ['manager']});
  return (auth: auth, sent: sent);
}

Future<({Auth auth, List<Sent> sent})> open(
  WidgetTester t,
  Widget Function(Auth a) home, {
  List<String> permissions = const ['invoice.read', 'invoice.manage', 'saved.manage'],
  bool owner = true,
  http.Response Function(http.Request req)? answer,
  Map<String, dynamic> Function()? unmatched,
  Map<String, dynamic> Function()? transaction,
  Book? book,
  double height = 2400,
}) async {
  await t.pumpWidget(const SizedBox());
  t.view.physicalSize = Size(390, height);
  t.view.devicePixelRatio = 1;
  addTearDown(t.view.reset);
  final s = signIn(permissions: permissions, owner: owner, answer: answer, unmatched: unmatched, transaction: transaction, book: book);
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

Future<void> tapLabel(WidgetTester t, Pattern label) async {
  final f = find.bySemanticsLabel(label);
  await t.ensureVisible(f.last);
  await t.pump();
  await t.tap(f.last);
  await settle(t);
}

void main() {
  setUpAll(loadFonts);
  setUp(() => matchClock = () => _now);

  test('the words: refusals, recognised, rules', () {
    String refusal(String code) => explainRefusal(ApiError(409, {'error': 'x', 'code': code}));
    expect(refusal('no_payer'), 'Taskiem was not told who paid this, so it cannot know their money next time.');
    expect(refusal('paired'), startsWith('That payout is already paired'));
    expect(refusal('stopped'), startsWith('That rule was stopped already'));
    final x = MoneyExplanation.fromJson(ruleExplanation());
    expect(whoSaid(x), 'Recognised by Taskiem');
    expect(explanationLine(x), 'From Mama Bisi · You said to always treat money from this payer as a loan · Recognised by Taskiem, 11 Nov 2026, 10:00');
    expect(whoSaid(MoneyExplanation.fromJson(pairedExplanation())), 'Recognised by Taskiem');
    final r = recognisedFrom(((recognisedUnmatched()['payments'] as List).first as Map)['recognised']);
    expect(r?.whatItWas, 'From our own account: GTBank');
    expect(r?.pairedPayout, 'P5');
    expect(recognisedFrom(null), isNull);
    expect(explainedLine({...moneyInExplanation(), 'rule': rule()}), '₦40,000 marked as A loan: From Mama Bisi. Their next money will be marked so too. Undo it on the transaction’s page.');
    expect(ruleTitle(rule()), 'M••• (••4445): A loan: From Mama Bisi');
    expect(ruleLine(rule()), 'Marked 3 payments · by their account · made by Ada, 5 Nov 2026');
    expect(ruleLine({...rule(stopped: true), 'by': 'name', 'times': 1}), 'Marked 1 payment · by their name · made by Ada, 5 Nov 2026 · stopped by Bisi, 8 Nov 2026');
    expect(wordUses(1), 'Said once');
  });

  testWidgets('To match: what Taskiem recognises at the top of the card; Yes explains it, a paired payout sent', (t) async {
    final s = await open(t, (a) => InvoiceMatchPage(auth: a));
    expect(find.textContaining('Looks like'), findsNWidgets(2));
    expect(find.text('Looks like Owner’s money'), findsOneWidget);
    expect(find.text('From the owner’s own wallet on You'), findsOneWidget);
    expect(find.text('The same amount as the ₦25,000 sent to our own account on 9 Nov'), findsOneWidget);
    await looks(t, 'money-in-recognised');
    await tapLabel(t, 'Yes, it was From our own account: GTBank');
    expect(posts(s.sent).single.line, 'POST /v1/money/entries/E2/explain {"reason":"own_transfer","note":"GTBank","payout":"P5"}');
    await tapLabel(t, 'Yes, it was Owner’s money');
    expect(posts(s.sent).last.line, 'POST /v1/money/entries/E3/explain {"reason":"owner_money"}');
    expect(find.text('₦40,000 marked as Owner’s money. Undo it on the transaction’s page.'), findsOneWidget);
  });

  testWidgets('To match: No hides it for this view and sends nothing; refused in plain words; a reader has no Yes', (t) async {
    final s = await open(t, (a) => InvoiceMatchPage(auth: a), answer: (_) => _refused('paired'));
    await tapLabel(t, 'No, it was not Owner’s money');
    expect(find.text('From the owner’s own wallet on You'), findsNothing);
    expect(find.textContaining('Looks like'), findsOneWidget);
    expect(posts(s.sent), isEmpty);
    await settle(t);
    await t.pump(const Duration(seconds: 31));
    await settle(t);
    expect(find.text('From the owner’s own wallet on You'), findsNothing, reason: 'still hidden after To match is read again');
    await tapLabel(t, 'Yes, it was From our own account: GTBank');
    expect(find.text('That payout is already paired with other money from our own account.'), findsOneWidget);

    await open(t, (a) => InvoiceMatchPage(auth: a), permissions: const ['invoice.read']);
    expect(find.text('From the owner’s own wallet on You'), findsOneWidget);
    expect(find.text('Yes'), findsNothing);
    expect(find.text('No'), findsNothing);
  });

  testWidgets('Not for an invoice: an owner may tick Always; it is sent, and the rule said', (t) async {
    final s = await open(t, (a) => InvoiceMatchPage(auth: a));
    await tapLabel(t, RegExp('^Not for an invoice: ₦40,000'));
    expect(find.text('Always treat money from this payer as this'), findsNothing, reason: 'nothing said yet');
    await tapRow(t, 'A loan');
    await tapRow(t, 'Always treat money from this payer as this');
    FocusManager.instance.primaryFocus?.unfocus();
    await t.pump();
    await looks(t, 'money-in-always');
    await t.tap(find.text('Save'));
    await settle(t);
    expect(posts(s.sent).single.line, 'POST /v1/money/entries/E3/explain {"reason":"loan","always":true}');
    expect(find.text('₦40,000 marked as A loan: From Mama Bisi. Their next money will be marked so too. Undo it on the transaction’s page.'), findsOneWidget);
  });

  testWidgets('Always: refused with no payer in plain words; not offered to staff, nor for cash', (t) async {
    await open(t, (a) => InvoiceMatchPage(auth: a), answer: (_) => _refused('no_payer'));
    await tapLabel(t, RegExp('^Not for an invoice: ₦40,000'));
    await tapRow(t, 'A loan');
    await tapRow(t, 'Always treat money from this payer as this');
    await t.tap(find.text('Save'));
    await settle(t);
    expect(find.text('Taskiem was not told who paid this, so it cannot know their money next time.'), findsOneWidget);
    expect(find.text('Save'), findsOneWidget, reason: 'the sheet stays open');

    final s = await open(t, (a) => InvoiceMatchPage(auth: a), owner: false);
    await tapLabel(t, RegExp('^Not for an invoice: ₦40,000'));
    await tapRow(t, 'A loan');
    expect(find.text('Always treat money from this payer as this'), findsNothing);
    await t.tap(find.text('Save'));
    await settle(t);
    expect(posts(s.sent).single.line, 'POST /v1/money/entries/E3/explain {"reason":"loan"}');

    Map<String, dynamic> cash() {
      final u = moneyInUnmatched(sendBack: false);
      final p = (u['payments'] as List)[1] as Map<String, dynamic>;
      p['kind'] = 'cash';
      p['channel'] = 'cash';
      return u;
    }

    await open(t, (a) => InvoiceMatchPage(auth: a), unmatched: cash);
    await tapLabel(t, RegExp('^Not for an invoice: ₦40,000'));
    await tapRow(t, 'A loan');
    expect(find.text('Always treat money from this payer as this'), findsNothing, reason: 'cash names no payer');
  });

  testWidgets('the transaction: Recognised by Taskiem with why; Undo of a rule’s mark offers to stop the rule', (t) async {
    Map<String, dynamic> tx() => {...moneyInTransaction(), 'explanations': [ruleExplanation()]};
    final s = await open(t, (a) => MoneyTransactionPage(auth: a, id: 'E3', now: () => _now), height: 1700, transaction: tx);
    expect(find.textContaining('You said to always treat money from this payer as a loan · Recognised by Taskiem, 11 Nov 2026, 10:00'), findsOneWidget);
    await looks(t, 'money-in-recognised-transaction');
    await tapLabel(t, 'Undo: A loan: From Mama Bisi');
    expect(find.text('Stop treating money from this payer this way?'), findsOneWidget);
    await t.tap(find.text('Stop the rule'));
    await settle(t);
    expect(posts(s.sent).map((x) => x.line), ['POST /v1/money/explanations/X5/undo {}', 'DELETE /v1/money/in-rules/R1 ']);
    expect(find.text('Stopped: Taskiem no longer marks this payer’s money.'), findsOneWidget);
    await t.pump(const Duration(seconds: 4));

    // Kept: nothing more is sent.
    final k = await open(t, (a) => MoneyTransactionPage(auth: a, id: 'E3', now: () => _now), height: 1700, transaction: tx);
    await tapLabel(t, 'Undo: A loan: From Mama Bisi');
    await t.tap(find.text('Keep it'));
    await settle(t);
    expect(posts(k.sent).map((x) => x.line), ['POST /v1/money/explanations/X5/undo {}']);
    await t.pump(const Duration(seconds: 4));

    // Not an owner, or the rule stopped already: not asked.
    for (final (owner, open_) in [(false, true), (true, false)]) {
      await open(t, (a) => MoneyTransactionPage(auth: a, id: 'E3', now: () => _now), height: 1700, owner: owner, transaction: () => {...moneyInTransaction(), 'explanations': [ruleExplanation(open: open_)]});
      await tapLabel(t, 'Undo: A loan: From Mama Bisi');
      expect(find.text('Stop treating money from this payer this way?'), findsNothing);
      await t.pump(const Duration(seconds: 4));
    }
  });

  testWidgets('the transaction: money from our own account shows the payout it was paired with', (t) async {
    final s = await open(t, (a) => MoneyTransactionPage(auth: a, id: 'E3', now: () => _now), height: 1700, transaction: () => {...moneyInTransaction(), 'explanations': [pairedExplanation()]});
    expect(find.textContaining('The same amount as the ₦20,000 sent to our own account on 5 Nov · Recognised by Taskiem'), findsOneWidget);
    await tapLabel(t, 'Open the payout this money came from');
    expect(s.sent.map((x) => x.line), contains('GET /v1/money/entries/P5 '));
    expect(find.textContaining('PO-5'), findsWidgets);
  });

  testWidgets('the transaction: Always offered where the payment names its payer', (t) async {
    final s = await open(t, (a) => MoneyTransactionPage(auth: a, id: 'E3', now: () => _now), height: 1700);
    await tapLabel(t, 'Not for an invoice: say what it was');
    await tapRow(t, 'A loan');
    expect(find.text('Always treat money from this payer as this'), findsOneWidget);
    await open(t, (a) => MoneyTransactionPage(auth: a, id: 'E3', now: () => _now), height: 1700, transaction: () => {...moneyInTransaction(explained: false), 'payer': null});
    await tapLabel(t, 'Not for an invoice: say what it was');
    await tapRow(t, 'A loan');
    expect(find.text('Always treat money from this payer as this'), findsNothing);
    expect(s.sent, isNotEmpty);
  });

  testWidgets('settings: reached from Money; the switch, our accounts, rules and words', (t) async {
    final book = Book();
    final s = await open(t, (a) => MoneyPage(auth: a, now: () => _now), book: book, height: 3600);
    await tapRow(t, 'Money that is not for an invoice');
    await settle(t);
    expect(find.text('Recognise my own money'), findsOneWidget);
    expect(find.text('Moniepoint ••3334'), findsOneWidget);
    expect(find.text('Where you withdraw to'), findsOneWidget);
    expect(find.text('Always ours'), findsOneWidget);
    expect(find.text('GTBank main'), findsOneWidget);
    expect(find.text('GTBank ••6789 · marked by Ada'), findsOneWidget);
    expect(find.text('M••• ••4445'), findsOneWidget);
    expect(find.textContaining('A loan: From Mama Bisi'), findsOneWidget);
    expect(find.textContaining('Marked 3 payments · by their account · made by Ada, 5 Nov 2026'), findsOneWidget);
    expect(find.text('Said once · not a quick choice'), findsOneWidget);
    expect(find.textContaining('stopped by Bisi'), findsNothing, reason: 'stopped rules under the toggle');
    await looks(t, 'money-in-settings');

    await tapLabel(t, 'Recognise my own money');
    expect(posts(s.sent).last.line, 'PUT /v1/money/settings {"recognise":false}');
    expect(find.text('Off: nothing is marked or suggested'), findsOneWidget);
    await t.pump(const Duration(seconds: 4));

    await tapLabel(t, 'This is our account: Access savings');
    expect(posts(s.sent).last.line, 'PUT /v1/money/own-accounts/A2 {"ours":true}');
    expect(book.accounts[1]['ours'], true);
    await t.pump(const Duration(seconds: 4));

    await tapLabel(t, 'Show Money back from a supplier as a quick choice');
    expect(posts(s.sent).last.line, 'PUT /v1/money/words {"words":"Money back from a supplier","hidden":false}');
    await tapLabel(t, 'Show POS settlement as a quick choice');
    expect(posts(s.sent).last.line, 'PUT /v1/money/words {"words":"POS settlement","hidden":true}');
    expect(find.text('Said 6 times · not a quick choice'), findsOneWidget);
    await t.pump(const Duration(seconds: 4));

    await tapLabel(t, 'Stop treating M•••’s money this way');
    await t.tap(find.text('Stop the rule'));
    await settle(t);
    expect(posts(s.sent).last.line, 'DELETE /v1/money/in-rules/R1 ');
    expect(find.text('None yet'), findsOneWidget, reason: 'the stopped rule left the list');
    await t.pump(const Duration(seconds: 4));

    await tapLabel(t, 'Show stopped rules');
    expect(s.sent.where((x) => x.line.startsWith('GET /v1/money/in-rules')).last.line, 'GET /v1/money/in-rules stopped=true');
    expect(find.text('Stopped'), findsNWidgets(2));
    expect(find.textContaining('stopped by Bisi, 8 Nov 2026'), findsOneWidget);
    expect(find.bySemanticsLabel(RegExp('^Stop treating')), findsNothing);
    await looks(t, 'money-in-settings-stopped');
  });

  testWidgets('settings: refused in plain words; staff see and hide words; a reader only sees', (t) async {
    await open(t, (a) => MoneyInSettingsPage(auth: a), answer: (_) => _refused('stopped'));
    // A finger over the word reaches it too.
    await t.ensureVisible(find.text('Stop'));
    await t.pump();
    await t.tapAt(t.getRect(find.text('Stop')).topCenter - const Offset(0, 12));
    await settle(t);
    await t.tap(find.text('Stop the rule'));
    await settle(t);
    expect(find.text('That rule was stopped already: Taskiem no longer marks this payer’s money.'), findsOneWidget);
    await t.pump(const Duration(seconds: 4));

    bool on(WidgetTester t, String label) {
      final n = t.getSemantics(find.bySemanticsLabel(label));
      return n.getSemanticsData().flagsCollection.isEnabled == Tristate.isTrue;
    }

    final s = await open(t, (a) => MoneyInSettingsPage(auth: a), owner: false);
    expect(find.text('Only an owner changes what Taskiem recognises.'), findsOneWidget);
    await looks(t, 'money-in-settings-staff');
    expect(on(t, 'Recognise my own money'), isFalse);
    expect(on(t, 'This is our account: Access savings'), isFalse);
    expect(find.bySemanticsLabel(RegExp('^Stop treating')), findsNothing);
    expect(on(t, 'Show POS settlement as a quick choice'), isTrue);
    await tapLabel(t, 'Show POS settlement as a quick choice');
    expect(posts(s.sent).single.line, 'PUT /v1/money/words {"words":"POS settlement","hidden":true}');
    await t.pump(const Duration(seconds: 4));

    await open(t, (a) => MoneyInSettingsPage(auth: a), owner: false, permissions: const ['invoice.read']);
    expect(on(t, 'Show POS settlement as a quick choice'), isFalse);
    expect(find.text('Save another bank account'), findsNothing);
  });

  testWidgets('at large text on a small phone: the recognised card, Always and the settings, nothing cut off', (t) async {
    final s = signIn();
    await expectLargeText(t, TaskiemApp(mode: TkMode.light, home: InvoiceMatchPage(auth: s.auth)), drive: settle);
    await expectLargeText(
      t,
      TaskiemApp(mode: TkMode.dark, home: InvoiceMatchPage(auth: s.auth)),
      drive: (t) async {
        await settle(t);
        await tapLabel(t, RegExp('^Not for an invoice: ₦40,000'));
        await tapRow(t, 'A loan');
        await settle(t);
        await t.scrollUntilVisible(find.text('Always treat money from this payer as this'), 200, scrollable: find.ancestor(of: find.text('A loan').last, matching: find.byType(Scrollable)).first);
        await tapRow(t, 'Always treat money from this payer as this');
      },
    );
    await expectLargeText(t, TaskiemApp(mode: TkMode.light, home: MoneyInSettingsPage(auth: s.auth)), drive: settle);
    final x = signIn(transaction: () => {...moneyInTransaction(), 'explanations': [ruleExplanation(), pairedExplanation()]});
    await expectLargeText(t, TaskiemApp(mode: TkMode.light, home: MoneyTransactionPage(auth: x.auth, id: 'E3', now: () => _now)), drive: settle);
  });
}
