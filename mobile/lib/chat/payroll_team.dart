// Staff and pay from Taskiem (P4b-2, docs/spec/chat-pay-people.md):
// Payroll → Team (everyone in Payrolla, pay to those who may see it), Add
// someone with their account checked, Change (name, email, department,
// pay from a date; never the phone or a job title), a new salary account
// held for another approver, End employment (today); Payroll → Account
// changes, approved with Payrolla's code or rejected with a note; and My
// pay, where a staff member asks for their own new account and types the
// code Payrolla texts them. Payrolla keeps the pay and the accounts; an
// account number and a code go to Payrolla once and are kept nowhere.

import 'dart:async';
import 'dart:convert' show jsonDecode;
import 'dart:math' as math;

import 'package:flutter/material.dart' show showDatePicker;
import 'package:flutter/widgets.dart';

import '../api/api.g.dart';
import '../api/transport.dart' show ApiError;
import '../app/auth.dart';
import '../kit/forms.dart' show TkSwitchRow, errorWords, nairaKobo;
import '../kit/kit.dart' show TkAppLook;
import '../kit/list.dart' show TkEmpty;
import '../kit/look.dart';
import '../kit/mobile.dart';
import '../kit/modal.dart' show showTkToast;
import '../kit/open.dart';
import '../kit/open_money.dart';
import '../kit/open_pay.dart';
import '../kit/open_school.dart' show TkPageFigure;
import '../kit/open_stock.dart' show TkCountBox, TkTwoFields;
import '../kit/page.dart';
import '../kit/sheet.dart';
import '../kit/slip.dart';
import '../theme/look.dart';
import '../theme/theme.dart';
import 'pay_diary.dart' show bankNameCase;
import 'approve.dart' show TkTextBox;
import 'customer.dart' show phoneWords;
import 'groups.dart' show askSure, pickOneOf;
import 'live.dart' show ChatLive, LiveEvent, LivePayrollBankChange;
import 'payroll_code.dart';
import 'payroll_page.dart' show PayrollStaffPage, peopleCount;
import 'payroll_settings.dart' show payrollKey;
import 'payslip.dart' show MyPayGreen, MyPayslipsSection, payNotTheirs;
import 'product_form.dart' show SaveKey;
import 'words.dart' show CardTone, naira;

Map<String, dynamic>? _map(Object? v) => v is Map ? v.cast<String, dynamic>() : null;
String _str(Object? v) => v is String ? v : '';

Future<void> _push(BuildContext context, Widget page) => Navigator.of(context).push(TkRoute<void>(pageBuilder: (_, _, _) => page));

/// Opens Payroll → Team.
Future<void> openPayrollTeam(BuildContext context, Auth auth, {String backLabel = 'Back to Payroll'}) => _push(context, PayrollTeamPage(auth: auth, backLabel: backLabel));

/// Opens Payroll → Account changes; [live], the chat's live stream, reads
/// the list again when one is decided elsewhere.
Future<void> openPayrollChanges(BuildContext context, Auth auth, {String backLabel = 'Back to Payroll', ChatLive? live}) =>
    _push(context, PayrollChangesPage(auth: auth, backLabel: backLabel, live: live));

/// Opens My pay.
Future<void> openMyPay(BuildContext context, Auth auth, {String backLabel = 'Back'}) => _push(context, MyPayPage(auth: auth, backLabel: backLabel));

/// "••6789".
String masked(String last4) => '••$last4';

/// "Guaranty Trust Bank ••6789", or that there is none.
String payrollBankLine(Map<String, dynamic>? b) => b == null ? 'No account yet' : '${_str(b['bank'])} ${masked(_str(b['last4']))}';

/// How a held change was asked for, in words.
String payrollViaWords(String via, String? askedBy) => switch (via) {
  'in_taskiem' => (askedBy ?? '').isEmpty ? 'Asked in Taskiem' : 'Asked by $askedBy in Taskiem',
  'by_employee' => 'Asked by the employee',
  _ => 'Asked in Payrolla',
};

/// A person's line on Team: their department, their account, and whether
/// they left or have a change waiting.
String payrollMemberSub(PayrollTeamMember m) => [
  if ((m.department ?? '').isNotEmpty) m.department!,
  payrollBankLine(_map(m.bank)),
  if (m.status == 'left') 'Has left',
  if (m.waitingChange != null) 'Account change waiting',
].join(' · ');

String _today() {
  final n = DateTime.now();
  String p(int v) => v.toString().padLeft(2, '0');
  return '${n.year}-${p(n.month)}-${p(n.day)}';
}

/// The banks a salary account can be at, read once.
List<ListPayrollBanksResponseBanksItem>? _banks;

/// Picks a bank from Payrolla's list, searched by name.
Future<ListPayrollBanksResponseBanksItem?> _pickBank(BuildContext context, Auth auth, String? value) async {
  final banks = _banks ??= (await auth.api.listPayrollBanks()).banks;
  if (!context.mounted) return null;
  final code = await pickOneOf(context, open: true, title: 'Bank', value: value, searchHint: 'Search banks', choices: [for (final b in banks) (b.code, b.name, '')]);
  return code == null ? null : banks.firstWhere((b) => b.code == code);
}

/// The bank and the account number, with the bank's name for the account
/// checked and shown before saving.
class _AccountFields extends StatefulWidget {
  const _AccountFields({required this.auth, required this.account, required this.bank, required this.onBank, this.check = true});
  final Auth auth;
  final TextEditingController account;
  final ListPayrollBanksResponseBanksItem? bank;
  final ValueChanged<ListPayrollBanksResponseBanksItem> onBank;
  final bool check;

  @override
  State<_AccountFields> createState() => _AccountFieldsState();
}

class _AccountFieldsState extends State<_AccountFields> {
  PayrollNameCheckResponse? _checked;
  String? _problem;
  bool _busy = false;

  /// The bank is being picked: its list is read first.
  bool _picking = false;
  late String _was = _digits;

  String get _digits => widget.account.text.replaceAll(RegExp(r'[\s-]'), '');

  @override
  void initState() {
    super.initState();
    widget.account.addListener(_typed);
  }

  @override
  void dispose() {
    widget.account.removeListener(_typed);
    super.dispose();
  }

  /// Another number: the name found was for the one before.
  void _typed() {
    if (_digits == _was || !mounted) return;
    setState(() => (_was = _digits, _checked = null, _problem = null));
  }

  Future<void> _pick() async {
    if (_picking) return;
    setState(() => _picking = true);
    try {
      final b = await _pickBank(context, widget.auth, widget.bank?.code);
      if (b == null || !mounted) return;
      widget.onBank(b);
      setState(() => (_checked = null, _problem = null));
    } on Object catch (e) {
      if (mounted) showTkToast(context, errorWords(e), error: true);
    } finally {
      if (mounted) setState(() => _picking = false);
    }
  }

