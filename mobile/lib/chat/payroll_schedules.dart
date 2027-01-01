// Payroll settings and the tax and pension schedules (P4b-5,
// docs/spec/chat-pay-people.md): how the payroll is set up in Payrolla,
// read-only with Change in Payrolla (GET /v1/payroll/settings); Tax and
// pension, each payroll's PAYE, pension, NHF and NHIS schedules (GET
// /v1/payroll/schedules); and one schedule with a line per person, its
// pension PINs and PFAs masked until a passkey shows them, and Download as
// a spreadsheet handed to the phone's share sheet (POST …/reveal,
// …/download). Read from Payrolla when opened and kept nowhere on the
// phone, as payslips are.

import 'dart:async';
import 'dart:convert';
import 'dart:typed_data';

import 'package:flutter/widgets.dart';

import '../api/api.g.dart';
import '../api/transport.dart' show ApiError;
import '../app/auth.dart';
import '../app/links.dart' show openOutside;
import '../app/passkey.dart' show passkeyProof;
import '../kit/forms.dart' show errorWords;
import '../kit/list.dart' show TkEmpty;
import '../kit/look.dart';
import '../kit/mobile.dart';
import '../kit/modal.dart' show openOrSay, showTkToast;
import '../kit/open_money.dart';
import '../kit/open.dart';
import '../kit/open_pay.dart';
import '../kit/page.dart';
import '../kit/sheet.dart' show TkCta;
import '../theme/look.dart';
import 'attachments.dart' show handOffFile;
import 'words.dart' show CardTone, naira;

Future<void> _push(BuildContext context, Widget page) => Navigator.of(context).push(TkRoute<void>(pageBuilder: (_, _, _) => page));

/// Payroll → Tax and pension.
Future<void> openPayrollSchedules(BuildContext context, Auth auth, {String backLabel = 'Back to Payroll'}) =>
    _push(context, PayrollSchedulesPage(auth: auth, backLabel: backLabel));

/// Payroll settings → How payroll is set up.
Future<void> openPayrollSetup(BuildContext context, Auth auth, {String backLabel = 'Back to Payroll settings'}) =>
    _push(context, PayrollSetupPage(auth: auth, backLabel: backLabel));

/// "3 people".
String schedulePeople(int n) => n == 1 ? '1 person' : '$n people';

/// A schedule's row: "Due 10 Dec · 3 people".
String scheduleSub(PayrollSchedule s) => [s.when ?? s.stateWords, schedulePeople(s.people)].join(' · ');

CardTone scheduleTone(PayrollSchedule s) => switch (s.state) { 'paid' => CardTone.lime, 'to_pay' => CardTone.warn, _ => CardTone.plain };

/// What is still to pay: its total, by kind in the order given, and when
/// ("due 10 Dec"; "first due 7 Dec" where they differ).
({int totalKobo, List<({String title, int kobo})> kinds, String due}) schedulesToPay(List<PayrollSchedule> list) {
  final open = list.where((s) => s.state == 'to_pay').toList();
  final kinds = <String, int>{};
  for (final s in open) {
    kinds.update(s.title, (n) => n + s.totalKobo, ifAbsent: () => s.totalKobo);
  }
  const months = ['Jan', 'Feb', 'Mar', 'Apr', 'May', 'Jun', 'Jul', 'Aug', 'Sep', 'Oct', 'Nov', 'Dec'];
  // "Due 10 Dec" says no year when it is this one: the first one after its
  // payroll's month. "Due 10 Jan 2027" says its own.
  (int, String)? first;
  final days = <String>{};
  for (final s in open) {
    final m = RegExp(r'^Due (\d+) ([A-Z][a-z]{2})(?: (\d{4}))?$').firstMatch(s.when ?? '');
    final month = m == null ? -1 : months.indexOf(m.group(2)!);
    final p = s.period.split('-').map(int.tryParse).toList();
    if (m == null || month < 0) continue;
    final year = int.tryParse(m.group(3) ?? '');
    if (year == null && (p.length < 2 || p[0] == null || p[1] == null)) continue;
    final from = year != null ? year * 12 + month : p[0]! * 12 + p[1]! - 1;
    final at = (from + (month - from) % 12) * 31 + int.parse(m.group(1)!);
    days.add('$at');
    if (first == null || at < first.$1) first = (at, [m.group(1), m.group(2), ?m.group(3)].join(' '));
  }
  return (
    totalKobo: open.fold(0, (n, s) => n + s.totalKobo),
    kinds: [for (final e in kinds.entries) (title: e.key, kobo: e.value)],
    due: first == null ? '' : (days.length > 1 ? 'first due ${first.$2}' : 'due ${first.$2}'),
  );
}

