// The Wallet (docs/spec/transactions-page.md, "The wallet"): the balance
// on its card with an eye that hides it on this phone, the wallet's own
// number with Copy and Share, Add money, Send (for those who may pay),
// Money and Statement; the last transactions with See all; with no
// wallet, the offer of one; a balance that could not be read said so.

import 'dart:async';
import 'dart:convert';
import 'dart:io' show File;

import 'package:flutter/services.dart' show SystemChannels;
import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:taskiem/api/api.g.dart' show Me, ReceiveMoney;
import 'package:taskiem/app/auth.dart';
import 'package:taskiem/chat/pin_pad.dart' show PinPadSheet;
import 'package:taskiem/chat/withdraw.dart';
import 'package:taskiem/chat/chat_link_page.dart' show shareWords;
import 'package:taskiem/chat/money_page.dart' show MoneyPage;
import 'package:taskiem/chat/transactions_page.dart' show TxExportSheet;
import 'package:taskiem/chat/wallet_page.dart';
import 'package:taskiem/kit/balance.dart' show tkHiddenAmount, tkSpacedNumber;
import 'package:taskiem/main.dart';
import 'package:taskiem/theme/theme.dart';

import 'guidelines.dart';
import 'looks.dart';
import 'support.dart';

final _now = DateTime.utc(2026, 11, 25, 9);

const _receive = {
  'available': true,
  'plan': true,
  'on': true,
  'default_owner_type': 'client_end_business',
  'two_approvers_above_kobo': 0,
  'account': {'account_number': '9900000001', 'bank_name': 'Wema Bank', 'account_name': 'Ada’s Kitchen'},
  'withdraw_to': {'bank_code': '058', 'bank_name': 'GTBank', 'account_number': '0123456789', 'account_name': 'Ada Obi'},
  'sweep': {'mode': 'weekly', 'day': 'friday', 'time': '18:00', 'above_kobo': 0, 'keep_kobo': 0, 'fee_allowance_kobo': 0, 'minimum_kobo': 0},
};

final _rows = [
  {'id': 'E1', 'movement': 'E1', 'kind': 'account_credit', 'direction': 'in', 'amount_kobo': 18000000, 'status': 'settled', 'channel': 'iswallet/taskiem', 'reference': 'T998877', 'when': '2026-11-25T08:00:00Z', 'vendor': 'Kemi Stores', 'to_match': false, 'statuses': 1},
  {'id': 'E2', 'movement': 'E2', 'kind': 'payout', 'direction': 'out', 'amount_kobo': 4500000, 'status': 'pending', 'channel': 'iswallet/taskiem', 'reference': 'PAY-77', 'when': '2026-11-24T08:00:00Z', 'description': 'Chidi Okafor', 'to_match': false, 'statuses': 1},
];

