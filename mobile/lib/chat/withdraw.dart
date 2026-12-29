// Withdraw and automatic transfers on the phone (the founder, 2 December
// 2026: "why do we have to go to the web to do it?"): the Taskiem wallet's
// money to the business's own bank account, as a bank app does it, never
// from the browser.
//
//   - Withdraw (the Wallet card's round button): the saved account at the
//     top (Change, for owners), the amount with All of it, Continue; then
//     Confirm, its amount large, to whom, who approves it; Withdraw brings
//     the PIN's sheet (the server checks the PIN: receive_money.go
//     withdrawProof), then what became of it: waiting for the approvers'
//     OK, as every withdrawal does (the approval rule taskiem_withdrawals).
//   - The withdrawal account (owners): the bank, the number, and from how
//     much two owners approve; confirmed with the PIN or passkey, then
//     saved, the bank's name for it in the accent.
//     Withdrawals and automatic transfers only ever go to it.
//   - Automatic transfers (owners): Off, every week on a day at a time, or
//     whenever the wallet holds more than an amount; what to keep in the
//     wallet; no approval, as it only ever pays the saved account.
//
// A change a business holds for a second person (four-eyes) says so in one
// line; the setting before stays in force until then.

import 'dart:async';

import 'package:flutter/widgets.dart';

import '../api/api.g.dart';
import '../api/transport.dart';
import '../app/auth.dart';
import '../app/passkey.dart';
import '../app/you_money.dart' show RequestKey;
import '../kit/filters.dart' show TkChoiceChips;
import '../kit/forms.dart' show errorWords, groupNaira;
import '../kit/look.dart';
import '../kit/mobile.dart';
import '../kit/modal.dart' show showTkToast;
import '../kit/open.dart';
import '../kit/page.dart' show TkPageScreen;
import '../kit/sheet.dart';
import '../theme/look.dart';
import '../theme/theme.dart';
import 'approve.dart' show TkTextBox;
import 'deal.dart' show dealKobo;
import 'pay_sheet.dart' show PayBankPage, openPay;
import 'pin_pad.dart';
import 'words.dart' show naira, whenInWords;

bool _isOwner(Auth auth) => (auth.me?.roles as List?)?.contains('owner') ?? false;

/// Words of the page itself, in line with its fields.
Widget _said(String words, Color color) => Padding(padding: const EdgeInsets.symmetric(horizontal: 4), child: Text(words, style: tkText(size: 15, lineHeight: 1.42, color: color)));

String _masked(String n) => n.length > 4 ? '••${n.substring(n.length - 4)}' : n;

/// Withdraw from the Wallet card: the saved account first (an owner
/// chooses one when there is none); true once one was asked for.
Future<bool> openWithdraw(BuildContext context, Auth auth, ReceiveMoney r, {int? available}) async {
  var setting = r;
  if (setting.withdrawTo == null) {
    if (!_isOwner(auth)) {
      showTkToast(context, 'An owner chooses the bank account withdrawals go to first.');
      return false;
    }
    final saved = await openPay<ReceiveMoney>(context, (_) => WithdrawalAccountPage(auth: auth, setting: setting));
    if (saved?.withdrawTo == null || !context.mounted) return false;
    setting = saved!;
  }
  final done = await openPay<bool>(context, (_) => WithdrawPage(auth: auth, setting: setting, available: available));
  return done == true;
}

/// Where a withdrawal on You goes (personal-money.md §6: Your bank account
/// only), what the wallet's tier allows, in words, and from when a changed
/// account can be withdrawn to (the server's `withdraw_from`: 24 hours after
/// the change; null once it can).
typedef YouWithdrawTo = ({String name, String bank, String number, String? limits, DateTime? from});

/// Your bank account read again after Change: [read] false when it could
/// not be read (the page keeps what it showed); else [to], null when there
/// is no account the bank named any more (removed, or not checked).
typedef YouWithdrawChanged = ({bool read, YouWithdrawTo? to});

/// Withdraw on You (personal-money.md §7): the person's own bank account,
/// Change opening Your bank account, Continue its own confirming page.
typedef YouWithdraw = ({
  YouWithdrawTo to,
  Future<YouWithdrawChanged> Function(BuildContext context) change,
  Widget Function(YouWithdrawTo to, int amountKobo) confirm,
  DateTime Function() now,
});

