// The Wallet on You (docs/spec/personal-money.md §7): the person's own
// Taskiem wallet, as a business's Wallet tab shows the business's.
//
//   - Before a wallet: one page, what it is for and Open my wallet (their
//     email and BVN, why each is asked; OpenWalletSheet, given `auth.you`).
//     A wallet opened whose number did not come yet is finished with Try
//     again (POST /v1/me/wallet with no body: nothing asked again).
//   - After: the business's balance card (TkBalanceCard) with the
//     wallet's own number to add money to, Add money, Send (the business's
//     Pay sheet on `auth.you`), Withdraw (the business's Withdraw page, to
//     Your bank account only) and Airtime and bills; the latest movements
//     with See all (the business's Transactions on `auth.you`); then Your
//     bank account, Daily limit, the wallet's limits in words, Statement.
//   - Withdraw is confirmed with the fingerprint, the PIN or a passkey (the
//     server's `step_up` answer says which), with one Idempotency-Key per
//     withdrawal, then followed by its run until it is paid, failed or not
//     known (GET /v1/me/wallet/withdrawals/{run}).
//
// `auth` here is the person; every money call goes through `auth.you`
// (lib/app/you_money.dart), never a business's.

import 'dart:async';

import 'package:flutter/widgets.dart';

import '../api/api.g.dart';
import '../api/transport.dart';
import '../app/auth.dart';
import '../app/passkey.dart';
import '../app/pay_key.dart';
import '../app/you_money.dart' show RequestKey;
import '../kit/balance.dart';
import '../kit/forms.dart' show errorWords;
import '../kit/kit.dart';
import '../kit/list.dart' show TkLoading;
import '../kit/look.dart';
import '../kit/mobile.dart';
import '../kit/modal.dart' show showTkToast;
import '../kit/open.dart';
import '../kit/open_money.dart' show showTkOpenSheet;
import '../kit/page.dart' show TkPageScreen;
import '../kit/sheet.dart';
import '../theme/look.dart';
import '../theme/theme.dart';
import 'approve.dart' show TkTextBox;
import 'bills.dart' show buyBills;
import 'chat_link_page.dart' show shareWords;
import 'deal.dart' show dealKobo;
import 'people_cards.dart' show PayoutAccountPage;
import 'pay_sheet.dart' show openPay;
import 'pin_pad.dart';
import 'saved_accounts.dart' show OpenWalletSheet;
import 'transactions_page.dart' show Movement, TxFilter, openTransaction, openTransactions, showTxExport, txRow;
import 'wallet_page.dart' show openWalletSend, accountWords, copyAccount, readWalletHidden, showAddMoneyTo, toggleWalletHidden, walletHidden;
import 'withdraw.dart' show WithdrawPage, YouWithdrawChanged, YouWithdrawTo;
import 'words.dart' show naira;

// --- what the wallet says ---

/// The person's wallet, as GET /v1/me/wallet says it.
class YouWalletView {
  YouWalletView(this.raw);
  final YouWallet raw;

  Map<String, dynamic>? get _w => raw.wallet is Map ? (raw.wallet as Map).cast<String, dynamic>() : null;

  /// Opened (whether or not its number came).
  bool get open => _w != null;
  bool get available => raw.available;

  /// Open, but its number did not come yet: Try again finishes it.
  bool get finish => raw.finish == true;
  int? get balance => (_w?['balance_kobo'] as num?)?.toInt();
  String? get balanceProblem => _w?['balance_problem'] as String?;
  String? get number => _w?['account_number'] as String?;
  String get bank => (_w?['bank_name'] as String?) ?? '';
  String get name => (_w?['account_name'] as String?) ?? '';
  String? get accountProblem => _w?['account_problem'] as String?;

  /// active, on_hold or closed.
  String get status => (_w?['status'] as String?) ?? 'active';

  /// Whose hold stops payments out of it now: 'one' (its own), 'everyone',
  /// or null for none.
  String? get payoutsHeld => _w?['payouts_held'] as String?;

  /// The tier's limits in words ("Up to ₦50,000 a payment and ₦50,000 a
  /// day."), when the tier has them.
  String? get limits {
    final l = _w?['limits'];
    return l is Map && l['words'] is String ? l['words'] as String : null;
  }

  TkAccount? get account {
    final n = number;
    return n == null || n.isEmpty ? null : (bank: bank, number: n, name: name);
  }

  /// Your bank account, where withdrawals go.
  YouBankAccount? get to => raw.withdrawTo is Map ? YouBankAccount.fromJson((raw.withdrawTo as Map).cast<String, dynamic>()) : null;
  /// The room All of it leaves for the bank's fee, which comes on top.
  int get feeAllowance => raw.feeAllowanceKobo ?? 0;
  int? get payLimit => (raw.payLimitKobo as num?)?.toInt();
  String why(String k) => (raw.why[k] as String?) ?? '';
}

/// "Ada Obi · GTBank ••6789".
String bankLine(YouBankAccount b) => '${b.accountName} · ${b.bank} ${b.accountNumber.length > 4 ? '••${b.accountNumber.substring(b.accountNumber.length - 4)}' : b.accountNumber}';

// --- refusals in plain words ---

