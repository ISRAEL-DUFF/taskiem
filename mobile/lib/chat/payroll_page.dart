// Payroll in Taskiem, on Payrolla (P4a; docs/spec/build-plan-saved-tools-
// payments.md P4): payroll is Payrolla's. Payrolla calculates, approves and
// pays it; Taskiem shows it in its own screens through Payrolla's API
// (GET /v1/payroll, /v1/payroll/runs/{run}, /v1/payroll/staff) and never
// approves or pays from here. The runs, newest first, with the latest
// one's net pay on top; a run's lines, those not paid first, and
// Payrolla's approval link while it waits; and the staff, each with who
// they are in Payrolla, confirmed by an owner (PUT /v1/staff/{user}/
// payrolla). Shown to those with payroll.read (the owner's alone unless
// given): it says what people earn.

import 'dart:async';

import 'package:flutter/widgets.dart';

import '../api/api.g.dart';
import '../api/transport.dart' show ApiError;
import '../app/auth.dart';
import '../kit/forms.dart' show errorWords;
import '../kit/kit.dart' show TkSmallButton;
import '../kit/list.dart' show TkEmpty;
import '../kit/look.dart';
import '../kit/mobile.dart';
import '../kit/modal.dart' show showTkToast;
import '../kit/open.dart';
import '../kit/open_money.dart';
import '../kit/open_pay.dart';
import '../kit/open_school.dart' show TkPageFigure;
import '../kit/page.dart';
import '../theme/look.dart';
import 'groups.dart' show askSure, pickOneOf;
import 'invoices_page.dart' show shortDay;
import 'live.dart' show ChatLive;
import 'payroll_run.dart' show PayrollRunPage, PayrollPrepare, payrollMonthPay;

export 'payroll_run.dart' show PayrollRunPage;
import 'payroll_schedules.dart' show openPayrollSchedules;
import 'payroll_settings.dart' show PayrollSettingsPage;
import 'payroll_team.dart' show openMyPay, openPayrollChanges, openPayrollTeam;
import 'words.dart' show CardTone, naira, nairaShort;

Map<String, dynamic>? _mapOrNull(Object? v) => v is Map ? v.cast<String, dynamic>() : null;
String _str(Object? v) => v is String ? v : '';

Future<void> _push(BuildContext context, Widget page) => Navigator.of(context).push(TkRoute<void>(pageBuilder: (_, _, _) => page));

/// Whether [auth] is shown payroll: each payroll right comes with seeing it
/// (api/auth.go PermPayrollSee).
bool maySeePayroll(Auth auth) => auth.me?.personal != true && auth.can('payroll.read|payroll.prepare|payroll.approve');

/// Opens Payroll.
Future<void> openPayroll(BuildContext context, Auth auth, {String backLabel = 'Back', ChatLive? live}) =>
    _push(context, PayrollPage(auth: auth, backLabel: backLabel, live: live));

/// A run's status in plain words, with its pill's tone.
({String words, CardTone tone}) payrollStatus(String status) => switch (status) {
  'DRAFT' => (words: 'Draft', tone: CardTone.plain),
  'COMPUTED' => (words: 'Waiting for approval', tone: CardTone.warn),
  'APPROVED' => (words: 'Approved', tone: CardTone.plain),
  'LOCKED' => (words: 'Locked', tone: CardTone.plain),
  'DISBURSING' => (words: 'Paying', tone: CardTone.plain),
  'COMPLETED' => (words: 'Paid', tone: CardTone.lime),
  'PARTIALLY_COMPLETED' => (words: 'Partly paid', tone: CardTone.warn),
  'CANCELLED' => (words: 'Cancelled', tone: CardTone.plain),
  'FAILED' => (words: 'Failed', tone: CardTone.danger),
  _ => (words: status.isEmpty ? 'Draft' : status[0] + status.substring(1).toLowerCase().replaceAll('_', ' '), tone: CardTone.plain),
};

/// One person's pay in plain words: paid, waiting, not paid, returned.
({String words, CardTone tone}) payrollLineState(String state) => switch (state) {
  'paid' => (words: 'Paid', tone: CardTone.lime),
  'failed' => (words: 'Not paid', tone: CardTone.danger),
  'returned' => (words: 'Returned', tone: CardTone.danger),
  _ => (words: 'Waiting', tone: CardTone.plain),
};

const _monthNames = ['January', 'February', 'March', 'April', 'May', 'June', 'July', 'August', 'September', 'October', 'November', 'December'];