/// Schedules by payroll month, in the order given (newest first).
List<({String words, List<PayrollSchedule> schedules})> schedulesByMonth(List<PayrollSchedule> list) {
  final out = <({String period, String words, List<PayrollSchedule> schedules})>[];
  for (final s in list) {
    if (out.isNotEmpty && out.last.period == s.period) {
      out.last.schedules.add(s);
    } else {
      out.add((period: s.period, words: s.periodWords, schedules: [s]));
    }
  }
  return [for (final m in out) (words: m.words, schedules: m.schedules)];
}

/// Payrolla hasn't allowed Taskiem to read the schedules.
bool scopeRefused(Object? e) => e is ApiError && e.body['code'] == 'scope_required';

Widget _refused(BuildContext context, Object e, String what) {
  final look = TkLook.of(context);
  if (scopeRefused(e)) {
    return TkCallout(leading: TkSquare('b-lock', color: look.orange), title: 'Payrolla hasn’t allowed this', sub: errorWords(e), subLines: 4, color: look.orange);
  }
  return TkCallout(leading: TkSquare('b-alert', color: look.red), title: '$what did not load', sub: errorWords(e), subLines: 4, color: look.red);
}

/// How the payroll is set up in Payrolla: read-only, with Change in
/// Payrolla.
class PayrollSetupPage extends StatelessWidget {
  const PayrollSetupPage({super.key, required this.auth, this.backLabel = 'Back to Payroll settings'});
  final Auth auth;
  final String backLabel;

  // The open look (docs/spec/mobile-app-look.md, "The open look", "Payroll
  // and team").
  @override
  Widget build(BuildContext context) => TkOpen(child: _SetupOpen(this));
}

class _SetupOpen extends StatefulWidget {
  const _SetupOpen(this.page);
  final PayrollSetupPage page;

  @override
  State<_SetupOpen> createState() => _PayrollSetupPageState();
}

class _PayrollSetupPageState extends State<_SetupOpen> {
  GetPayrollSettingsResponse? _view;
  Object? _error;

  @override
  void initState() {
    super.initState();
    unawaited(_load());
  }

  Future<void> _load() async {
    try {
      final v = await widget.page.auth.api.getPayrollSettings();
      if (mounted) setState(() => (_view = v, _error = null));
    } on Object catch (e) {
      if (mounted) setState(() => _error = e);
    }
  }

  String _icon(PayrollSettingRow r) => switch (r.key) {
    'pay_frequency' => 'b-calendar',
    'tax_state' => 'b-pin',
    'separation_of_duties' => 'b-shield',
    'funding' => 'b-bank',
    _ => 'b-receipt',
  };

  @override
  Widget build(BuildContext context) {
    final look = TkLook.of(context);
    final s = _view?.settings;
    final change = s?.changeUrl;
    return TkPageScreen(
      title: 'How payroll is set up',
      backLabel: widget.page.backLabel,
      description: 'Read from Payrolla when you open this. Change any of it in Payrolla.',
      onRefresh: _load,
      foot: change == null || change.isEmpty
          ? null
          : TkCta(
              label: 'Change in Payrolla',
              icon: 'b-arrow',
              onTap: () => unawaited(openOrSay(context, () => openOutside(Uri.parse(change)), 'Payrolla could not be opened.')),
            ),
      children: [
        if (_error != null) _refused(context, _error!, 'The setup'),
        if (s == null && _error == null) const TkSkeleton(rows: 4, label: 'Loading…'),
        if (s != null) ...[
          TkSection(
            title: 'Your payroll',
            inset: 56,
            children: [
              for (final r in s.rows)
                if (r.warn != true) TkListRow(title: r.label, sub: r.value, subLines: 4, titleLines: 2, icon: _icon(r)),
            ],
          ),
          // What Payrolla still needs, after what is set.
          for (final r in s.rows)
            if (r.warn == true) TkCallout(leading: TkSquare('b-alert', color: look.orange), title: r.label, sub: r.value, subLines: 5, color: look.orange),
          if (s.notSetUp != null)
            TkCallout(leading: TkSquare('b-alert', color: look.orange), title: 'No deductions yet', sub: s.notSetUp!, subLines: 3, color: look.orange),
          if (s.deductions.isNotEmpty)
            TkSection(
              title: 'Deductions in force',
              inset: 12,
              children: [
                for (final r in s.deductions)
                  TkListRow(
                    title: r.label,
                    sub: r.value,
                    subLines: 3,
                    titleLines: 2,
                    leading: const SizedBox.shrink(),
                    status: r.on == null ? null : (r.on! ? 'On' : 'Off'),
                    statusAccent: r.on == true ? (fill: look.lime, ink: look.accent) : null,
                  ),
              ],
            ),
        ],
      ],
    );
  }
}

