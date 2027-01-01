// This month's payroll in Taskiem (P4b-3, docs/spec/chat-pay-people.md):
// one payroll, each person's pay and its breakdown, a bonus or a
// deduction (before tax), leaving someone out and putting them back,
// Recalculate and Cancel before approval, the wallet against the total,
// and Approve, Reject and Lock and pay, each step that commits money
// confirmed with the code Payrolla sends to the approver
// (GET /v1/payroll/runs/{run}, POST …/adjustments, …/exclusions,
// …/compute, …/cancel, …/confirmations, …/approve, …/lock, …/reject).
// Also the payroll's card in the Taskiem chat. The code is sent to
// Payrolla once and kept nowhere.

import 'dart:async';
import 'dart:convert';

import 'package:flutter/widgets.dart';

import '../api/api.g.dart';
import '../api/transport.dart' show ApiError;
import '../app/auth.dart';
import '../app/links.dart' show openOutside;
import '../kit/forms.dart' show errorWords;
import '../kit/filters.dart' show TkChoiceChips;
import '../kit/kit.dart' show TkPress;
import '../kit/look.dart';
import '../kit/mobile.dart';
import '../kit/modal.dart' show openOrSay, showTkToast;
import '../kit/open.dart';
import '../kit/open_money.dart';
import '../kit/open_pay.dart';
import '../kit/page.dart';
import '../kit/sheet.dart';
import '../kit/slip.dart';
import '../theme/look.dart';
import '../theme/theme.dart';
import 'approve.dart' show TkTextBox;
import 'groups.dart' show askSure, pickOneOf;
import 'invoices_page.dart' show shortDay;
import 'live.dart' show ChatLive, LiveEvent, LivePayrollRun;
import 'payroll_code.dart';
import 'payroll_page.dart' show payrollLineState, payrollPeriod, payrollRefusal, payrollStatus, peopleCount;
import 'payroll_settings.dart' show PayrollSettingsPage, payrollKey;
import 'product_form.dart' show SaveKey;
import 'payslip.dart' show PayslipPage, payNotTheirs;
import 'team_pages.dart' show StaffPersonPage;
import 'words.dart' show CardTone, naira;

Future<void> _push(BuildContext context, Widget page) => Navigator.of(context).push(TkRoute<void>(pageBuilder: (_, _, _) => page));

/// In the open look wherever it opens from: a page of payroll's, or the
/// payroll's card in the chat.
Future<T?> _sheet<T>(BuildContext context, Widget sheet) => showTkOpenSheet<T>(context, (_) => sheet);

/// Why Payrolla could not work the payroll out after a change to it (the
/// change itself stands); null when it did.
String? payrollNotWorkedOut(Object? answer) {
  final wrong = switch (answer) {
    ComputePayrollRunResponse(:final computeError) => computeError,
    PreparePayrollRunResponse(:final computeError) => computeError,
    AdjustPayrollRunResponse(:final computeError) => computeError,
    UnadjustPayrollRunResponse(:final computeError) => computeError,
    ExcludePayrollRunResponse(:final computeError) => computeError,
    PutBackPayrollRunResponse(:final computeError) => computeError,
    _ => null,
  };
  return (wrong ?? '').isEmpty ? null : wrong;
}

/// The decision next for one who may decide: approve a payroll waiting
/// for approval, lock an approved one.
String? payrollNextDecision(String status) => switch (status) { 'COMPUTED' => 'approve', 'APPROVED' => 'lock', _ => null };

/// The chat's card offers Recalculate to one who may prepare a payroll
/// Payrolla hasn't worked out yet (may.prepare is already only for a
/// payroll open to changes).
bool payrollMayRecalculate(String status, bool mayPrepare) => mayPrepare && status == 'DRAFT';

/// "Approve", "Lock and pay", "Pay now", "Pay the failed ones again".
String payrollActionWords(String action) => switch (action) {
  'lock' => 'Lock and pay',
  'pay_now' => 'Pay now',
  'retry_failed' => 'Pay the failed ones again',
  _ => 'Approve',
};

/// Said before a lock's code is asked for.
String payrollLockWarning(String payDay) => 'Locking pays everyone on $payDay. A locked payroll can’t be unlocked.';

/// What changed since last month, a line each.
List<String> payrollChanges(GetPayrollRunResponseChanges? c) => c == null
    ? const []
    : [
        if (c.new_.isNotEmpty) 'New this month: ${c.new_.join(', ')}',
        if (c.left.isNotEmpty) 'Not paid this month: ${c.left.join(', ')}',
        for (final p in c.payChanged) '${p.name}: pay ${naira(p.fromKobo)} to ${naira(p.toKobo)}',
      ];

/// Naira typed (digits, commas) as kobo, or null.
int? payrollKobo(String typed) {
  final t = typed.replaceAll(RegExp(r'[₦,\s]'), '');
  final n = double.tryParse(t);
  if (n == null || n < 1) return null;
  return (n * 100).round();
}

// --- the code sheet ---

/// Approve or Lock and pay: Payrolla sends the person a code, they type it
/// here, and it is sent to Payrolla once. Closes with what to say.
class PayrollCodeSheet extends StatefulWidget {
  const PayrollCodeSheet({super.key, required this.auth, required this.run, required this.action, this.lines = const []});
  final Auth auth;
  final PayrollRun run;
  final String action;

  /// Each person's pay: those that failed are what paying them again pays.
  final List<GetPayrollRunResponseLinesItem> lines;

  @override
  State<PayrollCodeSheet> createState() => _PayrollCodeSheetState();
}

class _PayrollCodeSheetState extends State<PayrollCodeSheet> with TkSending {
  final _code = TextEditingController();
  StartPayrollRunCodeResponse? _sent;
  bool _needNew = false;
  bool _notLinked = false;
  bool _asking = false;

  @override
  void dispose() {
    _code.dispose();
    super.dispose();
  }

  Future<void> _send() async {
    setState(() => (_asking = true, error = null));
    try {
      final r = await widget.auth.api.startPayrollRunCode(run: widget.run.runId, body: StartPayrollRunCodeRequest(action: widget.action, key: payrollKey()));
      if (!mounted) return;
      _code.clear();
      setState(() => (_sent = r, _needNew = false));
    } on Object catch (e) {
      if (mounted) setState(() => (error = errorWords(e), _notLinked = e is ApiError && e.body['code'] == 'not_linked'));
    } finally {
      if (mounted) setState(() => _asking = false);
    }
  }