DateTime? _ymd(String s) => s.length < 10 ? null : DateTime.tryParse('${s.substring(0, 10)}T12:00:00Z');

/// A run's period: "November 2026" for a whole month, "1 – 15 November
/// 2026" for part of one, else from one day to the other.
/// [short]: the month in three letters ("Nov 2026"), for a row beside its
/// amount and status.
String payrollPeriod(String start, String end, {bool short = false}) {
  final a = _ymd(start), b = _ymd(end);
  String month(DateTime d) => short ? _monthNames[d.month - 1].substring(0, 3) : _monthNames[d.month - 1];
  if (a == null) return 'Payroll';
  if (b == null) return '${month(a)} ${a.year}';
  if (a.year == b.year && a.month == b.month) {
    final last = DateTime.utc(a.year, a.month + 1, 0).day;
    if (a.day == 1 && b.day == last) return '${month(a)} ${a.year}';
    return '${a.day} – ${b.day} ${month(a)} ${a.year}';
  }
  final y = a.year == b.year ? '' : ' ${a.year}';
  return '${a.day} ${_monthNames[a.month - 1].substring(0, 3)}$y – ${b.day} ${_monthNames[b.month - 1].substring(0, 3)} ${b.year}';
}

/// "November’s payroll", or "this payroll" for part of a month.
String payrollOf(PayrollRun r) {
  final period = payrollPeriod(r.periodStart, r.periodEnd);
  final month = period.split(' ').first;
  return _monthNames.contains(month) ? '$month’s payroll' : 'this payroll';
}

String peopleCount(int n) => n == 1 ? '1 person' : '$n people';

/// A refusal from Payrolla, in a callout's title.
String _refusalTitle(Object e, String otherwise) => switch (e is ApiError ? _str(e.body['code']) : '') {
  'scope_required' => 'Payrolla’s key cannot read payroll',
  'reconnect' => 'Reconnect Payrolla',
  'not_connected' => 'Payrolla is not connected',
  'payrolla_down' => 'Payrolla did not answer',
  _ => otherwise,
};

/// The server's words whole (the app's font has no arrow: "Settings, Connected apps").
Widget payrollRefusal(BuildContext context, Object e, String otherwise) {
  final look = TkLook.of(context);
  final down = e is ApiError && e.body['code'] == 'payrolla_down';
  final color = down ? look.orange : look.red;
  return TkCallout(leading: TkSquare(down ? 'b-clock' : 'b-alert', color: color), title: _refusalTitle(e, otherwise), sub: errorWords(e).replaceAll(' → ', ', '), subLines: 6, color: color);
}

// --- Payroll: the runs ---

class PayrollPage extends StatelessWidget {
  const PayrollPage({super.key, required this.auth, this.backLabel = 'Back', this.live});
  final Auth auth;
  final String backLabel;

  /// The chat's live stream, for Account changes.
  final ChatLive? live;

  // The open look (docs/spec/mobile-app-look.md, "The open look", "Payroll
  // and team").
  @override
  Widget build(BuildContext context) => TkOpen(child: _PayrollOpen(this));
}

class _PayrollOpen extends StatefulWidget {
  const _PayrollOpen(this.page);
  final PayrollPage page;

  @override
  State<_PayrollOpen> createState() => _PayrollPageState();
}

class _PayrollPageState extends State<_PayrollOpen> {
  PayrollPage get _page => widget.page;
  GetPayrollResponse? _got;
  List<PayrollRun> _runs = const [];
  String? _next;
  Object? _error;
  bool _more = false;

  Auth get _auth => _page.auth;

  @override
  void initState() {
    super.initState();
    unawaited(_load());
  }

  Future<void> _load() async {
    try {
      final had = _runs.length;
      final r = await _auth.api.getPayroll();
      // As many as Show more had brought: a run opened far down is still there
      // on the way back.
      final runs = [...r.runs];
      var next = r.nextCursor;
      while (next != null && runs.length < had) {
        final more = await _auth.api.getPayroll(cursor: next);
        final ids = {for (final x in runs) x.runId};
        runs.addAll(more.runs.where((x) => !ids.contains(x.runId)));
        if (more.nextCursor == next || more.runs.isEmpty) break;
        next = more.nextCursor;
      }
      if (mounted) setState(() => (_got = r, _runs = runs, _next = next, _error = null));
    } on Object catch (e) {
      if (mounted) setState(() => _error = e);
    }
  }