  Future<void> _check() async {
    final b = widget.bank;
    final digits = _digits;
    if (b == null || digits.length != 10) return;
    setState(() => (_busy = true, _problem = null));
    try {
      final r = await widget.auth.api.payrollNameCheck(body: PayrollNameCheckRequest(bankCode: b.code, accountNumber: digits));
      if (mounted && digits == _digits && b.code == widget.bank?.code) setState(() => _checked = r);
    } on Object catch (e) {
      if (mounted) setState(() => _problem = errorWords(e));
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    final look = TkLook.of(context);
    final c = _checked;
    final ready = !_busy && widget.bank != null && _digits.length == 10;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        TkKitField(
          label: 'Bank',
          field: false,
          child: TkPickBox(
            label: 'Bank',
            shown: widget.bank?.name ?? (_picking && _banks == null ? 'Loading the banks…' : 'Choose the bank'),
            empty: widget.bank == null,
            onTap: () => unawaited(_pick()),
          ),
        ),
        const SizedBox(height: 17),
        TkKitField(
          label: 'Account number',
          error: _problem,
          under: c != null && c.checked ? TkCheckedName(bankNameCase(c.accountName ?? ''), sub: 'The bank’s name for this account') : null,
          child: TkTextBox(
            key: const ValueKey('payroll-account'),
            controller: widget.account,
            digits: 10,
            end: widget.check && c == null ? TkInWords(label: _busy ? 'Checking…' : 'Check the account', size: 15, onTap: ready ? () => unawaited(_check()) : null) : null,
          ),
        ),
        if (c != null && !c.checked) ...[
          const SizedBox(height: 12),
          TkCallout(leading: TkSquare('b-query', color: look.teal), title: 'Checked when you save', sub: c.words, subLines: 3, color: look.teal),
        ],
      ],
    );
  }
}

/// "Looks like Tunde Ade, already on payroll (same phone)".
String payrollLooksLike(GetPayrollTeamResponseStaffItemOnPayroll o) => 'Looks like ${o.name}, already on payroll (same ${o.by})';

/// Add someone to payroll; from a staff member when [from] is given, or
/// from a name said in the chat ([name]). From the chat's card ([card]),
/// saving it makes the card the done card. It pops the person added.
class PayrollAddSheet extends StatefulWidget {
  const PayrollAddSheet({super.key, required this.auth, this.from, this.name, this.card});
  final Auth auth;
  final GetPayrollTeamResponseStaffItem? from;
  final String? name;
  final String? card;

  @override
  State<PayrollAddSheet> createState() => _PayrollAddSheetState();
}

/// Add to payroll from a staff member's own page: the form filled in from
/// them, as Team has them now. True once they are added.
Future<bool> addStaffToPayroll(BuildContext context, Auth auth, String user, String name) async {
  final team = await auth.api.getPayrollTeam();
  final from = team.staff.where((s) => s.userId == user).firstOrNull;
  if (!context.mounted) return false;
  return await showTkOpenSheet<PayrollTeamMember>(context, (_) => PayrollAddSheet(auth: auth, from: from, name: name)) != null;
}

/// Today, for the Add someone form's start date (tests set a day).
@visibleForTesting
DateTime Function() payrollToday = DateTime.now;

String _ymd(DateTime d) => '${d.year}-${d.month.toString().padLeft(2, '0')}-${d.day.toString().padLeft(2, '0')}';

/// "1 Dec 2026", in a field that is half the width.
String _shortDate(DateTime d) => '${d.day} ${payrollDateWords(d).split(' ')[1].substring(0, 3)} ${d.year}';

/// "1 December 2026".
String payrollDateWords(DateTime d) {
  const months = ['January', 'February', 'March', 'April', 'May', 'June', 'July', 'August', 'September', 'October', 'November', 'December'];
  return '${d.day} ${months[d.month - 1]} ${d.year}';
}

class _PayrollAddSheetState extends State<PayrollAddSheet> with TkSending {
  final _first = TextEditingController();
  final _last = TextEditingController();
  final _phone = TextEditingController();
  final _email = TextEditingController();
  final _dept = TextEditingController();
  final _gross = TextEditingController();
  final _basic = TextEditingController();
  final _housing = TextEditingController();
  final _transport = TextEditingController();
  final _account = TextEditingController();
  ListPayrollBanksResponseBanksItem? _bank;
  DateTime _start = payrollToday();
  bool _parts = false;
  bool _pensionable = true;
  final _key = SaveKey();
  String? _problem;
  bool _busy = false;
  PayrollTeamMember? _done;

  @override
  void initState() {
    super.initState();
    final f = widget.from;
    final full = (f?.name ?? widget.name ?? '').trim();
    final words = full.split(RegExp(r'\s+')).where((w) => w.isNotEmpty).toList();
    _first.text = words.length > 1 ? words.sublist(0, words.length - 1).join(' ') : full;
    _last.text = words.length > 1 ? words.last : '';
    if (f != null) {
      _phone.text = f.phone ?? '';
      _email.text = f.email ?? '';
    }
    // A problem said goes once something is changed.
    for (final c in [_first, _last, _phone, _email, _gross, _basic, _housing, _transport, _account]) {
      c.addListener(_changed);
    }
  }

  // The bar of the split follows what is typed.
  void _changed() => setState(() => _problem = null);

  @override
  void dispose() {
    for (final c in [_first, _last, _phone, _email, _dept, _gross, _basic, _housing, _transport, _account]) {
      c.dispose();
    }
    super.dispose();
  }

  /// A part of the pay: 0 when empty, null when it is not an amount.
  int? _part(TextEditingController c) => c.text.trim().isEmpty ? 0 : nairaKobo(c.text);

  String? _missing() {
    if (_first.text.trim().isEmpty || _last.text.trim().isEmpty) return 'Give their first and last names.';
    if (_phone.text.trim().isEmpty && _email.text.trim().isEmpty) return 'Give a phone number or an email, for their payslip.';
    final g = nairaKobo(_gross.text);
    if (g == null || g <= 0) return 'Give their monthly pay.';
    final parts = [_part(_basic), _part(_housing), _part(_transport)];
    if (parts.any((p) => p == null || p < 0)) return 'Basic, housing and transport are amounts, like 150,000.';
    if (parts.fold<int>(0, (a, p) => a + p!) > g) return 'Basic, housing and transport can’t add up to more than the monthly pay.';
    if (_bank == null || _account.text.replaceAll(RegExp(r'[\s-]'), '').length != 10) return 'Choose their bank and type the 10-digit account number.';
    return null;
  }