/// A refusal of the person's money, by its code (api/you_wallet.go,
/// you_pay.go): the title it is shown under; its line is the server's own
/// words, in plain words already.
String youRefusalTitle(ApiError e) => switch (e.body['code']) {
  'tier_limit' => 'Over your wallet’s limit',
  'over_daily_limit' => 'Over your daily limit',
  'pin_limit' => 'Over what your PIN can send',
  'fingerprint_limit' => 'Over what your fingerprint can send',
  'not_enough' || 'short' => 'Not enough in your wallet',
  'no_wallet' => 'Open your wallet first',
  'no_number' => 'Your account number is not ready',
  'wallet_closed' => 'Your wallet is closed',
  'on_hold' => 'Your wallet is on hold',
  'payouts_held' => 'Payments out are paused',
  'key_reused' => 'Start again',
  'no_bank_account' => 'Add your bank account first',
  'bank_account_unchecked' => 'Check your bank account',
  'bank_account_new' => 'Your bank account is new',
  'bank_account_changed' => 'Your bank account changed',
  'not_your_name' => 'Not in your name',
  'no_such_account' => 'The bank found no such account',
  'pin_wrong' => 'Wrong PIN',
  'pin_locked' => 'Your PIN is locked',
  'no_pin' => 'No PIN yet',
  'passkey_wrong' => 'Passkey not accepted',
  'fingerprint_wrong' => 'Fingerprint not accepted',
  'fingerprint_expired' => 'Too slow: try again',
  'slow_down' => 'Too many tries',
  'provider' => 'The bank did not answer',
  'not_on_you' => 'That is for a business',
  _ => 'Not sent',
};

// --- PIN or passkey, as the server asks ---

/// [call] as is; when the server asks for a step up (403 `step_up`, a
/// change to Your bank account, a higher daily limit), the PIN sheet (or a
/// passkey from it, or a passkey alone when the PIN cannot), asked for
/// [operation] on the person's own money, and [call] again with it. Null
/// when the person closed the sheet.
Future<T?> youProved<T>(BuildContext context, Auth auth, String operation, String line, Future<T> Function(String? pin, Map<String, dynamic>? passkey) call) async {
  try {
    return await call(null, null);
  } on ApiError catch (e) {
    if (e.status != 403 || e.body['code'] != 'step_up' || !context.mounted) rethrow;
    final methods = ((e.body['methods'] as List?) ?? const []).whereType<String>().toSet();
    final money = auth.you;
    Future<T> byPasskey() async => call(null, await passkeyProof(money, operation, ''));
    if (!methods.contains('pin')) {
      if (methods.contains('passkey')) return await byPasskey();
      rethrow;
    }
    T? got;
    Object? refused;
    final outcome = await askPin(
      context,
      PinAsk(
        line: line,
        passkey: methods.contains('passkey'),
        submit: (digits) async {
          try {
            got = await call(digits, null);
            return const PinOk();
          } on ApiError catch (e) {
            if (e.body['code'] == 'pin_wrong') return PinWrong(e.message);
            refused = e;
            return const PinStop();
          } on Object catch (e) {
            // No answer: said where it was asked for, the pad not left checking.
            refused = e;
            return const PinStop();
          }
        },
      ),
    );
    if (outcome == PinOutcome.passkey) return await byPasskey();
    if (outcome == PinOutcome.forgot && context.mounted) openPinSettings(context, auth);
    if (refused != null) throw refused!;
    return got;
  }
}

// --- the tab ---

class YouWalletPage extends StatelessWidget {
  const YouWalletPage({super.key, required this.auth, this.now, this.tab = true, this.backLabel = 'Back', this.shown});

  /// The person (their money is `auth.you`).
  final Auth auth;
  final DateTime Function()? now;
  final bool tab;
  final String backLabel;

  /// Told each time the tab is shown again (kept in the tabs' stack, it
  /// would otherwise show what it read first): read again.
  final Listenable? shown;

  // The open look (docs/spec/mobile-app-look.md, "The open look").
  @override
  Widget build(BuildContext context) => TkOpen(child: _YouWalletPageOpen(this));
}

class _YouWalletPageOpen extends StatefulWidget {
  const _YouWalletPageOpen(this.page);
  final YouWalletPage page;

  @override
  State<_YouWalletPageOpen> createState() => _YouWalletPageState();
}

class _YouWalletPageState extends State<_YouWalletPageOpen> {
  YouWalletPage get _page => widget.page;
  YouWalletView? _w;
  List<Movement>? _recent;
  String? _error;
  bool _busy = false;

  Auth get _money => _page.auth.you;
  DateTime get _now => (_page.now ?? DateTime.now)();

  @override
  void initState() {
    super.initState();
    _page.shown?.addListener(_shownAgain);
    unawaited(readWalletHidden(_page.auth));
    _load();
  }

  @override
  void dispose() {
    _page.shown?.removeListener(_shownAgain);
    super.dispose();
  }

  void _shownAgain() => unawaited(_load());