/// Withdraw: to the saved account, how much (All of it), Continue. On You
/// ([you]), to the person's own bank account, with no approval.
class WithdrawPage extends StatelessWidget {
  const WithdrawPage({super.key, required this.auth, this.setting, this.available, this.feeKobo, this.you}) : assert(setting != null || you != null);
  final Auth auth;
  final ReceiveMoney? setting;
  final YouWithdraw? you;

  /// What the wallet holds, in kobo, when known.
  final int? available;

  /// The room All of it leaves for the bank's fee, which comes on top; the
  /// business's own when it is not said.
  final int? feeKobo;

  @override
  Widget build(BuildContext context) => TkOpen(child: _WithdrawPage(this));
}

class _WithdrawPage extends StatefulWidget {
  const _WithdrawPage(this.page);
  final WithdrawPage page;

  @override
  State<_WithdrawPage> createState() => _WithdrawPageState();
}

class _WithdrawPageState extends State<_WithdrawPage> {
  WithdrawPage get _page => widget.page;

  late ReceiveMoney? _r = _page.setting;
  late YouWithdrawTo? _you = _page.you?.to;
  final _amount = TextEditingController();
  // One key per withdrawal, held here and tied to the amount and the
  // account: back from Confirm and asked again, it is asked for once.
  final _key = RequestKey(prefix: 'wd');
  // On You, a changed bank account waits its 24 hours: drawn again then.
  Timer? _wait;

  @override
  void initState() {
    super.initState();
    _amount.addListener(() => setState(() {}));
    _waitFor();
  }

  @override
  void dispose() {
    _wait?.cancel();
    _amount.dispose();
    super.dispose();
  }

  /// Until when withdrawals cannot reach Your bank account (changed less
  /// than 24 hours ago); null when they can.
  DateTime? get _waitUntil {
    final from = _you?.from, you = _page.you;
    return from != null && you != null && from.isAfter(you.now()) ? from : null;
  }

  void _waitFor() {
    _wait?.cancel();
    final until = _waitUntil;
    if (until == null) return;
    _wait = Timer(until.difference(_page.you!.now()) + const Duration(seconds: 1), () {
      if (mounted) setState(() {});
    });
  }

  int? get _kobo => dealKobo(_amount.text);

  /// What the wallet holds, less room for the bank's fee: what All of it
  /// fills in.
  int get _all => (_page.available ?? 0) - (_page.feeKobo ?? _r?.sweep?.feeAllowanceKobo ?? 0);

  String? get _problem {
    final k = _kobo;
    if (_amount.text.trim().isEmpty) return '';
    if (k == null || k < 100) return 'Say how much, like 45,000 or 45k.';
    final a = _page.available;
    if (a != null && k > a) return 'Your wallet holds ${naira(a)}: withdraw that much or less.';
    return null;
  }

  Future<void> _change() async {
    final you = _page.you;
    if (you != null) {
      final got = await you.change(context);
      if (!got.read || !mounted) return;
      setState(() => _you = got.to);
      _waitFor();
      return;
    }
    final saved = await openPay<ReceiveMoney>(context, (_) => WithdrawalAccountPage(auth: _page.auth, setting: _r!));
    if (saved != null && mounted) setState(() => _r = saved);
  }

  Future<void> _continue() async {
    final you = _page.you;
    final done = await openPay<bool>(context, (_) => you != null ? you.confirm(_you!, _kobo!) : WithdrawConfirmPage(auth: _page.auth, setting: _r!, amountKobo: _kobo!, requestKey: _key));
    if (done == true && mounted) Navigator.of(context).pop(true);
  }