  Future<void> _save() async {
    final missing = _missing();
    if (missing != null) {
      setState(() => _problem = missing);
      return;
    }
    setState(() => (_busy = true, _problem = null));
    try {
      AddPayrollEmployeeRequest body(String key) => AddPayrollEmployeeRequest(
        key: key,
        firstName: _first.text.trim(),
        lastName: _last.text.trim(),
        phone: _phone.text.trim().isEmpty ? null : _phone.text.trim(),
        email: _email.text.trim().isEmpty ? null : _email.text.trim(),
        department: _dept.text.trim().isEmpty ? null : _dept.text.trim(),
        startDate: _ymd(_start),
        pay: PayrollPayInput(
          grossKobo: nairaKobo(_gross.text)!,
          basicKobo: _part(_basic),
          housingKobo: _part(_housing),
          transportKobo: _part(_transport),
          pensionable: _pensionable,
        ),
        bank: AddPayrollEmployeeRequestBank(bankCode: _bank!.code, accountNumber: _account.text.replaceAll(RegExp(r'[\s-]'), '')),
        staffUser: widget.from?.userId,
        card: widget.card,
      );
      // Put away while it goes, or once added: who opened it still hears.
      final employee = await keeping(widget.auth.api.addPayrollEmployee(body: body(_key.of(body('').toJson()))).then((r) => r.employee));
      if (mounted) setState(() => _done = employee);
    } on Object catch (e) {
      if (mounted) setState(() => _problem = errorWords(e));
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  /// The pay split: a bar of its parts, each typed at its row's end, and
  /// what is in none of them.
  Widget _split(BuildContext context) {
    final t = TkTheme.tokens(context);
    final colors = tkOpenShares(context);
    final parts = [
      ('Basic', _basic, const ValueKey('payroll-basic')),
      ('Housing', _housing, const ValueKey('payroll-housing')),
      ('Transport', _transport, const ValueKey('payroll-transport')),
    ];
    final gross = nairaKobo(_gross.text) ?? 0;
    final kobo = <int>[for (final p in parts) math.max(0, _part(p.$2) ?? 0)];
    final left = gross - kobo.fold<int>(0, (a, k) => a + k);
    int share(int k) => gross <= 0 || k <= 0 ? 0 : (1000 * k / gross).ceil();
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        // Always there, empty when over: the boxes under it keep their place
        // (and the one typed in, its caret).
        Padding(
          padding: const EdgeInsets.only(bottom: 6),
          child: TkSplitBar(
            height: 8,
            legend: false,
            parts: [
              if (left >= 0)
                for (var i = 0; i < parts.length; i++) (label: parts[i].$1, share: share(kobo[i]), color: colors[i]),
              (label: 'In none of these', share: left >= 0 ? share(left) : 1000, color: tkOpenEdge(context)),
            ],
          ),
        ),
        for (var i = 0; i < parts.length; i++) ...[
          if (i > 0) const Padding(padding: EdgeInsets.only(left: 24), child: TkOpenLine()),
          Padding(
            padding: const EdgeInsets.symmetric(vertical: 8),
            child: Row(
              children: [
                TkKeyDot(colors[i], room: 11),
                const SizedBox(width: 13),
                Expanded(child: ExcludeSemantics(child: Text(parts[i].$1, style: tkText(size: 16.5, lineHeight: 1.35, color: t.text)))),
                const SizedBox(width: 12),
                TkCountBox(key: parts[i].$3, controller: parts[i].$2, label: parts[i].$1, money: true),
              ],
            ),
          ),
        ],
        if (gross > 0 && left > 0 && left < gross)
          Padding(padding: const EdgeInsets.only(top: 6), child: Text('${naira(left)} of the monthly pay is in none of these.', style: tkText(size: 14.5, lineHeight: 1.42, color: t.muted))),
      ],
    );
  }

  @override
  Widget build(BuildContext context) {
    final done = _done;
    if (done != null) {
      final b = _map(done.bank);
      return TkDoneSheet(
        name: done.name,
        title: 'Added to payroll',
        sub: b == null ? done.name : '${done.name} is paid into',
        rows: [
          if (b != null) ...[
            if (_str(b['account_name']).isNotEmpty) ('Account name', bankNameCase(_str(b['account_name']))),
            ('Bank', _str(b['bank'])),
            ('Account', masked(_str(b['last4']))),
          ],
        ],
        onDone: () => Navigator.of(context).pop(done),
      );
    }
    final who = widget.from?.name ?? widget.name;
    return TkFormSheet(
      title: 'Add someone to payroll',
      crumb: (who ?? '').isEmpty ? null : who,
      wrong: _problem,
      action: _busy ? 'Adding…' : 'Add to payroll',
      onAction: _busy ? null : () => unawaited(_save()),
      second: 'Cancel',
      secondUnder: true,
      onSecond: () => Navigator.of(context).pop(),
      children: [
        if (widget.from?.onPayroll != null)
          TkCallout(
            key: const ValueKey('payroll-add-looks-like'),
            leading: TkSquare('b-alert', color: TkLook.of(context).orange),
            title: payrollLooksLike(widget.from!.onPayroll!),
            sub: 'Then don’t add them again: an owner links them under Staff in Payrolla.',
            subLines: 4,
            color: TkLook.of(context).orange,
          ),
        TkFormGroup(
          title: 'Who',
          children: [
            TkTwoFields(
              TkKitField(label: 'First name', child: TkTextBox(key: const ValueKey('payroll-first'), controller: _first, max: 80, voice: false)),
              TkKitField(label: 'Last name', child: TkTextBox(key: const ValueKey('payroll-last'), controller: _last, max: 80, voice: false)),
            ),
            TkKitField(label: 'Phone', hint: 'A phone or an email is needed, for their payslip.', child: TkTextBox(controller: _phone, phone: true)),
            TkKitField(label: 'Email', child: TkTextBox(controller: _email, plain: true, hint: 'Optional')),
            TkTwoFields(
              TkKitField(
                label: 'Start date',
                field: false,
                child: TkPickBox(
                  label: 'Start date',
                  shown: _shortDate(_start),
                  icon: 'b-calendar',
                  onTap: () async {
                    final now = DateTime.now();
                    final d = await showDatePicker(context: context, initialDate: _start, firstDate: DateTime(now.year - 2), lastDate: DateTime(now.year + 1, 12, 31));
                    if (d != null && mounted) setState(() => _start = d);
                  },
                ),
              ),
              TkKitField(label: 'Department', child: TkTextBox(controller: _dept, max: 80, voice: false, hint: 'Optional')),
            ),
          ],
        ),
        TkFormGroup(
          title: 'Pay',
          children: [
            TkKitField(label: 'Monthly pay', child: TkTextBox(key: const ValueKey('payroll-gross'), controller: _gross, money: true, prefix: '₦', figure: 31)),
            if (_parts)
              _split(context)
            else
              TkWordsLine(TkInWords(label: 'Split into basic, housing and transport', size: 15, flush: true, onTap: () => setState(() => _parts = true))),
            TkSwitchRow(label: 'Pension is taken from this pay', on: _pensionable, onChanged: (v) => setState(() => _pensionable = v)),
          ],
        ),
        TkFormGroup(title: 'Salary account', children: [_AccountFields(auth: widget.auth, account: _account, bank: _bank, onBank: (b) => setState(() => (_bank = b, _problem = null)))]),
      ],
    );
  }
}

/// The chat's Add someone card ("add musa to payroll", a payroll_add
/// message): its staff member's user id or "new", the name said, and
/// Payrolla's id for them once added. Nothing of pay or an account.
({String staff, String name, String? employee})? payrollAddCardOf(String text) {
  try {
    final v = jsonDecode(text);
    if (v is Map && v['staff'] is String && (v['staff'] as String).isNotEmpty && v['name'] is String) {
      final e = v['employee'];
      return (staff: v['staff'] as String, name: v['name'] as String, employee: e is String && e.isNotEmpty ? e : null);
    }
  } on FormatException {
    return null;
  }
  return null;
}

/// "Added Musa Bello — Access Bank ••2222".
String payrollAddedWords(PayrollTeamMember m) {
  final b = _map(m.bank);
  return b == null ? 'Added ${m.name} to payroll' : 'Added ${m.name} — ${payrollBankLine(b)}';
}

/// The chat's Add someone card: Add to payroll opens the form over the
/// chat, filled in from the staff member as Team has them now; saved, the
/// card says who was added, read from Payrolla when shown.
class PayrollAddChatCard extends StatefulWidget {
  const PayrollAddChatCard({super.key, required this.auth, required this.id, required this.staff, required this.name, this.employee});
  final Auth auth;

  /// The card's message id, sent with the form so the card becomes the
  /// done card.
  final String id;
  final String staff;
  final String name;
  final String? employee;

  @override
  State<PayrollAddChatCard> createState() => _PayrollAddChatCardState();
}

class _PayrollAddChatCardState extends State<PayrollAddChatCard> {
  late String? _added = widget.employee;
  PayrollTeamMember? _member;

  /// It could not be read; [_hidden]: it is not theirs to see.
  bool _failed = false;
  bool _hidden = false;
  bool _busy = false;

  /// Added from here just now: the stamp lands.
  bool _fresh = false;

  @override
  void initState() {
    super.initState();
    if (_added != null) unawaited(_read());
  }