  Future<void> _load() async {
    try {
      final w = YouWalletView(await _money.api.getYouWallet());
      if (!mounted) return;
      setState(() => (_w = w, _error = null));
      // On hold or closed, the server keeps its movements to itself (423,
      // 409): not asked, so not shown as an error under the callout.
      if (!w.open || w.status != 'active') return;
      final r = await _money.api.listMoneyEntries(movements: 'true', limit: '8');
      if (mounted) setState(() => _recent = r.entries);
    } on Object catch (e) {
      if (mounted) setState(() => _error = errorWords(e));
    }
  }

  Future<void> _open(YouWalletView w) async {
    final opened = await showTkOpenSheet<bool>(context, (_) => OpenWalletSheet(auth: _money, why: w.raw.why));
    if (opened == true && mounted) {
      showTkToast(context, 'Your Taskiem wallet is open');
      await _load();
    }
  }

  /// The number did not come: asked again, with nothing asked of the
  /// person (POST /v1/me/wallet with no body).
  Future<void> _finish() async {
    setState(() => _busy = true);
    try {
      final w = YouWalletView(YouWallet.fromJson((await _money.transport.send('POST', '/v1/me/wallet'))! as Map<String, dynamic>));
      if (mounted) setState(() => _w = w);
      await _load();
    } on Object catch (e) {
      if (mounted) showTkToast(context, errorWords(e), error: true);
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  Future<void> _addMoney(YouWalletView w) {
    final a = w.account;
    if (a == null) {
      showTkToast(context, w.accountProblem ?? 'Your account number is on its way. Try again in a minute.');
      return Future.value();
    }
    return showAddMoneyTo(context, a, then: 'It shows in Transactions, and you are told when it comes in.');
  }

  Future<void> _withdraw(YouWalletView w) async {
    if (await openYouWithdraw(context, _page.auth, w, now: _page.now)) await _load();
  }

  Future<void> _bills() async {
    if (await buyBills(context, _money) != null) await _load();
  }

  Future<void> _bankAccount() async {
    await Navigator.of(context).push(TkRoute<void>(pageBuilder: (_, _, _) => PayoutAccountPage(auth: _page.auth, backLabel: 'Back to Wallet')));
    await _load();
  }

  Future<void> _limit() async {
    await Navigator.of(context).push(TkRoute<void>(pageBuilder: (_, _, _) => YouPayLimitPage(auth: _page.auth)));
    await _load();
  }

  @override
  Widget build(BuildContext context) {
    final look = TkLook.of(context);
    final w = _w;
    return TkPageScreen(
      title: 'Wallet',
      back: !_page.tab,
      backLabel: _page.backLabel,
      description: 'Your own Taskiem wallet: what it holds, its own account number to add money to, and what moved in and out of it. Send pays anyone’s bank account or Taskiem wallet; Withdraw sends your money to your own bank account. Only you see it: no business does.',
      onRefresh: _load,
      // On the page's green, edge to edge: the balance, or before a wallet
      // what one is and Open my wallet.
      hero: w == null
          ? (_error != null ? null : const TkBalanceCard(label: 'Taskiem wallet', caption: 'Available balance', amount: '₦ …', line: 'Reading your balance…'))
          : (w.open ? _balance(w) : _offer(w)),
      children: [
        if (_error != null && w == null) TkCallout(leading: TkSquare('b-alert', color: look.red), title: _error!, color: look.red, subLines: 3, button: 'Try again', onPressed: _load),
        if (w != null && !w.open) ..._before(w),
        if (w != null && w.open) ..._after(w),
      ],
    );
  }

  /// No wallet yet: what one is, and Open my wallet.
  Widget _offer(YouWalletView w) => Builder(
    builder: (context) {
      final t = TkTheme.tokens(context);
      const title = 'A wallet of your own';
      return Padding(
        padding: const EdgeInsets.fromLTRB(20, 18, 20, 26),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            ConstrainedBox(
              constraints: const BoxConstraints(maxWidth: 240),
              child: Align(
                alignment: Alignment.centerLeft,
                child: SizedBox(width: 240 * MediaQuery.textScalerOf(context).scale(10) / 10, child: Semantics(header: true, child: Text(title, style: tkOpenType(title, size: 30, lineHeight: 1.12, color: t.text)))),
              ),
            ),
            const SizedBox(height: 12),
            Text(
              w.available ? 'Your own account number to receive money, and money sent from it to anyone, from this phone.' : 'Taskiem cannot open wallets here yet.',
              style: tkText(size: 15.5, lineHeight: 1.45, color: t.muted),
            ),
            if (w.available) ...[const SizedBox(height: 24), TkCta(label: 'Open my wallet', onTap: () => _open(w))],
          ],
        ),
      );
    },
  );

  /// What a wallet gives, and what opening it asks.
  List<Widget> _before(YouWalletView w) {
    return [
      if (w.available) ...[
        TkSection(
          title: 'What you get',
          inset: 56,
          children: [
            TkListRow(title: 'Your own account number', sub: 'Anyone can send money to it, from any bank', icon: 'b-bank', chevron: false),
            TkListRow(title: 'Send and withdraw', sub: 'Any bank; free to Taskiem wallets', icon: 'b-send', chevron: false),
            TkListRow(title: 'Airtime, data and bills', sub: 'Electricity and TV too', icon: 'b-phone', chevron: false),
            TkListRow(title: 'Limits to start', sub: 'Up to ₦50,000 a payment and ₦50,000 a day', icon: 'b-lock', chevron: false),
          ],
        ),
        TkSection(
          title: 'What opening asks',
          inset: 56,
          children: [
            TkListRow(title: 'Your email', sub: w.why('email'), icon: 'b-mail', chevron: false, subLines: 3),
            TkListRow(title: 'Your BVN', sub: w.why('bvn'), icon: 'b-key', chevron: false, subLines: 3),
          ],
        ),
      ],
    ];
  }