/// Payroll → Tax and pension: each payroll's schedules, newest first.
class PayrollSchedulesPage extends StatelessWidget {
  const PayrollSchedulesPage({super.key, required this.auth, this.backLabel = 'Back to Payroll'});
  final Auth auth;
  final String backLabel;

  // The open look (docs/spec/mobile-app-look.md, "The open look", "Payroll
  // and team").
  @override
  Widget build(BuildContext context) => TkOpen(child: _SchedulesOpen(this));
}

class _SchedulesOpen extends StatefulWidget {
  const _SchedulesOpen(this.page);
  final PayrollSchedulesPage page;

  @override
  State<_SchedulesOpen> createState() => _PayrollSchedulesPageState();
}

class _PayrollSchedulesPageState extends State<_SchedulesOpen> {
  List<PayrollSchedule>? _list;
  Object? _error;

  @override
  void initState() {
    super.initState();
    unawaited(_load());
  }

  Future<void> _load() async {
    try {
      final v = await widget.page.auth.api.listPayrollSchedules();
      if (mounted) setState(() => (_list = v.schedules, _error = null));
    } on Object catch (e) {
      if (mounted) setState(() => _error = e);
    }
  }

  @override
  Widget build(BuildContext context) {
    final list = _list;
    final due = schedulesToPay(list ?? const []);
    final kinds = due.kinds.where((k) => k.kobo > 0).toList();
    return TkPageScreen(
      title: 'Tax and pension',
      backLabel: widget.page.backLabel,
      description: 'The PAYE, pension, NHF and NHIS to pay for each payroll, worked out by Payrolla once the payroll is locked.',
      onRefresh: _load,
      hero: list == null
          ? (_error == null ? const TkMoneyTop(label: 'To pay', kobo: null) : null)
          : due.totalKobo > 0
          ? TkMoneyTop(
              semanticsLabel: 'To pay: ${naira(due.totalKobo)}${due.due.isEmpty ? '' : ', ${due.due}'}',
              label: 'To pay',
              end: due.due,
              kobo: due.totalKobo,
              children: [
                TkMoneyShares([for (var i = 0; i < kinds.length; i++) (color: tkPayShares[i % tkPayShares.length], words: kinds[i].title, kobo: kinds[i].kobo, amount: naira(kinds[i].kobo))]),
              ],
            )
          : list.isEmpty
          ? null
          : TkPineSays(title: 'Nothing waiting to be paid', sub: list.every((s) => s.state == 'paid') ? 'Everything below is paid.' : 'The rest is being prepared.'),
      children: [
        if (_error != null) _refused(context, _error!, 'Tax and pension'),
        if (list == null && _error == null) const TkSkeleton(rows: 4, label: 'Loading…'),
        if (list != null && list.isEmpty)
          const TkEmpty(icon: 'b-receipt', title: 'Nothing to pay yet', line: 'Tax and pension are worked out when a payroll is locked.'),
        if (list != null)
          for (final m in schedulesByMonth(list))
            TkSection(
              title: m.words,
              inset: 56,
              children: [
                for (final s in m.schedules)
                  TkListRow(
                    title: s.title,
                    sub: scheduleSub(s),
                    subLines: 3,
                    titleLines: 2,
                    icon: switch (s.kind) {
                      'pension' => 'b-shield',
                      'nhf' => 'b-store',
                      'nhis' => 'b-heart',
                      _ => 'b-receipt',
                    },
                    amountKobo: s.totalKobo,
                    status: s.stateWords,
                    statusTone: s.state == 'to_pay' ? CardTone.warn : CardTone.plain,
                    semanticsLabel: '${s.title}, ${s.periodWords}: ${naira(s.totalKobo)}, ${scheduleSub(s)}',
                    onTap: () => unawaited(_push(context, PayrollSchedulePage(auth: widget.page.auth, id: s.id, summary: s))),
                  ),
              ],
            ),
      ],
    );
  }
}

/// One schedule: a line per person; pension PINs and PFAs masked until a
/// passkey shows them; Download as a spreadsheet.
class PayrollSchedulePage extends StatelessWidget {
  const PayrollSchedulePage({super.key, required this.auth, required this.id, this.summary, this.backLabel = 'Back to Tax and pension'});
  final Auth auth;
  final String id;
  final PayrollSchedule? summary;
  final String backLabel;