  @override
  Widget build(BuildContext context) {
    final look = TkLook.of(context);
    final onYou = _page.you != null;
    final you = _you;
    final r = _r;
    final to = you != null
        ? (accountName: you.name, bankName: you.bank as String?, accountNumber: you.number)
        : r != null
        ? (accountName: r.withdrawTo!.accountName, bankName: r.withdrawTo!.bankName, accountNumber: r.withdrawTo!.accountNumber)
        : null;
    final problem = _problem;
    final a = _page.available;
    final two = r?.twoApproversAboveKobo ?? 0;
    final until = _waitUntil;
    return TkPageScreen(
      title: 'Withdraw',
      backLabel: 'Back to Wallet',
      foot: TkCta(label: 'Continue', onTap: problem == null && to != null && until == null ? _continue : null),
      // How much, on the green, over what the wallet holds.
      hero: Padding(
        padding: const EdgeInsets.fromLTRB(20, 10, 20, 24),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            ExcludeSemantics(child: Text('How much?', style: tkText(size: 15, lineHeight: 1.35, color: TkPine.soft))),
            Semantics(
              label: 'How much?',
              child: TkTextBox(key: const ValueKey('withdraw-amount'), controller: _amount, money: true, prefix: '₦', figure: 44, bare: true, max: 20),
            ),
            const SizedBox(height: 6),
            ColoredBox(color: TkPine.white.withValues(alpha: 0.14), child: const SizedBox(height: 1)),
            if (a != null) ...[
              const SizedBox(height: 12),
              Row(
                children: [
                  Expanded(
                    child: Text.rich(
                      TextSpan(children: [const TextSpan(text: 'Available '), TextSpan(text: naira(a), style: tkStandOut(TkPine.white))]),
                      style: tkText(size: 15, lineHeight: 1.4, color: TkPine.soft),
                    ),
                  ),
                  if (_all >= 100) ...[
                    const SizedBox(width: 12),
                    TkInWords(
                      label: 'All of it',
                      semantics: 'Withdraw all of it, less room for the bank’s fee: ${naira(_all)}',
                      size: 15,
                      onTap: () => _amount.text = groupNaira((_all / 100).toStringAsFixed(_all % 100 == 0 ? 0 : 2)),
                    ),
                  ],
                ],
              ),
            ],
          ],
        ),
      ),
      children: [
        if (problem != null && problem.isNotEmpty) _said(problem, look.redInk),
        // As much as it holds: the fee may not be covered.
        if (problem == null && a != null && _kobo! >= _all) _said('The bank’s fee comes on top. All of it leaves ${naira(a - _all)} in the wallet for it.', TkTheme.tokens(context).muted),
        if (to == null)
          // On You, Your bank account was removed, or the bank has not named
          // the new one: withdrawals wait for it.
          TkCallout(
            leading: TkSquare('b-bank', color: look.orange),
            title: 'Add your bank account first',
            sub: 'Withdrawals go only to your own bank account, in your name, named by the bank.',
            color: look.orange,
            subLines: 3,
            button: 'Your bank account',
            onPressed: _change,
          ),
        if (to != null)
          TkSection(
            title: 'To your bank',
            children: [
              TkListRow(
                title: to.accountName,
                sub: '${to.bankName ?? 'Your bank'} · ${_masked(to.accountNumber)}',
                semanticsLabel: 'To ${to.accountName}, ${to.bankName ?? 'your bank'} ${_masked(to.accountNumber)}',
                icon: 'b-bank',
                square: look.teal,
                titleLines: 2,
                chevron: false,
                trailing: onYou
                    ? TkInWords(label: 'Change', semantics: 'Change your bank account', size: 15, onTap: _change)
                    : _isOwner(_page.auth)
                    ? TkInWords(label: 'Change', semantics: 'Change the withdrawal account', size: 15, onTap: _change)
                    : null,
              ),
            ],
          ),
        if (until != null)
          Semantics(
            liveRegion: true,
            child: TkCallout(
              leading: TkSquare('b-clock', color: look.orange),
              title: 'Your bank account changed',
              sub: 'Withdrawals reach it from ${whenInWords(until, _page.you!.now())}.',
              color: look.orange,
              subLines: 3,
            ),
          ),
        TkCallout(
          leading: TkSquare('b-check-ring', color: look.teal),
          color: look.teal,
          subLines: 5,
          title: '',
          sub: onYou
              ? ['It goes only to your own bank account. The bank’s fee comes on top.', ?_page.you!.to.limits].join(' ')
              : two > 0
              ? '${naira(two)} or more takes two owners’ OK; less, one owner’s.'
              : 'An owner approves each withdrawal before it goes.',
        ),
      ],
    );
  }
}