  Future<void> _read() async {
    try {
      final r = await widget.auth.api.getPayrollEmployee(employee: _added!);
      if (mounted) setState(() => _member = r.employee);
    } on Object catch (e) {
      if (mounted) setState(() => (_failed = true, _hidden = payNotTheirs(e)));
    }
  }

  Future<void> _open() async {
    if (_busy) return;
    setState(() => _busy = true);
    GetPayrollTeamResponseStaffItem? from;
    try {
      if (widget.staff != 'new') {
        final team = await widget.auth.api.getPayrollTeam();
        from = team.staff.where((s) => s.userId == widget.staff).firstOrNull;
      }
    } on Object catch (e) {
      if (mounted) showTkToast(context, errorWords(e), error: true);
      return;
    } finally {
      if (mounted) setState(() => _busy = false);
    }
    if (!mounted) return;
    final r = await showTkOpenSheet<PayrollTeamMember>(context, (_) => PayrollAddSheet(auth: widget.auth, from: from, name: widget.name, card: widget.id));
    if (r != null && mounted) setState(() => (_added = r.id, _member = r, _fresh = true));
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final m = _member;
    final name = m?.name ?? widget.name;
    final bank = _map(m?.bank);
    Widget who(String line, {Widget? end}) => Row(
      children: [
        TkFace(tkInitials(name), size: 40),
        const SizedBox(width: 11),
        Expanded(
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Text(name, style: tkText(size: 15.5, weight: 620, lineHeight: 1.3, color: t.text)),
              if (line.isNotEmpty) TkSlipSmall(line, size: 13),
            ],
          ),
        ),
        if (end != null) ...[const SizedBox(width: 8), end],
      ],
    );
    if (_added != null) {
      return TkSlipFrame(
        width: 316,
        label: m != null ? payrollAddedWords(m) : '$name, on payroll',
        child: TkSlip(
          top: 12,
          under: _failed && !_hidden
              ? TkSlipAnswers([
                  slipAnswer('Try again', () {
                    setState(() => _failed = false);
                    unawaited(_read());
                  }, said: 'Load $name again'),
                ], start: true)
              : null,
          child: who(m != null ? (bank == null ? '' : payrollBankLine(bank)) : (!_failed ? 'Loading…' : (_hidden ? 'You can’t see the team here.' : 'Their account did not load.')), end: TkStamp('On payroll', lands: _fresh)),
        ),
      );
    }
    return TkSlipFrame(
      width: 316,
      label: 'Add ${widget.name} to payroll',
      child: TkSlipPlace(
        answers: true,
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            who('Not on payroll yet'),
            const SizedBox(height: 7),
            const TkSlipSmall('Their pay and bank account go in a form. The bank checks the account, and you see the name on it.'),
            TkSlipAnswers([slipAnswer(_busy ? 'Opening…' : 'Add to payroll', _busy ? null : () => unawaited(_open()), said: 'Add ${widget.name} to payroll')], start: true),
          ],
        ),
      ),
    );
  }
}

/// Change someone's details or their pay from a date.
class PayrollChangeSheet extends StatefulWidget {
  const PayrollChangeSheet({super.key, required this.auth, required this.member});
  final Auth auth;
  final PayrollTeamMember member;

  @override
  State<PayrollChangeSheet> createState() => _PayrollChangeSheetState();
}

class _PayrollChangeSheetState extends State<PayrollChangeSheet> with TkSending {
  late final _dept = TextEditingController(text: widget.member.department ?? '');
  late final _email = TextEditingController(text: widget.member.email ?? '');
  late final _gross = TextEditingController(text: widget.member.pay == null ? '' : naira(widget.member.pay!.grossKobo).substring(1));
  DateTime _from = DateTime.now();
  final _key = SaveKey();

  @override
  void dispose() {
    for (final c in [_dept, _email, _gross]) {
      c.dispose();
    }
    super.dispose();
  }

  Future<void> _save() async {
    final m = widget.member;
    final gross = nairaKobo(_gross.text);
    final pay = gross != null && gross > 0 && gross != m.pay?.grossKobo ? PayrollPayInput(grossKobo: gross, from: _ymd(_from)) : null;
    final dept = _dept.text.trim() != (m.department ?? '') ? _dept.text.trim() : null;
    final email = _email.text.trim() != (m.email ?? '') ? _email.text.trim() : null;
    if (pay == null && dept == null && email == null) {
      setState(() => error = 'Nothing to change.');
      return;
    }
    await sending(() async {
      final r = await widget.auth.api.changePayrollEmployee(employee: m.id, body: ChangePayrollEmployeeRequest(key: _key.of([dept, email, pay?.toJson()]), department: dept, email: email, pay: pay));
      return r.words ?? 'Saved';
    });
  }

  @override
  Widget build(BuildContext context) {
    final look = TkLook.of(context);
    final m = widget.member;
    final dept = TkKitField(label: 'Department', child: TkTextBox(key: const ValueKey('payroll-change-department'), controller: _dept, max: 80, voice: false, hint: 'None'));
    final email = TkKitField(label: 'Email', child: TkTextBox(controller: _email, plain: true, hint: 'None'));
    final now = m.pay == null ? '' : naira(m.pay!.grossKobo);
    return TkFormSheet(
      fit: true,
      title: 'Change',
      crumb: m.name,
      wrong: error,
      action: busy ? 'Saving…' : 'Save',
      onAction: busy ? null : () => unawaited(_save()),
      second: 'Cancel',
      secondUnder: true,
      onSecond: () => Navigator.of(context).pop(),
      children: [
        TkFormGroup(
          children: [
            // An email there already is read whole, on a line of its own.
            if ((m.email ?? '').length > 14) ...[dept, email] else TkTwoFields(dept, email),
            TkKitField(
              label: 'Monthly pay',
              hint: now.isEmpty ? null : '$now now',
              child: TkTextBox(key: const ValueKey('payroll-change-gross'), controller: _gross, money: true, prefix: '₦', figure: 31),
            ),
            TkKitField(
              label: 'New pay starts',
              field: false,
              child: TkPickBox(
                label: 'New pay starts',
                shown: _ymd(_from) == _today() ? 'Today' : payrollDateWords(_from),
                icon: 'b-calendar',
                onTap: () async {
                  final now = DateTime.now();
                  final d = await showDatePicker(context: context, initialDate: _from, firstDate: DateTime(now.year - 1), lastDate: DateTime(now.year + 2));
                  if (d != null && mounted) setState(() => _from = d);
                },
              ),
            ),
          ],
        ),
        TkCallout(
          leading: TkSquare('b-phone', color: look.teal),
          title: 'Phone: ${(m.phone ?? '').isEmpty ? 'none' : phoneWords(m.phone!)}',
          sub: 'A phone number is changed in Payrolla. Payrolla keeps no job title. Their name, the parts of their pay and pension are changed on Taskiem’s web.',
          subLines: 6,
          color: look.teal,
        ),
      ],
    );
  }
}

/// A new salary account for someone, held for another approver.
class PayrollBankSheet extends StatefulWidget {
  const PayrollBankSheet({super.key, required this.auth, required this.member});
  final Auth auth;
  final PayrollTeamMember member;

  @override
  State<PayrollBankSheet> createState() => _PayrollBankSheetState();
}

class _PayrollBankSheetState extends State<PayrollBankSheet> with TkSending {
  final _account = TextEditingController();
  ListPayrollBanksResponseBanksItem? _bank;
  final _key = SaveKey();

  @override
  void dispose() {
    _account.dispose();
    super.dispose();
  }