  Future<void> _showMore() async {
    final cursor = _next;
    if (cursor == null || _more) return;
    setState(() => _more = true);
    try {
      final r = await _auth.api.getPayroll(cursor: cursor);
      if (mounted) setState(() => (_runs = [..._runs, ...r.runs.where((x) => !_runs.any((y) => y.runId == x.runId))], _next = r.nextCursor));
    } on Object catch (e) {
      if (mounted) showTkToast(context, errorWords(e), error: true);
    } finally {
      if (mounted) setState(() => _more = false);
    }
  }

  Future<void> _open(PayrollRun r) async {
    await _push(context, PayrollRunPage(auth: _auth, run: r.runId, summary: r));
    // Approved, paid or cancelled there.
    if (mounted) unawaited(_load());
  }

  void _settings() => unawaited(_push(context, PayrollSettingsPage(auth: _auth)).then((_) {
    if (mounted) unawaited(_load());
  }));

  Widget _row(PayrollRun r) {
    final s = payrollStatus(r.status);
    final period = payrollPeriod(r.periodStart, r.periodEnd);
    final day = shortDay(r.payDate);
    final people = peopleCount(r.employeeCount);
    return TkListRow(
      title: period,
      icon: 'b-calendar',
      amountKobo: r.totalNetKobo,
      // Plain success is grey; colour is for what waits or went wrong.
      two: TkTwoLines(state: s.words, tone: s.tone == CardTone.lime ? CardTone.plain : s.tone, line: people, end: day),
      semanticsLabel: '$period: ${day.isEmpty ? '' : 'pay day $day, '}$people, ${naira(r.totalNetKobo)}, ${s.words}. Open',
      onTap: () => unawaited(_open(r)),
    );
  }

  /// The green: this month's payroll (else the latest), what it comes to and
  /// how it stands, the months before it beside it.
  Widget _green(PayrollRun r, String company) {
    final s = payrollStatus(r.status);
    final day = shortDay(r.payDate);
    final period = payrollPeriod(r.periodStart, r.periodEnd);
    final said = s.words.toLowerCase();
    final sub = ['to ${peopleCount(r.employeeCount)}', if (day.isNotEmpty) 'pay day $day', if (s.tone != CardTone.warn && s.tone != CardTone.danger) said].join(' · ');
    final months = payrollMonthPay([r, ..._runs.where((x) => x.runId != r.runId)], r);
    return TkMoneyTop(
      semanticsLabel: '$period payroll: ${naira(r.totalNetKobo)} net to ${peopleCount(r.employeeCount)}, ${s.words}',
      label: period,
      end: company,
      kobo: r.totalNetKobo,
      sub: sub,
      subLate: s.tone == CardTone.warn || s.tone == CardTone.danger ? said : '',
      children: [
        if (months.length > 1) ...[
          const SizedBox(height: 22),
          TkPineBars(
            height: 72,
            values: [for (final m in months) m.kobo.toDouble()],
            labels: [for (final m in months) m.month],
            over: [for (final m in months) nairaShort(m.kobo).replaceFirst('₦', '')],
          ),
        ],
        TkPineCta(
          label: 'See ${payrollOf(r)}',
          semantics: 'See the $period payroll',
          onTap: () => unawaited(_open(r)),
        ),
      ],
    );
  }

  Widget? _hero(GetPayrollResponse? got) {
    if (got == null) return _error == null ? const TkMoneyTop(label: 'Payroll', kobo: null) : null;
    if (!got.connected) {
      if (got.ended == true) return null;
      return TkPineSays(
        title: 'Pay everyone from here',
        sub: got.isOwner == true
            ? 'Payroll runs in Payrolla. Connect it to see its runs here: in one step, or with the key from Payrolla’s Connected apps.'
            : 'Payroll runs in Payrolla. Ask the owner to connect Payrolla.',
        children: [if (got.isOwner == true) TkPineCta(label: 'Connect Payrolla', onTap: _settings)],
      );
    }
    final company = got.company?.name ?? '';
    final month = got.thisMonth;
    if (month != null && month.run == null && (got.mayPrepare ?? false)) {
      return PayrollPrepare(auth: _auth, month: month, company: company, onChanged: () => unawaited(_load()));
    }
    // This month's, or the latest that was not cancelled.
    final r = month?.run ?? _runs.where((r) => r.status != 'CANCELLED').firstOrNull;
    return r == null ? null : _green(r, company);
  }

