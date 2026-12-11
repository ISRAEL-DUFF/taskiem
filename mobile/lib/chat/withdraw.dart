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
//     much two owners approve; saved, the bank's name for it in the accent.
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
import '../kit/filters.dart' show TkChoiceChips;
import '../kit/forms.dart' show errorWords;
import '../kit/icon.dart';
import '../kit/kit.dart';
import '../kit/look.dart';
import '../kit/mobile.dart';
import '../kit/modal.dart' show showTkToast;
import '../kit/page.dart' show TkPageScreen;
import '../kit/sheet.dart';
import '../theme/look.dart';
import '../theme/theme.dart';
import 'approve.dart' show TkTextBox;
import 'deal.dart' show dealKobo;
import 'pay_sheet.dart' show PayBankPage, openPay;
import 'pin_pad.dart';
import 'words.dart' show naira, whenWords;

bool _isOwner(Auth auth) => (auth.me?.roles as List?)?.contains('owner') ?? false;

/// "Today, 15:30" inside a sentence: "today, 15:30".
String _inSentence(String w) => RegExp(r'^(Today|Tomorrow|Yesterday)\b').hasMatch(w) ? w[0].toLowerCase() + w.substring(1) : w;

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
class WithdrawPage extends StatefulWidget {
  const WithdrawPage({super.key, required this.auth, this.setting, this.available, this.you}) : assert(setting != null || you != null);
  final Auth auth;
  final ReceiveMoney? setting;
  final YouWithdraw? you;

  /// What the wallet holds, in kobo, when known.
  final int? available;

  @override
  State<WithdrawPage> createState() => _WithdrawPageState();
}