  /// What it holds, its account number, and what can be done with it.
  Widget _balance(YouWalletView w) {
    final a = w.account;
    final held = w.status != 'active';
    // Without its account number (to finish), nothing can leave it yet.
    final off = held || w.finish || a == null;
    return ValueListenableBuilder<bool>(
        valueListenable: walletHidden,
        builder: (context, hidden, _) {
          final b = w.balance;
          return TkBalanceCard(
            label: 'Taskiem wallet',
            caption: 'Available balance',
            amount: b != null ? naira(b) : 'Not read',
            hidden: hidden && b != null,
            onToggle: b == null ? null : () => toggleWalletHidden(_page.auth),
            line: b == null ? (w.balanceProblem ?? 'The balance could not be read just now. Pull down to try again.') : null,
            account: a,
            accountLine: a != null ? null : (w.accountProblem ?? 'Your account number is on its way.'),
            onCopy: a == null ? null : () => copyAccount(context, a),
            onShare: a == null ? null : () => shareWords(accountWords(a)),
            actions: [
              (icon: 'b-plus', label: 'Add money', semantics: 'Add money: your account number', onTap: held ? null : () => _addMoney(w)),
              (
                icon: 'b-send',
                label: 'Send',
                semantics: 'Send money',
                // The ways You may pay (a bank account, a saved person; never
                // several at once) in a sheet, as the Wallet's.
                onTap: off
                    ? null
                    : () async {
                        if (await openWalletSend(context, _money)) await _load();
                      },
              ),
              (icon: 'b-out', label: 'Withdraw', semantics: 'Withdraw to your bank account', onTap: off ? null : () => _withdraw(w)),
              (icon: 'b-bolt', label: 'Bills', semantics: 'Airtime, data and bills', onTap: off ? null : _bills),
            ],
          );
        },
      );
  }

  List<Widget> _after(YouWalletView w) {
    final look = TkLook.of(context);
    final a = w.account;
    final recent = _recent;
    final to = w.to;
    final held = w.status != 'active';
    final limit = w.payLimit;
    return [
      if (w.finish || a == null)
        TkCallout(
          leading: TkSquare('b-clock', color: look.teal),
          title: 'Your account number is on its way',
          sub: 'The bank has not given it yet. Finish asks again: nothing is asked of you again.',
          color: look.teal,
          subLines: 3,
          button: _busy ? 'Asking…' : 'Finish',
          onPressed: _busy ? null : _finish,
        ),
      if (held)
        TkCallout(
          leading: TkSquare('b-lock', color: look.orange),
          title: w.status == 'closed' ? 'Your wallet is closed' : 'Your wallet is on hold',
          sub: w.status == 'closed' ? 'Nothing can be paid or bought from it.' : 'Nothing can be paid or bought from it for now. Write to Taskiem’s support to know why.',
          color: look.orange,
          subLines: 3,
        ),
      if (!held && w.payoutsHeld != null)
        TkCallout(
          leading: TkSquare('b-lock', color: look.orange),
          title: 'Payments out are paused',
          sub: w.payoutsHeld == 'everyone'
              ? 'Taskiem has paused them for everyone for now. Money still comes in.'
              : 'Taskiem has paused them for this wallet. Money still comes in. Write to Taskiem’s support to know why.',
          color: look.orange,
          subLines: 3,
        ),
      if (!held && recent == null && _error == null) const TkLoading(rows: 3, label: 'Loading the transactions…'),
      if (!held && _error != null) TkCallout(leading: TkSquare('b-alert', color: look.red), title: _error!, color: look.red, subLines: 3),
      if (!held && recent != null)
        TkSection(
          title: 'Recent transactions',
          inset: 56,
          onSeeAll: () => openTransactions(context, _money, backLabel: 'Back to Wallet', now: _page.now),
          seeAllLabel: 'See all transactions',
          empty: 'No money has moved yet. It shows here as it comes in and goes out.',
          children: [for (final m in recent.take(8)) txRow(context, m, now: _now, onTap: () => openTransaction(context, _money, m, now: _page.now))],
        ),
      TkSection(
        title: 'Your wallet',
        inset: 56,
        children: [
          TkListRow(
            title: 'Your bank account',
            sub: to == null ? 'Where withdrawals go' : (to.checked ? bankLine(to) : '${bankLine(to)} · Not checked by the bank'),
            icon: 'b-bank',
            square: look.violet,
            onTap: _bankAccount,
          ),
          TkListRow(
            title: 'Daily limit',
            sub: limit == null ? 'None of your own' : '${naira(limit)} a day, set by you',
            icon: 'b-gauge',
            square: look.blue,
            onTap: _limit,
          ),
          if (w.limits != null) TkListRow(title: 'Wallet limits', sub: w.limits!, icon: 'b-shield', chevron: false, subLines: 3),
          // On hold or closed the server gives no statement: not offered.
          if (!held) TkListRow(
            title: 'Statement',
            sub: 'A PDF or CSV of your wallet, for any period',
            icon: 'b-download',
            square: look.teal,
            onTap: () => showTxExport(context, _money, const TxFilter(period: 'month'), now: _now),
          ),
        ],
      ),
    ];
  }
}