  Future<void> _confirm() async {
    final sent = _sent;
    final code = _code.text.replaceAll(RegExp(r'\D'), '');
    if (sent == null || code.length != 6) return;
    final api = widget.auth.api, run = widget.run.runId;
    // Each try at a code is its own submission.
    final id = sent.challenge.challengeId;
    await sending(() async {
      try {
        return switch (widget.action) {
          'lock' => (await api.lockPayrollRun(run: run, body: LockPayrollRunRequest(challengeId: id, code: code, key: payrollKey()))).words,
          'pay_now' => (await api.payPayrollRunNow(run: run, body: PayPayrollRunNowRequest(challengeId: id, code: code, key: payrollKey()))).words,
          'retry_failed' => (await api.retryPayrollRunFailed(run: run, body: RetryPayrollRunFailedRequest(challengeId: id, code: code, key: payrollKey()))).words,
          _ => (await api.approvePayrollRun(run: run, body: ApprovePayrollRunRequest(challengeId: id, code: code, key: payrollKey()))).words,
        };
      } on ApiError catch (e) {
        _needNew = codeIsOver(e);
        rethrow;
      }
    });
  }

  @override
  Widget build(BuildContext context) {
    final look = TkLook.of(context);
    final sent = _sent;
    final r = widget.run;
    final action = widget.action;
    final day = shortDay(r.payDate);
    final wait = busy || _asking;
    final asks = sent == null || _needNew;
    final failed = widget.lines.where((l) => l.state == 'failed').toList();
    return TkFormSheet(
      fit: true,
      title: payrollActionWords(action),
      crumb: '${payrollPeriod(r.periodStart, r.periodEnd)} payroll',
      action: _asking ? 'Sending…' : (asks ? (_needNew ? 'Send a new code' : 'Send me a code') : payrollActionWords(action)),
      onAction: wait ? null : () => unawaited(asks ? _send() : _confirm()),
      second: asks ? 'Cancel' : 'Send a new code',
      secondUnder: true,
      onSecond: wait ? null : () => asks ? Navigator.of(context).pop() : unawaited(_send()),
      children: [
        // On which day, but where the note under it says so.
        if (action != 'retry_failed')
          TkSheetFigure(naira(r.totalNetKobo), line: 'to ${peopleCount(r.employeeCount)}${action == 'approve' && day.isNotEmpty ? ' on $day' : ''}')
        else if (failed.isNotEmpty)
          TkSheetFigure(naira(failed.fold(0, (n, l) => n + l.netKobo)), line: 'to ${peopleCount(failed.length)}, of ${naira(r.totalNetKobo)} to ${peopleCount(r.employeeCount)}'),
        if (action == 'lock')
          TkCallout(
            key: const ValueKey('payroll-lock-warning'),
            leading: TkSquare('b-lock', color: look.orange),
            title: 'Locking pays everyone on ${day.isEmpty ? 'pay day' : day}',
            sub: 'A locked payroll can’t be unlocked.',
            subLines: 3,
            color: look.orange,
          ),
        if (action == 'pay_now')
          TkCallout(
            key: const ValueKey('payroll-pay-now-warning'),
            leading: TkSquare('b-cash', color: look.orange),
            title: 'Payrolla pays everyone now instead of on ${day.isEmpty ? 'pay day' : day}.',
            subLines: 3,
            color: look.orange,
          ),
        if (action == 'retry_failed')
          TkCallout(
            key: const ValueKey('payroll-retry-note'),
            leading: TkSquare('b-cash', color: look.teal),
            title: 'Each failed payment goes again',
            sub: 'To the person’s current account. Payments the bank returned are not sent again.',
            subLines: 3,
            color: look.teal,
          ),
        if (sent == null)
          TkCallout(
            leading: TkSquare('b-lock', color: look.teal),
            title: 'A code from Payrolla',
            sub: 'Payrolla sends a code to your own phone, email or authenticator app for this one step.',
            subLines: 4,
            color: look.teal,
          )
        else
          PayrollCodeStep(boxKey: const ValueKey('payroll-run-code'), sentTo: sent.sentTo, safer: sent.safer, code: _code, wrong: error, onChanged: () => setState(() => error = null)),
        if (sent == null && error != null)
          TkCallout(
            leading: TkSquare('b-alert', color: look.red),
            title: error!,
            color: look.red,
            under: true,
            button: _notLinked ? 'Link my Payrolla account' : null,
            onPressed: _notLinked ? () => unawaited(_push(context, PayrollSettingsPage(auth: widget.auth))) : null,
          ),
      ],
    );
  }
}

/// Reject: back to whoever prepared it, with a short note. No code.
class PayrollRejectSheet extends StatefulWidget {
  const PayrollRejectSheet({super.key, required this.auth, required this.run, this.linked = true});
  final Auth auth;

  /// Whether they linked their own Payrolla account: asked for before the
  /// note is typed.
  final bool linked;
  final PayrollRun run;

  @override
  State<PayrollRejectSheet> createState() => _PayrollRejectSheetState();
}

class _PayrollRejectSheetState extends State<PayrollRejectSheet> with TkSending {
  final _note = TextEditingController();
  final _key = SaveKey();

  @override
  void initState() {
    super.initState();
    _note.addListener(() => setState(() {}));
  }

  @override
  void dispose() {
    _note.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final note = _note.text.trim();
    if (!widget.linked) {
      return TkFormSheet(
        fit: true,
        title: 'Send it back',
        crumb: '${payrollPeriod(widget.run.periodStart, widget.run.periodEnd)} payroll',
        action: 'Link my Payrolla account',
        onAction: () => unawaited(_push(context, PayrollSettingsPage(auth: widget.auth))),
        second: 'Cancel',
        secondUnder: true,
        onSecond: () => Navigator.of(context).pop(),
        children: [
          TkCallout(leading: TkSquare('b-alert', color: TkLook.of(context).orange), title: 'Link your Payrolla account first', sub: 'It takes one code.', color: TkLook.of(context).orange),
        ],
      );
    }
    return TkFormSheet(
      fit: true,
      title: 'Send it back',
      crumb: '${payrollPeriod(widget.run.periodStart, widget.run.periodEnd)} payroll',
      wrong: error,
      action: busy ? 'Sending…' : 'Send it back',
      onAction: busy || note.isEmpty ? null : () => unawaited(sending(() async => (await widget.auth.api.rejectPayrollRun(run: widget.run.runId, body: RejectPayrollRunRequest(note: note, key: _key.of(note)))).words)),
      second: 'Cancel',
      secondUnder: true,
      onSecond: () => Navigator.of(context).pop(),
      children: [
        tkOnLine(
          TkKitField(
            label: 'What needs fixing',
            count: '${_note.text.length} of 300',
            hint: 'Whoever prepared it is told, with your note. Nothing is paid.',
            child: TkTextBox(key: const ValueKey('payroll-reject-note'), controller: _note, max: 300, lines: 2),
          ),
        ),
      ],
    );
  }
}