/// Confirm a withdrawal: the amount large, to whom, who approves it;
/// Withdraw brings the PIN's sheet; then what became of it.
class WithdrawConfirmPage extends StatelessWidget {
  const WithdrawConfirmPage({super.key, required this.auth, required this.setting, required this.amountKobo, this.requestKey});
  final Auth auth;
  final ReceiveMoney setting;
  final int amountKobo;

  /// The withdrawal's key, held by the page before; its own when not given.
  final RequestKey? requestKey;

  @override
  Widget build(BuildContext context) => TkOpen(child: _WithdrawConfirmPage(this));
}

class _WithdrawConfirmPage extends StatefulWidget {
  const _WithdrawConfirmPage(this.page);
  final WithdrawConfirmPage page;

  @override
  State<_WithdrawConfirmPage> createState() => _WithdrawConfirmPageState();
}

class _WithdrawConfirmPageState extends State<_WithdrawConfirmPage> {
  WithdrawConfirmPage get _page => widget.page;

  // One key for this withdrawal: asked again, never twice.
  late final RequestKey _keys = _page.requestKey ?? RequestKey(prefix: 'wd');
  bool _busy = false;
  bool _asked = false;
  String? _error;

  Auth get _auth => _page.auth;

  Future<Withdrawal> _send({String? pin, Map<String, dynamic>? passkey}) async {
    final to = _page.setting.withdrawTo!;
    final made = await _auth.api.withdrawToBank(
      body: WithdrawToBankRequest(amountKobo: _page.amountKobo, pin: pin, passkey: passkey),
      idempotencyKey: _keys.of({'amount_kobo': _page.amountKobo, 'bank': to.bankCode, 'to': to.accountNumber}),
    );
    _keys.done();
    return made;
  }

  /// No answer, or the server failed: it may have been asked for.
  static String _wrong(Object e) =>
      e is Offline || (e is ApiError && e.status >= 500) ? 'Not known yet: it may have reached Taskiem. Tap Withdraw again; it is never asked for twice.' : errorWords(e);

  /// Withdraw: the PIN on its own sheet (the passkey instead, from it).
  Future<void> _withdraw() async {
    setState(() => (_busy = true, _error = null));
    try {
      final refused = await _confirmIt(
        context,
        _auth,
        line: 'Withdraw ${naira(_page.amountKobo)} to ${_page.setting.withdrawTo!.accountName}',
        operation: 'receive_money.withdraw',
        wrong: _wrong,
        send: ({pin, passkey}) => _send(pin: pin, passkey: passkey),
        done: () => mounted ? setState(() => _asked = true) : null,
      );
      if (mounted && refused != null) setState(() => _error = refused);
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    final r = _page.setting;
    final to = r.withdrawTo!;
    final amount = naira(_page.amountKobo);
    final two = r.twoApproversAboveKobo > 0 && _page.amountKobo >= r.twoApproversAboveKobo;
    if (_asked) {
      // Asked for: every withdrawal waits for the approvers' OK.
      return TkPageScreen(
        title: 'Withdraw',
        backLabel: 'Done',
        onBack: () => Navigator.of(context).pop(true),
        foot: TkCta(label: 'Done', onTap: () => Navigator.of(context).pop(true)),
        children: [
          Semantics(
            container: true,
            liveRegion: true,
            label: 'Waiting for approval. $amount to ${to.accountName}.',
            excludeSemantics: true,
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                TkReceiptTop(
                  mark: TkMark('b-clock', ink: look.orangeInk, ground: tkAmberGround(context)),
                  words: two ? 'Waiting for two owners’ OK' : 'Waiting for an owner’s OK',
                  ink: look.orangeInk,
                  amount: amount,
                  children: [Text('to ${to.accountName} · ${to.bankName ?? 'your bank'}', textAlign: TextAlign.center, style: tkText(size: 15, lineHeight: 1.4, color: t.muted))],
                ),
                const SizedBox(height: 14),
                const TkReceiptWords('They are asked in Taskiem. It goes the moment they say yes; it shows in your transactions.'),
              ],
            ),
          ),
        ],
      );
    }
    // Not left while it is asked for: its answer would not be seen.
    return PopScope(
      canPop: !_busy,
      child: TkPageScreen(
        title: 'Confirm',
        backLabel: 'Back',
        description: 'The withdrawal goes to the account as soon as it is approved: by an owner, or by two owners from the business’s limit up.',
        foot: TkCta(label: _busy ? 'Withdrawing…' : 'Withdraw $amount', onTap: _busy ? null : _withdraw),
        children: [
          Semantics(
            container: true,
            label: 'You are withdrawing $amount to ${to.accountName}, ${to.bankName ?? ''} ${to.accountNumber}.',
            excludeSemantics: true,
            child: TkReceiptTop(
              mark: TkMark('b-bank', duo: true, ink: look.icon, ground: look.chipOn),
              words: 'You are withdrawing',
              amount: amount,
              children: [TkReceiptWho(name: to.accountName, where: '${to.bankName ?? 'Your bank'} · ${to.accountNumber}')],
            ),
          ),
          TkReceiptLines([
            ('Arrives', 'In minutes, once approved'),
            ('Approved by', two ? 'Two owners, from ${naira(r.twoApproversAboveKobo)}' : 'An owner'),
          ]),
          if (_error != null)
            Semantics(liveRegion: true, child: _said(_error!, look.redInk)),
        ],
      ),
    );
  }
}