// --- withdraw ---

/// Withdraw on You: to Your bank account (chosen first when there is
/// none, or the bank did not name it), the business's Withdraw page with
/// the person's account, then its own confirming page. True once a
/// withdrawal was started.
Future<bool> openYouWithdraw(BuildContext context, Auth auth, YouWalletView w, {DateTime Function()? now}) async {
  YouWithdrawTo? toOf(YouBankAccount? b) =>
      b == null || !b.checked ? null : (name: b.accountName, bank: b.bank, number: b.accountNumber, limits: w.limits, from: b.withdrawFrom);
  Future<YouWithdrawChanged> change(BuildContext context) async {
    await Navigator.of(context).push(TkRoute<void>(pageBuilder: (_, _, _) => PayoutAccountPage(auth: auth, backLabel: 'Back to Withdraw')));
    try {
      return (read: true, to: toOf(YouWalletView(await auth.you.api.getYouWallet()).to));
    } on Object {
      return (read: false, to: null);
    }
  }

  var to = toOf(w.to);
  if (to == null) {
    to = (await change(context)).to;
    if (to == null || !context.mounted) return false;
  }
  // One key per withdrawal, kept here (not on the confirming page) and
  // tied to the amount and the account: going back from Confirm and
  // pressing again, or asking again after the network failed, sends the
  // same key, so it is made once; a new one for another amount, or once
  // one was made.
  final key = RequestKey(prefix: 'wd');
  final done = await openPay<bool>(
    context,
    (_) => WithdrawPage(
      auth: auth.you,
      available: w.balance,
      feeKobo: w.feeAllowance,
      you: (
        to: to!,
        change: change,
        confirm: (to, kobo) => YouWithdrawConfirmPage(auth: auth, to: to, amountKobo: kobo, requestKey: key),
        now: now ?? DateTime.now,
      ),
    ),
  );
  return done == true;
}

/// Confirm a withdrawal on You: the amount large, to whom; Withdraw asks
/// the way the server takes (the fingerprint on this phone, the PIN, or a
/// passkey), then follows it until it ends.
class YouWithdrawConfirmPage extends StatelessWidget {
  const YouWithdrawConfirmPage({super.key, required this.auth, required this.to, required this.amountKobo, this.requestKey, this.every = const Duration(seconds: 3)});
  final Auth auth;
  final YouWithdrawTo to;
  final int amountKobo;

  /// The withdrawal's key, held by the page before (Withdraw): the same
  /// amount to the same account asked again takes the same key until one
  /// was made. Its own when not given.
  final RequestKey? requestKey;

  /// How often a withdrawal on its way is asked about.
  final Duration every;

  @override
  Widget build(BuildContext context) => TkOpen(child: _YouWithdrawConfirmPage(this));
}

class _YouWithdrawConfirmPage extends StatefulWidget {
  const _YouWithdrawConfirmPage(this.page);
  final YouWithdrawConfirmPage page;

  @override
  State<_YouWithdrawConfirmPage> createState() => _YouWithdrawConfirmPageState();
}

class _YouWithdrawConfirmPageState extends State<_YouWithdrawConfirmPage> {
  YouWithdrawConfirmPage get _page => widget.page;

  // One key for this withdrawal (the page before's, when given): asked
  // again (Try again, back and Withdraw again), never twice.
  late final RequestKey _keys = _page.requestKey ?? RequestKey(prefix: 'wd');
  String get _key => _keys.of({'amount_kobo': _page.amountKobo, 'to': _page.to.number});
  bool _busy = false;
  String? _error;
  String _errorTitle = 'Not sent';
  // The network failed while it was asked: it may have reached Taskiem.
  // Asked again with its key (no proof: only one made is answered) until
  // Taskiem says.
  bool _unknown = false;
  Timer? _check;
  YouWithdrawalState? _state;
  YouWithdrawal? _started;
  Timer? _follow;

  Auth get _money => _page.auth.you;

  @override
  void dispose() {
    _follow?.cancel();
    _check?.cancel();
    super.dispose();
  }

  Future<YouWithdrawal> _send({String? pin, Map<String, dynamic>? passkey, YouWithdrawRequestFingerprint? fingerprint}) =>
      _money.api.youWithdraw(body: YouWithdrawRequest(amountKobo: _page.amountKobo, pin: pin, passkey: passkey, fingerprint: fingerprint), idempotencyKey: _key);

  /// Whether [e] leaves it unknown whether the withdrawal reached Taskiem:
  /// no answer, or the server failed while it was asked.
  static bool _mayHaveReached(Object e) => e is ApiError ? e.status == 0 || e.status >= 500 : e is! PasskeyCancelled;