/// A bonus or a deduction for one person, with why. Closes with true.
class PayrollAdjustSheet extends StatefulWidget {
  const PayrollAdjustSheet({super.key, required this.auth, required this.run, required this.lines});
  final Auth auth;
  final String run;
  final List<GetPayrollRunResponseLinesItem> lines;

  @override
  State<PayrollAdjustSheet> createState() => _PayrollAdjustSheetState();
}

class _PayrollAdjustSheetState extends State<PayrollAdjustSheet> with TkSending {
  final _amount = TextEditingController();
  final _reason = TextEditingController();
  final _key = SaveKey();
  // Nobody and neither chosen: the first person, or a bonus, is never saved
  // because the sheet began with it.
  String _who = '';
  String? _type;

  @override
  void dispose() {
    _amount.dispose();
    _reason.dispose();
    super.dispose();
  }

  String get _whoName => widget.lines.where((l) => l.employeeId == _who).firstOrNull?.name ?? '';

  Future<void> _pick() async {
    final id = await pickOneOf(
      context,
      open: true,
      faces: true,
      title: 'Who is it for?',
      value: _who,
      searchHint: widget.lines.length > 5 ? 'Find a name' : null,
      choices: [for (final l in widget.lines) (l.employeeId, l.name, naira(l.netKobo))],
    );
    if (id != null && mounted) setState(() => (_who = id, error = null));
  }

  Future<void> _save() async {
    final kobo = payrollKobo(_amount.text);
    final reason = _reason.text.trim();
    final type = _type;
    if (_who.isEmpty || type == null) {
      setState(() => error = _who.isEmpty ? 'Say who it is for.' : 'Say if it is a bonus or a deduction.');
      return;
    }
    if (kobo == null || reason.isEmpty) {
      setState(() => error = 'Say how much, and why.');
      return;
    }
    await sending(() async {
      return widget.auth.api.adjustPayrollRun(run: widget.run, body: AdjustPayrollRunRequest(employeeId: _who, type: type, amountKobo: kobo, reason: reason, key: _key.of([_who, type, kobo, reason])));
    });
  }

  @override
  Widget build(BuildContext context) {
    final bonus = _type == 'bonus';
    return TkFormSheet(
      fit: true,
      title: 'A bonus or deduction',
      wrong: error,
      action: busy ? 'Adding…' : (bonus ? 'Add the bonus' : _type == null ? 'Add it' : 'Add the deduction'),
      onAction: busy ? null : () => unawaited(_save()),
      second: 'Cancel',
      secondUnder: true,
      onSecond: () => Navigator.of(context).pop(),
      children: [
        tkOnLine(
          Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              TkKitField(
                label: 'Who',
                field: false,
                child: TkPickBox(label: 'Who it is for', shown: _whoName.isEmpty ? 'Choose…' : _whoName, empty: _whoName.isEmpty, face: _whoName, onTap: () => unawaited(_pick())),
              ),
              const SizedBox(height: 20),
              TkChoiceChips<String?>(label: 'Which', chips: const [('bonus', 'A bonus'), ('deduction', 'A deduction')], on: _type, onPick: (v) => setState(() => (_type = v, error = null))),
              const SizedBox(height: 18),
              TkKitField(
                label: 'How much?',
                hint: bonus ? 'Before tax: tax and pension apply as usual.' : (_type == null ? null : 'Taken off before tax, so their pay falls by a little less than this.'),
                child: TkTextBox(key: const ValueKey('payroll-adjust-amount'), controller: _amount, money: true, prefix: '₦', figure: 31),
              ),
              const SizedBox(height: 17),
              TkKitField(
                label: 'Why',
                hint: bonus ? null : 'An advance repaid is a deduction.',
                child: TkTextBox(key: const ValueKey('payroll-adjust-reason'), controller: _reason, max: 200),
              ),
            ],
          ),
        ),
      ],
    );
  }
}

/// One person's pay, line by line; Leave out this month for those who may.
class PayrollLineSheet extends StatefulWidget {
  const PayrollLineSheet({super.key, required this.auth, required this.run, required this.line, required this.mayChange, this.payslip = false, this.period = ''});

  /// The payroll's ("November 2026"), said when they are left out of it.
  final String period;
  final Auth auth;
  final String run;
  final GetPayrollRunResponseLinesItem line;
  final bool mayChange;

  /// Open the payslip (a locked payroll, for payroll.read): the sheet
  /// closes with 'payslip'.
  final bool payslip;

  @override
  State<PayrollLineSheet> createState() => _PayrollLineSheetState();
}

class _PayrollLineSheetState extends State<PayrollLineSheet> with TkSending {
  final _reason = TextEditingController();
  final _key = SaveKey();
  bool _leaving = false;

  @override
  void dispose() {
    _reason.dispose();
    super.dispose();
  }

  Future<void> _leave() async {
    final reason = _reason.text.trim();
    if (reason.isEmpty) {
      setState(() => error = 'Say why.');
      return;
    }
    await sending(() async {
      return widget.auth.api.excludePayrollRun(run: widget.run, body: ExcludePayrollRunRequest(employeeId: widget.line.employeeId, reason: reason, key: _key.of(reason)));
    });
  }

  @override
  Widget build(BuildContext context) {
    final l = widget.line;
    final name = l.name.isEmpty ? 'Someone' : l.name;
    final face = TkFace(tkInitials(name), size: 56, name: name);
    if (_leaving) {
      return TkFormSheet(
        key: const ValueKey('leave-out'),
        fit: true,
        lead: face,
        title: 'Leave ${name.split(' ').first} out?',
        sub: [if (widget.period.isNotEmpty) widget.period, naira(l.netKobo)].join(' · '),
        wrong: error,
        danger: true,
        action: busy ? 'Leaving out…' : 'Leave out',
        onAction: busy ? null : () => unawaited(_leave()),
        second: 'Keep them in',
        secondUnder: true,
        onSecond: busy ? null : () => setState(() => (_leaving = false, error = null)),
        children: [
          tkOnLine(
            TkKitField(
              label: 'Why leave them out',
              hint: 'They’re not paid in this payroll only. Next month they’re in it again.',
              child: TkTextBox(key: const ValueKey('payroll-leave-reason'), controller: _reason, max: 200),
            ),
          ),
        ],
      );
    }
    final items = l.items ?? const <GetPayrollRunResponseLinesItemItemsItem>[];
    final emp = items.where((i) => i.kind == 'employer');
    return TkFormSheet(
      fit: true,
      lead: face,
      title: name,
      sub: 'This month’s pay',
      action: 'Done',
      onAction: () => Navigator.of(context).pop(false),
      second: widget.mayChange ? 'Leave out this month' : (widget.payslip ? 'Open the payslip' : null),
      secondUnder: true,
      secondDanger: widget.mayChange,
      onSecond: widget.mayChange ? () => setState(() => _leaving = true) : () => Navigator.of(context).pop('payslip'),
      children: [
        PayLines(
          earnings: [for (final i in items) if (i.kind == 'earning') (i.label, i.amountKobo)],
          grossKobo: l.totalEarningsKobo ?? l.grossKobo ?? 0,
          deductions: [for (final i in items) if (i.kind == 'deduction') (i.label, i.amountKobo)],
          netKobo: l.netKobo,
        ),
        if (emp.isNotEmpty)
          TkSection(title: 'The business also pays', children: [TkFactLines([for (final i in emp) (words: i.label, note: '', end: naira(i.amountKobo))])]),
      ],
    );
  }
}