  Future<void> _save() async {
    final digits = _account.text.replaceAll(RegExp(r'[\s-]'), '');
    if (_bank == null || digits.length != 10) {
      setState(() => error = 'Choose the bank and type the 10-digit account number.');
      return;
    }
    await sending(() async => (await widget.auth.api.askPayrollBankChange(employee: widget.member.id, body: AskPayrollBankChangeRequest(key: _key.of([_bank!.code, digits]), bankCode: _bank!.code, accountNumber: digits))).words);
  }

  @override
  Widget build(BuildContext context) {
    final look = TkLook.of(context);
    final b = _map(widget.member.bank);
    return TkFormSheet(
      fit: true,
      title: 'New salary account',
      crumb: widget.member.name,
      wrong: error,
      action: busy ? 'Asking…' : 'Ask for the change',
      onAction: busy ? null : () => unawaited(_save()),
      second: 'Cancel',
      secondUnder: true,
      onSecond: () => Navigator.of(context).pop(),
      children: [
        TkCallout(
          leading: TkSquare('b-lock', color: look.orange),
          title: 'Held until it’s approved',
          sub: 'They’re paid into ${b == null ? 'their current account' : masked(_str(b['last4']))} until another approver approves it, or you do if you’re the only one.',
          subLines: 4,
          color: look.orange,
        ),
        TkFormGroup(children: [_AccountFields(auth: widget.auth, account: _account, bank: _bank, onBank: (b) => setState(() => (_bank = b, error = null)))]),
      ],
    );
  }
}

/// One person in payroll: what they are paid and into which account, and
/// what can be changed. It gives back which ('change', 'bank', 'end').
class PayrollPersonSheet extends StatelessWidget {
  const PayrollPersonSheet({super.key, required this.member});
  final PayrollTeamMember member;

  @override
  Widget build(BuildContext context) {
    final m = member;
    final bank = _map(m.bank);
    final pay = m.pay;
    Widget act(String key, String title, String icon, {bool danger = false}) => TkListRow(
      title: title,
      icon: icon,
      danger: danger,
      titleLines: 2,
      trailing: danger ? null : const TkGoes(),
      onTap: () => Navigator.of(context).pop(key),
    );
    return TkSheet(
      title: m.name,
      sub: (m.department ?? '').isEmpty ? null : m.department,
      lead: TkFace(tkInitials(m.name), size: 56, name: m.name),
      fit: true,
      body: ListView(
        shrinkWrap: true,
        padding: EdgeInsets.fromLTRB(16, 4, 16, 14 + MediaQuery.paddingOf(context).bottom),
        children: [
          if (pay != null) ...[TkSheetFigure(naira(pay.grossKobo), line: 'a month'), const SizedBox(height: 10)],
          TkPanel(
            inset: 56,
            children: [
              TkListRow(
                title: payrollBankLine(bank),
                sub: [
                  if (bank != null && _str(bank['account_name']).isNotEmpty) bankNameCase(_str(bank['account_name'])),
                  if (m.waitingChange != null) 'A change to it is waiting for approval',
                ].join('\n'),
                subLines: 4,
                titleLines: 2,
                icon: 'b-bank',
              ),
              act('change', 'Change details or pay', 'b-note'),
              act('bank', 'New salary account', 'b-bank'),
              act('end', 'End employment', 'b-x', danger: true),
            ],
          ),
        ],
      ),
    );
  }
}

/// Payroll → Team.
class PayrollTeamPage extends StatelessWidget {
  const PayrollTeamPage({super.key, required this.auth, this.backLabel = 'Back to Payroll'});
  final Auth auth;
  final String backLabel;

  // The open look (docs/spec/mobile-app-look.md, "The open look", "Payroll
  // and team").
  @override
  Widget build(BuildContext context) => TkOpen(child: _TeamOpen(this));
}

class _TeamOpen extends StatefulWidget {
  const _TeamOpen(this.page);
  final PayrollTeamPage page;

  @override
  State<_TeamOpen> createState() => _PayrollTeamPageState();
}

class _PayrollTeamPageState extends State<_TeamOpen> {
  GetPayrollTeamResponse? _team;
  Object? _error;
  String? _said;

  Auth get _auth => widget.page.auth;

  @override
  void initState() {
    super.initState();
    unawaited(_load());
  }

  Future<void> _load() async {
    try {
      final t = await _auth.api.getPayrollTeam();
      if (mounted) setState(() => (_team = t, _error = null));
    } on Object catch (e) {
      if (mounted) setState(() => _error = e);
    }
  }

  Future<void> _after(Object? r) async {
    if (r is String && mounted) setState(() => _said = r);
    if (r != null) await _load();
  }

  Future<void> _add([GetPayrollTeamResponseStaffItem? from]) async {
    final r = await showTkOpenSheet<PayrollTeamMember>(context, (_) => PayrollAddSheet(auth: _auth, from: from));
    await _after(r == null ? null : true);
  }

  Future<void> _act(PayrollTeamMember m) async {
    final what = await showTkOpenSheet<String>(context, (_) => PayrollPersonSheet(member: m));
    if (!mounted || what == null) return;
    switch (what) {
      case 'change':
        await _after(await showTkOpenSheet<String>(context, (_) => PayrollChangeSheet(auth: _auth, member: m)));
      case 'bank':
        await _after(await showTkOpenSheet<String>(context, (_) => PayrollBankSheet(auth: _auth, member: m)));
      case 'end':
        final yes = await askSure(context,
            title: 'End ${m.name}’s employment?', body: 'This takes effect today. Payrolla can’t set a last day.', ok: 'Yes, end it today', danger: true, face: m.name);
        if (!yes || !mounted) return;
        try {
          final r = await _auth.api.endPayrollEmployee(employee: m.id, body: EndPayrollEmployeeRequest(key: payrollKey(), confirm: 'yes'));
          await _after(r.words);
        } on Object catch (e) {
          if (mounted) showTkToast(context, errorWords(e), error: true);
        }
    }
  }

  /// A staff member linked to nobody in Payrolla. One who looks to be on
  /// payroll is linked, not added again: the same name may be somebody else,
  /// the same phone or email is not.
  Widget _notIn(GetPayrollTeamResponseStaffItem s) {
    final on = s.onPayroll;
    final sub = on == null ? 'Not on payroll yet' : payrollLooksLike(on);
    void add() => unawaited(_add(s));
    void link() => unawaited(_push(context, PayrollStaffPage(auth: _auth, backLabel: 'Back to Team')).then((_) => _load()));
    final may = on == null || on.by == 'name'
        ? (label: 'Add', said: 'Add ${s.name} to payroll', tap: add)
        : _auth.can('payroll.read')
        ? (label: 'Link', said: 'Link ${s.name} in Staff in Payrolla', tap: link)
        : null;
    return TkListRow(
      title: s.name.isEmpty ? (s.email ?? 'Someone') : s.name,
      letters: s.name,
      sub: sub,
      subLines: 3,
      titleLines: 2,
      semanticsLabel: '${s.name}: ${sub[0].toLowerCase()}${sub.substring(1)}',
      trailing: may == null ? null : TkInWords(label: may.label, semantics: may.said, size: 15, onTap: may.tap),
      onTap: may?.tap,
    );
  }

  Widget _row(PayrollTeamMember m, bool prepare) {
    final pay = m.pay;
    final left = m.status == 'left';
    return TkListRow(
      title: m.name,
      letters: m.name,
      // Whether they left or have a change waiting is at the end.
      sub: [if ((m.department ?? '').isNotEmpty) m.department!, payrollBankLine(_map(m.bank))].join(' · '),
      subLines: 3,
      titleLines: 2,
      amountKobo: pay?.grossKobo,
      status: m.waitingChange != null ? 'Change waiting' : (left ? 'Left' : null),
      statusTone: m.waitingChange != null ? CardTone.warn : CardTone.plain,
      semanticsLabel: '${m.name}: ${payrollMemberSub(m)}${pay == null ? '' : ', ${naira(pay.grossKobo)} a month'}',
      onTap: prepare && !left ? () => unawaited(_act(m)) : null,
    );
  }