/// A withdrawal, or where withdrawals go, confirmed: the PIN on its own
/// sheet, or the passkey instead from it, given to [send]. [done] once it
/// went through; else what went wrong, or null when it was closed.
Future<String?> _confirmIt(
  BuildContext context,
  Auth auth, {
  required String line,
  required String operation,
  required String Function(Object) wrong,
  required Future<void> Function({String? pin, Map<String, dynamic>? passkey}) send,
  required void Function() done,
}) async {
  String? refused;
  try {
    final outcome = await askPin(
      context,
      PinAsk(
        line: line,
        passkey: true,
        submit: (digits) async {
          try {
            await send(pin: digits);
            return const PinOk();
          } on ApiError catch (e) {
            if (e.body['code'] == 'pin_wrong') return PinWrong(e.message);
            refused = wrong(e);
            return const PinStop();
          } on Object catch (e) {
            refused = wrong(e);
            return const PinStop();
          }
        },
      ),
    );
    if (!context.mounted) return null;
    switch (outcome) {
      case PinOutcome.done:
        done();
      case PinOutcome.passkey:
        await send(passkey: await passkeyProof(auth, operation, auth.me?.tenantId?.toString() ?? ''));
        done();
      case PinOutcome.forgot:
        openPinSettings(context, auth);
      case PinOutcome.fingerprint:
      case PinOutcome.cancelled:
        return refused;
    }
  } on PasskeyCancelled {
    // Closed the phone's passkey sheet: nothing was done.
  } on Object catch (e) {
    return wrong(e);
  }
  return null;
}

/// The withdrawal account (owners): the bank, the number, from how much
/// two owners approve; saved, the bank's name for it. Closes with the
/// setting saved.
class WithdrawalAccountPage extends StatelessWidget {
  const WithdrawalAccountPage({super.key, required this.auth, required this.setting});
  final Auth auth;
  final ReceiveMoney setting;

  @override
  Widget build(BuildContext context) => TkOpen(child: _WithdrawalAccountPage(this));
}

class _WithdrawalAccountPage extends StatefulWidget {
  const _WithdrawalAccountPage(this.page);
  final WithdrawalAccountPage page;

  @override
  State<_WithdrawalAccountPage> createState() => _WithdrawalAccountPageState();
}

class _WithdrawalAccountPageState extends State<_WithdrawalAccountPage> {
  WithdrawalAccountPage get _page => widget.page;