  @override
  Widget build(BuildContext context) {
    final look = TkLook.of(context);
    final got = _got;
    final owner = got?.isOwner == true;
    return TkPageScreen(
      title: 'Payroll',
      backLabel: _page.backLabel,
      description: 'Payroll is Payrolla’s: it works out each person’s pay, tax and pension, and pays them. Taskiem shows its runs here, and who each of your staff is in Payrolla. '
          'Nothing is paid without a code Payrolla sends to whoever approves it.',
      onRefresh: _load,
      hero: _hero(got),
      children: [
        if (_error != null) payrollRefusal(context, _error!, 'Payroll did not load'),
        if (got == null && _error == null) const TkSkeleton(rows: 3, label: 'Loading the payroll…'),
        if (got != null && !got.connected && got.ended == true)
          TkCallout(
            leading: TkSquare('b-alert', color: look.red),
            title: owner ? 'Payrolla is no longer connected' : 'Payroll isn’t connected right now',
            sub: owner ? 'Reconnect Payrolla to see and run your payroll here.' : 'The owner has been told.',
            subLines: 4,
            color: look.red,
            foot: !owner
                ? null
                : Align(
                    alignment: AlignmentDirectional.centerStart,
                    child: Padding(
                      padding: const EdgeInsets.only(top: 14),
                      child: TkSmallButton(label: 'Reconnect Payrolla', primary: true, onPressed: _settings),
                    ),
                  ),
          )
        else if (got != null && !got.connected)
          const TkSection(
            title: 'What you get',
            inset: 56,
            children: [
              TkListRow(title: 'Net pay, tax and pension', sub: 'Worked out for each person by Payrolla', icon: 'b-cash', titleLines: 2),
              TkListRow(title: 'Nothing paid without a code', sub: 'Payrolla sends one to whoever approves', icon: 'b-shield', titleLines: 2),
              TkListRow(title: 'Payslips in their own chat', sub: 'And a link for someone not on Taskiem', icon: 'b-receipt', titleLines: 2),
            ],
          ),
        if (got != null && got.connected && got.auth == 'key' && owner)
          TkCallout(
            leading: TkSquare('b-alert', color: look.orange),
            title: 'Reconnect Payrolla',
            sub: 'Connect again in one step so you can run payroll here.',
            subLines: 3,
            color: look.orange,
            under: true,
            button: 'Reconnect Payrolla',
            onPressed: _settings,
          ),
        if (got != null && got.connected) ...[
          if (got.test == true)
            TkCallout(leading: TkSquare('b-alert', color: look.orange), title: 'Payrolla’s test mode', sub: 'These runs are practice: no one is paid.', color: look.orange),
          if (_runs.isEmpty)
            const TkEmpty(icon: 'b-calendar', title: 'No payroll runs yet', line: 'Runs made in Payrolla show here.')
          else
            Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                TkSection(title: 'Runs', inset: 56, children: [for (final r in _runs) _row(r)]),
                if (_next != null)
                  Padding(
                    padding: const EdgeInsets.only(left: 48),
                    child: TkWordsLine(TkInWords(label: _more ? 'Loading…' : 'Show more', semantics: 'Show more runs', size: 15, flush: true, onTap: _more ? null : () => unawaited(_showMore()))),
                  ),
              ],
            ),
          TkSection(
            title: 'People',
            inset: 56,
            children: [
              if (_auth.can('payroll.read|payroll.prepare')) TkListRow(title: 'Team', sub: 'Everyone, their pay and account', icon: 'b-person', trailing: const TkGoes(), onTap: () => unawaited(openPayrollTeam(context, _auth))),
              TkListRow(title: 'Account changes', sub: 'New accounts waiting for approval', icon: 'b-bank', trailing: const TkGoes(), onTap: () => unawaited(openPayrollChanges(context, _auth, live: _page.live))),
              if (_auth.can('payroll.read')) TkListRow(
                title: 'Staff in Payrolla',
                sub: 'Who each of your staff is there',
                icon: 'b-swap',
                trailing: const TkGoes(),
                onTap: () => unawaited(_push(context, PayrollStaffPage(auth: _auth, backLabel: 'Back to Payroll'))),
              ),
            ],
          ),
          TkSection(
            title: 'Yours',
            inset: 56,
            children: [
              TkListRow(title: 'My pay', sub: 'Your own payslips and salary account', icon: 'b-cash', trailing: const TkGoes(), onTap: () => unawaited(openMyPay(context, _auth, backLabel: 'Back to Payroll'))),
            ],
          ),
          TkSection(
            title: 'Payrolla',
            inset: 56,
            children: [
              TkListRow(title: 'Tax and pension', sub: 'PAYE, pension, NHF and NHIS to pay', icon: 'b-receipt', trailing: const TkGoes(), onTap: () => unawaited(openPayrollSchedules(context, _auth))),
              TkListRow(title: 'Payroll settings', sub: 'Connecting, setup, and who approves', icon: 'b-gear', trailing: const TkGoes(), onTap: _settings),
            ],
          ),
        ],
      ],
    );
  }
}