  @override
  Widget build(BuildContext context) {
    final look = TkLook.of(context);
    final t = _team;
    final prepare = t?.may.prepare ?? false;
    final here = [...?t?.team.where((m) => m.status != 'left')];
    // Their pay together, only where all of it may be seen.
    final all = here.isNotEmpty && here.every((m) => m.pay != null) ? here.fold(0, (n, m) => n + m.pay!.grossKobo) : 0;
    return TkPageScreen(
      title: 'Team',
      backLabel: widget.page.backLabel,
      description: 'Everyone in your Payrolla, and the account each is paid into. Payrolla keeps the pay and the accounts.',
      onRefresh: _load,
      foot: t != null && prepare ? TkCta(label: 'Add someone', icon: 'b-plus', onTap: () => unawaited(_add())) : null,
      children: [
        if (_error != null) TkCallout(leading: TkSquare('b-alert', color: look.red), title: 'Your team did not load', sub: errorWords(_error!), subLines: 4, color: look.red),
        if (t == null && _error == null) const TkSkeleton(rows: 4, label: 'Loading your team…'),
        if (_said != null) TkSaid([_said!]),
        if (here.isNotEmpty)
          TkPageFigure(
            label: 'In Payrolla',
            figure: '${here.length}',
            after: here.length == 1 ? 'person' : 'people',
            line: all > 0 ? '${naira(all)} a month, before deductions' : '',
            semanticsLabel: '${peopleCount(here.length)} in Payrolla${all > 0 ? ', ${naira(all)} a month before deductions' : ''}',
          ),
        if (t != null && t.team.isEmpty) const TkEmpty(icon: 'b-people', title: 'No one is in your Payrolla yet', line: 'Add someone with their pay and account.'),
        if (t != null && t.team.isNotEmpty) TkSection(title: 'Everyone', count: t.team.length, children: [for (final m in t.team) _row(m, prepare)]),
        if (t != null && prepare && t.staff.isNotEmpty)
          TkSection(
            title: 'Staff not in Payrolla',
            count: t.staff.length,
            children: [
              for (final s in t.staff)
                _notIn(s),
            ],
          ),
      ],
    );
  }
}

/// The new account a held change asks for, and who asked, a line each.
Widget _changeFacts(PayrollBankChange c) => TkFactLines([
  (words: 'New account name', note: '', end: c.accountName),
  (words: 'Bank', note: '', end: c.bank),
  (words: 'Account', note: '', end: masked(c.last4)),
  switch (payrollViaWords(c.via, c.askedBy)) {
    final w when w.startsWith('Asked by ') => (words: 'Asked by', note: '', end: w.substring(9)),
    final w => (words: 'Asked', note: '', end: w.replaceFirst('Asked ', '')),
  },
]);

/// A held change as one who can’t approve it sees it: the whole of the new
/// account, and whom it waits for.
class PayrollHeldChangeSheet extends StatelessWidget {
  const PayrollHeldChangeSheet({super.key, required this.change});
  final PayrollBankChange change;

  @override
  Widget build(BuildContext context) {
    final look = TkLook.of(context);
    final name = change.employee ?? 'Someone';
    // Nothing to do here, so no button: the × or a pull down closes it.
    return TkAppLook(
      child: TkSheet(
        fit: true,
        lead: TkFace(tkInitials(name), size: 56, name: name),
        title: 'New salary account',
        sub: name,
        body: ListView(
          shrinkWrap: true,
          padding: const EdgeInsets.fromLTRB(16, 0, 16, 20),
          children: [
            _changeFacts(change),
            const SizedBox(height: 12),
            const TkOpenLine(dashed: true),
            const SizedBox(height: 12),
            TkCallout(leading: TkSquare('b-clock', color: look.teal), title: 'Waiting for an approver', sub: 'They’re still paid into their current account until it’s approved.', subLines: 3, color: look.teal),
          ],
        ),
      ),
    );
  }
}

/// Approve a held change with the code Payrolla sends the approver. It
/// gives back what was said, or 'reject' to send it back instead.
class PayrollApproveSheet extends StatefulWidget {
  const PayrollApproveSheet({super.key, required this.auth, required this.change});
  final Auth auth;
  final PayrollBankChange change;

  @override
  State<PayrollApproveSheet> createState() => _PayrollApproveSheetState();
}

class _PayrollApproveSheetState extends State<PayrollApproveSheet> with TkSending {
  final _code = TextEditingController();
  StartBankChangeCodeResponse? _sent;
  bool _needNew = false;
  bool _asking = false;

  @override
  void dispose() {
    _code.dispose();
    super.dispose();
  }

  Future<void> _send() async {
    setState(() => (_asking = true, error = null));
    try {
      final r = await widget.auth.api.startBankChangeCode(change: widget.change.id, body: StartBankChangeCodeRequest(key: payrollKey()));
      if (!mounted) return;
      _code.clear();
      setState(() => (_sent = r, _needNew = false));
    } on Object catch (e) {
      if (mounted) setState(() => error = errorWords(e));
    } finally {
      if (mounted) setState(() => _asking = false);
    }
  }

  Future<void> _approve() async {
    final sent = _sent;
    final code = _code.text.replaceAll(RegExp(r'\D'), '');
    if (sent == null || code.length != 6) return;
    await sending(() async {
      try {
        return (await widget.auth.api.approveBankChange(
          change: widget.change.id,
          body: ApproveBankChangeRequest(challengeId: sent.challenge.challengeId, code: code, key: payrollKey()),
        )).words;
      } on ApiError catch (e) {
        _needNew = codeIsOver(e);
        rethrow;
      }
    });
  }

  @override
  Widget build(BuildContext context) {
    final c = widget.change;
    final sent = _sent;
    final name = c.employee ?? 'Someone';
    final wait = busy || _asking;
    final asks = sent == null || _needNew;
    void reject() => Navigator.of(context).pop('reject');
    return TkFormSheet(
      fit: true,
      lead: TkFace(tkInitials(name), size: 56, name: name),
      title: 'Approve the account change?',
      sub: name,
      wrong: sent == null ? error : null,
      action: _asking ? 'Sending…' : (busy ? 'Approving…' : (_needNew ? 'Send a new code' : (sent == null ? 'Send me a code' : 'Approve'))),
      onAction: wait ? null : () => unawaited(asks ? _send() : _approve()),
      second: asks ? 'Reject' : 'Send a new code',
      secondUnder: true,
      secondDanger: asks,
      onSecond: wait ? null : (asks ? reject : () => unawaited(_send())),
      third: asks ? null : 'Reject',
      onThird: wait ? null : reject,
      children: [
        _changeFacts(c),
        const TkOpenLine(dashed: true),
        if (c.mine && c.onlyApprover == true)
          TkCallout(leading: TkSquare('b-person', color: TkLook.of(context).teal), title: 'You asked for this', sub: 'You’re the only approver, so you can approve it yourself.', subLines: 3, color: TkLook.of(context).teal),
        if (sent != null)
          PayrollCodeStep(boxKey: const ValueKey('payroll-approve-code'), sentTo: sent.sentTo, safer: sent.safer, code: _code, wrong: error, onChanged: () => setState(() => error = null))
        else
          TkCallout(
            leading: TkSquare('b-lock', color: TkLook.of(context).teal),
            title: 'A code from Payrolla',
            sub: 'Payrolla sends a code to your own phone, email or authenticator app for this one step.',
            subLines: 4,
            color: TkLook.of(context).teal,
          ),
      ],
    );
  }
}