  late final _number = TextEditingController(text: _page.setting.withdrawTo?.accountNumber ?? '');
  late final _two = TextEditingController(text: _page.setting.twoApproversAboveKobo > 0 ? groupNaira((_page.setting.twoApproversAboveKobo ~/ 100).toString()) : '');
  late String? _bankCode = _page.setting.withdrawTo?.bankCode;
  late String? _bankName = _page.setting.withdrawTo?.bankName;
  List<ListPayBanksResponseBanksItem>? _banks;
  ReceiveMoney? _saved;
  late String _twoWas = _two.text;
  bool _busy = false;
  String? _error;

  @override
  void initState() {
    super.initState();
    _number.addListener(() => setState(() => _saved = null));
    // As the number: what was saved is not what is typed now.
    _two.addListener(() {
      if (_two.text == _twoWas) return;
      _twoWas = _two.text;
      setState(() => _saved = null);
    });
  }

  @override
  void dispose() {
    _number.dispose();
    _two.dispose();
    super.dispose();
  }

  String get _digits => _number.text.replaceAll(RegExp(r'\D'), '');

  Future<void> _pickBank() async {
    try {
      _banks ??= [
        for (final b in (await _page.auth.api.listReceiveMoneyBanks()).banks)
          ListPayBanksResponseBanksItem(code: '${b['code'] ?? ''}', name: '${b['name'] ?? ''}'),
      ]..removeWhere((b) => b.name.isEmpty || b.code.isEmpty);
    } on Object catch (e) {
      if (mounted) setState(() => _error = errorWords(e));
      return;
    }
    if (!mounted) return;
    final name = await Navigator.of(context).push<String>(TkRoute<String>(pageBuilder: (_, _, _) => PayBankPage(banks: _banks!, value: _bankName, backLabel: 'Back to Withdrawal account')));
    if (name == null || !mounted) return;
    final b = _banks!.firstWhere((b) => b.name == name);
    setState(() => (_bankCode = b.code, _bankName = b.name, _saved = null));
  }

  /// Saved once the owner confirms with their PIN or passkey: all the
  /// wallet's money goes here.
  Future<void> _save() async {
    setState(() => (_busy = true, _error = null));
    final two = _two.text.trim().isEmpty ? 0 : dealKobo(_two.text);
    ReceiveMoney? r;
    try {
      final refused = await _confirmIt(
        context,
        _page.auth,
        line: 'Send withdrawals to ${_bankName ?? 'your bank'} ${_masked(_digits)}',
        operation: 'receive_money.withdraw_to',
        wrong: errorWords,
        send: ({pin, passkey}) async => r = await _page.auth.api.putReceiveMoneyWithdrawals(
          body: PutReceiveMoneyWithdrawalsRequest(
            bankCode: _bankCode!,
            bankName: _bankName,
            accountNumber: _digits,
            twoApproversAboveKobo: two,
            pin: pin,
            passkey: passkey,
          ),
        ),
        done: () {},
      );
      if (!mounted) return;
      final saved = r;
      setState(() => (_error = refused, _saved = saved));
      if (saved != null && (saved.withdrawWaiting ?? '').isEmpty) showTkToast(context, 'Saved: withdrawals go to ${saved.withdrawTo?.accountName ?? 'this account'}');
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    final look = TkLook.of(context);
    final saved = _saved;
    final ready = _bankCode != null && RegExp(r'^\d{10}$').hasMatch(_digits) && (_two.text.trim().isEmpty || dealKobo(_two.text) != null);
    final waiting = saved?.withdrawWaiting ?? _page.setting.withdrawWaiting;
    return TkPageScreen(
      title: 'Withdrawal account',
      backLabel: 'Back',
      // Under the head's ⋯, not a line on the page (the review, 22 December 2026).
      description: 'Withdrawals and automatic transfers only ever go here.',
      onBack: () => Navigator.of(context).pop(saved),
      foot: saved != null
          ? TkCta(label: 'Done', onTap: () => Navigator.of(context).pop(saved))
          : TkCta(label: _busy ? 'Saving…' : 'Save', onTap: _busy || !ready ? null : _save),
      children: [
        if ((waiting ?? '').isNotEmpty) Semantics(liveRegion: true, child: _said(waiting!, look.orangeInk)),
        TkFormGroup(
          children: [
            TkKitField(label: 'Bank', field: false, child: TkPickBox(label: 'Bank', shown: _bankName ?? 'Choose your bank', empty: _bankName == null, onTap: () => unawaited(_pickBank()))),
            TkKitField(
              label: 'Account number',
              hint: saved == null ? 'The bank’s name for it is checked as it is saved.' : null,
              under: saved?.withdrawTo == null
                  ? null
                  : Semantics(
                      liveRegion: true,
                      label: 'The bank says ${saved!.withdrawTo!.accountName}',
                      excludeSemantics: true,
                      child: TkCheckedName(saved.withdrawTo!.accountName),
                    ),
              child: TkTextBox(key: const ValueKey('withdraw-account'), controller: _number, size: 15, digits: 10),
            ),
            TkKitField(
              label: 'Two owners approve from',
              hint: 'Leave it empty for one owner every time.',
              child: TkTextBox(key: const ValueKey('withdraw-two'), controller: _two, size: 15, money: true, prefix: '₦'),
            ),
          ],
        ),
        if (_error != null) Semantics(liveRegion: true, child: _said(_error!, look.redInk)),
      ],
    );
  }
}

/// The weekdays, as the server says them and as the chips show them.
const _days = [('monday', 'Mon'), ('tuesday', 'Tue'), ('wednesday', 'Wed'), ('thursday', 'Thu'), ('friday', 'Fri'), ('saturday', 'Sat'), ('sunday', 'Sun')];

/// What automatic transfers do now, in words: "Every Friday at 18:00".
String sweepWords(ReceiveMoneySweep? s) {
  if (s == null || s.mode == 'off') return 'Off';
  if (s.mode == 'weekly') {
    final day = s.day == null || s.day!.isEmpty ? 'week' : '${s.day![0].toUpperCase()}${s.day!.substring(1)}';
    return 'Every $day${(s.time ?? '').isEmpty ? '' : ' at ${s.time}'}';
  }
  return 'When it holds more than ${naira(s.aboveKobo)}';
}

/// Automatic transfers (owners): Off, every week, or above an amount;
/// what to keep; to the saved account, with no approval. Closes with the
/// setting saved.
class AutoTransfersPage extends StatelessWidget {
  const AutoTransfersPage({super.key, required this.auth, required this.setting});
  final Auth auth;
  final ReceiveMoney setting;