class _WithdrawPageState extends State<WithdrawPage> {
  late ReceiveMoney? _r = widget.setting;
  late YouWithdrawTo? _you = widget.you?.to;
  final _amount = TextEditingController();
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
    final from = _you?.from, you = widget.you;
    return from != null && you != null && from.isAfter(you.now()) ? from : null;
  }

  void _waitFor() {
    _wait?.cancel();
    final until = _waitUntil;
    if (until == null) return;
    _wait = Timer(until.difference(widget.you!.now()) + const Duration(seconds: 1), () {
      if (mounted) setState(() {});
    });
  }

  int? get _kobo => dealKobo(_amount.text);

  String? get _problem {
    final k = _kobo;
    if (_amount.text.trim().isEmpty) return '';
    if (k == null || k < 100) return 'Say how much, like 45,000 or 45k.';
    final a = widget.available;
    if (a != null && k > a) return 'Your wallet holds ${naira(a)}: withdraw that much or less.';
    return null;
  }

  Future<void> _change() async {
    final you = widget.you;
    if (you != null) {
      final got = await you.change(context);
      if (!got.read || !mounted) return;
      setState(() => _you = got.to);
      _waitFor();
      return;
    }
    final saved = await openPay<ReceiveMoney>(context, (_) => WithdrawalAccountPage(auth: widget.auth, setting: _r!));
    if (saved != null && mounted) setState(() => _r = saved);
  }

  Future<void> _continue() async {
    final you = widget.you;
    final done = await openPay<bool>(context, (_) => you != null ? you.confirm(_you!, _kobo!) : WithdrawConfirmPage(auth: widget.auth, setting: _r!, amountKobo: _kobo!));
    if (done == true && mounted) Navigator.of(context).pop(true);
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    final onYou = widget.you != null;
    final you = _you;
    final r = _r;
    final to = you != null
        ? (accountName: you.name, bankName: you.bank as String?, accountNumber: you.number)
        : r != null
        ? (accountName: r.withdrawTo!.accountName, bankName: r.withdrawTo!.bankName, accountNumber: r.withdrawTo!.accountNumber)
        : null;
    final problem = _problem;
    final a = widget.available;
    final two = r?.twoApproversAboveKobo ?? 0;
    final until = _waitUntil;
    return TkPageScreen(
      title: 'Withdraw',
      backLabel: 'Back to Wallet',
      foot: TkCta(label: 'Continue', onTap: problem == null && to != null && until == null ? _continue : null),
      children: [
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
        if (to != null) TkKitField(
          label: 'To your bank',
          field: false,
          child: Container(
            padding: const EdgeInsets.fromLTRB(12, 10, 6, 10),
            decoration: BoxDecoration(color: look.soft, borderRadius: BorderRadius.circular(16)),
            child: Row(
              children: [
                Container(
                  width: 40,
                  height: 40,
                  decoration: BoxDecoration(color: tkFaceGrey(context), shape: BoxShape.circle),
                  alignment: Alignment.center,
                  child: TkIcon('b-bank', size: 20, stroke: 1.9, color: look.icon),
                ),
                const SizedBox(width: 12),
                Expanded(
                  child: Semantics(
                    label: 'To ${to.accountName}, ${to.bankName ?? 'your bank'} ${_masked(to.accountNumber)}',
                    excludeSemantics: true,
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: [
                        Text(to.accountName, style: tkText(size: 16, weight: 600, color: t.text)),
                        Text('${to.bankName ?? 'Your bank'} · ${_masked(to.accountNumber)}', style: tkText(size: 13.5, lineHeight: 1.35, color: t.muted)),
                      ],
                    ),
                  ),
                ),
                if (onYou) TkTextButton(label: 'Change', semantics: 'Change your bank account', onTap: _change)
                else if (_isOwner(widget.auth)) TkTextButton(label: 'Change', semantics: 'Change the withdrawal account', onTap: _change),
              ],
            ),
          ),
        ),
        TkFormGroup(
          children: [
            TkKitField(
              label: 'Amount',
              hint: a == null ? null : 'Available ${naira(a)}',
              child: Row(
                children: [
                  Expanded(child: TkTextBox(key: const ValueKey('withdraw-amount'), controller: _amount, size: 18, height: 46, money: true, prefix: '₦')),
                  if (a != null && a >= 100) ...[
                    const SizedBox(width: 8),
                    TkTextButton(label: 'All of it', semantics: 'Withdraw all of it: ${naira(a)}', onTap: () => _amount.text = (a / 100).toStringAsFixed(a % 100 == 0 ? 0 : 2)),
                  ],
                ],
              ),
            ),
          ],
        ),
        if (until != null)
          Semantics(
            liveRegion: true,
            child: TkCallout(
              leading: TkSquare('b-clock', color: look.orange),
              title: 'Your bank account changed',
              sub: 'Withdrawals reach it from ${_inSentence(whenWords(until, widget.you!.now()))}.',
              color: look.orange,
              subLines: 3,
            ),
          ),
        if (problem != null && problem.isNotEmpty) Text(problem, style: tkText(size: 14, lineHeight: 1.35, color: t.danger)),
        Text(
          onYou
              ? ['It goes only to your own bank account. The bank’s fee comes on top.', ?widget.you!.to.limits].join(' ')
              : two > 0
              ? 'Over ${naira(two)} takes two owners’ OK; less, one owner’s.'
              : 'An owner approves each withdrawal before it goes.',
          style: tkText(size: 14, lineHeight: 1.4, color: t.muted),
        ),
      ],
    );
  }
}

/// Confirm a withdrawal: the amount large, to whom, who approves it;
/// Withdraw brings the PIN's sheet; then what became of it.
class WithdrawConfirmPage extends StatefulWidget {
  const WithdrawConfirmPage({super.key, required this.auth, required this.setting, required this.amountKobo});
  final Auth auth;
  final ReceiveMoney setting;
  final int amountKobo;

  @override
  State<WithdrawConfirmPage> createState() => _WithdrawConfirmPageState();
}

class _WithdrawConfirmPageState extends State<WithdrawConfirmPage> {
  // One key for this withdrawal: asked again, never twice.
  final _key = 'wd-${DateTime.now().microsecondsSinceEpoch}';
  bool _busy = false;
  bool _asked = false;
  String? _error;