/// Reject a held change with a short note.
class PayrollRejectSheet extends StatefulWidget {
  const PayrollRejectSheet({super.key, required this.auth, required this.change});
  final Auth auth;
  final PayrollBankChange change;

  @override
  State<PayrollRejectSheet> createState() => _PayrollRejectSheetState();
}

class _PayrollRejectSheetState extends State<PayrollRejectSheet> with TkSending {
  final _note = TextEditingController();
  final _key = SaveKey();

  @override
  void dispose() {
    _note.dispose();
    super.dispose();
  }

  Future<void> _reject() async {
    if (_note.text.trim().isEmpty) {
      setState(() => error = 'Say in a few words why.');
      return;
    }
    await sending(() async => (await widget.auth.api.rejectBankChange(change: widget.change.id, body: RejectBankChangeRequest(key: _key.of(_note.text.trim()), note: _note.text.trim()))).words);
  }

  @override
  Widget build(BuildContext context) {
    final look = TkLook.of(context);
    final c = widget.change;
    final name = c.employee ?? 'Someone';
    return TkFormSheet(
      fit: true,
      lead: TkFace(tkInitials(name), size: 56, name: name),
      title: 'Reject the account change',
      sub: name,
      wrong: error,
      danger: true,
      action: busy ? 'Rejecting…' : 'Reject',
      onAction: busy ? null : () => unawaited(_reject()),
      second: 'Cancel',
      secondUnder: true,
      onSecond: () => Navigator.of(context).pop(),
      children: [
        _changeFacts(c),
        const TkOpenLine(dashed: true),
        if (c.mine && c.onlyApprover != true)
          TkCallout(leading: TkSquare('b-person', color: look.teal), title: 'You asked for this, so someone else must approve it.', sub: 'You can still take it back here.', subLines: 3, color: look.teal),
        tkOnLine(TkKitField(label: 'Why, in a few words (they are told this)', child: TkTextBox(key: const ValueKey('payroll-reject-note'), controller: _note, max: 300, lines: 2))),
      ],
    );
  }
}

/// Payroll → Account changes.
class PayrollChangesPage extends StatelessWidget {
  const PayrollChangesPage({super.key, required this.auth, this.backLabel = 'Back to Payroll', this.live});
  final Auth auth;
  final String backLabel;

  /// The chat's live stream: a payroll_bank_change event for a change on
  /// the list (decided elsewhere: another approver, a chat app, Payrolla)
  /// reads it again.
  final ChatLive? live;

  // The open look.
  @override
  Widget build(BuildContext context) => TkOpen(child: _ChangesOpen(this));
}

class _ChangesOpen extends StatefulWidget {
  const _ChangesOpen(this.page);
  final PayrollChangesPage page;

  @override
  State<_ChangesOpen> createState() => _PayrollChangesPageState();
}

class _PayrollChangesPageState extends State<_ChangesOpen> {
  GetPayrollBankChangesResponse? _list;
  Object? _error;
  String? _said;
  StreamSubscription<LiveEvent>? _heard;

  @override
  void initState() {
    super.initState();
    unawaited(_load());
    _heard = widget.page.live?.events.listen((e) {
      if (e is LivePayrollBankChange && (_list?.changes.any((c) => c.id == e.change) ?? false)) unawaited(_load());
    });
  }

  @override
  void dispose() {
    unawaited(_heard?.cancel());
    super.dispose();
  }

  Future<void> _load() async {
    try {
      final l = await widget.page.auth.api.getPayrollBankChanges();
      if (mounted) setState(() => (_list = l, _error = null));
    } on Object catch (e) {
      if (mounted) setState(() => _error = e);
    }
  }

  /// Approve it or reject it; one's own request can only be taken back,
  /// unless they are the company's only approver.
  Future<void> _act(PayrollBankChange c) async {
    final auth = widget.page.auth;
    var r = c.mine && c.onlyApprover != true ? 'reject' : await showTkOpenSheet<String>(context, (_) => PayrollApproveSheet(auth: auth, change: c));
    if (!mounted) return;
    if (r == 'reject') r = await showTkOpenSheet<String>(context, (_) => PayrollRejectSheet(auth: auth, change: c));
    if (r != null && mounted) {
      setState(() => _said = r);
      await _load();
    }
  }

  @override
  Widget build(BuildContext context) {
    final look = TkLook.of(context);
    final l = _list;
    final approve = l?.may.approve ?? false;
    final n = l?.changes.length ?? 0;
    return TkPageScreen(
      title: 'Account changes',
      backLabel: widget.page.backLabel,
      description: 'New salary accounts wait here until an approver approves them, with a code Payrolla sends. Whoever asked can’t approve their own, unless they’re the only approver.',
      onRefresh: _load,
      children: [
        if (_error != null) TkCallout(leading: TkSquare('b-alert', color: look.red), title: 'Account changes did not load', sub: errorWords(_error!), subLines: 4, color: look.red),
        if (l == null && _error == null) const TkSkeleton(rows: 3, label: 'Loading…'),
        if (_said != null) TkSaid([_said!]),
        if (n > 0)
          TkPageFigure(
            label: 'New salary accounts',
            figure: '$n',
            after: 'waiting',
            line: l!.changes.any((c) => c.onlyApprover == true) ? 'You’re the only approver, so you can approve your own.' : 'Someone other than whoever asked approves each one.',
            semanticsLabel: '$n new salary ${n == 1 ? 'account' : 'accounts'} waiting',
          ),
        if (l != null && n == 0) const TkEmpty(icon: 'b-bank', title: 'No account change is waiting', line: 'A new salary account waits here until it’s approved.'),
        if (l != null && n > 0)
          TkSection(
            title: 'Waiting',
            count: n,
            children: [
              for (final c in l.changes)
                TkListRow(
                  title: c.employee ?? 'Someone',
                  letters: c.employee ?? '?',
                  // The bank's name for it is on the sheet it opens.
                  two: TkTwoLines(
                    line: [
                      '${c.bank} ${masked(c.last4)}',
                      if (c.mine) 'You asked' else switch (c.via) { 'in_taskiem' => (c.askedBy ?? '').isEmpty ? 'In Taskiem' : 'By ${c.askedBy}', 'by_employee' => 'By them', _ => 'In Payrolla' },
                    ].join(' · '),
                  ),
                  trailing: approve && (!c.mine || c.onlyApprover == true) ? TkInWords(label: 'Decide', semantics: 'Decide ${c.employee ?? 'this'}’s account change', size: 15, onTap: () => unawaited(_act(c))) : null,
                  semanticsLabel: '${c.employee}: ${c.accountName}, ${c.bank} ${masked(c.last4)}, ${payrollViaWords(c.via, c.askedBy)}${c.mine ? ', you asked' : ''}',
                  onTap: () => unawaited(approve ? _act(c) : showTkOpenSheet<void>(context, (_) => PayrollHeldChangeSheet(change: c))),
                ),
            ],
          ),
      ],
    );
  }
}

/// Change my salary account: the bank's name for it first, then the code
/// Payrolla texts me.
class MyPayAccountSheet extends StatefulWidget {
  const MyPayAccountSheet({super.key, required this.auth});
  final Auth auth;

  @override
  State<MyPayAccountSheet> createState() => _MyPayAccountSheetState();
}

class _MyPayAccountSheetState extends State<MyPayAccountSheet> with TkSending {
  final _account = TextEditingController();
  final _code = TextEditingController();
  ListPayrollBanksResponseBanksItem? _bank;
  StartMyBankChangeResponse? _sent;
  bool _needNew = false;
  bool _asking = false;