  void _refused(Object e) {
    _check?.cancel();
    _unknown = _mayHaveReached(e);
    if (_unknown) {
      _errorTitle = 'Not known yet';
      _error = 'It may have reached Taskiem. Taskiem is asked again; it is never sent twice.';
      _check = Timer.periodic(_page.every, (_) => unawaited(_ask()));
    } else if (e is ApiError) {
      _errorTitle = youRefusalTitle(e);
      _error = e.message;
    } else {
      _errorTitle = 'Not sent';
      _error = errorWords(e);
    }
  }

  /// After the network failed: asked again with its key and no proof. One
  /// made is answered as it stands (then followed); asked for a proof, it
  /// did not reach Taskiem.
  Future<void> _ask() async {
    if (_busy || !_unknown) return;
    try {
      final got = await _send();
      _check?.cancel();
      if (mounted) _started_(got);
    } on ApiError catch (e) {
      if (_mayHaveReached(e)) return;
      _check?.cancel();
      if (!mounted) return;
      setState(() {
        _unknown = false;
        if (e.status == 403 && e.body['code'] == 'step_up') {
          _errorTitle = 'Not sent';
          _error = 'It did not reach Taskiem: nothing left your wallet. Try again.';
        } else {
          _refused(e);
        }
      });
    } on Object {
      // Still no answer: asked again in a moment.
    }
  }