  @override
  Widget build(BuildContext context) => TkOpen(child: _AutoTransfersPage(this));
}

class _AutoTransfersPage extends StatefulWidget {
  const _AutoTransfersPage(this.page);
  final AutoTransfersPage page;

  @override
  State<_AutoTransfersPage> createState() => _AutoTransfersPageState();
}

class _AutoTransfersPageState extends State<_AutoTransfersPage> {
  AutoTransfersPage get _page => widget.page;

  late final ReceiveMoneySweep? _s = _page.setting.sweep;
  late String _mode = _s?.mode ?? 'off';
  late String _day = (_s?.day ?? '').isEmpty ? 'friday' : _s!.day!;
  late final _time = TextEditingController(text: (_s?.time ?? '').isEmpty ? '18:00' : _s!.time);
  late final _above = TextEditingController(text: (_s?.aboveKobo ?? 0) > 0 ? groupNaira((_s!.aboveKobo ~/ 100).toString()) : '');
  late final _keep = TextEditingController(text: (_s?.keepKobo ?? 0) > 0 ? groupNaira((_s!.keepKobo ~/ 100).toString()) : '');
  bool _busy = false;
  String? _error;
  ReceiveMoney? _saved;

  @override
  void initState() {
    super.initState();
    for (final c in [_time, _above, _keep]) {
      c.addListener(() => setState(() {}));
    }
  }

  @override
  void dispose() {
    _time.dispose();
    _above.dispose();
    _keep.dispose();
    super.dispose();
  }

  String? get _problem {
    if (_mode == 'weekly' && !RegExp(r'^([01]\d|2[0-3]):[0-5]\d$').hasMatch(_time.text.trim())) return 'Say a time like 18:00.';
    if (_mode == 'above') {
      final a = dealKobo(_above.text);
      if (a == null || a < 100000) return 'Say an amount of ₦1,000 or more.';
    }
    if (_keep.text.trim().isNotEmpty && dealKobo(_keep.text) == null) return 'Say how much to keep, like 50,000.';
    return null;
  }

