// Money on You in the app (docs/spec/personal-money.md §7, phase 3): the
// Wallet tab before and after a wallet (opening with the email and BVN,
// the number finished), the business's Transactions on the person's own
// money, Withdraw to Your bank account confirmed and followed until it
// ended, Send by an account number with its Idempotency-Key (reused on a
// retry) and the PIN, bills with their key, the Taskiem chat on You and its
// Start something, Your bank account by the bank's list (PIN or passkey),
// the daily limit, and the person's money never shown as a business. Every
// request goes to /v1/me/: nothing of a business is asked. Pictured light
// and dark.

import 'dart:async' show Completer;
import 'dart:convert' show utf8;
import 'dart:io' show File;
import 'dart:typed_data' show Uint8List;

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:taskiem/api/api.g.dart' show BusinessEntry;
import 'package:taskiem/api/transport.dart';
import 'package:taskiem/app/passkey.dart';
import 'package:taskiem/app/pay_key.dart';
import 'package:taskiem/app/route.dart' show YouPage, youRouteOf;
import 'package:taskiem/app/you_money.dart';
import 'package:taskiem/chat/bills.dart' show buyBills;
import 'package:taskiem/chat/people_cards.dart' show PayoutAccountPage;
import 'package:taskiem/chat/saved_accounts.dart' show SavedAccountsPage;
import 'package:taskiem/chat/pin_pad.dart' show PinPadSheet;
import 'package:taskiem/screens/you_pin.dart' show PinScreen;
import 'package:taskiem/chat/attachments.dart' show PickedFile;
import 'package:taskiem/chat/taskiem.dart' show TaskiemScreen;
import 'package:taskiem/chat/transactions_page.dart' show MoneyTransactionsPage, TxFilterSheet;
import 'package:taskiem/chat/wallet_page.dart' show forgetWalletHidden, walletSend;
import 'package:taskiem/chat/you_taskiem.dart';
import 'package:taskiem/chat/withdraw.dart' show WithdrawPage;
import 'package:taskiem/chat/you_wallet.dart';
import 'package:taskiem/kit/balance.dart' show tkHiddenAmount;
import 'package:taskiem/kit/kit.dart' show TkField;
import 'package:taskiem/main.dart';
import 'package:taskiem/screens/start_something.dart' show StartSomethingScreen;
import 'package:taskiem/screens/you.dart' show YouHome;
import 'package:taskiem/screens/switcher.dart' show businessesOnly;
import 'package:taskiem/theme/theme.dart';

import 'bills_test.dart' show airtime, biller;
import 'saved_smart_test.dart' show gtb, mtn, opay, part, smarto;
import 'guidelines.dart';
import 'looks.dart';
import 'my_chats_test.dart' show Api, answer, at, drain, phone, press, settle;
import 'passkey_test.dart' show FakePasskeys;
import 'pay_test.dart' show payment;
import 'support.dart' show loadFonts, snap, typePin;
import 'you_stage3_test.dart' show you;

const _why = {
  'email': 'Your wallet is opened in your name with your email: the bank writes to you there.',
  'bvn': 'Every Nigerian bank account needs a BVN. It goes to the bank once to open your wallet; Taskiem does not keep it.',
};

const _bank = {'bank': 'GTBank', 'bank_code': '058', 'account_number': '0123456789', 'account_name': 'Tolu Ade', 'checked': true};

Map<String, dynamic> wallet({bool open = true, bool number = true, bool finish = false, String status = 'active', String? held, Map<String, dynamic>? to = _bank, int? limit}) => {
  'available': true,
  'asks': open ? <String>[] : ['email', 'bvn'],
  'why': _why,
  'withdraw_to': to,
  'pay_limit_kobo': limit,
  if (finish) 'finish': true,
  'wallet': open
      ? {
          'balance_kobo': 4530000,
          'account_number': number ? '9900000123' : null,
          'bank_name': 'Wema Bank',
          'account_name': 'Tolu Ade',
          'tier': 'TIER_1',
          'limits': {'payment_kobo': 5000000, 'day_kobo': 5000000, 'words': 'Up to ₦50,000 a payment and ₦50,000 a day.'},
          'opened_at': '2026-11-10T10:00:00Z',
          'status': status,
          'payouts_held': ?held,
        }
      : null,
};

final _rows = [
  {'id': 'E1', 'movement': 'E1', 'kind': 'account_credit', 'direction': 'in', 'amount_kobo': 2000000, 'status': 'settled', 'channel': 'iswallet/taskiem', 'reference': 'T998877', 'when': '2026-11-16T08:00:00Z', 'vendor': 'Chidi Okeke', 'to_match': false, 'statuses': 1},
  {'id': 'E2', 'movement': 'E2', 'kind': 'payout', 'direction': 'out', 'amount_kobo': 500000, 'status': 'pending', 'channel': 'iswallet/taskiem', 'reference': 'PAY-77', 'when': '2026-11-15T08:00:00Z', 'description': 'Adebayo Musa', 'to_match': false, 'statuses': 1},
];

Map<String, dynamic> get _entries => {
  'entries': _rows,
  'totals': {'count': 2, 'in_settled_kobo': 2000000, 'in_pending_kobo': 0, 'out_settled_kobo': 0, 'out_pending_kobo': 500000, 'fees_kobo': 0, 'other_currencies': 0},
  'channels': ['iswallet/taskiem'],
};

http.Response _err(int status, String code, String words, [Map<String, dynamic> more = const {}]) => answer({'error': words, 'code': code, ...more}, status);

/// The person's money served: the wallet, its movements.
Api money({Map<String, dynamic>? w}) {
  final api = you();
  var shown = w ?? wallet();
  api.routes['GET /v1/me/wallet'] = (_) => shown;
  api.routes['POST /v1/me/wallet'] = (r) {
    shown = wallet();
    return answer(shown, r.body.isEmpty ? 200 : 201);
  };
  api.routes['GET /v1/me/transactions'] = (_) => _entries;
  api.routes['GET /v1/me/wallet/banks'] = (_) => {
    'banks': [
      {'code': '058', 'name': 'GTBank'},
      {'code': '044', 'name': 'Access Bank'},
    ],
  };
  return api;
}

/// Nothing of a business was asked: every request is the person's own.
void onlyYou(Api api) {
  final others = [for (final c in api.calls) if (!c.url.path.startsWith('/v1/me')) '${c.method} ${c.url.path}'];
  expect(others, isEmpty, reason: 'only /v1/me/ is asked on You');
}

Future<void> openWallet(WidgetTester t, Api api, {TkMode mode = TkMode.light}) async {
  await t.pumpWidget(TaskiemApp(mode: mode, home: YouWalletPage(auth: api.auth(), now: () => at)));
  await settle(t);
}