  @override
  void dispose() {
    _account.dispose();
    _code.dispose();
    super.dispose();
  }

  Future<void> _send() async {
    final digits = _account.text.replaceAll(RegExp(r'[\s-]'), '');
    if (_bank == null || digits.length != 10) {
      setState(() => error = 'Choose the bank and type the 10-digit account number.');
      return;
    }
    setState(() => (_asking = true, error = null));
    try {
      final r = await widget.auth.api.startMyBankChange(body: StartMyBankChangeRequest(key: payrollKey(), bankCode: _bank!.code, accountNumber: digits));
      if (!mounted) return;
      _code.clear();
      setState(() => (_sent = r, _needNew = false));
    } on Object catch (e) {
      if (mounted) setState(() => error = errorWords(e));
    } finally {
      if (mounted) setState(() => _asking = false);
    }
  }

  Future<void> _confirm() async {
    final sent = _sent;
    final code = _code.text.replaceAll(RegExp(r'\D'), '');
    if (sent == null || code.length != 6) return;
    await sending(() async {
      try {
        return (await widget.auth.api.confirmMyBankChange(body: ConfirmMyBankChangeRequest(challengeId: sent.challenge.challengeId, code: code, key: payrollKey()))).words;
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
    final wait = busy || _asking;
    if (sent == null) {
      return TkFormSheet(
        key: const ValueKey('mypay-account'),
        fit: true,
        title: 'Change my salary account',
        wrong: error,
        action: _asking ? 'Checking…' : 'Continue',
        onAction: wait ? null : () => unawaited(_send()),
        second: 'Cancel',
        secondUnder: true,
        onSecond: () => Navigator.of(context).pop(),
        children: [
          TkFormGroup(children: [_AccountFields(auth: widget.auth, account: _account, bank: _bank, onBank: (b) => setState(() => (_bank = b, error = null)), check: false)]),
          TkCallout(leading: TkSquare('b-lock', color: look.teal), title: 'A code by text', sub: 'Payrolla checks the account with the bank and texts you a code.', subLines: 3, color: look.teal),
        ],
      );
    }
    return TkFormSheet(
      key: const ValueKey('mypay-mine'),
      fit: true,
      title: 'Is this your account?',
      crumb: 'Change my salary account',
      action: _asking ? 'Sending…' : (_needNew ? 'Send a new code' : 'Yes, it’s mine'),
      onAction: wait ? null : () => unawaited(_needNew ? _send() : _confirm()),
      second: _needNew ? 'Cancel' : 'Send a new code',
      secondUnder: true,
      onSecond: wait ? null : () => _needNew ? Navigator.of(context).pop() : unawaited(_send()),
      children: [
        TkSheetName(bankNameCase(sent.accountName), line: '${sent.bank} ${masked(sent.last4)}'),
        const TkOpenLine(dashed: true),
        PayrollCodeStep(
          boxKey: const ValueKey('mypay-code'),
          sentTo: sent.sentTo,
          line: 'If this is your account, type the code here.',
          code: _code,
          wrong: error,
          onChanged: () => setState(() => error = null),
        ),
      ],
    );
  }
}

/// My pay: a staff member's own salary account in Payrolla, and their
/// payslips.
class MyPayPage extends StatelessWidget {
  const MyPayPage({super.key, required this.auth, this.backLabel = 'Back'});
  final Auth auth;
  final String backLabel;

  // The open look.
  @override
  Widget build(BuildContext context) => TkOpen(child: _MyPayOpen(this));
}

class _MyPayOpen extends StatefulWidget {
  const _MyPayOpen(this.page);
  final MyPayPage page;

  @override
  State<_MyPayOpen> createState() => _MyPayPageState();
}

class _MyPayPageState extends State<_MyPayOpen> {
  GetMyPayResponse? _mine;
  Object? _error;
  GetMyPayslipsResponse? _slips;
  Object? _slipsError;
  String? _said;

  Auth get _auth => widget.page.auth;

  @override
  void initState() {
    super.initState();
    unawaited(_load());
  }

  Future<void> _load() => Future.wait([_readPay(), _readSlips()]);

  Future<void> _readPay() async {
    try {
      final m = await _auth.api.getMyPay();
      if (mounted) setState(() => (_mine = m, _error = null));
    } on Object catch (e) {
      if (mounted) setState(() => _error = e);
    }
  }

  Future<void> _readSlips() async {
    try {
      final r = await _auth.api.getMyPayslips();
      if (mounted) setState(() => (_slips = r, _slipsError = null));
    } on Object catch (e) {
      if (mounted) setState(() => _slipsError = e);
    }
  }

  Future<void> _change() async {
    final r = await showTkOpenSheet<String>(context, (_) => MyPayAccountSheet(auth: _auth));
    if (r != null && mounted) {
      setState(() => _said = r);
      await _load();
    }
  }

  @override
  Widget build(BuildContext context) {
    final look = TkLook.of(context);
    final m = _mine;
    final me = m?.me;
    final bank = _map(me?.bank);
    final waiting = _map(me?.waitingChange);
    final left = me?.status == 'left';
    final slips = _slips != null && _slips!.linked ? _slips!.payslips : const <GetMyPayslipsResponsePayslipsItem>[];
    return TkPageScreen(
      title: 'My pay',
      backLabel: widget.page.backLabel,
      description: 'The account your salary is paid into, as Payrolla has it. A new account waits for your employer to approve it.',
      onRefresh: _load,
      hero: me != null && slips.isNotEmpty ? MyPayGreen(auth: _auth, slips: slips) : null,
      children: [
        if (_error != null) TkCallout(leading: TkSquare('b-alert', color: look.red), title: 'My pay did not load', sub: errorWords(_error!), subLines: 4, color: look.red),
        if (m == null && _error == null) const TkSkeleton(rows: 2, label: 'Loading…'),
        if (_said != null) TkSaid([_said!]),
        if (m != null && !m.linked)
          TkCallout(
            leading: TkSquare('b-query', color: look.teal),
            title: 'Not linked to Payrolla yet',
            sub: 'Ask the owner to add you to payroll in this business.',
            subLines: 3,
            color: look.teal,
          ),
        if (me != null) ...[
          TkSection(
            title: 'Salary account',
            inset: 56,
            lead: TkPaidInto(
              figure: bank == null ? 'No account yet' : masked(_str(bank['last4'])),
              words: bank == null,
              line: bank == null
                  ? (left ? '' : 'Your salary is paid into it once you add one')
                  : [if (_str(bank['account_name']).isNotEmpty) bankNameCase(_str(bank['account_name'])), _str(bank['bank'])].join(' · '),
              act: left ? null : TkInWords(label: 'Change', semantics: 'Change my salary account', size: 15, onTap: () => unawaited(_change())),
            ),
            children: [
              if (waiting != null)
                TkListRow(
                  title: 'Waiting for your employer',
                  sub: '${_str(waiting['account_name'])}, ${_str(waiting['bank'])} ${masked(_str(waiting['last4']))}',
                  subLines: 3,
                  titleLines: 2,
                  icon: 'b-clock',
                  square: look.orange,
                ),
              TkListRow(
                title: 'Your phone in Payrolla',
                sub: '${(me.phone ?? '').isEmpty ? 'None' : phoneWords(me.phone!)} · your employer sets it',
                subLines: 2,
                titleLines: 2,
                icon: 'b-phone',
              ),
            ],
          ),
          MyPayslipsSection(auth: _auth, got: _slips, error: _slipsError),
        ],
      ],
    );
  }
}