  /// Withdraw: asked with no proof first (a withdrawal asked again with
  /// its key is answered as it stands); then the way the server takes.
  Future<void> _withdraw() async {
    _check?.cancel();
    setState(() => (_busy = true, _error = null, _unknown = false));
    try {
      YouWithdrawal? got;
      try {
        got = await _send();
      } on ApiError catch (e) {
        if (e.status != 403 || e.body['code'] != 'step_up') rethrow;
        got = await _prove(((e.body['methods'] as List?) ?? const []).whereType<String>().toSet(), e.body['fingerprint_limit_kobo'], e.body['pin_limit_kobo'], e);
      }
      if (got != null && mounted) _started_(got);
    } on PasskeyCancelled {
      // Closed the phone's passkey sheet: nothing asked for.
    } on Object catch (e) {
      if (mounted) setState(() => _refused(e));
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  Future<YouWithdrawal?> _prove(Set<String> methods, Object? fpLimit, Object? pinLimit, ApiError asked) async {
    final fpKey = await payKeyHere(_money);
    final fpFits = fpKey != null && methods.contains('fingerprint') && (fpLimit is! num || _page.amountKobo <= fpLimit);
    // Why the fingerprint did not do it, said on the PIN's sheet.
    String? fpWhy;
    if (fpFits) {
      try {
        return await _send(fingerprint: await withdrawFingerprintProof(_money, _page.amountKobo, _key));
      } on ApiError catch (e) {
        if (e.body['code'] != 'fingerprint_limit' && e.body['code'] != 'no_fingerprint') rethrow;
        // The fingerprint cannot send this one: the PIN or a passkey.
        fpWhy = e.message;
      } on FingerprintCancelled {
        // Closed the fingerprint's prompt: the PIN or a passkey instead,
        // as a payment's confirm does.
      } on FingerprintUnavailable catch (e) {
        fpWhy = e.message;
      } on FingerprintGone catch (e) {
        fpWhy = e.message;
      }
    }
    if (!mounted) return null;
    // Over what the PIN can confirm now: the passkey, or said first.
    final overPin = pinLimit is num && _page.amountKobo > pinLimit;
    if (!methods.contains('pin') || overPin) {
      if (methods.contains('passkey')) return _send(passkey: await passkeyProof(_money, 'you.withdraw', ''));
      if (overPin && methods.contains('pin')) {
        throw ApiError(403, {
          'error': 'Your PIN can confirm up to ${naira(pinLimit.toInt())} more today. Withdraw less.',
          'code': 'pin_limit',
        });
      }
      // No PIN, or one locked for now: the server says which, and what to do.
      throw ApiError(403, {'error': methods.isEmpty ? asked.message : 'Set a PIN in Settings to withdraw from this phone.', 'code': asked.body['pin_why'] is String ? asked.body['pin_why'] : 'no_pin'});
    }
    YouWithdrawal? got;
    Object? refused;
    final outcome = await askPin(
      context,
      PinAsk(
        line: 'Withdraw ${naira(_page.amountKobo)} to ${_page.to.name}',
        note: fpWhy,
        passkey: methods.contains('passkey'),
        submit: (digits) async {
          try {
            got = await _send(pin: digits);
            return const PinOk();
          } on ApiError catch (e) {
            if (e.body['code'] == 'pin_wrong') return PinWrong(e.message);
            refused = e;
            return const PinStop();
          } on Object catch (e) {
            refused = e;
            return const PinStop();
          }
        },
      ),
    );
    switch (outcome) {
      case PinOutcome.done:
        return got;
      case PinOutcome.passkey:
        return _send(passkey: await passkeyProof(_money, 'you.withdraw', ''));
      case PinOutcome.forgot:
        if (mounted) openPinSettings(context, _page.auth);
        return null;
      case PinOutcome.fingerprint:
      case PinOutcome.cancelled:
        if (refused != null) throw refused!;
        return null;
    }
  }

  // ignore: non_constant_identifier_names
  void _started_(YouWithdrawal w) {
    // Made: another withdrawal is a new key.
    _keys.done();
    setState(() => (_started = w, _unknown = false, _error = null));
    unawaited(_read());
    _follow = Timer.periodic(_page.every, (_) => unawaited(_read()));
  }

  /// How the withdrawal stands, until it ended.
  Future<void> _read() async {
    final run = _started?.runId;
    if (run == null) return;
    try {
      final s = await _money.api.getYouWithdrawal(run: run);
      if (!mounted) return;
      setState(() => _state = s);
      if (const {'paid', 'failed', 'unknown'}.contains(s.state)) _follow?.cancel();
    } on Object {
      // Asked again in a moment.
    }
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    final to = _page.to;
    final amount = naira(_page.amountKobo);
    if (_started != null) {
      final s = _state?.state ?? 'sending';
      final (title, icon, ink, bg) = switch (s) {
        'paid' => ('Sent to your bank', 'b-check', look.accent, look.chipOn),
        'failed' => ('Not sent', 'b-x', look.redInk, look.red.withValues(alpha: 0.14)),
        'unknown' => ('Not known yet', 'b-alert', look.orangeInk, tkAmberGround(context)),
        'checking' => ('Being checked with the bank', 'b-clock', look.orangeInk, tkAmberGround(context)),
        _ => ('On its way', 'b-clock', look.orangeInk, tkAmberGround(context)),
      };
      final words = (_state?.words ?? '').isNotEmpty
          ? _state!.words!
          : switch (s) {
              'failed' => 'Nothing left your wallet.',
              'unknown' => 'It may have reached your bank. Taskiem is checking, and tells you how it ended.',
              'checking' => 'Taskiem is checking with the bank. You are told how it ends.',
              _ => 'It usually arrives in minutes. You are told when it does.',
            };
      return TkPageScreen(
        title: 'Withdraw',
        backLabel: 'Done',
        onBack: () => Navigator.of(context).pop(true),
        foot: TkCta(label: 'Done', onTap: () => Navigator.of(context).pop(true)),
        children: [
          Semantics(
            container: true,
            liveRegion: true,
            label: '$title. $amount to ${to.name}. $words',
            excludeSemantics: true,
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                TkReceiptTop(
                  mark: TkMark(icon, ink: ink, ground: bg),
                  words: title,
                  ink: ink,
                  amount: amount,
                  children: [Text('to ${to.name} · ${to.bank}', textAlign: TextAlign.center, style: tkText(size: 15, lineHeight: 1.4, color: t.muted))],
                ),
                const SizedBox(height: 14),
                TkReceiptWords(words),
              ],
            ),
          ),
        ],
      );
    }
    // Not left while it is being asked: its answer would be lost, and the
    // person could ask again (the key is the page before's, so it would be
    // the same withdrawal, but its end would not be seen).
    return PopScope(
      canPop: !_busy,
      child: TkPageScreen(
      title: 'Confirm',
      backLabel: 'Back',
      foot: TkCta(label: _busy ? 'Withdrawing…' : (_unknown ? 'Ask again' : _error != null ? 'Try again' : 'Withdraw $amount'), onTap: _busy ? null : _withdraw),
      children: [
        Semantics(
          container: true,
          label: 'You are withdrawing $amount to ${to.name}, ${to.bank} ${to.number}.',
          excludeSemantics: true,
          child: TkReceiptTop(
            mark: TkMark('b-bank', duo: true, ink: look.icon, ground: look.chipOn),
            words: 'You are withdrawing',
            amount: amount,
            children: [TkReceiptWho(name: to.name, where: '${to.bank} · ${to.number}')],
          ),
        ),
        const TkReceiptLines([
          ('Arrives', 'In minutes'),
          ('The bank’s fee', 'On top, from your wallet'),
        ]),
        Padding(
          padding: const EdgeInsets.symmetric(horizontal: 4),
          child: Text('Confirmed with your fingerprint, PIN or passkey. It goes only to your own bank account.', textAlign: TextAlign.center, style: tkText(size: 14, lineHeight: 1.42, color: t.muted)),
        ),
        if (_error != null)
          Semantics(
            liveRegion: true,
            child: _unknown
                ? TkCallout(leading: TkSquare('b-clock', color: look.orange), title: _errorTitle, sub: _error, color: look.orange, subLines: 4)
                : TkCallout(leading: TkSquare('b-alert', color: look.red), title: _errorTitle, sub: _error, color: look.red, subLines: 4),
          ),
      ],
      ),
    );
  }
}

// --- the daily limit ---

/// Daily limit (personal-money.md §6): the most a day out of the wallet,
/// set by the person; what left it today. Lowering it needs nothing;
/// raising or taking it away needs the PIN or a passkey.
class YouPayLimitPage extends StatelessWidget {
  const YouPayLimitPage({super.key, required this.auth});
  final Auth auth;

  // The open look (docs/spec/mobile-app-look.md, "The open look").
  @override
  Widget build(BuildContext context) => TkOpen(child: _YouPayLimitPageOpen(this));
}