// --- staff in Payrolla ---

class PayrollStaffPage extends StatelessWidget {
  const PayrollStaffPage({super.key, required this.auth, this.backLabel = 'Back'});
  final Auth auth;
  final String backLabel;

  // The open look.
  @override
  Widget build(BuildContext context) => TkOpen(child: _StaffOpen(this));
}

class _StaffOpen extends StatefulWidget {
  const _StaffOpen(this.page);
  final PayrollStaffPage page;

  @override
  State<_StaffOpen> createState() => _PayrollStaffPageState();
}

class _PayrollStaffPageState extends State<_StaffOpen> {
  GetPayrollStaffResponse? _got;
  Object? _error;
  String? _busy;

  Auth get _auth => widget.page.auth;

  bool get _owner => (_auth.me?.roles as List?)?.contains('owner') ?? false;

  @override
  void initState() {
    super.initState();
    unawaited(_load());
  }

  Future<void> _load() async {
    try {
      final r = await _auth.api.getPayrollStaff();
      if (mounted) setState(() => (_got = r, _error = null));
    } on Object catch (e) {
      if (mounted) setState(() => _error = e);
    }
  }

  /// [employee] linked to the staff member (null unlinks them).
  Future<void> _put(GetPayrollStaffResponseStaffItem s, String? employee, String said) async {
    setState(() => _busy = s.userId);
    try {
      await _auth.api.putStaffPayrolla(user: s.userId, body: PutStaffPayrollaRequest(employeeId: employee));
      if (!mounted) return;
      showTkToast(context, said);
      await _load();
    } on Object catch (e) {
      if (mounted) showTkToast(context, errorWords(e), error: true);
    } finally {
      if (mounted) setState(() => _busy = null);
    }
  }

  Future<void> _choose(GetPayrollStaffResponseStaffItem s) async {
    final got = _got;
    if (got == null || _busy != null) return;
    final now = _str(_mapOrNull(s.payrolla)?['employee_id']);
    final free = [
      for (final e in got.employees)
        if (e.linkedTo == null || e.linkedTo == s.userId) e,
    ];
    if (free.isEmpty) {
      showTkToast(context, 'Everyone in Payrolla is linked to someone already.', error: true);
      return;
    }
    final id = await pickOneOf(
      context,
      title: 'Who is ${s.name} in Payrolla?',
      open: true,
      faces: true,
      value: now.isEmpty ? null : now,
      searchHint: free.length > 5 ? 'Find a name' : null,
      choices: [
        for (final e in free) (e.id, e.name, [e.department ?? '', if (e.status == 'TERMINATED') 'Left'].where((w) => w.isNotEmpty).join(' · ')),
      ],
    );
    if (id == null || id == now || !mounted) return;
    final e = free.firstWhere((e) => e.id == id);
    await _put(s, id, 'Linked: ${s.name} is ${e.name} in Payrolla');
  }

  Future<void> _unlink(GetPayrollStaffResponseStaffItem s, String employee) async {
    final yes = await askSure(
      context,
      title: 'Unlink ${s.name} from Payrolla?',
      body: 'Payroll stops naming them as $employee, and Payrolla’s messages about their pay stop reaching their chat. Nothing changes in Payrolla.',
      ok: 'Unlink',
      cancel: 'Keep it',
      danger: true,
      face: s.name,
    );
    if (!yes || !mounted) return;
    await _put(s, null, 'Unlinked ${s.name}');
  }