  Auth get _auth => widget.auth;

  Future<Withdrawal> _send({String? pin, Map<String, dynamic>? passkey}) =>
      _auth.api.withdrawToBank(body: WithdrawToBankRequest(amountKobo: widget.amountKobo, pin: pin, passkey: passkey), idempotencyKey: _key);

  /// Withdraw: the PIN on its own sheet (the passkey instead, from it).
  Future<void> _withdraw() async {
    setState(() => (_busy = true, _error = null));
    var refused = '';
    try {
      final to = widget.setting.withdrawTo!;
      final outcome = await askPin(
        context,
        PinAsk(
          line: 'Withdraw ${naira(widget.amountKobo)} to ${to.accountName}',
          passkey: true,
          submit: (digits) async {
            try {
              await _send(pin: digits);
              return const PinOk();
            } on ApiError catch (e) {
              if (e.body['code'] == 'pin_wrong') return PinWrong(e.message);
              refused = e.message;
              return const PinStop();
            } on Object catch (e) {
              refused = errorWords(e);
              return const PinStop();
            }
          },
        ),
      );
      if (!mounted) return;
      switch (outcome) {
        case PinOutcome.done:
          setState(() => _asked = true);
        case PinOutcome.passkey:
          final target = _auth.me?.tenantId?.toString() ?? '';
          final proof = await passkeyProof(_auth, 'receive_money.withdraw', target);
          await _send(passkey: proof);
          if (mounted) setState(() => _asked = true);
        case PinOutcome.forgot:
          openPinSettings(context, _auth);
        case PinOutcome.fingerprint:
        case PinOutcome.cancelled:
          if (refused.isNotEmpty) setState(() => _error = refused);
      }
    } on PasskeyCancelled {
      // Closed the phone's passkey sheet: nothing asked for.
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
    final r = widget.setting;
    final to = r.withdrawTo!;
    final amount = naira(widget.amountKobo);
    final two = r.twoApproversAboveKobo > 0 && widget.amountKobo >= r.twoApproversAboveKobo;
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
              children: [
                const SizedBox(height: 24),
                Container(
                  width: 76,
                  height: 76,
                  decoration: BoxDecoration(color: look.orange.withValues(alpha: 0.16), shape: BoxShape.circle),
                  alignment: Alignment.center,
                  child: TkIcon('b-clock', size: 38, stroke: 2.2, color: look.orangeInk),
                ),
                const SizedBox(height: 18),
                Text(two ? 'Waiting for two owners’ OK' : 'Waiting for an owner’s OK', textAlign: TextAlign.center, style: tkText(size: 20, weight: 600, color: t.text)),
                const SizedBox(height: 4),
                FittedBox(fit: BoxFit.scaleDown, child: Text(amount, maxLines: 1, style: tkFigure(context, size: 30))),
                const SizedBox(height: 6),
                Text('to ${to.accountName} · ${to.bankName ?? 'your bank'}', textAlign: TextAlign.center, style: tkText(size: 15, lineHeight: 1.35, color: t.muted)),
                const SizedBox(height: 16),
                Text(
                  'They are asked in Taskiem. It goes the moment they say yes; it shows in your transactions.',
                  textAlign: TextAlign.center,
                  style: tkText(size: 14, lineHeight: 1.45, color: t.muted),
                ),
              ],
            ),
          ),
        ],
      );
    }
    return TkPageScreen(
      title: 'Confirm',
      backLabel: 'Back',
      foot: TkCta(label: _busy ? 'Withdrawing…' : 'Withdraw $amount', onTap: _busy ? null : _withdraw),
      children: [
        Semantics(
          container: true,
          label: 'You are withdrawing $amount to ${to.accountName}, ${to.bankName ?? ''} ${to.accountNumber}.',
          excludeSemantics: true,
          child: Column(
            children: [
              Text('You are withdrawing', style: tkText(size: 14, weight: 500, color: t.muted)),
              const SizedBox(height: 4),
              FittedBox(fit: BoxFit.scaleDown, child: Text(amount, maxLines: 1, style: tkFigure(context, size: 30))),
              const SizedBox(height: 12),
              Text.rich(
                TextSpan(children: [const TextSpan(text: 'to '), TextSpan(text: to.accountName, style: tkText(size: 15, weight: 600, color: t.text))]),
                style: tkText(size: 15, color: t.text),
              ),
              Text('${to.bankName ?? 'Your bank'} · ${to.accountNumber}', style: tkText(size: 13.5, lineHeight: 1.35, color: t.muted)),
            ],
          ),
        ),
        Container(
          padding: const EdgeInsets.fromLTRB(16, 6, 16, 6),
          decoration: BoxDecoration(color: look.soft, borderRadius: BorderRadius.circular(16)),
          child: TkLines([
            ('Amount', amount),
            ('Arrives', 'In minutes, once approved'),
            ('Approved by', two ? 'Two owners' : 'An owner'),
          ]),
        ),
        Text(
          two ? 'Over ${naira(r.twoApproversAboveKobo)}, so two owners approve it. It goes as soon as they do.' : 'An owner approves it; it goes as soon as they do.',
          style: tkText(size: 14, lineHeight: 1.4, color: t.muted),
        ),
        if (_error != null)
          Semantics(liveRegion: true, child: Text(_error!, style: tkText(size: 14, lineHeight: 1.4, color: t.danger))),
      ],
    );
  }
}