  Future<void> _save() async {
    setState(() => (_busy = true, _error = null));
    try {
      final r = await _page.auth.api.putReceiveMoneySweep(
        body: PutReceiveMoneySweepRequest(
          mode: _mode,
          day: _mode == 'weekly' ? _day : null,
          time: _mode == 'weekly' ? _time.text.trim() : null,
          aboveKobo: _mode == 'above' ? dealKobo(_above.text) : null,
          keepKobo: _mode == 'off' ? null : (dealKobo(_keep.text) ?? 0),
        ),
      );
      if (!mounted) return;
      setState(() => _saved = r);
      final waiting = r.sweep?.waiting ?? '';
      showTkToast(context, waiting.isEmpty ? 'Saved: ${sweepWords(r.sweep)}' : 'Saved: it starts once a second person agrees');
      Navigator.of(context).pop(r);
    } on Object catch (e) {
      if (mounted) setState(() => _error = errorWords(e));
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    final to = _page.setting.withdrawTo;
    final problem = _problem;
    final waiting = (_saved ?? _page.setting).sweep?.waiting;
    final fee = _s?.feeAllowanceKobo ?? 0;
    Widget choice(String mode, String icon, String title, String sub) => TkListRow(
      title: title,
      sub: sub,
      icon: icon,
      square: look.teal,
      chevron: false,
      strong: _mode == mode,
      trailing: TkTick(_mode == mode),
      semanticsLabel: [title, if (sub.isNotEmpty) sub, if (_mode == mode) 'chosen'].join(', '),
      onTap: to == null ? null : () => setState(() => _mode = mode),
    );
    return TkPageScreen(
      title: 'Automatic transfers',
      backLabel: 'Back to Wallet',
      foot: to == null ? null : TkCta(label: _busy ? 'Saving…' : 'Save', onTap: _busy || problem != null ? null : _save),
      children: [
        if ((waiting ?? '').isNotEmpty) Semantics(liveRegion: true, child: _said(waiting!, look.orangeInk)),
        if (to == null)
          _said('Choose the bank account withdrawals go to first: automatic transfers only ever go there.', t.muted)
        else ...[
          TkSection(
            inset: 56,
            children: [
              choice('off', 'b-x', 'Off', 'I withdraw when I choose'),
              choice('weekly', 'b-calendar', 'Every week', 'On a day, at a time'),
              choice('above', 'b-bars', 'Above an amount', 'Over an amount, checked hourly'),
            ],
          ),
          if (_mode == 'weekly')
            TkFormGroup(
              children: [
                TkKitField(
                  label: 'Day',
                  field: false,
                  child: TkChoiceChips<String>(label: 'Day', chips: [for (final (v, w) in _days) (v, w)], on: _day, onPick: (v) => setState(() => _day = v)),
                ),
                TkKitField(label: 'Time', hint: 'Lagos time, like 18:00', child: TkTextBox(key: const ValueKey('sweep-time'), controller: _time, size: 15)),
              ],
            ),
          if (_mode == 'above')
            TkFormGroup(
              children: [
                TkKitField(label: 'When it holds more than', child: TkTextBox(key: const ValueKey('sweep-above'), controller: _above, size: 15, money: true, prefix: '₦')),
              ],
            ),
          if (_mode != 'off') ...[
            TkFormGroup(
              children: [
                TkKitField(label: 'Keep in the wallet', hint: 'Optional', child: TkTextBox(key: const ValueKey('sweep-keep'), controller: _keep, size: 15, money: true, prefix: '₦')),
              ],
            ),
            _said(
              'The rest goes to ${to.accountName} · ${to.bankName ?? 'your bank'} ${_masked(to.accountNumber)}${fee > 0 ? ', less ${naira(fee)} for the bank’s fee' : ''}. No approval: it only ever goes to this account.',
              t.muted,
            ),
          ],
          if (problem != null) _said(problem, look.redInk),
          if (_error != null) Semantics(liveRegion: true, child: _said(_error!, look.redInk)),
        ],
      ],
    );
  }
}