void main() {
  setUpAll(loadFonts);
  setUp(() {
    TkField.debugHideCaret = true;
    forgetWalletHidden();
  });

  group('the You transport', () {
    test('each business money call has its /v1/me/ address; anything else of a business is refused', () {
      expect(youPath('/v1/payments'), '/v1/me/payments');
      expect(youPath('/v1/payments/p1/confirm'), '/v1/me/payments/p1/confirm');
      expect(youPath('/v1/payments/p1/fingerprint/confirm'), '/v1/me/payments/p1/fingerprint/confirm');
      expect(youPath('/v1/payments/banks'), '/v1/me/payments/banks');
      expect(youPath('/v1/bills/billers'), '/v1/me/bills/billers');
      expect(youPath('/v1/bills/billers/dstv/products'), '/v1/me/bills/billers/dstv/products');
      expect(youPath('/v1/bills/purchases'), '/v1/me/bills/purchases');
      expect(youPath('/v1/money/entries'), '/v1/me/transactions');
      expect(youPath('/v1/money/entries/E1'), '/v1/me/transactions/E1');
      expect(youPath('/v1/money/exports/log?from=2026-11-01&to=2026-11-30&format=pdf'), '/v1/me/statement?from=2026-11-01&to=2026-11-30&format=pdf');
      expect(youPath('/v1/taskiem-chat'), '/v1/me/taskiem-chat');
      expect(youPath('/v1/taskiem-chat/menus/m1/close'), '/v1/me/taskiem-chat/menus/m1/close');
      // A voice note in the Taskiem chat on You (23 December 2026).
      expect(youPath('/v1/taskiem-chat/files'), '/v1/me/taskiem-chat/files');
      expect(youPath('/v1/taskiem-chat/n1/recording'), '/v1/me/taskiem-chat/n1/recording');
      expect(youPath('/v1/chat/stream'), '/v1/me/taskiem-chat/stream');
      expect(youPath('/v1/chat/actions'), '/v1/me/chat/actions');
      expect(youPath('/v1/chat/actions/pay.account/choices'), '/v1/me/chat/actions/pay.account/choices');
      expect(youPath('/v1/chat/actions/saved.add/run'), '/v1/me/chat/actions/saved.add/run');
      expect(youPath('/v1/saved/group'), '/v1/me/saved/group');
      expect(youPath('/v1/saved/s1/parts'), '/v1/me/saved/s1/parts');
      expect(youPath('/v1/saved/s1/ungroup'), '/v1/me/saved/s1/ungroup');
      // The person's own step-ups are asked of the wallet; others are not.
      expect(youPath('/v1/me/step-up/options', body: {'operation': 'money.pay', 'target': 'payment:p1'}), '/v1/me/wallet/step-up/options');
      expect(youPath('/v1/me/step-up/options', body: {'operation': 'you.withdraw'}), '/v1/me/wallet/step-up/options');
      expect(youPath('/v1/me/step-up/options', body: {'operation': 'passkey.add'}), '/v1/me/step-up/options');
      expect(youPath('/v1/me/wallet'), '/v1/me/wallet');
      // A business's own things have no address on You.
      for (final p in ['/v1/link-chats', '/v1/chat-tools', '/v1/stock', '/v1/invoices', '/v1/bills', '/v1/settings/receive-money', '/v1/payroll/runs', '/v1/money/summary']) {
        expect(youPath(p), isNull, reason: p);
      }
    });

    test('every /v1/me/ address it sends to is one the API has (the generated client)', () {
      final client = File('lib/api/api.g.dart').readAsStringSync();
      final paths = {for (final m in RegExp(r"'(/v1/me/[^']*)'").allMatches(client)) m.group(1)!.replaceAll(RegExp(r'\$\{[^}]*\}'), '{}')};
      for (final p in [
        '/v1/payments', '/v1/payments/x', '/v1/payments/x/confirm', '/v1/payments/x/cancel', '/v1/payments/x/again', '/v1/payments/x/choices',
        '/v1/payments/x/change', '/v1/payments/x/receipt', '/v1/payments/x/share', '/v1/payments/x/fingerprint', '/v1/payments/x/fingerprint/confirm',
        '/v1/payments/banks', '/v1/payments/balance', '/v1/payments/name-check', '/v1/payments/read',
        '/v1/bills/billers', '/v1/bills/billers/x/products', '/v1/bills/validate', '/v1/bills/purchases',
        '/v1/money/entries', '/v1/money/entries/x', '/v1/taskiem-chat', '/v1/taskiem-chat/menus/x/close',
        '/v1/chat/actions', '/v1/chat/actions/x/choices', '/v1/chat/actions/x/run', '/v1/saved/group', '/v1/saved/x/parts', '/v1/saved/x/ungroup',
      ]) {
        final to = youPath(p)!.replaceAll('/x', '/{}');
        expect(paths, contains(to), reason: '$p → $to');
      }
    });

    test('a request key: the same request again keeps its key; another, or one after it was made, a new one', () {
      final k = RequestKey();
      final a = k.of({'amount_kobo': 100});
      expect(k.of({'amount_kobo': 100}), a);
      final b = k.of({'amount_kobo': 200});
      expect(b, isNot(a));
      k.done();
      expect(k.of({'amount_kobo': 200}), isNot(b));
    });

    test('the person’s money: their permissions as its owner, no business area, and their session', () {
      final person = Api().auth();
      final m = person.you;
      expect(m.isYou, isTrue);
      expect(person.isYou, isFalse);
      expect(identical(m.you, m), isTrue);
      expect(m.can('money.pay'), isTrue);
      expect(m.can('invoice.manage'), isFalse);
      expect(m.me?.areas?['links'], isFalse);
      expect(m.me?.user?.name, 'Tolu Ade');
      expect(m.transport.token, person.transport.token);
      expect(() => m.transport.send('GET', '/v1/link-chats'), throwsA(isA<ApiError>().having((e) => e.body['code'], 'code', 'not_on_you')));
    });

    test('a push of money (/you/wallet) opens the Wallet', () {
      expect(youRouteOf('/you/wallet')?.page, YouPage.wallet);
      expect(youRouteOf('/you/wallet/x'), isNull);
    });

    test('a personal money space is never listed as a business', () {
      final list = [
        BusinessEntry.fromJson({'id': 't1', 'name': 'Mama’s Kitchen', 'kind': 'business', 'locked': false}),
        BusinessEntry.fromJson({'id': 't2', 'name': 'Tolu Ade', 'kind': 'personal', 'locked': false}),
      ];
      expect([for (final b in businessesOnly(list)) b.name], ['Mama’s Kitchen']);
    });
  });

  testWidgets('You: the Wallet tab beside Chats, Orders and Discover, and the Taskiem chat pinned at the top of Chats', (t) async {
    phone(t);
    final api = money();
    api.routes['GET /v1/me/storefront-orders'] = (_) => {'orders': <Object>[], 'waiting': false, 'waiting_count': 0};
    final auth = api.auth();
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: YouHome(auth: auth, now: () => at, presence: false)));
    await settle(t);
    for (final tab in ['Chats', 'Wallet', 'Orders', 'Discover']) {
      expect(find.bySemanticsLabel(RegExp('^$tab')), findsWidgets, reason: tab);
    }
    expect(find.byKey(const ValueKey('row taskiem')), findsOneWidget);
    await press(t, find.text('Wallet').last);
    expect(find.text('₦45,300'), findsOneWidget);
    expect(api.sent('GET', '/v1/me/wallet'), hasLength(1));
    await drain(t);
  });

  testWidgets('before a wallet: what it is for, what opening asks and why; Open my wallet with the email and BVN', (t) async {
    phone(t);
    final api = money(w: wallet(open: false));
    await openWallet(t, api);
    expect(find.text('A wallet of your own'), findsOneWidget);
    expect(find.text(_why['email']!), findsOneWidget);
    expect(find.text(_why['bvn']!), findsOneWidget);
    expect(find.text('Up to ₦50,000 a payment and ₦50,000 a day'), findsOneWidget);
    await looks(t, 'you-wallet-before');
    await snap(t, 'you-wallet-before');

    await press(t, find.text('Open my wallet'));
    expect(find.text('Open your wallet'), findsOneWidget);
    expect(find.text('Your BVN'), findsWidgets);
    await t.enterText(find.descendant(of: find.byKey(const ValueKey('wallet-email')), matching: find.byType(EditableText)), 'tolu@example.com');
    await t.enterText(find.descendant(of: find.byKey(const ValueKey('wallet-bvn')), matching: find.byType(EditableText)), '22212345678');
    await t.pump();
    await snap(t, 'you-wallet-open-sheet');
    await press(t, find.text('Open my wallet').last);
    expect(api.sent('POST', '/v1/me/wallet').map(api.body), [
      {'email': 'tolu@example.com', 'bvn': '22212345678'},
    ]);
    expect(find.text('₦45,300'), findsOneWidget);
    onlyYou(api);
    await drain(t);
  });

  testWidgets('opening refused: said in plain words, the sheet stays', (t) async {
    phone(t);
    final api = money(w: wallet(open: false));
    api.routes['POST /v1/me/wallet'] = (_) => _err(400, 'not_opened', 'The bank could not check that BVN against your name. Check it and try again.');
    await openWallet(t, api);
    await press(t, find.text('Open my wallet'));
    await t.enterText(find.descendant(of: find.byKey(const ValueKey('wallet-email')), matching: find.byType(EditableText)), 'tolu@example.com');
    await t.enterText(find.descendant(of: find.byKey(const ValueKey('wallet-bvn')), matching: find.byType(EditableText)), '22212345678');
    await press(t, find.text('Open my wallet').last);
    expect(find.text('The bank could not check that BVN against your name. Check it and try again.'), findsOneWidget);
    await drain(t);
  });

  testWidgets('the wallet: its balance, number, four actions, the latest movements, your bank account, limits and statement', (t) async {
    phone(t);
    final api = money();
    await openWallet(t, api);
    expect(find.text('₦45,300'), findsOneWidget);
    expect(find.text('9900 000 123'), findsOneWidget);
    for (final a in ['Add money', 'Send', 'Withdraw', 'Bills']) {
      expect(find.text(a), findsOneWidget, reason: a);
    }
    expect(find.text('Chidi Okeke'), findsOneWidget);
    expect(api.calls.where((c) => c.url.path == '/v1/me/transactions').single.url.queryParameters, {'movements': 'true', 'limit': '8'});
    expect(find.text('Tolu Ade · GTBank ••6789'), findsOneWidget);
    expect(find.text('Up to ₦50,000 a payment and ₦50,000 a day.'), findsOneWidget);
    expect(find.text('None of your own'), findsOneWidget);
    // Never a business's words.
    expect(find.textContaining('business'), findsNothing);
    expect(find.textContaining('owner'), findsNothing);
    await looks(t, 'you-wallet');
    await snap(t, 'you-wallet');

    // See all: the business's Transactions, on the person's own money,
    // its filters without the business's (account, matched).
    await press(t, find.bySemanticsLabel('See all transactions'));
    expect(find.byType(MoneyTransactionsPage), findsOneWidget);
    expect(find.text('Adebayo Musa'), findsOneWidget);
    await press(t, find.bySemanticsLabel(RegExp('^Filters')).first);
    expect(find.byType(TxFilterSheet), findsOneWidget);
    expect(find.text('Matched to an invoice or order'), findsNothing);
    expect(find.text('Every account'), findsNothing);
    await snap(t, 'you-transactions-filters');
    onlyYou(api);
    await drain(t);
  });

  testWidgets('the eye hides the balance on You, and this phone remembers after the app closes', (t) async {
    final api = money();
    final auth = api.auth();
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: YouWalletPage(auth: auth, now: () => at)));
    await settle(t);
    await t.tap(find.bySemanticsLabel('Hide the balance'));
    await t.pump();
    expect(find.text(tkHiddenAmount), findsOneWidget);
    forgetWalletHidden();
    await t.pumpWidget(const SizedBox());
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: YouWalletPage(auth: auth, now: () => at)));
    await settle(t);
    expect(find.text(tkHiddenAmount), findsOneWidget);
  });

  testWidgets('a wallet opened without its number: nothing can leave it; Finish finishes it, nothing asked again', (t) async {
    phone(t);
    final api = money(w: wallet(number: false, finish: true));
    await openWallet(t, api);
    expect(find.text('Your account number is on its way'), findsOneWidget);
    // The server's words say Finish: so does the button.
    expect(find.text('Try again'), findsNothing);
    for (final a in ['Send', 'Withdraw', 'Bills']) {
      await t.tap(find.text(a));
      await settle(t);
    }
    expect(find.byType(WithdrawPage), findsNothing, reason: 'Withdraw is off until the number comes');
    expect(api.sent('GET', '/v1/me/chat/actions'), isEmpty, reason: 'Send is off too');
    await press(t, find.text('Finish'));
    expect(api.sent('POST', '/v1/me/wallet').single.body, isEmpty, reason: 'nothing asked again');
    expect(find.text('9900 000 123'), findsOneWidget);
    await drain(t);
  });

  testWidgets('a wallet on hold: said once, nothing can be sent from it, and its movements and statement not offered', (t) async {
    phone(t);
    final api = money(w: wallet(status: 'on_hold'));
    // The server keeps them to itself while it is on hold.
    api.routes['GET /v1/me/transactions'] = (_) => _err(423, 'on_hold', 'Your wallet is on hold.');
    await openWallet(t, api);
    expect(find.text('Your wallet is on hold'), findsOneWidget);
    expect(find.text('Your wallet is on hold.'), findsNothing, reason: 'said once, not again as an error');
    expect(api.sent('GET', '/v1/me/transactions'), isEmpty);
    expect(find.text('Recent transactions'), findsNothing);
    expect(find.text('Statement'), findsNothing);
    expect(find.text('Your bank account'), findsOneWidget);
    await t.tap(find.text('Send'));
    await settle(t);
    expect(api.sent('GET', '/v1/me/chat/actions'), isEmpty);
    await drain(t);
  });

  testWidgets('payments out paused by Taskiem: said, whose it is, and its movements still shown', (t) async {
    phone(t);
    final api = money(w: wallet(held: 'one'));
    await openWallet(t, api);
    expect(find.text('Payments out are paused'), findsOneWidget);
    expect(find.textContaining('for this wallet. Money still comes in.'), findsOneWidget);
    expect(find.text('Recent transactions'), findsOneWidget);
    await drain(t);
    final all = money(w: wallet(held: 'everyone'));
    await openWallet(t, all);
    expect(find.textContaining('for everyone for now'), findsOneWidget);
    await drain(t);
  });

  testWidgets('a wallet closed: said, and no movements or statement offered', (t) async {
    phone(t);
    final api = money(w: wallet(status: 'closed'));
    await openWallet(t, api);
    expect(find.text('Your wallet is closed'), findsOneWidget);
    expect(api.sent('GET', '/v1/me/transactions'), isEmpty);
    expect(find.text('Statement'), findsNothing);
    await drain(t);
  });

  testWidgets('the Wallet tab is read again each time it is shown: money that came in meanwhile shows', (t) async {
    phone(t);
    var w = wallet();
    final api = money();
    api.routes['GET /v1/me/wallet'] = (_) => w;
    api.routes['GET /v1/me/storefront-orders'] = (_) => {'orders': <Object>[], 'waiting': false, 'waiting_count': 0};
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: YouHome(auth: api.auth(), now: () => at, presence: false)));
    await settle(t);
    await press(t, find.text('Wallet').last);
    expect(find.text('₦45,300'), findsOneWidget);
    w = {...wallet(), 'wallet': {...(wallet()['wallet'] as Map<String, dynamic>), 'balance_kobo': 6530000}};
    await press(t, find.text('Chats').last);
    await press(t, find.text('Wallet').last);
    expect(api.sent('GET', '/v1/me/wallet'), hasLength(2));
    expect(find.text('₦65,300'), findsOneWidget);
    await drain(t);
  });

  testWidgets('withdraw: to your bank account, the PIN the server asks for, one key, followed until it is paid', (t) async {
    phone(t);
    final api = money();
    final keys = <String?>[];
    api.routes['POST /v1/me/wallet/withdraw'] = (r) {
      keys.add(r.headers['Idempotency-Key']);
      final b = api.body(r);
      if (b['pin'] == null) return _err(403, 'step_up', 'Confirm it with your PIN or passkey.', {'step_up': 'required', 'methods': ['pin', 'passkey'], 'pin_limit_kobo': 10000000});
      return answer({'run_id': 'r1', 'request_id': 'q1', 'created': true, 'amount_kobo': 1000000, 'to': _bank}, 201);
    };
    var state = 'sending';
    api.routes['GET /v1/me/wallet/withdrawals/r1'] = (_) => {'run_id': 'r1', 'request_id': 'q1', 'amount_kobo': 1000000, 'to': _bank, 'at': '2026-11-16T10:30:00Z', 'state': state, if (state == 'paid') 'words': '₦10,000 sent to GTBank ••6789.'};
    await openWallet(t, api);
    await press(t, find.text('Withdraw'));
    expect(find.text('Tolu Ade'), findsOneWidget);
    expect(find.text('GTBank · ••6789'), findsOneWidget);
    expect(find.textContaining('two owners'), findsNothing);
    await t.enterText(find.descendant(of: find.byKey(const ValueKey('withdraw-amount')), matching: find.byType(EditableText)), '10000');
    await settle(t);
    await snap(t, 'you-withdraw');
    await press(t, find.text('Continue'));
    expect(find.text('You are withdrawing'), findsOneWidget);
    await looks(t, 'you-withdraw-confirm');
    await press(t, find.text('Withdraw ₦10,000'));
    expect(find.byType(PinPadSheet), findsOneWidget);
    await typePin(t, '1234');
    await settle(t);
    expect(api.sent('POST', '/v1/me/wallet/withdraw').map(api.body).last, {'amount_kobo': 1000000, 'pin': '1234'});
    expect(keys, hasLength(2));
    expect(keys.toSet(), hasLength(1), reason: 'one key for the withdrawal');
    expect(find.text('On its way'), findsOneWidget);
    state = 'paid';
    await t.pump(const Duration(seconds: 3));
    await settle(t);
    expect(find.text('Sent to your bank'), findsOneWidget);
    expect(find.text('₦10,000 sent to GTBank ••6789.'), findsOneWidget);
    await snap(t, 'you-withdraw-paid');
    onlyYou(api);
    await drain(t);
  });

  testWidgets('withdraw refused: the wallet’s limit in plain words, then Try again with the same key', (t) async {
    phone(t);
    final api = money();
    final keys = <String?>[];
    api.routes['POST /v1/me/wallet/withdraw'] = (r) {
      keys.add(r.headers['Idempotency-Key']);
      return _err(409, 'tier_limit', 'Your wallet can send up to ₦50,000 a day: ₦20,000 is left today.');
    };
    await openWallet(t, api);
    await press(t, find.text('Withdraw'));
    await t.enterText(find.descendant(of: find.byKey(const ValueKey('withdraw-amount')), matching: find.byType(EditableText)), '30000');
    await settle(t);
    await press(t, find.text('Continue'));
    await press(t, find.text('Withdraw ₦30,000'));
    expect(find.text('Over your wallet’s limit'), findsOneWidget);
    expect(find.text('Your wallet can send up to ₦50,000 a day: ₦20,000 is left today.'), findsOneWidget);
    await snap(t, 'you-withdraw-refused');
    await press(t, find.text('Try again'));
    expect(keys, hasLength(2));
    expect(keys.toSet(), hasLength(1));
    await drain(t);
  });

  testWidgets('withdraw: not left while it is asked; the network failed: Not known yet, asked again; back and Withdraw again, still one key', (t) async {
    phone(t);
    final api = money();
    final keys = <String?>[];
    var n = 0;
    Completer<Object?>? hold;
    api.routes['POST /v1/me/wallet/withdraw'] = (r) {
      keys.add(r.headers['Idempotency-Key']);
      n++;
      final b = api.body(r);
      if (n == 1) return (hold = Completer<Object?>()).future;
      if (b['pin'] != null) throw http.ClientException('the network went');
      if (n < 5) throw http.ClientException('still no network');
      return answer({'run_id': 'r1', 'request_id': 'q1', 'created': false, 'amount_kobo': 1000000, 'to': _bank}, 200);
    };
    api.routes['GET /v1/me/wallet/withdrawals/r1'] = (_) => {'run_id': 'r1', 'request_id': 'q1', 'amount_kobo': 1000000, 'to': _bank, 'at': '2026-11-16T10:30:00Z', 'state': 'sending'};
    await openWallet(t, api);
    await press(t, find.text('Withdraw'));
    await t.enterText(find.descendant(of: find.byKey(const ValueKey('withdraw-amount')), matching: find.byType(EditableText)), '10000');
    await settle(t);
    await press(t, find.text('Continue'));
    await press(t, find.text('Withdraw ₦10,000'));
    // Asked, no answer yet: Back does nothing.
    await Navigator.of(t.element(find.text('You are withdrawing'))).maybePop();
    await settle(t);
    expect(find.text('You are withdrawing'), findsOneWidget, reason: 'not left mid-request');
    hold!.complete(_err(403, 'step_up', 'Confirm it with your PIN or passkey.', {'step_up': 'required', 'methods': ['pin', 'passkey'], 'pin_limit_kobo': 10000000}));
    await settle(t);
    await typePin(t, '1234');
    await settle(t);
    expect(find.text('Not known yet'), findsOneWidget);
    expect(find.text('Not sent'), findsNothing, reason: 'it may have reached Taskiem');
    await snap(t, 'you-withdraw-unknown');
    // Followed: asked again with its key (no proof), still no answer.
    await t.pump(const Duration(seconds: 3));
    await settle(t);
    expect(n, 3);
    expect(find.text('Not known yet'), findsOneWidget);
    // Back, and Withdraw again: the same withdrawal, the same key.
    await Navigator.of(t.element(find.text('You are withdrawing'))).maybePop();
    await settle(t);
    await press(t, find.text('Continue'));
    await press(t, find.text('Withdraw ₦10,000'));
    expect(find.text('Not known yet'), findsOneWidget);
    await t.pump(const Duration(seconds: 3));
    await settle(t);
    expect(find.text('On its way'), findsOneWidget, reason: 'Taskiem had it: followed from there');
    expect(keys, hasLength(5));
    expect(keys.toSet(), hasLength(1), reason: 'one withdrawal, one key, whatever happened');
    await drain(t);
  });

  testWidgets('withdraw: another amount is another withdrawal, with a new key', (t) async {
    phone(t);
    final api = money();
    final keys = <String?>[];
    api.routes['POST /v1/me/wallet/withdraw'] = (r) {
      keys.add(r.headers['Idempotency-Key']);
      return _err(409, 'tier_limit', 'Your wallet can send up to ₦50,000 a day: ₦20,000 is left today.');
    };
    await openWallet(t, api);
    await press(t, find.text('Withdraw'));
    final box = find.descendant(of: find.byKey(const ValueKey('withdraw-amount')), matching: find.byType(EditableText));
    await t.enterText(box, '30000');
    await settle(t);
    await press(t, find.text('Continue'));
    await press(t, find.text('Withdraw ₦30,000'));
    await Navigator.of(t.element(find.text('You are withdrawing'))).maybePop();
    await settle(t);
    await t.enterText(box, '20000');
    await settle(t);
    await press(t, find.text('Continue'));
    await press(t, find.text('Withdraw ₦20,000'));
    expect(keys, hasLength(2));
    expect(keys.toSet(), hasLength(2));
    expect(keys.every((k) => k!.startsWith('wd-')), isTrue);
    await drain(t);
  });

  for (final (what, fails, note) in [
    ('closed', const FingerprintCancelled() as Exception, null),
    ('locked by the phone', const FingerprintUnavailable('Too many tries: the phone has locked its fingerprint for now.') as Exception, 'Too many tries: the phone has locked its fingerprint for now.'),
  ]) {
    testWidgets('withdraw with the fingerprint on: the fingerprint $what, the PIN sheet instead (passkey offered)', (t) async {
      phone(t);
      final was = payKeys;
      payKeys = _Keys(fails);
      addTearDown(() => payKeys = was);
      final api = money();
      final auth = api.auth();
      await auth.store.keys.write('paykey:u1', 'k1');
      api.routes['POST /v1/me/wallet/withdraw/fingerprint'] = (_) => {'challenge': 'ch1', 'expires_in': 60, 'limit_kobo': 2000000};
      api.routes['POST /v1/me/wallet/withdraw'] = (r) {
        final b = api.body(r);
        if (b['pin'] == null) {
          return _err(403, 'step_up', 'Confirm it.', {'step_up': 'required', 'methods': ['fingerprint', 'pin', 'passkey'], 'pin_limit_kobo': 10000000, 'fingerprint_limit_kobo': 2000000});
        }
        return answer({'run_id': 'r1', 'request_id': 'q1', 'created': true, 'amount_kobo': 1000000, 'to': _bank}, 201);
      };
      api.routes['GET /v1/me/wallet/withdrawals/r1'] = (_) => {'run_id': 'r1', 'request_id': 'q1', 'amount_kobo': 1000000, 'to': _bank, 'at': '2026-11-16T10:30:00Z', 'state': 'sending'};
      await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: YouWalletPage(auth: auth, now: () => at)));
      await settle(t);
      await press(t, find.text('Withdraw'));
      await t.enterText(find.descendant(of: find.byKey(const ValueKey('withdraw-amount')), matching: find.byType(EditableText)), '10000');
      await settle(t);
      await press(t, find.text('Continue'));
      await press(t, find.text('Withdraw ₦10,000'));
      expect(find.byType(PinPadSheet), findsOneWidget, reason: 'the PIN, not "Try again" on the fingerprint');
      expect(find.text('Use passkey'), findsOneWidget);
      if (note != null) {
        expect(find.text(note), findsOneWidget);
        await snap(t, 'you-withdraw-fingerprint-locked');
      }
      await typePin(t, '1234');
      await settle(t);
      expect(find.text('On its way'), findsOneWidget);
      await drain(t);
    });
  }

  testWidgets('withdraw over what the PIN can confirm now: the passkey, not the PIN; with no passkey, said first', (t) async {
    phone(t);
    final was = passkeys;
    passkeys = FakePasskeys();
    addTearDown(() => passkeys = was);
    final api = money();
    var methods = ['pin', 'passkey'];
    api.routes['POST /v1/me/wallet/step-up/options'] = (_) => {'publicKey': {'challenge': 'ch', 'rpId': 'taskiem.test'}};
    api.routes['POST /v1/me/wallet/withdraw'] = (r) {
      final b = api.body(r);
      if (b['passkey'] == null) return _err(403, 'step_up', 'Confirm it.', {'step_up': 'required', 'methods': methods, 'pin_limit_kobo': 500000});
      return answer({'run_id': 'r1', 'request_id': 'q1', 'created': true, 'amount_kobo': 1000000, 'to': _bank}, 201);
    };
    api.routes['GET /v1/me/wallet/withdrawals/r1'] = (_) => {'run_id': 'r1', 'request_id': 'q1', 'amount_kobo': 1000000, 'to': _bank, 'at': '2026-11-16T10:30:00Z', 'state': 'sending'};
    await openWallet(t, api);
    await press(t, find.text('Withdraw'));
    await t.enterText(find.descendant(of: find.byKey(const ValueKey('withdraw-amount')), matching: find.byType(EditableText)), '10000');
    await settle(t);
    await press(t, find.text('Continue'));
    methods = ['pin'];
    await press(t, find.text('Withdraw ₦10,000'));
    expect(find.byType(PinPadSheet), findsNothing);
    expect(find.text('Over what your PIN can send'), findsOneWidget);
    expect(find.textContaining('Your PIN can confirm up to ₦5,000 more today'), findsOneWidget);
    methods = ['pin', 'passkey'];
    await press(t, find.text('Try again'));
    expect(find.byType(PinPadSheet), findsNothing, reason: 'over the PIN: straight to the passkey');
    expect(api.sent('POST', '/v1/me/wallet/withdraw').map(api.body).last['passkey'], isA<Map<String, dynamic>>());
    expect(find.text('On its way'), findsOneWidget);
    await drain(t);
  });

  testWidgets('withdraw to a bank account changed today: the wait said, Continue off until it passes', (t) async {
    phone(t);
    var clock = at;
    final api = money(w: wallet(to: {..._bank, 'withdraw_from': at.add(const Duration(hours: 5)).toIso8601String()}));
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: YouWalletPage(auth: api.auth(), now: () => clock)));
    await settle(t);
    await press(t, find.text('Withdraw'));
    await t.enterText(find.descendant(of: find.byKey(const ValueKey('withdraw-amount')), matching: find.byType(EditableText)), '10000');
    await settle(t);
    expect(find.text('Your bank account changed'), findsOneWidget);
    await snap(t, 'you-withdraw-wait');
    await t.tap(find.text('Continue'));
    await settle(t);
    expect(find.text('You are withdrawing'), findsNothing, reason: 'Continue is off while it waits');
    clock = at.add(const Duration(hours: 5, minutes: 1));
    await t.pump(const Duration(hours: 5, seconds: 2));
    await settle(t);
    expect(find.text('Your bank account changed'), findsNothing);
    await press(t, find.text('Continue'));
    expect(find.text('You are withdrawing'), findsOneWidget);
    await drain(t);
  });

  testWidgets('withdraw, Change: an account the bank has not named shows as none, not the old one', (t) async {
    phone(t);
    final api = money();
    api.routes['GET /v1/me/payout-account'] = (_) => {'account': {'bank': 'GTBank', 'bank_code': '058', 'account_number': '0123456789', 'account_name': 'Tolu Ade'}, 'checked': true, 'words': ''};
    await openWallet(t, api);
    await press(t, find.text('Withdraw'));
    expect(find.text('Tolu Ade'), findsOneWidget);
    // Changed meanwhile to one the bank did not name.
    api.routes['GET /v1/me/wallet'] = (_) => wallet(to: {..._bank, 'account_number': '1112223334', 'checked': false});
    await press(t, find.text('Change'));
    await Navigator.of(t.element(find.byType(PayoutAccountPage))).maybePop();
    await settle(t);
    expect(find.text('Add your bank account first'), findsOneWidget);
    expect(find.text('GTBank · ••6789'), findsNothing);
    await drain(t);
  });

  testWidgets('withdraw with no bank account: Your bank account first, the bank chosen and its name kept', (t) async {
    phone(t);
    final api = money(w: wallet(to: null));
    api.routes['GET /v1/me/payout-account'] = (_) => {'account': null, 'checked': false, 'words': ''};
    api.routes['PUT /v1/me/payout-account'] = (r) {
      api.routes['GET /v1/me/wallet'] = (_) => wallet();
      return {'account': {'bank': 'GTBank', 'bank_code': '058', 'account_number': '0123456789', 'account_name': 'Tolu Ade'}, 'checked': true, 'words': 'Withdrawals go here.'};
    };
    await openWallet(t, api);
    await press(t, find.text('Withdraw'));
    expect(find.text('Your bank account'), findsWidgets);
    await press(t, find.text('Choose your bank'));
    await press(t, find.text('GTBank'));
    final number = find.byType(EditableText).first;
    await t.enterText(number, '0123456789');
    await settle(t);
    await snap(t, 'you-bank-account');
    await press(t, find.text('Save'));
    expect(api.sent('PUT', '/v1/me/payout-account').map(api.body).single, {'account_name': '', 'account_number': '0123456789', 'bank': 'GTBank', 'bank_code': '058'});
    await drain(t);
  });

  testWidgets('Your bank account changed: the passkey when the server takes only that', (t) async {
    phone(t);
    final was = passkeys;
    final fake = FakePasskeys();
    passkeys = fake;
    addTearDown(() => passkeys = was);
    final api = money();
    api.routes['GET /v1/me/payout-account'] = (_) => {'account': {'bank': 'GTBank', 'bank_code': '058', 'account_number': '0123456789', 'account_name': 'Tolu Ade'}, 'checked': true, 'words': ''};
    api.routes['POST /v1/me/wallet/step-up/options'] = (_) => {'publicKey': {'challenge': 'ch', 'rpId': 'taskiem.test'}};
    api.routes['PUT /v1/me/payout-account'] = (r) => api.body(r)['passkey'] == null
        ? _err(403, 'step_up', 'Confirm the change with your passkey.', {'step_up': 'required', 'methods': ['passkey']})
        : {'account': {'bank': 'Access Bank', 'bank_code': '044', 'account_number': '1112223334', 'account_name': 'Tolu Ade'}, 'checked': true, 'words': 'Withdrawals reach it from tomorrow.'};
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: PayoutAccountPage(auth: api.auth())));
    await settle(t);
    await press(t, find.text('GTBank'));
    await press(t, find.text('Access Bank'));
    await t.enterText(find.byType(EditableText).first, '1112223334');
    await settle(t);
    await press(t, find.text('Save'));
    expect(api.sent('POST', '/v1/me/wallet/step-up/options').map(api.body).single, {'operation': 'you.bank_account'});
    expect(api.sent('PUT', '/v1/me/payout-account').map(api.body).last['passkey'], isA<Map<String, dynamic>>());
    expect(find.text('Withdrawals reach it from tomorrow.'), findsOneWidget);
    FocusManager.instance.primaryFocus?.unfocus();
    await t.pump(const Duration(seconds: 5));
    await looks(t, 'you-bank-account');
    await drain(t);
  });

  testWidgets('the daily limit: what left today, raising it with the PIN, taking it away', (t) async {
    phone(t);
    final api = money();
    var limit = 2000000;
    api.routes['GET /v1/me/pay-limit'] = (_) => {'daily_limit_kobo': limit, 'spent_today_kobo': 500000};
    api.routes['PUT /v1/me/pay-limit'] = (r) {
      final b = api.body(r);
      if (b['pin'] == null) return _err(403, 'step_up', 'Raising your limit needs your PIN or passkey.', {'step_up': 'required', 'methods': ['pin']});
      limit = (b['daily_limit_kobo'] as num?)?.toInt() ?? 0;
      return {'daily_limit_kobo': b['daily_limit_kobo'], 'spent_today_kobo': 500000};
    };
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: YouPayLimitPage(auth: api.auth())));
    await settle(t);
    expect(find.text('₦20,000'), findsOneWidget);
    expect(find.text('₦5,000'), findsOneWidget);
    await looks(t, 'you-pay-limit');
    await t.enterText(find.descendant(of: find.byKey(const ValueKey('pay-limit')), matching: find.byType(EditableText)), '50000');
    await settle(t);
    await press(t, find.text('Save'));
    await typePin(t, '1234');
    await settle(t);
    expect(api.sent('PUT', '/v1/me/pay-limit').map(api.body).last, {'daily_limit_kobo': 5000000, 'pin': '1234'});
    expect(find.text('₦50,000'), findsOneWidget);
    await press(t, find.text('Take the limit away'));
    await typePin(t, '1234');
    await settle(t);
    expect(api.sent('PUT', '/v1/me/pay-limit').map(api.body).last, {'daily_limit_kobo': null, 'pin': '1234'});
    await drain(t);
  });

  testWidgets('Send: an account number named by the bank, one key reused on a retry, confirmed with the PIN', (t) async {
    phone(t);
    final api = money();
    api.routes['GET /v1/me/chat/actions'] = (_) => {
      'topics': [
        {
          'id': 'money',
          'name': 'Money',
          'color': 'lime',
          'icon': 'money',
          'actions': [
            {
              'id': 'pay.account',
              'title': 'Send money',
              'line': 'To any bank account',
              'icon': 'money',
              'does': 'asks',
              'opens': 'form',
              'tool': 'pay',
              'confirm': 'passkey',
              'fields': [
                {'key': 'number', 'label': 'Account number', 'kind': 'account'},
                {'key': 'bank', 'label': 'Bank', 'kind': 'bank'},
                {'key': 'amount', 'label': 'Amount', 'kind': 'money'},
              ],
            },
          ],
        },
      ],
    };
    api.routes['GET /v1/me/payments/balance'] = (_) => {'available_kobo': 4530000, 'from': 'Taskiem wallet', 'wallet': true};
    api.routes['GET /v1/me/payments/banks'] = (_) => {
      'banks': [
        {'code': '058', 'name': 'Guaranty Trust Bank', 'likely': true},
      ],
      'from': 'iswallet/taskiem',
    };
    api.routes['POST /v1/me/payments/name-check'] = (_) => {
      'account': '••6789',
      'banks': [
        {'bank_name': 'Guaranty Trust Bank', 'bank_code': '058', 'account_name': 'ADEBAYO MUSA'},
      ],
    };
    var down = true;
    final keys = <String?>[];
    api.routes['POST /v1/me/payments'] = (r) {
      keys.add(r.headers['Idempotency-Key']);
      if (down) {
        down = false;
        throw http.ClientException('no network');
      }
      return answer({'payment': {...payment('p1', payee: '0123456789'), 'personal': true}}, 201);
    };
    var pinSet = false;
    api.routes['GET /v1/me/pin'] = (_) => {'set': false, 'digits': 4, 'ways': ['code']};
    api.routes['POST /v1/me/payments/p1/confirm'] = (r) => !pinSet
        ? _err(403, 'step_up', 'Set a PIN first: you confirm with it.', {'step_up': 'required', 'methods': <String>[], 'pin_why': 'no_pin', 'pin_words': 'Set a PIN first: you confirm with it.'})
        : api.body(r)['pin'] == null
        ? _err(403, 'step_up', 'Confirm it with your PIN.', {'step_up': 'required', 'methods': ['pin', 'passkey'], 'pin_limit_kobo': 10000000})
        : answer({'payment': {...payment('p1', status: 'sending'), 'personal': true}}, 202);
    final auth = api.auth();
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: Builder(builder: (c) => Center(child: GestureDetector(onTap: () => walletSend(c, auth.you), child: const Text('go'))))));
    await settle(t);
    await press(t, find.text('go'));
    expect(find.text('Send money'), findsWidgets);
    final boxes = find.byType(EditableText);
    await t.enterText(boxes.at(0), '0123456789');
    await settle(t);
    await press(t, find.text('Choose the bank'));
    await press(t, find.text('Guaranty Trust Bank').first);
    await snap(t, 'you-send');
    // The amount box is the last one but the narration's.
    await t.enterText(find.byType(EditableText).at(1), '45000');
    await settle(t);
    await press(t, find.text('Continue'));
    // The network failed: said, and Continue asks again with the same key.
    await press(t, find.text('Continue'));
    expect(keys, hasLength(2));
    expect(keys.first, isNotNull);
    expect(keys.toSet(), hasLength(1), reason: 'a retry is the same payment');
    expect(api.sent('POST', '/v1/me/payments').map(api.body).last, containsPair('account_number', '0123456789'));
    expect(api.sent('POST', '/v1/me/payments').map(api.body).last, containsPair('mine', true));
    await snap(t, 'you-send-check');
    // No PIN, and no passkey: what to do, with a link to it; nothing of a
    // passkey, the web or a page You has not.
    expect(find.text('Set a PIN first'), findsOneWidget);
    expect(find.textContaining('passkey'), findsNothing);
    pinSet = true;
    await press(t, find.text('Set a PIN'));
    await Navigator.of(t.element(find.byType(PinScreen))).maybePop();
    await settle(t);
    await press(t, find.text('Pay ₦45,000'));
    expect(find.byType(PinPadSheet), findsOneWidget);
    await typePin(t, '1234');
    await settle(t);
    expect(api.sent('POST', '/v1/me/payments/p1/confirm').map(api.body).last, containsPair('pin', '1234'));
    onlyYou(api);
    await drain(t);
  });

  testWidgets('Bills on You: airtime from the person’s wallet, its key sent', (t) async {
    phone(t);
    final api = money();
    api.routes['GET /v1/me/bills/billers'] = (_) => {
      'billers': [biller('mtn', 'MTN', 'airtime'), biller('airtel', 'Airtel', 'airtime')],
    };
    api.routes['POST /v1/me/bills/purchases'] = (_) => answer({'payment': airtime('b6')}, 201);
    api.routes['POST /v1/me/payments/b6/confirm'] = (_) => _err(403, 'step_up', 'Confirm it with your PIN.', {'step_up': 'required', 'methods': ['pin'], 'pin_limit_kobo': 10000000});
    api.routes['GET /v1/me/payments/balance'] = (_) => {'available_kobo': 4530000, 'from': 'Taskiem wallet', 'wallet': true};
    final auth = api.auth();
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: Builder(builder: (c) => Center(child: GestureDetector(onTap: () => buyBills(c, auth.you), child: const Text('go'))))));
    await settle(t);
    await press(t, find.text('go'));
    await press(t, find.text('Airtime'));
    final boxes = find.byType(EditableText);
    await t.enterText(boxes.at(0), '0803 123 4567');
    await t.enterText(boxes.at(1), '500');
    await settle(t);
    await press(t, find.text('Continue'));
    final sent = api.sent('POST', '/v1/me/bills/purchases').single;
    expect(api.body(sent), {'category': 'airtime', 'biller_id': 'mtn', 'customer': '08031234567', 'amount_kobo': 50000, 'from': 'tools'});
    expect(sent.headers['Idempotency-Key'], isNotNull);
    expect(find.text('Pay ₦500'), findsOneWidget);
    onlyYou(api);
    await drain(t);
  });

  testWidgets('the Taskiem chat on You: its history, what is said, and Start something from a business’s command', (t) async {
    phone(t);
    final api = money();
    final history = <Map<String, dynamic>>[
      {'id': 'h1', 'channel': 'web', 'inbound': true, 'kind': 'text', 'text': 'balance', 'created_at': '2026-11-16T10:00:00Z'},
      {'id': 'h2', 'channel': 'web', 'inbound': false, 'kind': 'text', 'text': 'Your wallet holds ₦45,300.', 'created_at': '2026-11-16T10:00:01Z'},
    ];
    api.routes['GET /v1/me/taskiem-chat'] = (_) => {'messages': history};
    api.routes['GET /v1/me/chat/actions'] = (_) => {'topics': <Object>[]};
    api.routes['POST /v1/me/taskiem-chat'] = (r) => {
      'messages': [
        {'id': 'h3', 'channel': 'web', 'inbound': true, 'kind': 'text', 'text': api.body(r)['text'], 'created_at': '2026-11-16T10:01:00Z'},
        {
          'id': 'h4',
          'channel': 'web',
          'inbound': false,
          'kind': 'text',
          'text': 'That is for a business. Start something to have one.',
          'created_at': '2026-11-16T10:01:01Z',
          'buttons': [
            {'id': 'you:start', 'title': 'Start something'},
          ],
        },
      ],
    };
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: YouTaskiemScreen(auth: api.auth(), follow: false, now: () => at)));
    await settle(t);
    expect(find.byType(TaskiemScreen), findsOneWidget);
    await snap(t, 'you-taskiem-open');
    expect(find.textContaining('Your wallet holds ₦45,300.', findRichText: true), findsOneWidget);
    await looks(t, 'you-taskiem');
    await t.enterText(find.byType(EditableText).last, 'record a sale');
    await t.pump();
    await press(t, find.bySemanticsLabel('Send'));
    expect(api.sent('POST', '/v1/me/taskiem-chat').map(api.body).single, {'text': 'record a sale'});
    expect(find.textContaining('That is for a business. Start something to have one.', findRichText: true), findsOneWidget);
    await snap(t, 'you-taskiem');
    await press(t, find.text('Start something').last);
    expect(find.byType(StartSomethingScreen), findsOneWidget);
    expect(api.sent('POST', '/v1/me/taskiem-chat'), hasLength(1), reason: 'the button opens Start something; nothing is said');
    onlyYou(api);
    await drain(t);
  });

  testWidgets('the Taskiem chat on You: a voice note goes to You’s own address; a photo is not read there', (t) async {
    phone(t);
    final api = money();
    api.routes['GET /v1/me/taskiem-chat'] = (_) => {'messages': <Object>[]};
    api.routes['GET /v1/me/chat/actions'] = (_) => {'topics': <Object>[]};
    api.routes['POST /v1/me/taskiem-chat/files'] = (_) => {
      'messages': [
        {'id': 'v1', 'channel': 'web', 'inbound': true, 'kind': 'voice', 'text': 'balance', 'created_at': '2026-11-16T10:01:00Z'},
        {'id': 'v2', 'channel': 'web', 'inbound': false, 'kind': 'text', 'text': 'Your Taskiem wallet holds ₦45,300 now.', 'created_at': '2026-11-16T10:01:01Z', 'heard': {'words': 'balance'}},
      ],
    };
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: YouTaskiemScreen(auth: api.auth(), follow: false, now: () => at)));
    await settle(t);
    final data = t.widget<TaskiemScreen>(find.byType(TaskiemScreen)).data;
    await t.runAsync(() => data.sendFile(PickedFile(bytes: Uint8List.fromList(utf8.encode('OggS')), name: 'voice-note.ogg', type: 'audio/ogg'), ''));
    await settle(t);
    expect(api.sent('POST', '/v1/me/taskiem-chat/files'), hasLength(1));
    expect(find.textContaining('Your Taskiem wallet holds ₦45,300 now.', findRichText: true), findsOneWidget);
    // A photo: not sent, said in words.
    await t.runAsync(() => data.sendFile(PickedFile(bytes: Uint8List.fromList([0xff, 0xd8, 0xff]), name: 'cake.jpg', type: 'image/jpeg'), ''));
    await settle(t);
    expect(api.sent('POST', '/v1/me/taskiem-chat/files'), hasLength(1));
    expect(data.error, 'Photos are not read here. Write it instead.');
    onlyYou(api);
    await drain(t);
  });

  testWidgets('Smartos on You: the person’s own, made main and ungrouped at /v1/me/saved', (t) async {
    phone(t);
    final api = you();
    var parts = [part(gtb('adeyemi-gtb', 'mine'), 'GTB'), part(opay('mine'), 'Opay', main: false), part(mtn('mine'), 'MTN')];
    api.routes['GET /v1/me/saved'] = (_) => {'saved': [smarto(parts, owner: 'mine'), gtb('adeyemi-gtb', 'mine'), opay('mine'), mtn('mine')], 'limit': 2000};
    api.routes['GET /v1/me/saved-kinds'] = (_) => {'kinds': <Object>[], 'limit': 40, 'starters': <Object>[], 'to_change': true};
    api.routes['PUT /v1/me/saved/m1/parts'] = (r) {
      final sent = (api.body(r)['parts'] as List).cast<Map<String, dynamic>>();
      final all = {for (final x in parts) x['id']: x};
      parts = [for (final p in sent) {...all[p['id']]!, 'label': p['label'], 'main': p['main']}];
      return {'saved': smarto(parts, owner: 'mine')};
    };
    api.routes['POST /v1/me/saved/m1/ungroup'] = (_) => http.Response('', 204);
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: SavedAccountsPage(auth: api.auth(), mine: true)));
    await settle(t);
    await press(t, find.text('@adeyemi · GTB, Opay, MTN'));
    await press(t, find.text('Opay'));
    await press(t, find.text('Make main'));
    expect(api.body(api.sent('PUT', '/v1/me/saved/m1/parts').last)['parts'], [
      {'id': 'a1', 'label': 'GTB', 'main': false},
      {'id': 'a2', 'label': 'Opay', 'main': true},
      {'id': 'p1', 'label': 'MTN', 'main': true},
    ]);
    await t.pump(const Duration(seconds: 7)); // the notice over the sheet's end gone
    await settle(t);
    await press(t, find.text('Ungroup'));
    await press(t, find.text('Ungroup').last);
    expect(api.sent('POST', '/v1/me/saved/m1/ungroup'), hasLength(1));
    onlyYou(api);
    await drain(t);
  });

  test('refusals of the person’s money are titled in plain words by their code', () {
    String title(String code) => youRefusalTitle(ApiError(409, {'code': code, 'error': 'x'}));
    expect(title('tier_limit'), 'Over your wallet’s limit');
    expect(title('over_daily_limit'), 'Over your daily limit');
    expect(title('pin_limit'), 'Over what your PIN can send');
    expect(title('fingerprint_limit'), 'Over what your fingerprint can send');
    expect(title('not_enough'), 'Not enough in your wallet');
    expect(title('no_wallet'), 'Open your wallet first');
    expect(title('wallet_closed'), 'Your wallet is closed');
    expect(title('on_hold'), 'Your wallet is on hold');
    expect(title('payouts_held'), 'Payments out are paused');
    expect(title('key_reused'), 'Start again');
    // Every refusal of the person's money, and paying from the wallet, has
    // a title of its own (phase 5's table and bank_account_new).
    for (final c in [
      'no_number', 'no_bank_account', 'bank_account_unchecked', 'bank_account_new', 'bank_account_changed', 'not_your_name', 'no_such_account', //
      'slow_down', 'provider', 'pin_wrong', 'pin_locked', 'no_pin', 'passkey_wrong', 'fingerprint_wrong', 'fingerprint_expired', 'short', 'not_on_you',
    ]) {
      expect(title(c), isNot('Not sent'), reason: c);
    }
    expect(title('no_bank_account'), 'Add your bank account first');
    expect(title('bank_account_new'), 'Your bank account is new');
    // No technical words (docs/spec/no-technical-steps.md).
    for (final c in ['tier_limit', 'over_daily_limit', 'pin_limit', 'not_enough', 'no_wallet', 'wallet_closed', 'on_hold', 'key_reused', 'something_else']) {
      expect(title(c), isNot(matches(RegExp(r'tier|code|key|kobo|limit_|error|idempot', caseSensitive: false))), reason: c);
    }
  });

  // Guidelines: large text cuts nothing, and what can be pressed is
  // labelled and big enough.
  testWidgets('the wallet, before and after, and the daily limit: large text and what can be pressed', (t) async {
    for (final home in [
      (Api a) => YouWalletPage(auth: a.auth(), now: () => at),
      (Api a) => YouPayLimitPage(auth: a.auth()),
    ]) {
      for (final w in [wallet(), wallet(open: false)]) {
        final api = money(w: w);
        api.routes['GET /v1/me/pay-limit'] = (_) => {'daily_limit_kobo': 2000000, 'spent_today_kobo': 500000};
        await expectLargeText(t, TaskiemApp(mode: TkMode.light, home: home(api)), drive: settle);
        await drain(t);
      }
    }
  });
}

/// The phone's fingerprint, stood in: the key is there, signing fails as
/// [fails] (closed, or the phone locked it).
class _Keys implements PayKeyPlatform {
  _Keys(this.fails);
  final Exception fails;
  @override
  Future<bool> available() async => true;
  @override
  Future<String> create(String alias, {required String prompt}) async => 'PUB';
  @override
  Future<String> sign(String alias, String words, {required String prompt}) async => throw fails;
  @override
  Future<void> remove(String alias) async {}
}