/// [call], and when the server asks for the owner's passkey first (403
/// step_up required, naming the passkey: another withdrawal account, or
/// automatic transfers turned on or loosened), the passkey asked for what
/// it names and [call] again with it.
Future<T> _withOwnerPasskey<T>(Auth auth, Future<T> Function(Map<String, dynamic>? passkey) call) async {
  try {
    return await call(null);
  } on ApiError catch (e) {
    final methods = e.body['methods'];
    if (e.status != 403 || e.body['step_up'] != 'required' || methods is! List || !methods.contains('passkey')) rethrow;
    return call(await passkeyProof(auth, '${e.body['operation']}', '${e.body['target']}'));
  }
}

/// The withdrawal account (owners): the bank, the number, from how much
/// two owners approve; saved, the bank's name for it, once the owner's
/// passkey confirmed another account than the one before. Closes with the
/// setting saved.
class WithdrawalAccountPage extends StatefulWidget {
  const WithdrawalAccountPage({super.key, required this.auth, required this.setting});
  final Auth auth;
  final ReceiveMoney setting;

  @override
  State<WithdrawalAccountPage> createState() => _WithdrawalAccountPageState();
}

class _WithdrawalAccountPageState extends State<WithdrawalAccountPage> {
  late final _number = TextEditingController(text: widget.setting.withdrawTo?.accountNumber ?? '');
  late final _two = TextEditingController(text: widget.setting.twoApproversAboveKobo > 0 ? (widget.setting.twoApproversAboveKobo ~/ 100).toString() : '');
  late String? _bankCode = widget.setting.withdrawTo?.bankCode;
  late String? _bankName = widget.setting.withdrawTo?.bankName;
  List<ListPayBanksResponseBanksItem>? _banks;
  ReceiveMoney? _saved;
  bool _busy = false;
  String? _error;