  Widget _row(BuildContext context, GetPayrollStaffResponseStaffItem s) {
    final linked = _mapOrNull(s.payrolla);
    final suggested = linked == null ? _mapOrNull(s.suggested) : null;
    final busy = _busy != null;
    final owner = _owner;
    if (linked != null) {
      final emp = _str(linked['name']).isEmpty ? 'someone' : _str(linked['name']);
      final by = _str(linked['linked_by_name']);
      return TkListRow(
        title: s.name,
        letters: s.name,
        sub: [emp, if (by.isNotEmpty) 'linked by $by'].join(' · '),
        titleLines: 2,
        semanticsLabel: '${s.name}: $emp in Payrolla${owner ? '. Change' : ''}',
        // Unlink is pressed on its own, beside choosing someone else.
        merge: false,
        onTap: owner && !busy ? () => unawaited(_choose(s)) : null,
        trailing: owner ? TkInWords(label: 'Unlink', semantics: 'Unlink ${s.name} from Payrolla', size: 15, onTap: busy ? null : () => unawaited(_unlink(s, emp))) : null,
      );
    }
    if (suggested != null) {
      final emp = _str(suggested['name']);
      final by = _str(suggested['by']) == 'phone' ? 'same phone' : 'same email';
      return TkListRow(
        title: s.name,
        letters: s.name,
        sub: 'Looks like $emp ($by)',
        subLines: 3,
        titleLines: 2,
        semanticsLabel: '${s.name}: looks like $emp in Payrolla, $by${owner ? '. Choose someone else' : ''}',
        merge: false,
        onTap: owner && !busy ? () => unawaited(_choose(s)) : null,
        trailing: owner
            ? TkSmallButton(
                label: 'Confirm',
                primary: true,
                roomy: true,
                semantics: 'Confirm ${s.name} is $emp',
                onPressed: busy ? null : () => unawaited(_put(s, _str(suggested['employee_id']), 'Linked: ${s.name} is $emp in Payrolla')),
              )
            : null,
      );
    }
    return TkListRow(
      title: s.name,
      letters: s.name,
      sub: 'Not linked to anyone in Payrolla',
      titleLines: 2,
      semanticsLabel: '${s.name}: not linked in Payrolla${owner ? '. Choose' : ''}',
      onTap: owner && !busy ? () => unawaited(_choose(s)) : null,
      trailing: owner ? TkInWords(label: 'Choose', semantics: 'Choose who ${s.name} is in Payrolla', size: 15, onTap: busy ? null : () => unawaited(_choose(s))) : null,
    );
  }

  @override
  Widget build(BuildContext context) {
    final look = TkLook.of(context);
    final got = _got;
    final staff = got?.staff ?? const <GetPayrollStaffResponseStaffItem>[];
    final toConfirm = staff.where((s) => s.payrolla == null && s.suggested != null).toList();
    final none = staff.where((s) => s.payrolla == null && s.suggested == null).toList();
    final linked = staff.where((s) => s.payrolla != null).toList();
    final free = got?.employees.where((e) => e.linkedTo == null && e.status != 'TERMINATED').length ?? 0;
    return TkPageScreen(
      title: 'Staff in Payrolla',
      backLabel: widget.page.backLabel,
      description: 'Who each of your staff is in Payrolla: Payroll names them, and Payrolla’s messages about their pay reach their own chat. '
          'Taskiem suggests the employee with the same email or phone; an owner confirms each one. Nothing changes in Payrolla.',
      onRefresh: _load,
      children: [
        if (_error != null) payrollRefusal(context, _error!, 'The staff did not load'),
        if (got == null && _error == null) const TkSkeleton(rows: 4, label: 'Loading your staff…'),
        if (staff.isNotEmpty)
          TkPageFigure(
            label: 'Linked',
            figure: '${linked.length}',
            after: 'of ${staff.length} staff',
            line: 'so payslips and pay reach them in Taskiem',
            semanticsLabel: '${linked.length} of ${staff.length} staff linked',
          ),
        if (got != null && !_owner)
          TkCallout(leading: TkSquare('b-lock', color: look.violet), title: 'An owner links staff to Payrolla', color: look.violet),
        if (toConfirm.isNotEmpty) TkSection(title: 'To confirm', count: toConfirm.length, children: [for (final s in toConfirm) _row(context, s)]),
        if (none.isNotEmpty) TkSection(title: 'Not linked', count: none.length, children: [for (final s in none) _row(context, s)]),
        if (linked.isNotEmpty) TkSection(title: 'Linked', count: linked.length, children: [for (final s in linked) _row(context, s)]),
        if (got != null && staff.isEmpty) const TkEmpty(icon: 'b-people', title: 'No staff yet', line: 'Add your staff under Team first.'),
        if (got != null && free > 0)
          TkCallout(
            leading: TkSquare('b-person', color: look.teal),
            title: free == 1 ? '1 employee in Payrolla is not linked' : '$free employees in Payrolla are not linked',
            sub: 'Add them to your staff under Team, then link them here.',
            subLines: 3,
            color: look.teal,
          ),
      ],
    );
  }
}