void main() {
  setUpAll(loadFonts);
  setUp(forgetWalletHidden);

  Future<void> settle(WidgetTester t) async {
    for (var i = 0; i < 6; i++) {
      await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 30)));
      await t.pump();
    }
    await t.pumpAndSettle();
  }

  Auth signIn(List<String> sent, {bool wallet = true, bool balance = true, bool owner = false, Future<http.Response?> Function(http.Request req)? write}) {
    final f = Fixture('chats');
    http.Response ok(Object b, [int status = 200]) => http.Response(jsonEncode(b), status, headers: {'content-type': 'application/json'});
    final a = f.auth(
      also: (req) async {
        if (req.method != 'GET') return write?.call(req);
        sent.add('GET ${req.url.path} ${req.url.query}');
        return switch (req.url.path) {
          '/v1/settings/receive-money' => ok(wallet ? _receive : {'available': true, 'plan': true, 'on': false, 'default_owner_type': 'client_end_business', 'two_approvers_above_kobo': 0}),
          '/v1/receive-money/balance' => balance ? ok({'available_kobo': 12534050, 'ledger_kobo': 12984050, 'currency': 'NGN', 'at': '2026-11-25T08:58:00Z'}) : ok({'error': 'the wallet did not answer'}, 502),
          '/v1/saved/provider' => ok({
            'owner': true,
            'wallet': {'available': true, 'plan': true},
            'providers': [
              {'id': 'paystack', 'name': 'Paystack'},
            ],
          }),
          '/v1/money/entries' => ok({
            'entries': wallet ? _rows : [],
            'totals': {'count': 2, 'in_settled_kobo': 18000000, 'in_pending_kobo': 0, 'out_settled_kobo': 0, 'out_pending_kobo': 4500000, 'fees_kobo': 0, 'other_currencies': 0},
            'channels': ['iswallet/taskiem'],
          }),
          _ => null,
        };
      },
    );
    if (owner) {
      // An owner who may start withdrawals.
      final j = jsonDecode(File('${f.dir}/${f.answers['/v1/me']!['file']}').readAsStringSync()) as Map<String, dynamic>;
      a.me = Me.fromJson({
        ...j,
        'roles': ['owner'],
        'permissions': [...(j['permissions'] as List), 'run.start', 'money.pay'],
      });
    }
    return a;
  }

  Future<(List<String>, Auth)> open(WidgetTester t, {bool wallet = true, bool balance = true, double height = 1400}) async {
    await t.pumpWidget(const SizedBox());
    t.view.physicalSize = Size(390, height);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
    final sent = <String>[];
    final auth = signIn(sent, wallet: wallet, balance: balance);
    // As the bottom bar's tab shows it.
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: WalletPage(auth: auth, now: () => _now, tab: true)));
    await settle(t);
    return (sent, auth);
  }

  test('the account in words to share, the number spaced', () {
    expect(accountWords((bank: 'Wema Bank', number: '9900000001', name: 'Ada’s Kitchen')), 'Bank: Wema Bank\nAccount number: 9900000001\nName: Ada’s Kitchen');
    expect(tkSpacedNumber('9900000001'), '9900 000 001');
    expect(tkSpacedNumber('12345'), '12345');
  });

  testWidgets('the wallet: its balance, number, actions and the last transactions', (t) async {
    String? copied;
    t.binding.defaultBinaryMessenger.setMockMethodCallHandler(SystemChannels.platform, (call) async {
      if (call.method == 'Clipboard.setData') copied = (call.arguments as Map)['text'] as String;
      return null;
    });
    final words = <String>[];
    final was = shareWords;
    shareWords = (w) async => words.add(w);
    addTearDown(() => shareWords = was);
    final (sent, _) = await open(t);
    expect(find.bySemanticsLabel(RegExp('Available balance ₦125,340.50')), findsOneWidget);
    expect(find.text('Ledger ₦129,840.50 · Updated 09:58'), findsOneWidget);
    expect(find.text('9900 000 001'), findsOneWidget);
    expect(find.text('Wema Bank · Ada’s Kitchen'), findsOneWidget);
    expect(sent, contains('GET /v1/money/entries limit=8&movements=true&channel=iswallet%2Ftaskiem'), reason: 'the wallet’s own transactions');
    expect(find.text('Kemi Stores'), findsOneWidget);
    expect(find.text('+₦180,000'), findsOneWidget);
    // Set on the phone now (the founder, 2 December 2026): no "on the web".
    expect(find.text('Ada Obi · GTBank ••6789'), findsOneWidget);
    expect(find.text('Every Friday at 18:00'), findsOneWidget);
    expect(find.textContaining('on the web'), findsNothing);
    expect(find.text('Withdraw'), findsOneWidget, reason: 'Withdraw on the card');
    expect(find.bySemanticsLabel('Send money: only for those who may pay people'), findsOneWidget, reason: 'the fixture’s person may not pay people');
    expect(find.bySemanticsLabel('Airtime, data and bills: only for those who may pay people'), findsOneWidget, reason: 'Bills beside Send, as Send');
    await looks(t, 'wallet');

    await t.tap(find.bySemanticsLabel('Copy the account number'));
    await t.pump();
    expect(copied, '9900000001');
    await t.pump(const Duration(seconds: 4));
    await t.tap(find.bySemanticsLabel('Share the account details'));
    await t.pump();
    expect(words.single, 'Bank: Wema Bank\nAccount number: 9900000001\nName: Ada’s Kitchen');

    // Add money: the number to transfer to.
    await t.tap(find.bySemanticsLabel('Add money: your account number'));
    await t.pumpAndSettle();
    expect(find.text('Transfer to it from any bank'), findsOneWidget);
    expect(find.bySemanticsLabel('Copy the account number'), findsWidgets);
    await looks(t, 'add-money');
    await t.tap(find.text('Share details'));
    await t.pump();
    expect(words.length, 2);
    await t.tap(find.bySemanticsLabel('Close'));
    await t.pumpAndSettle();

    // Statement: the export, of the wallet, this month (the page's row:
    // Withdraw has the card's place).
    await t.ensureVisible(find.text('Statement'));
    await t.tap(find.text('Statement'));
    await t.pumpAndSettle();
    expect(find.byType(TxExportSheet), findsOneWidget);
    expect(find.text('Taskiem wallet'), findsWidgets);
    await t.tap(find.bySemanticsLabel('Close'));
    await t.pumpAndSettle();

    // Transactions: the list, of the wallet, from See all.
    expect(find.bySemanticsLabel('Transactions'), findsNothing, reason: 'Money in its place on the card');
    await t.tap(find.bySemanticsLabel('See all transactions'));
    await settle(t);
    expect(sent.last, 'GET /v1/money/entries movements=true&channel=iswallet%2Ftaskiem');
    expect(find.bySemanticsLabel('Remove Taskiem wallet'), findsOneWidget);
    await t.tap(find.bySemanticsLabel('Back to Wallet').last);
    await settle(t);

    // Money: pushed over the Wallet, Back to Wallet.
    await t.tap(find.bySemanticsLabel('Money: money in and out, invoices, bills'));
    await settle(t);
    expect(find.byType(MoneyPage), findsOneWidget);
    expect(find.text('Bank statement'), findsOneWidget, reason: 'Money’s Go to');
    await t.tap(find.bySemanticsLabel('Back to Wallet').last);
    await settle(t);
    expect(find.byType(MoneyPage), findsNothing);
  });

  testWidgets('Withdraw on the phone: to the saved account, the PIN on its sheet, then waiting for the OK; the account and automatic transfers', (t) async {
    await t.pumpWidget(const SizedBox());
    t.view.physicalSize = const Size(390, 900);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
    final sent = <String>[];
    final bodies = <String, List<Map<String, dynamic>>>{};
    http.Response ok(Object b, [int status = 200]) => http.Response(jsonEncode(b), status, headers: {'content-type': 'application/json'});
    final auth = signIn(
      sent,
      owner: true,
      write: (req) async {
        final b = req.body.isEmpty ? <String, dynamic>{} : jsonDecode(req.body) as Map<String, dynamic>;
        (bodies['${req.method} ${req.url.path}'] ??= []).add(b);
        return switch ('${req.method} ${req.url.path}') {
          'POST /v1/receive-money/withdraw' =>
            b['pin'] == '4829'
                ? ok({'run_id': 'r1', 'workflow_id': 'w1', 'request_id': 'k', 'created': true}, 201)
                : ok({'error': 'That PIN is not right. 4 tries left.', 'code': 'pin_wrong'}, 403),
          'PUT /v1/settings/receive-money/sweep' => ok({
            ..._receive,
            'sweep': {'mode': 'above', 'above_kobo': b['above_kobo'], 'keep_kobo': b['keep_kobo'], 'fee_allowance_kobo': 5000, 'minimum_kobo': 100000},
          }),
          _ => null,
        };
      },
    );
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: WalletPage(auth: auth, now: () => _now, tab: true)));
    await settle(t);

    // Withdraw: the saved account, how much.
    await t.tap(find.bySemanticsLabel('Withdraw to your bank'));
    await settle(t);
    expect(find.byType(WithdrawPage), findsOneWidget);
    expect(find.text('Ada Obi'), findsOneWidget);
    expect(find.text('GTBank · ••6789'), findsOneWidget);
    expect(find.text('Available ₦125,340.50'), findsOneWidget);
    await t.enterText(find.descendant(of: find.byKey(const ValueKey('withdraw-amount')), matching: find.byType(EditableText)), '50000');
    await settle(t);
    await looks(t, 'withdraw');
    await t.tap(find.text('Continue'));
    await settle(t);

    // Confirm: the amount large, to whom; the PIN only on Withdraw.
    expect(find.text('You are withdrawing'), findsOneWidget);
    expect(find.text('An owner'), findsOneWidget);
    expect(find.byType(PinPadSheet), findsNothing);
    await looks(t, 'withdraw-confirm');
    await t.tap(find.text('Withdraw ₦50,000'));
    await settle(t);
    expect(find.text('Withdraw ₦50,000 to Ada Obi'), findsOneWidget);
    await typePin(t, '1111');
    await settle(t);
    expect(find.text('That PIN is not right. 4 tries left.'), findsOneWidget);
    await typePin(t, '4829');
    await settle(t);
    expect(bodies['POST /v1/receive-money/withdraw']!.last, {'amount_kobo': 5000000, 'pin': '4829'});
    // Asked for: waiting for the approvers' OK.
    expect(find.text('Waiting for an owner’s OK'), findsOneWidget);
    await looks(t, 'withdraw-waiting');
    await t.tap(find.text('Done'));
    await settle(t);
    expect(find.byType(WithdrawPage), findsNothing);

    // Automatic transfers: above an amount, keeping some.
    await t.ensureVisible(find.text('Automatic transfers'));
    await t.tap(find.text('Automatic transfers'));
    await settle(t);
    expect(find.byType(AutoTransfersPage), findsOneWidget);
    await t.tap(find.text('Above an amount'));
    await settle(t);
    await t.enterText(find.descendant(of: find.byKey(const ValueKey('sweep-above')), matching: find.byType(EditableText)), '200000');
    await t.enterText(find.descendant(of: find.byKey(const ValueKey('sweep-keep')), matching: find.byType(EditableText)), '50000');
    await settle(t);
    await looks(t, 'auto-transfers');
    await t.tap(find.text('Save'));
    await settle(t);
    expect(bodies['PUT /v1/settings/receive-money/sweep']!.single, {'mode': 'above', 'above_kobo': 20000000, 'keep_kobo': 5000000});
    expect(find.byType(AutoTransfersPage), findsNothing);

    // The withdrawal account: owners change it.
    await t.ensureVisible(find.text('Withdrawal account'));
    await t.tap(find.text('Withdrawal account'));
    await settle(t);
    expect(find.byType(WithdrawalAccountPage), findsOneWidget);
    expect(find.bySemanticsLabel('More'), findsWidgets, reason: 'what it is for, under ⋯');
    await looks(t, 'withdrawal-account');
  });

  // Airtime, data and bills, on the card beside Send (the founder, 8
  // December 2026: moved from Send's page): the four kinds to buy. Five
  // round actions fit a small phone.
  testWidgets('Bills on the card: airtime, data, electricity and TV', (t) async {
    await t.pumpWidget(const SizedBox());
    t.view.physicalSize = const Size(340, 900);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
    final auth = signIn(<String>[], owner: true);
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: WalletPage(auth: auth, now: () => _now, tab: true)));
    await settle(t);
    for (final a in ['Add money', 'Send', 'Bills', 'Money', 'Withdraw']) {
      expect(find.text(a), findsOneWidget, reason: a);
    }
    await t.tap(find.bySemanticsLabel('Airtime, data and bills'));
    await settle(t);
    for (final k in ['Airtime', 'Data', 'Electricity', 'TV']) {
      expect(find.text(k), findsOneWidget, reason: k);
    }
  });

  testWidgets('the Wallet as the bottom bar’s tab: no Back', (t) async {
    await t.pumpWidget(const SizedBox());
    t.view.physicalSize = const Size(390, 1400);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: WalletPage(auth: signIn([]), now: () => _now, tab: true)));
    await settle(t);
    expect(find.bySemanticsLabel('Back'), findsNothing);
    expect(find.text('Wallet'), findsWidgets);
    expect(find.bySemanticsLabel(RegExp('Available balance ₦125,340.50')), findsOneWidget);
  });

  testWidgets('the eye hides the balance, and this phone remembers', (t) async {
    final (_, auth) = await open(t);
    await t.tap(find.bySemanticsLabel('Hide the balance'));
    await t.pump();
    expect(find.text(tkHiddenAmount), findsOneWidget);
    expect(find.bySemanticsLabel(RegExp('Available balance ₦125,340.50')), findsNothing);
    expect(find.text('Ledger •••• · Updated 09:58'), findsOneWidget);
    expect(await auth.store.keys.read('wallet-balance-hidden'), 'yes');
    await snap(t, 'wallet-hidden');

    // Read again by a page opened afresh.
    forgetWalletHidden();
    await t.pumpWidget(const SizedBox());
    await t.pumpWidget(TaskiemApp(mode: TkMode.dark, home: WalletPage(auth: auth, now: () => _now)));
    await settle(t);
    expect(find.text(tkHiddenAmount), findsOneWidget);
    await t.tap(find.bySemanticsLabel('Show the balance'));
    await t.pump();
    expect(find.bySemanticsLabel(RegExp('Available balance ₦125,340.50')), findsOneWidget);
    expect(await auth.store.keys.read('wallet-balance-hidden'), isNull);
  });

  testWidgets('no wallet: Open a wallet offered at the top', (t) async {
    await open(t, wallet: false);
    expect(find.text('Open a Taskiem wallet'), findsOneWidget);
    expect(find.text('Open a wallet'), findsOneWidget);
    expect(find.text('No money has moved yet. It shows here as it comes in and goes out.'), findsOneWidget);
    await snap(t, 'wallet-none');
  });

  testWidgets('a balance not read: said, the rest still there', (t) async {
    await open(t, balance: false);
    expect(find.text('Not read'), findsOneWidget);
    expect(find.text('The balance could not be read just now. Pull down to try again.'), findsOneWidget);
    expect(find.text('9900 000 001'), findsOneWidget);
  });

  testWidgets('at large text on a small phone: nothing cut off, all pressable', (t) async {
    final auth = signIn([]);
    await expectLargeText(t, TaskiemApp(mode: TkMode.light, home: WalletPage(auth: auth, now: () => _now)), drive: settle);
    await expectLargeText(t, TaskiemApp(mode: TkMode.dark, home: WalletPage(auth: signIn([], wallet: false), now: () => _now)), drive: settle);
  });

  testWidgets('Withdraw put away while it is asked for: still said, and the same key if asked again', (t) async {
    await t.pumpWidget(const SizedBox());
    t.view.physicalSize = const Size(390, 900);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
    final keys = <String?>[];
    var hold = Completer<http.Response>();
    http.Response ok(Object b, [int status = 200]) => http.Response(jsonEncode(b), status, headers: {'content-type': 'application/json'});
    final auth = signIn(<String>[], owner: true, write: (req) async {
      if (req.url.path != '/v1/receive-money/withdraw') return null;
      keys.add(req.headers['Idempotency-Key'] ?? req.headers['idempotency-key']);
      return hold.future;
    });
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: WalletPage(auth: auth, now: () => _now, tab: true)));
    await settle(t);
    await t.tap(find.bySemanticsLabel('Withdraw to your bank'));
    await settle(t);
    await t.enterText(find.descendant(of: find.byKey(const ValueKey('withdraw-amount')), matching: find.byType(EditableText)), '50000');
    await settle(t);
    await t.tap(find.text('Continue'));
    await settle(t);
    await t.tap(find.text('Withdraw ₦50,000'));
    await settle(t);
    await typePin(t, '4829');
    // The PIN's sheet, then the page itself: the page waits for the answer.
    await t.binding.handlePopRoute();
    await settle(t);
    await t.binding.handlePopRoute();
    await settle(t);
    expect(find.text('You are withdrawing'), findsOneWidget);
    hold.completeError(http.ClientException('connection reset'));
    await settle(t);
    expect(find.textContaining('Not known yet'), findsOneWidget);
    // Back, and to it again: the same withdrawal.
    await t.binding.handlePopRoute();
    await settle(t);
    hold = Completer()..complete(ok({'run_id': 'r1', 'workflow_id': 'w1', 'request_id': 'k', 'created': false}));
    await t.tap(find.text('Continue'));
    await settle(t);
    await t.tap(find.text('Withdraw ₦50,000'));
    await settle(t);
    await typePin(t, '4829');
    await settle(t);
    expect(find.text('Waiting for an owner’s OK'), findsOneWidget);
    expect(keys.length, 2);
    expect(keys.toSet().length, 1);
    await t.pumpWidget(const SizedBox());
  });

  testWidgets('the withdrawal account saved, then its limit changed: Save again, not Done', (t) async {
    await t.pumpWidget(const SizedBox());
    t.view.physicalSize = const Size(390, 900);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
    final sent = <Map<String, dynamic>>[];
    http.Response said(Object body, int status) => http.Response(jsonEncode(body), status, headers: {'content-type': 'application/json'});
    final auth = signIn(
      <String>[],
      owner: true,
      write: (req) async {
        final b = jsonDecode(req.body) as Map<String, dynamic>;
        sent.add(b);
        return b['pin'] == '4829' ? said(_receive, 200) : said({'error': 'That PIN is not right. 4 tries left.', 'code': 'pin_wrong'}, 403);
      },
    );
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: WithdrawalAccountPage(auth: auth, setting: ReceiveMoney.fromJson(_receive))));
    await settle(t);
    // All the wallet's money goes there: nothing is saved before the PIN.
    await t.tap(find.text('Save'));
    await settle(t);
    expect(find.byType(PinPadSheet), findsOneWidget);
    expect(sent, isEmpty);
    await typePin(t, '1111');
    await settle(t);
    expect(find.textContaining('That PIN is not right'), findsOneWidget);
    await typePin(t, '4829');
    await settle(t);
    expect(sent.last['pin'], '4829');
    expect(sent.last['account_number'], isNotEmpty);
    expect(find.text('Done'), findsOneWidget);
    await t.enterText(find.descendant(of: find.byKey(const ValueKey('withdraw-two')), matching: find.byType(EditableText)), '750000');
    await settle(t);
    expect(find.text('Done'), findsNothing);
    expect(find.text('Save'), findsOneWidget);
    await t.pumpWidget(const SizedBox());
  });
}