  @override
  void initState() {
    super.initState();
    _number.addListener(() => setState(() => _saved = null));
    _two.addListener(() => setState(() {}));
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
        for (final b in (await widget.auth.api.listReceiveMoneyBanks()).banks)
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

  Future<void> _save() async {
    setState(() => (_busy = true, _error = null));
    try {
      final two = dealKobo(_two.text);
      final r = await _withOwnerPasskey(
        widget.auth,
        (passkey) => widget.auth.api.putReceiveMoneyWithdrawals(
          body: PutReceiveMoneyWithdrawalsRequest(
            bankCode: _bankCode!,
            bankName: _bankName,
            accountNumber: _digits,
            twoApproversAboveKobo: _two.text.trim().isEmpty ? 0 : two,
            passkey: passkey,
          ),
        ),
      );
      if (!mounted) return;
      setState(() => _saved = r);
      if ((r.withdrawWaiting ?? '').isEmpty) showTkToast(context, 'Saved: withdrawals go to ${r.withdrawTo?.accountName ?? 'this account'}');
    } on PasskeyCancelled {
      // Closed the phone's passkey sheet: nothing saved.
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
    final saved = _saved;
    final ready = _bankCode != null && RegExp(r'^\d{10}$').hasMatch(_digits) && (_two.text.trim().isEmpty || dealKobo(_two.text) != null);
    final waiting = saved?.withdrawWaiting ?? widget.setting.withdrawWaiting;
    return TkPageScreen(
      title: 'Withdrawal account',
      backLabel: 'Back',
      onBack: () => Navigator.of(context).pop(saved),
      foot: saved != null
          ? TkCta(label: 'Done', onTap: () => Navigator.of(context).pop(saved))
          : TkCta(label: _busy ? 'Checking with the bank…' : 'Save', onTap: _busy || !ready ? null : _save),
      children: [
        Text('Withdrawals and automatic transfers only ever go here.', style: tkText(size: 14, lineHeight: 1.4, color: t.muted)),
        if ((waiting ?? '').isNotEmpty) Semantics(liveRegion: true, child: Text(waiting!, style: tkText(size: 14, lineHeight: 1.4, color: look.orangeInk))),
        TkFormGroup(
          children: [
            TkKitField(label: 'Bank', field: false, child: TkPickBox(label: 'Bank', shown: _bankName ?? 'Choose your bank', onTap: () => unawaited(_pickBank()))),
            TkKitField(
              label: 'Account number',
              hint: saved == null ? 'The bank’s name for it is checked as it is saved.' : null,
              child: TkTextBox(key: const ValueKey('withdraw-account'), controller: _number, size: 15, height: 46, digits: 10),
            ),
            if (saved?.withdrawTo != null)
              Semantics(
                liveRegion: true,
                label: 'The bank says ${saved!.withdrawTo!.accountName}',
                excludeSemantics: true,
                child: Row(
                  children: [
                    Container(
                      width: 22,
                      height: 22,
                      decoration: BoxDecoration(color: look.chipOn, shape: BoxShape.circle),
                      alignment: Alignment.center,
                      child: TkIcon('b-check', size: 14, stroke: 3, color: look.accent),
                    ),
                    const SizedBox(width: 8),
                    Expanded(child: Text(saved.withdrawTo!.accountName, style: tkText(size: 16, weight: 700, letterSpacing: 0.2, color: look.accent))),
                  ],
                ),
              ),
            TkKitField(
              label: 'Two owners approve withdrawals over',
              hint: 'Leave it empty for one owner every time.',
              child: TkTextBox(key: const ValueKey('withdraw-two'), controller: _two, size: 15, height: 46, money: true, prefix: '₦'),
            ),
          ],
        ),
        if (_error != null) Semantics(liveRegion: true, child: Text(_error!, style: tkText(size: 14, lineHeight: 1.4, color: t.danger))),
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
class AutoTransfersPage extends StatefulWidget {
  const AutoTransfersPage({super.key, required this.auth, required this.setting});
  final Auth auth;
  final ReceiveMoney setting;

  @override
  State<AutoTransfersPage> createState() => _AutoTransfersPageState();
}

class _AutoTransfersPageState extends State<AutoTransfersPage> {
  late final ReceiveMoneySweep? _s = widget.setting.sweep;
  late String _mode = _s?.mode ?? 'off';
  late String _day = (_s?.day ?? '').isEmpty ? 'friday' : _s!.day!;
  late final _time = TextEditingController(text: (_s?.time ?? '').isEmpty ? '18:00' : _s!.time);
  late final _above = TextEditingController(text: (_s?.aboveKobo ?? 0) > 0 ? (_s!.aboveKobo ~/ 100).toString() : '');
  late final _keep = TextEditingController(text: (_s?.keepKobo ?? 0) > 0 ? (_s!.keepKobo ~/ 100).toString() : '');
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
      final r = await _withOwnerPasskey(
        widget.auth,
        (passkey) => widget.auth.api.putReceiveMoneySweep(
          body: PutReceiveMoneySweepRequest(
            mode: _mode,
            day: _mode == 'weekly' ? _day : null,
            time: _mode == 'weekly' ? _time.text.trim() : null,
            aboveKobo: _mode == 'above' ? dealKobo(_above.text) : null,
            keepKobo: _mode == 'off' ? null : (dealKobo(_keep.text) ?? 0),
            passkey: passkey,
          ),
        ),
      );
      if (!mounted) return;
      setState(() => _saved = r);
      final waiting = r.sweep?.waiting ?? '';
      showTkToast(context, waiting.isEmpty ? 'Saved: ${sweepWords(r.sweep)}' : 'Saved: it starts once a second person agrees');
      Navigator.of(context).pop(r);
    } on PasskeyCancelled {
      // Closed the phone's passkey sheet: nothing saved.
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
    final to = widget.setting.withdrawTo;
    final problem = _problem;
    final waiting = (_saved ?? widget.setting).sweep?.waiting;
    final fee = _s?.feeAllowanceKobo ?? 0;
    Widget choice(String mode, String icon, String title, String sub) => TkListRow(
      title: title,
      sub: sub,
      icon: icon,
      square: look.teal,
      chevron: false,
      trailing: TkTick(_mode == mode),
      semanticsLabel: [title, if (sub.isNotEmpty) sub, if (_mode == mode) 'chosen'].join(', '),
      onTap: to == null ? null : () => setState(() => _mode = mode),
    );
    return TkPageScreen(
      title: 'Automatic transfers',
      backLabel: 'Back to Wallet',
      foot: to == null ? null : TkCta(label: _busy ? 'Saving…' : 'Save', onTap: _busy || problem != null ? null : _save),
      children: [
        if ((waiting ?? '').isNotEmpty) Semantics(liveRegion: true, child: Text(waiting!, style: tkText(size: 14, lineHeight: 1.4, color: look.orangeInk))),
        if (to == null)
          Text('Choose the bank account withdrawals go to first: automatic transfers only ever go there.', style: tkText(size: 14.5, lineHeight: 1.4, color: t.muted))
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
                TkKitField(label: 'Time', hint: 'Lagos time, like 18:00', child: TkTextBox(key: const ValueKey('sweep-time'), controller: _time, size: 15, height: 46)),
              ],
            ),
          if (_mode == 'above')
            TkFormGroup(
              children: [
                TkKitField(label: 'When it holds more than', child: TkTextBox(key: const ValueKey('sweep-above'), controller: _above, size: 15, height: 46, money: true, prefix: '₦')),
              ],
            ),
          if (_mode != 'off') ...[
            TkFormGroup(
              children: [
                TkKitField(label: 'Keep in the wallet', hint: 'Optional', child: TkTextBox(key: const ValueKey('sweep-keep'), controller: _keep, size: 15, height: 46, money: true, prefix: '₦')),
              ],
            ),
            Text(
              'The rest goes to ${to.accountName} · ${to.bankName ?? 'your bank'} ${_masked(to.accountNumber)}${fee > 0 ? ', less ${naira(fee)} for the bank’s fee' : ''}. No approval: it only ever goes to this account.',
              style: tkText(size: 14, lineHeight: 1.4, color: t.muted),
            ),
          ],
          if (problem != null) Text(problem, style: tkText(size: 14, lineHeight: 1.35, color: t.danger)),
          if (_error != null) Semantics(liveRegion: true, child: Text(_error!, style: tkText(size: 14, lineHeight: 1.4, color: t.danger))),
        ],
      ],
    );
  }
}