// --- one payroll ---

class PayrollRunPage extends StatelessWidget {
  const PayrollRunPage({super.key, required this.auth, required this.run, this.summary, this.backLabel = 'Back to Payroll'});
  final Auth auth;
  final String run;

  /// The run as the list had it, shown while the whole run is read.
  final PayrollRun? summary;
  final String backLabel;

  // The open look (docs/spec/mobile-app-look.md, "The open look", "Payroll
  // and team").
  @override
  Widget build(BuildContext context) => TkOpen(child: _RunOpen(this));
}

class _RunOpen extends StatefulWidget {
  const _RunOpen(this.page);
  final PayrollRunPage page;

  @override
  State<_RunOpen> createState() => _PayrollRunPageState();
}

class _PayrollRunPageState extends State<_RunOpen> {
  GetPayrollRunResponse? _got;
  Object? _error;
  String? _said;
  bool _busy = false;

  Auth get _auth => widget.page.auth;
  String get _run => widget.page.run;

  @override
  void initState() {
    super.initState();
    unawaited(_load());
  }

  Future<void> _load() async {
    try {
      final r = await _auth.api.getPayrollRun(run: _run);
      if (mounted) setState(() => (_got = r, _error = null));
    } on Object catch (e) {
      if (mounted) setState(() => _error = e);
    }
  }