  // The open look (docs/spec/mobile-app-look.md, "The open look", "Payroll
  // and team").
  @override
  Widget build(BuildContext context) => TkOpen(child: _ScheduleOpen(this));
}

class _ScheduleOpen extends StatefulWidget {
  const _ScheduleOpen(this.page);
  final PayrollSchedulePage page;

  @override
  State<_ScheduleOpen> createState() => _PayrollSchedulePageState();
}

class _PayrollSchedulePageState extends State<_ScheduleOpen> {
  PayrollScheduleDetail? _d;

  /// As first read, its PINs hidden: what Hide the PINs goes back to.
  PayrollScheduleDetail? _hidden;
  Object? _error;
  bool _busy = false;

  Auth get _auth => widget.page.auth;

  @override
  void initState() {
    super.initState();
    unawaited(_load());
  }

  Future<void> _load() async {
    try {
      final d = await _auth.api.getPayrollSchedule(id: widget.page.id);
      if (mounted) setState(() => (_d = d, _hidden = d, _error = null));
    } on Object catch (e) {
      if (mounted) setState(() => _error = e);
    }
  }

  Future<PasskeyCredential> _passkey() async => PasskeyCredential.fromJson(await passkeyProof(_auth, 'payroll.reveal', widget.page.id));

  Future<void> _reveal() async {
    setState(() => _busy = true);
    try {
      final full = await _auth.api.revealPayrollSchedule(id: widget.page.id, body: RevealPayrollScheduleRequest(passkey: await _passkey()));
      if (mounted) setState(() => _d = full);
    } on Object catch (e) {
      if (mounted) showTkToast(context, errorWords(e), error: true);
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  Future<void> _download() async {
    final pension = _d?.schedule.kind == 'pension';
    setState(() => _busy = true);
    try {
      final r = await _auth.api.downloadPayrollSchedule(id: widget.page.id, body: DownloadPayrollScheduleRequest(passkey: pension ? await _passkey() : null));
      await handOffFile(Uint8List.fromList(utf8.encode(r.csv)), r.filename, 'text/csv', null);
    } on Object catch (e) {
      if (mounted) showTkToast(context, errorWords(e), error: true);
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    final d = _d;
    final s = d?.schedule ?? widget.page.summary;
    final pension = s?.kind == 'pension';
    final shown = d != null && !d.masked;
    final download = TkCta(label: 'Download', semantics: 'Download as a spreadsheet', onTap: _busy ? null : () => unawaited(_download()));
    return TkPageScreen(
      title: s?.title ?? 'Schedule',
      backLabel: widget.page.backLabel,
      description: 'Each person’s part. Pension PINs are hidden until you confirm with your passkey; nothing of this is kept on the phone.',
      onRefresh: _load,
      hero: s == null
          ? (_error == null ? const TkMoneyTop(label: 'To pay', kobo: null) : null)
          : TkMoneyTop(
              semanticsLabel: '${s.title}: ${naira(s.totalKobo)} for ${schedulePeople(s.people)}, ${s.when ?? s.stateWords}',
              label: s.stateWords,
              labelInk: switch (s.state) {
                'to_pay' => TkPine.late,
                'paid' => tkLookOpenPine.limeInk,
                _ => null,
              },
              end: s.when ?? '',
              kobo: s.totalKobo,
              sub: [s.periodWords, schedulePeople(s.people), 'to ${s.to}'].join(' · '),
            ),
      foot: d == null
          ? null
          // Nothing to show where nobody has a PIN or a PFA on file.
          : pension && (d.masked || _hidden?.masked == true) && d.lines.any((l) => (l.pin ?? '').isNotEmpty || (l.pfa ?? '').isNotEmpty)
          ? TkWordsFoot(
              label: shown ? 'Hide the PINs' : 'Show the PINs',
              semantics: shown ? 'Hide the pension PINs' : 'Show pension PINs with your passkey',
              onTap: _busy ? null : (shown ? () => setState(() => _d = _hidden) : () => unawaited(_reveal())),
              cta: download,
            )
          : download,
      children: [
        if (_error != null) _refused(context, _error!, 'This schedule'),
        if (d == null && _error == null) const TkSkeleton(rows: 3, label: 'Loading…'),
        if (d != null)
          TkSection(
            title: 'Each person',
            count: d.lines.length,
            children: [
              for (final l in d.lines)
                TkListRow(
                  title: l.name,
                  letters: l.name,
                  sub: pension ? 'PIN ${l.pin ?? 'not on file'} · PFA ${l.pfa ?? 'not on file'}' : '',
                  subLines: 4,
                  titleLines: 2,
                  amountKobo: l.amountKobo,
                ),
            ],
          ),
      ],
    );
  }
}