class _YouPayLimitPageOpen extends StatefulWidget {
  const _YouPayLimitPageOpen(this.page);
  final YouPayLimitPage page;

  @override
  State<_YouPayLimitPageOpen> createState() => _YouPayLimitPageState();
}

class _YouPayLimitPageState extends State<_YouPayLimitPageOpen> {
  YouPayLimitPage get _page => widget.page;
  final _amount = TextEditingController();
  YouPayLimit? _l;
  String? _error;
  bool _busy = false;

  Auth get _money => _page.auth.you;

  int? get _limit => (_l?.dailyLimitKobo as num?)?.toInt();

  @override
  void initState() {
    super.initState();
    _amount.addListener(() => setState(() {}));
    _load();
  }

  @override
  void dispose() {
    _amount.dispose();
    super.dispose();
  }

  Future<void> _load() async {
    try {
      final l = await _money.api.getYouPayLimit();
      if (mounted) setState(() => (_l = l, _error = null));
    } on Object catch (e) {
      if (mounted) setState(() => _error = errorWords(e));
    }
  }

  /// [kobo] a day, or none (null).
  Future<void> _save(int? kobo) async {
    setState(() => (_busy = true, _error = null));
    try {
      final got = await youProved<Object?>(
        context,
        _page.auth,
        'you.pay_limit',
        kobo == null ? 'Take your daily limit away' : 'Set your daily limit to ${naira(kobo)}',
        (pin, passkey) => _money.transport.send('PUT', '/v1/me/pay-limit', body: {'daily_limit_kobo': kobo, 'pin': ?pin, 'passkey': ?passkey}),
      );
      if (got is Map<String, dynamic> && mounted) {
        setState(() => _l = YouPayLimit.fromJson(got));
        _amount.clear();
        showTkToast(context, kobo == null ? 'No daily limit now' : 'Your daily limit is ${naira(kobo)}');
      }
    } on PasskeyCancelled {
      // Nothing changed.
    } on Object catch (e) {
      if (mounted) setState(() => _error = errorWords(e));
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  /// The limit, the figure the page is about, and how much of it has gone.
  Widget _today(int? limit, int spent) {
    final t = TkTheme.tokens(context);
    final quiet = tkText(size: 15, lineHeight: 1.4, color: t.muted);
    final gone = naira(spent);
    return Padding(
      padding: const EdgeInsets.fromLTRB(4, 8, 4, 8),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          MergeSemantics(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text('Your daily limit', style: quiet),
                const SizedBox(height: 2),
                if (limit == null)
                  Text('None', style: tkOpenType('None', size: 34, color: t.text))
                else
                  FittedBox(fit: BoxFit.scaleDown, alignment: Alignment.centerLeft, child: Text(naira(limit), maxLines: 1, style: tkOpenFigure(size: 40, color: t.text))),
                const SizedBox(height: 2),
                Text(limit == null ? 'Only your wallet’s own limits' : 'Set by you', style: quiet),
              ],
            ),
          ),
          const SizedBox(height: 22),
          if (limit != null && limit > 0) ...[
            TkProgress(spent / limit, color: spent >= limit ? TkLook.of(context).orange : TkLook.of(context).on, semanticsLabel: '$gone of ${naira(limit)} has left your wallet today'),
            const SizedBox(height: 10),
          ],
          MergeSemantics(
            child: Wrap(
              alignment: WrapAlignment.spaceBetween,
              spacing: 12,
              children: [
                Text('Left your wallet today', style: quiet),
                Text(gone, style: tkOpenAmount(color: t.text)),
              ],
            ),
          ),
        ],
      ),
    );
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    final l = _l;
    final limit = _limit;
    final kobo = dealKobo(_amount.text);
    final ok = kobo != null && kobo >= 100;
    return TkPageScreen(
      title: 'Daily limit',
      backLabel: 'Back',
      description: 'The most that can leave your wallet in a day, set by you: payments, bills and withdrawals together. Lowering it is at once; raising it, or taking it away, needs your PIN or passkey.',
      foot: TkCta(label: _busy ? 'Saving…' : 'Save', onTap: _busy || !ok ? null : () => _save(kobo)),
      children: [
        if (l == null && _error == null) const TkLoading(label: 'Loading your limit…'),
        if (l != null)
          _today(limit, l.spentTodayKobo),
        TkFormGroup(
          children: [
            TkKitField(
              label: limit == null ? 'Set a daily limit' : 'A new daily limit',
              hint: 'Raising it needs your PIN or passkey',
              child: TkTextBox(key: const ValueKey('pay-limit'), controller: _amount, size: 18, height: 46, money: true, prefix: '₦'),
            ),
          ],
        ),
        if (limit != null) Align(alignment: Alignment.centerLeft, child: TkTextButton(label: 'Take the limit away', danger: true, onTap: _busy ? null : () => _save(null))),
        if (_error != null) Semantics(liveRegion: true, child: TkCallout(leading: TkSquare('b-alert', color: look.red), title: _error!, color: look.red, subLines: 3)),
        Padding(padding: const EdgeInsets.symmetric(horizontal: 4), child: Text('Your wallet’s own limits hold as well.', style: tkText(size: 14, lineHeight: 1.4, color: t.muted))),
      ],
    );
  }
}