  Future<void> _do(Future<Object?> Function() fn, String said) async {
    if (_busy) return;
    setState(() => _busy = true);
    try {
      final out = await fn();
      if (!mounted) return;
      final wrong = payrollNotWorkedOut(out);
      showTkToast(context, wrong ?? said, error: wrong != null);
      await _load();
    } on Object catch (e) {
      if (mounted) showTkToast(context, errorWords(e), error: true);
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  Future<void> _decide(PayrollRun r, String action) async {
    final words = await _sheet<String>(context, action == 'reject' ? PayrollRejectSheet(auth: _auth, run: r, linked: _got?.may?.linked ?? true) : PayrollCodeSheet(auth: _auth, run: r, action: action, lines: _got?.lines ?? const []));
    if (words == null || !mounted) return;
    setState(() => _said = words);
    await _load();
  }

  Future<void> _openLine(GetPayrollRunResponseLinesItem l, bool may) async {
    final slips = _got?.payment?.mayPayslips ?? false;
    final changed = await _sheet<Object>(context, PayrollLineSheet(auth: _auth, run: _run, line: l, mayChange: may, payslip: slips && !may, period: _period));
    if (changed == 'payslip' && mounted) {
      await _push(context, PayslipPage(auth: _auth, payslip: l.payslipId, own: false, backLabel: 'Back to the payroll'));
      return;
    }
    if (changed is ExcludePayrollRunResponse && mounted) {
      final wrong = payrollNotWorkedOut(changed);
      showTkToast(context, wrong ?? '${l.name} left out this month', error: wrong != null);
      await _load();
    }
  }

  Future<void> _adjust(List<GetPayrollRunResponseLinesItem> lines) async {
    final added = await _sheet<AdjustPayrollRunResponse>(context, PayrollAdjustSheet(auth: _auth, run: _run, lines: lines));
    if (added == null || !mounted) return;
    final wrong = payrollNotWorkedOut(added);
    if (wrong != null) showTkToast(context, wrong, error: true);
    await _load();
  }

  Future<void> _cancel(PayrollRun r) async {
    final yes = await askSure(
      context,
      title: 'Cancel ${payrollPeriod(r.periodStart, r.periodEnd)} payroll?',
      body: 'No one is paid from it. You can prepare it again.',
      ok: 'Cancel this payroll',
      cancel: 'Keep it',
      danger: true,
      icon: 'b-calendar',
    );
    if (!yes || !mounted) return;
    await _do(() => _auth.api.cancelPayrollRun(run: _run, body: CancelPayrollRunRequest(key: payrollKey())), 'Payroll cancelled');
  }

  String get _period {
    final r = _got?.run.summary ?? widget.page.summary;
    return r == null ? '' : payrollPeriod(r.periodStart, r.periodEnd);
  }

  void _compute() => unawaited(_do(() => _auth.api.computePayrollRun(run: _run, body: ComputePayrollRunRequest(key: payrollKey())), 'Worked out again'));

  void _settings() => unawaited(_push(context, PayrollSettingsPage(auth: _auth)).then((_) {
    if (mounted) unawaited(_load());
  }));

  static const _order = {'failed': 0, 'returned': 1, 'waiting': 2, 'paid': 3};

  Widget _line(GetPayrollRunResponseLinesItem l, bool open, bool may) {
    final s = payrollLineState(l.state);
    final staff = l.staff is Map ? (l.staff! as Map).cast<String, dynamic>() : null;
    final staffId = staff?['user_id'] is String ? staff!['user_id'] as String : '';
    final staffName = staff?['name'] is String ? staff!['name'] as String : '';
    final reason = (l.reason ?? '').trim();
    final breakdown = (l.items ?? const []).isNotEmpty;
    final sub = [
      if (reason.isNotEmpty) reason,
      if (reason.isEmpty && staffId.isNotEmpty && staffName.isNotEmpty && staffName != l.name) 'Staff: $staffName',
      if (reason.isEmpty && staffId.isEmpty) 'Not linked to your staff',
    ].join(' · ');
    return TkListRow(
      title: l.name.isEmpty ? 'Someone' : l.name,
      letters: l.name,
      sub: sub,
      subLines: 4,
      titleLines: 2,
      amountKobo: l.netKobo,
      status: open && breakdown ? null : s.words,
      statusTone: s.tone == CardTone.lime ? CardTone.plain : s.tone,
      semanticsLabel: '${l.name}: ${naira(l.netKobo)}, ${s.words}${reason.isNotEmpty ? '. $reason' : ''}'
          '${breakdown ? '. See the breakdown' : staffId.isNotEmpty ? '. Open their staff page' : ''}',
      onTap: breakdown
          ? () => unawaited(_openLine(l, may))
          : staffId.isEmpty
              ? null
              : () => unawaited(openPayrollStaff(context, _auth, staffId)),
    );
  }

  /// The green: how it stands, what it comes to, what it is made of (or who
  /// has been paid), and the one thing to do next.
  Widget _green(PayrollRun r) {
    final got = _got;
    final st = payrollStatus(r.status);
    final pay = got?.payment;
    final paying = pay != null && pay.status != 'NOT_SCHEDULED';
    final day = shortDay(r.payDate);
    final may = got?.may;
    final next = (may?.approve ?? false) ? payrollNextDecision(r.status) : null;
    final approval = got?.approvalUrl ?? '';
    final period = payrollPeriod(r.periodStart, r.periodEnd);
    // The payment's own count once it is on its way, else the lines'.
    final k = got?.counts;
    final c = paying && pay.paid + pay.failed + pay.returned > 0
        ? (paid: pay.paid, waiting: pay.pending, failed: pay.failed, returned: pay.returned)
        : (k == null ? null : (paid: k.paid, waiting: k.waiting, failed: k.failed, returned: k.returned));
    final counted = c != null && c.paid + c.failed + c.returned > 0;
    final off = r.totalGrossKobo - r.totalNetKobo;
    final draft = r.status == 'DRAFT';
    // Its two parts only while it is being decided.
    final parts = r.status == 'COMPUTED' && !counted && r.totalNetKobo > 0 && off > 0;
    // The payment's own words once it is on its way.
    final words = paying && pay.words.isNotEmpty ? pay.words : (got?.paysOn ?? st.words);
    final worry = paying ? pay.tone == 'warn' || pay.tone == 'bad' : st.tone == CardTone.warn || st.tone == CardTone.danger;
    final wallet = got?.funding;
    final waitsForMoney = paying && pay.status == 'AWAITING_FUNDS';
    final recalc = draft && next == null && (may?.prepare ?? false);
    Widget cta(String label, VoidCallback? onTap, {String? semantics, String under = '', String words = '', String? wordsSemantics, VoidCallback? onWords, String? icon}) =>
        TkPineCta(label: label, semantics: semantics, under: under, words: words, wordsSemantics: wordsSemantics, onWords: onWords, icon: icon, onTap: onTap);
    return TkMoneyTop(
      key: paying ? const ValueKey('payroll-payment') : null,
      semanticsLabel: '${naira(r.totalNetKobo)} net to ${peopleCount(r.employeeCount)}${day.isEmpty ? '' : ', pay day $day'}. $words',
      label: words,
      labelInk: worry ? TkPine.late : (draft || r.status == 'CANCELLED' ? null : tkLookOpenPine.limeInk),
      end: day.isEmpty ? '' : 'Pay day $day',
      kobo: r.totalNetKobo,
      sub: got?.notWorkedOut != null && r.totalNetKobo == 0
          ? 'Payrolla has not worked it out yet'
          : ['net to ${peopleCount(r.employeeCount)}', if (!parts && r.totalGrossKobo > 0) '${naira(r.totalGrossKobo)} before deductions'].join(' · '),
      children: [
        if (parts) ...[
          TkMoneyShares([
            (color: tkLookOpenPine.limeInk, words: 'Net pay', kobo: r.totalNetKobo, amount: naira(r.totalNetKobo)),
            (color: TkPine.late, words: 'Deductions', kobo: off, amount: naira(off)),
          ]),
          TkPineWhole('Before deductions', naira(r.totalGrossKobo)),
        ],
        if (counted)
          TkMoneyShares([
            for (final (color, words, n) in [
              (tkLookOpenPine.limeInk, 'Paid', c.paid),
              (tkPineTeal, 'Waiting', c.waiting),
              (tkLookOpenPine.redInk, 'Not paid', c.failed),
              (TkPine.late, 'Returned by the bank', c.returned),
            ])
              (color: color, words: words, kobo: n, amount: peopleCount(n)),
          ]),
        // How far the wallet goes, where the server says what is in it.
        if (waitsForMoney && wallet != null && wallet.hasWallet && wallet.neededKobo > 0) ...[
          const SizedBox(height: 20),
          Builder(builder: (context) => TkProgress((wallet.availableKobo / wallet.neededKobo).clamp(0.0, 1.0), color: TkLook.of(context).on, semanticsLabel: 'In your Payrolla wallet, of what it needs')),
          Padding(padding: const EdgeInsets.only(top: 9), child: Text('${naira(wallet.availableKobo)} in your Payrolla wallet', style: tkText(size: 14.5, lineHeight: 1.4, color: TkPine.soft))),
        ],
        if (next == 'approve')
          cta('Approve', () => unawaited(_decide(r, 'approve')), semantics: 'Approve $period payroll', words: 'Reject', wordsSemantics: 'Reject: send it back', onWords: () => unawaited(_decide(r, 'reject')))
        else if (next == 'lock')
          cta('Lock and pay', () => unawaited(_decide(r, 'lock')), semantics: 'Lock and pay $period payroll', under: payrollLockWarning(day.isEmpty ? 'pay day' : day))
        else if (paying && pay.mayRetry)
          cta(
            'Pay the failed ones again',
            () => unawaited(_decide(r, 'retry_failed')),
            words: pay.mayPayNow ? 'Pay now' : '',
            onWords: pay.mayPayNow ? () => unawaited(_decide(r, 'pay_now')) : null,
          )
        else if (paying && pay.mayPayNow)
          cta('Pay now', () => unawaited(_decide(r, 'pay_now')))
        else if (!(may?.approve ?? false) && approval.isNotEmpty)
          cta('Review and approve in Payrolla', () => unawaited(openOrSay(context, () => openOutside(Uri.parse(approval)), 'Payrolla could not be opened.')), icon: 'b-arrow')
        else if (recalc)
          cta(_busy ? 'Recalculating…' : 'Recalculate', _busy ? null : _compute),
      ],
    );
  }

  List<Widget> _changes(GetPayrollRunResponseChanges c) => [
    for (final n in c.new_) TkListRow(title: n, letters: n, sub: 'New this month', titleLines: 2),
    for (final p in c.payChanged)
      TkListRow(
        title: p.name,
        letters: p.name,
        sub: 'Pay changed from ${naira(p.fromKobo)}',
        titleLines: 2,
        amount: naira(p.toKobo),
        semanticsLabel: '${p.name}: pay changed from ${naira(p.fromKobo)} to ${naira(p.toKobo)}',
      ),
    for (final n in c.left) TkListRow(title: n, letters: n, sub: 'Not paid this month', titleLines: 2),
  ];

  @override
  Widget build(BuildContext context) {
    final look = TkLook.of(context);
    final got = _got;
    final r = got?.run.summary ?? widget.page.summary;
    final lines = [...?got?.lines]..sort((a, b) => (_order[a.state] ?? 2) - (_order[b.state] ?? 2));
    final notPaid = lines.where((l) => l.state == 'failed' || l.state == 'returned').toList();
    final rest = lines.where((l) => l.state != 'failed' && l.state != 'returned').toList();
    final may = got?.may;
    final open = r != null && (r.status == 'DRAFT' || r.status == 'COMPUTED');
    final prep = (may?.prepare ?? false) && open;
    final next = r != null && (may?.approve ?? false) ? payrollNextDecision(r.status) : null;
    final changes = got?.changes;
    final changed = changes == null ? const <Widget>[] : _changes(changes);
    final pay = got?.payment;
    final short = pay == null || pay.status == 'SCHEDULED' ? got?.funding : null;
    final adjustments = got?.adjustments ?? const [];
    final out = got?.exclusions ?? const [];
    return TkPageScreen(
      title: r == null ? 'Payroll' : payrollPeriod(r.periodStart, r.periodEnd),
      backLabel: widget.page.backLabel,
      description: 'Each person’s pay as Payrolla works it out, and approving it. Each step that pays is confirmed with a code Payrolla sends you.',
      onRefresh: _load,
      hero: r == null ? (_error == null ? const TkMoneyTop(label: 'Net pay', kobo: null) : null) : _green(r),
      children: [
        if (_error != null) payrollRefusal(context, _error!, 'The run did not load'),
        if (_said != null) TkSaid(key: const ValueKey('payroll-said'), [_said!]),
        if (pay != null && pay.status == 'AWAITING_FUNDS')
          TkCallout(
            key: const ValueKey('payroll-add-money'),
            leading: TkSquare('b-alert', color: look.orange),
            title: 'Add money to your Payrolla wallet',
            sub: 'Payrolla pays as soon as it’s in.',
            subLines: 3,
            color: look.orange,
          ),
        if (pay != null && pay.returned > 0)
          TkCallout(
            key: const ValueKey('payroll-returned'),
            leading: TkSquare('b-alert', color: look.orange),
            title: pay.returned == 1 ? 'The bank sent 1 payment back' : 'The bank sent ${pay.returned} payments back',
            sub: 'Taskiem can’t send ${pay.returned == 1 ? 'it' : 'them'} again. Check their account under Team, and ask Payrolla how to pay them.',
            subLines: 5,
            color: look.orange,
          ),
        if (pay != null && pay.cannotPay && (pay.status == 'SCHEDULED' || pay.failed > 0))
          TkCallout(leading: TkSquare('b-lock', color: look.orange), title: 'In Payrolla you can’t send payments', sub: 'Ask the owner.', color: look.orange),
        if (got?.notWorkedOut != null)
          TkCallout(
            leading: TkSquare('b-alert', color: look.orange),
            title: got?.sentBack ?? false ? 'Sent back' : 'Not worked out yet',
            sub: got!.notWorkedOut,
            subLines: 6,
            color: look.orange,
            under: true,
            // The green has it while nothing else is to be done there.
            button: (may?.prepare ?? false) && !(r?.status == 'DRAFT' && next == null) ? 'Recalculate' : null,
            onPressed: _compute,
          ),
        if (got?.noAccount != null)
          TkCallout(
            key: const ValueKey('payroll-no-account'),
            leading: TkSquare('b-alert', color: look.orange),
            title: 'No account to be paid into',
            sub: got!.noAccount!.words,
            subLines: 8,
            color: look.orange,
          ),
        if (short != null && short.shortByKobo > 0)
          TkCallout(
            key: const ValueKey('payroll-short'),
            leading: TkSquare('b-alert', color: look.orange),
            title: 'Short by ${naira(short.shortByKobo)}',
            sub: short.words,
            subLines: 6,
            color: look.orange,
          ),
        if (next != null && !(may?.linked ?? false))
          TkCallout(
            leading: TkSquare('b-alert', color: look.orange),
            title: 'Link your Payrolla account first',
            sub: 'It takes one code.',
            color: look.orange,
            under: true,
            button: 'Link my Payrolla account',
            onPressed: _settings,
          ),
        if (may?.reconnect ?? false)
          TkCallout(
            leading: TkSquare('b-alert', color: look.orange),
            title: 'Reconnect Payrolla to do this here',
            color: look.orange,
            under: true,
            button: 'Payroll settings',
            onPressed: _settings,
          ),
        if (changed.isNotEmpty) TkSection(title: 'Since ${changes?.since ?? 'last month'}', children: changed),
        if (got == null && _error == null) const TkSkeleton(rows: 3, label: 'Loading the payroll…'),
        if (got != null && lines.isEmpty) const TkQuiet('No one in this payroll yet. Payrolla adds each person’s pay as it works the payroll out.'),
        if (notPaid.isNotEmpty) TkSection(title: 'Not paid', count: notPaid.length, children: [for (final l in notPaid) _line(l, open, prep)]),
        if (rest.isNotEmpty) TkSection(title: notPaid.isEmpty ? 'Each person' : 'Everyone else', count: notPaid.isEmpty ? rest.length : null, children: [for (final l in rest) _line(l, open, prep)]),
        if (adjustments.isNotEmpty || prep)
          TkSection(
            title: 'Bonuses and deductions',
            lead: adjustments.isEmpty ? const Padding(padding: EdgeInsets.symmetric(vertical: 8), child: TkQuiet('None this month.')) : null,
            children: [
              for (final a in adjustments)
                () {
                  final bonus = a.type == 'bonus';
                  final amount = '${bonus ? '+' : '−'}${naira(a.amountKobo)}';
                  return TkListRow(
                    title: a.name.isEmpty ? 'Someone' : a.name,
                    letters: a.name,
                    sub: '${bonus ? 'Bonus' : 'Deduction'} · ${a.reason}',
                    subLines: 3,
                    titleLines: 2,
                    amount: prep ? null : amount,
                    amountColor: bonus ? look.accent : null,
                    trailing: prep
                        ? TkEndActs(
                            over: amount,
                            overInk: bonus ? look.accent : null,
                            money: true,
                            act: TkInWords(
                              label: 'Remove',
                              danger: true,
                              room: const EdgeInsets.fromLTRB(20, 4, 0, 11),
                              semantics: 'Remove ${a.name}’s ${a.type}',
                              onTap: _busy ? null : () => unawaited(_do(() => _auth.api.unadjustPayrollRun(run: _run, id: a.id, key: payrollKey()), 'Removed')),
                            ),
                          )
                        : null,
                  );
                }(),
              if (prep) TkListRow(title: 'Add a bonus or deduction', icon: 'b-plus', accent: true, titleLines: 2, onTap: () => unawaited(_adjust(lines))),
            ],
          ),
        if (out.isNotEmpty)
          TkSection(
            title: 'Left out this month',
            children: [
              for (final x in out)
                TkListRow(
                  title: x.name,
                  letters: x.name,
                  sub: x.reason,
                  subLines: 3,
                  titleLines: 2,
                  trailing: prep
                      ? TkInWords(
                          label: 'Put back',
                          size: 15,
                          semantics: 'Put ${x.name} back',
                          onTap: _busy ? null : () => unawaited(_do(() => _auth.api.putBackPayrollRun(run: _run, id: x.id, key: payrollKey()), '${x.name} is back in')),
                        )
                      : null,
                ),
            ],
          ),
        if (prep)
          tkOnLine(
            Wrap(
              spacing: 28,
              children: [
                TkInWords(label: 'Recalculate', size: 15, flush: true, room: const EdgeInsets.symmetric(vertical: 12), onTap: _busy ? null : _compute),
                TkInWords(label: 'Cancel this payroll', size: 15, danger: true, flush: true, room: const EdgeInsets.symmetric(vertical: 12), onTap: _busy ? null : () => unawaited(_cancel(r))),
              ],
            ),
          ),
      ],
    );
  }
}

/// The months' net pay up to [upTo]'s, the last five there were a payroll
/// for, the oldest first: a cancelled one counts for nothing.
List<({String month, int kobo})> payrollMonthPay(List<PayrollRun> runs, PayrollRun upTo) {
  final by = <String, int>{};
  for (final r in runs) {
    if (r.periodStart.length < 7 || r.periodStart.compareTo(upTo.periodStart) > 0) continue;
    if (r.status == 'CANCELLED' && r.runId != upTo.runId) continue;
    by.update(r.periodStart.substring(0, 7), (n) => n + r.totalNetKobo, ifAbsent: () => r.totalNetKobo);
  }
  const names = ['Jan', 'Feb', 'Mar', 'Apr', 'May', 'Jun', 'Jul', 'Aug', 'Sep', 'Oct', 'Nov', 'Dec'];
  final months = by.keys.toList()..sort();
  return [
    for (final m in months.length > 5 ? months.sublist(months.length - 5) : months)
      if ((int.tryParse(m.substring(5, 7)) ?? 0) case final n when n >= 1 && n <= 12) (month: names[n - 1], kobo: by[m]!),
  ];
}

/// The Payroll page's green while this month's payroll is not prepared, for
/// those who may: Prepare opens the payroll once made.
class PayrollPrepare extends StatefulWidget {
  const PayrollPrepare({super.key, required this.auth, required this.month, required this.company, required this.onChanged});
  final Auth auth;
  final GetPayrollResponseThisMonth month;
  final String company;
  final VoidCallback onChanged;

  @override
  State<PayrollPrepare> createState() => _PayrollPrepareState();
}

class _PayrollPrepareState extends State<PayrollPrepare> {
  final _key = SaveKey();
  bool _busy = false;

  Future<void> _prepare() async {
    setState(() => _busy = true);
    try {
      final out = await widget.auth.api.preparePayrollRun(body: PreparePayrollRunRequest(period: widget.month.period, key: _key.of(widget.month.period)));
      if (!mounted) return;
      // The page behind draws the payroll in this one's place: what is
      // needed after is kept first.
      final auth = widget.auth;
      final changed = widget.onChanged;
      final nav = Navigator.of(context);
      changed();
      final wrong = payrollNotWorkedOut(out);
      if (wrong != null) showTkToast(context, wrong, error: true);
      await nav.push(TkRoute<void>(pageBuilder: (_, _, _) => PayrollRunPage(auth: auth, run: out.run.runId, summary: out.run)));
      changed();
    } on Object catch (e) {
      final existing = e is ApiError && e.body['run_id'] is String ? e.body['run_id'] as String : null;
      if (!mounted) return;
      showTkToast(context, errorWords(e), error: existing == null);
      if (existing != null) {
        // The page behind did not know of it.
        final changed = widget.onChanged;
        await _push(context, PayrollRunPage(auth: widget.auth, run: existing));
        changed();
      }
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    final m = widget.month;
    return TkPineSays(
      key: const ValueKey('payroll-this-month'),
      label: 'This month',
      end: widget.company,
      title: '${m.month}’s payroll is not prepared yet',
      sub: 'Payrolla works out each person’s pay, tax and pension.',
      children: [TkPineCta(label: _busy ? 'Preparing…' : 'Prepare ${m.month} payroll', onTap: _busy ? null : () => unawaited(_prepare()))],
    );
  }
}

/// The chat's card as the Taskiem conversation keeps it: the run and
/// its period.
({String run, String period})? payrollCardOf(String text) {
  try {
    final v = jsonDecode(text);
    if (v is Map && v['run_id'] is String && (v['run_id'] as String).isNotEmpty) {
      return (run: v['run_id'] as String, period: v['period'] is String ? v['period'] as String : '');
    }
  } on FormatException {
    return null;
  }
  return null;
}

/// A payroll's card in the Taskiem chat, drawn from Payrolla when shown,
/// with Approve (or Lock and pay), Reject and Open.
class PayrollChatCard extends StatefulWidget {
  const PayrollChatCard({super.key, required this.auth, required this.run, required this.period, this.live});
  final Auth auth;
  final String run;
  final String period;

  /// The chat's live stream: a payroll_run event for this payroll (decided
  /// elsewhere: another person, a chat app, Payrolla) reads it again.
  final ChatLive? live;

  @override
  State<PayrollChatCard> createState() => _PayrollChatCardState();
}

class _PayrollChatCardState extends State<PayrollChatCard> {
  GetPayrollRunResponse? _got;

  /// It could not be read; [_hidden]: it is not theirs to see.
  bool _failed = false;
  bool _hidden = false;
  bool _busy = false;
  String? _said;

  StreamSubscription<LiveEvent>? _heard;

  @override
  void initState() {
    super.initState();
    unawaited(_load());
    _heard = widget.live?.events.listen((e) {
      if (e is LivePayrollRun && e.run == widget.run) unawaited(_load());
    });
  }

  @override
  void dispose() {
    unawaited(_heard?.cancel());
    super.dispose();
  }

  /// Recalculate, as the payroll's page does (POST …/compute).
  Future<void> _recalculate() async {
    if (_busy) return;
    setState(() => _busy = true);
    try {
      final out = await widget.auth.api.computePayrollRun(run: widget.run, body: ComputePayrollRunRequest(key: payrollKey()));
      if (!mounted) return;
      setState(() => _said = out.computeError ?? 'Worked out again.');
      await _load();
    } on Object catch (e) {
      if (mounted) showTkToast(context, errorWords(e), error: true);
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  Future<void> _load() async {
    try {
      final r = await widget.auth.api.getPayrollRun(run: widget.run);
      if (mounted) setState(() => (_got = r, _failed = false));
    } on Object catch (e) {
      if (mounted) setState(() => (_failed = true, _hidden = payNotTheirs(e)));
    }
  }

  Future<void> _decide(PayrollRun r, String action) async {
    final words = await _sheet<String>(
        context, action == 'reject' ? PayrollRejectSheet(auth: widget.auth, run: r, linked: _got?.may?.linked ?? true) : PayrollCodeSheet(auth: widget.auth, run: r, action: action, lines: _got?.lines ?? const []));
    if (words == null || !mounted) return;
    setState(() => _said = words);
    await _load();
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final paper = TkPaperLook.of(context);
    final got = _got;
    final r = got?.run.summary;
    final name = '${widget.period.isEmpty ? 'This month’s' : widget.period} payroll';
    if (r == null) {
      return TkSlipFrame(
        label: name,
        child: TkSlip(
          top: 12,
          under: _failed && !_hidden
              ? TkSlipAnswers([slipAnswer('Try again', () {
                  setState(() => _failed = false);
                  unawaited(_load());
                }, said: 'Load the payroll again')], start: true)
              : null,
          child: TkSlipHead(label: name, figure: !_failed ? 'Loading the payroll…' : (_hidden ? 'You can’t see this payroll here' : 'This payroll did not load'), title: true),
        ),
      );
    }
    final pay = got?.payment;
    final next = (got?.may?.approve ?? false) ? (payrollNextDecision(r.status) ?? ((pay?.mayRetry ?? false) ? 'retry_failed' : null)) : null;
    final st = payrollStatus(r.status);
    final recalc = payrollMayRecalculate(r.status, got?.may?.prepare ?? false);
    final changes = got?.changes;
    // What became of it is stamped; what it waits for is said.
    final on = got?.paysOn;
    final stamp = on != null
        ? null
        : switch (r.status) {
            'DRAFT' || 'LOCKED' || 'CANCELLED' => TkStampTone.quiet,
            'APPROVED' || 'COMPLETED' => TkStampTone.good,
            'FAILED' => TkStampTone.bad,
            _ => null,
          };
    final said = [
      if (pay != null && pay.status != 'NOT_SCHEDULED' && pay.status != 'SCHEDULED')
        TkSlipSmall(pay.words, key: const ValueKey('payroll-card-payment'), size: 14, ink: pay.tone == 'ok' ? paper.good : paper.warn),
      if ((pay == null || pay.status == 'SCHEDULED') && (got?.funding?.shortByKobo ?? 0) > 0) TkSlipSmall('Your Payrolla wallet is short by ${naira(got!.funding!.shortByKobo)}', size: 14, ink: paper.warn),
      if (_said != null) Semantics(liveRegion: true, child: TkSlipSmall(_said!, size: 14)),
    ];
    void open() => unawaited(_push(context, PayrollRunPage(auth: widget.auth, run: r.runId, summary: r, backLabel: 'Back to the chat')));
    return TkSlipFrame(
      width: 316,
      label: name,
      child: TkSlipGrow(
        child: TkSlip(
          under: next == null && !recalc
              ? null
              : TkSlipAnswers([
                  if (next == 'approve') slipAnswer('Reject', () => unawaited(_decide(r, 'reject')), said: 'Reject ${widget.period} payroll', quiet: true),
                  if (next != null) slipAnswer(payrollActionWords(next), () => unawaited(_decide(r, next)), said: '${payrollActionWords(next)} ${widget.period} payroll'),
                  if (recalc)
                    slipAnswer(_busy ? 'Recalculating…' : 'Recalculate', _busy ? null : () => unawaited(_recalculate()), said: 'Recalculate ${widget.period} payroll'),
                ], start: true),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              // The slip itself opens the payroll.
              Semantics(
                container: true,
                button: true,
                label: '${widget.period} payroll: ${naira(r.totalNetKobo)}, ${peopleCount(r.employeeCount)}, ${on ?? st.words}. Open',
                onTap: open,
                excludeSemantics: true,
                child: TkPress(
                  scale: 0.985,
                  onTap: open,
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.stretch,
                    children: [
                      if (stamp == null) TkSlipSmall('$name ›', size: 13),
                      TkSlipHead(
                        label: stamp == null ? '' : '$name ›',
                        figure: naira(r.totalNetKobo),
                        end: stamp != null
                            ? TkStamp(st.words, tone: stamp, lands: _said != null)
                            : Padding(
                                padding: const EdgeInsets.only(top: 6),
                                child: ConstrainedBox(
                                  constraints: const BoxConstraints(maxWidth: 150),
                                  child: Text(
                                    on ?? st.words,
                                    textAlign: TextAlign.right,
                                    style: tkText(size: 14, weight: 580, lineHeight: 1.3, color: st.tone == CardTone.warn ? paper.warn : (st.tone == CardTone.danger ? paper.bad : t.muted)),
                                  ),
                                ),
                              ),
                      ),
                      const TkSlipRule(),
                      TkSlipLine('To', peopleCount(r.employeeCount)),
                      TkSlipLine('Pay day', shortDay(r.payDate)),
                      if (changes != null) ...[
                        if (changes.new_.isNotEmpty) TkSlipLine('New this month', changes.new_.join(', ')),
                        if (changes.left.isNotEmpty) TkSlipLine('Not paid this month', changes.left.join(', ')),
                        for (final p in changes.payChanged) TkSlipLine(p.name, '${naira(p.fromKobo)} to ${naira(p.toKobo)}'),
                      ],
                    ],
                  ),
                ),
              ),
              for (final w in said) Padding(padding: const EdgeInsets.only(top: 5), child: w),
            ],
          ),
        ),
      ),
    );
  }
}

/// Opens a staff member's page from a payroll (kept for the lines that
/// name one).
Future<void> openPayrollStaff(BuildContext context, Auth auth, String user) => _push(context, StaffPersonPage(auth: auth, user: user, backLabel: 'Back to the run'));
