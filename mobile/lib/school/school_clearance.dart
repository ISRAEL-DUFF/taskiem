// Clearance and the gate (docs/schools.md §12; web SchoolClearance.tsx,
// GateScreen): who is cleared this term and why, clearing one by an
// override nobody sets by hand, and the gate: a name typed, the child
// tapped, CLEARED or SEE THE BURSAR. The gate never shows an amount: the
// server sends none.

import 'dart:async';

import 'package:flutter/material.dart' show showDatePicker;
import 'package:flutter/services.dart' show SystemUiOverlayStyle;
import 'package:flutter/widgets.dart';

import '../api/transport.dart' show Offline;
import '../app/auth.dart';
import '../chat/approve.dart' show TkTextBox;
import '../kit/open.dart';
import '../kit/open_money.dart';
import '../kit/open_school.dart';
import '../kit/forms.dart' show errorWords;
import '../kit/icon.dart';
import '../kit/kit.dart';
import '../kit/list.dart' show TkLoading, TkSearchBox;
import '../kit/look.dart';
import '../kit/mobile.dart';
import '../kit/page.dart';
import '../chat/groups.dart' show pickOneOf;
import '../kit/sheet.dart' show TkKitField, TkPickBox;
import '../theme/look.dart';
import '../chat/words.dart' show CardTone;
import '../theme/theme.dart';
import 'school_chasing.dart' show shareCsv;
import 'school_tab.dart' show pushSchool, said;
import 'school_words.dart';
import 'students_page.dart' show SchoolClasses, StudentPage;

// --- Clearance ---

class ClearancePage extends StatelessWidget {
  const ClearancePage({super.key, required this.auth, this.classId = ''});
  final Auth auth;

  /// The class it opens on; '' for every class.
  final String classId;

  // The open look (docs/spec/mobile-app-look.md, "The open look", "The school").
  @override
  Widget build(BuildContext context) => TkOpen(child: _ClearancePageOpen(this));
}

class _ClearancePageOpen extends StatefulWidget {
  const _ClearancePageOpen(this.page);
  final ClearancePage page;

  @override
  State<_ClearancePageOpen> createState() => _ClearancePageState();
}

class _ClearancePageState extends State<_ClearancePageOpen> with SchoolClasses {
  ClearancePage get _page => widget.page;
  String _show = 'not';
  late String _class = _page.classId;
  Map<String, dynamic>? _r;
  String? _error;

  /// The last time it was read: an answer to one before is dropped.
  int _asked = 0;

  Auth get _auth => _page.auth;

  @override
  void initState() {
    super.initState();
    unawaited(readClasses(_auth));
    _load();
  }

  Future<void> _refresh() => Future.wait([_load(), readClasses(_auth)]);

  Future<void> _load() async {
    final n = ++_asked;
    try {
      final r = mapOf(await _auth.transport.send('GET', '$schoolApi/clearance', query: {if (_class.isNotEmpty) 'class': _class, if (_auth.mayReveal) 'reveal': 'true'}));
      if (mounted && n == _asked) setState(() => (_r = r, _error = null));
    } on Object catch (e) {
      if (mounted && n == _asked) setState(() => _error = errorWords(e));
    }
  }

  Future<void> _withdraw(Map<String, dynamic> o) async {
    try {
      await _auth.transport.send('POST', '$schoolApi/clearance-overrides/${str(o['id'])}/withdraw', body: const {});
      if (mounted) said(context, 'Override withdrawn');
      await _load();
    } on Object catch (e) {
      if (mounted) said(context, errorWords(e), error: true);
    }
  }

  @override
  Widget build(BuildContext context) {
    final r = _r;
    final totals = mapOf(r?['totals']) ?? const {};
    final all = maps(r?['students']);
    final rows = all.where((s) => _show == 'all' || (_show == 'not' ? str(s['status']) != 'cleared' : str(s['status']) == 'cleared')).toList();
    final n = kobo(totals['students']);
    final cleared = kobo(totals['cleared']);
    final csv = Uri(queryParameters: {if (_class.isNotEmpty) 'class': _class, 'format': 'csv'}).query;
    const pick = '#class';
    return TkPageScreen(
      title: 'Clearance',
      backLabel: 'Back to School',
      onRefresh: _refresh,
      description: 'Cleared is worked out from the fees, never set by hand: paid in full, nothing to pay, a payment plan in good standing, or an override with its reason.',
      action: Row(
        mainAxisSize: MainAxisSize.min,
        children: [
          TkHeadButton(icon: 'b-gate', label: 'The gate', onTap: () => pushSchool<void>(context, GateScreen(auth: _auth))),
          TkHeadButton(icon: 'b-share', label: 'Share as a spreadsheet', onTap: () => shareCsv(context, _auth, '$schoolApi/clearance?$csv', 'clearance.csv')),
        ],
      ),
      children: [
        if (_error != null) TkErrorBox(_error!),
        if (r == null && _error == null) const TkLoading(rows: 4, label: 'Loading clearance…'),
        if (r != null)
          TkPageFigure(
            semanticsLabel: '$cleared of $n cleared',
            label: 'Cleared',
            end: str(r['term']).isEmpty ? 'as of today' : str(r['term']),
            figure: '$cleared',
            after: 'of $n ${n == 1 ? 'student' : 'students'}',
            line: '${kobo(totals['partly_paid'])} partly paid · ${kobo(totals['not_paid'])} not paid',
            level: n == 0 ? 0 : cleared / n,
            levelSaid: 'Cleared of all',
          ),
        TkWide(
          child: TkChips<String>(
            label: 'Show',
            opens: const {pick},
            chips: [
              if (classes.isNotEmpty || classesFailed) (pick, classWords(_class)),
              ('not', 'Not cleared'),
              ('yes', 'Cleared'),
              ('all', 'Everyone'),
            ],
            on: _show,
            onPick: (v) async {
              if (v != pick) {
                setState(() => _show = v);
                return;
              }
              if (classes.isEmpty && !await readClasses(_auth, say: true) || !context.mounted) return;
              final c = await pickOneOf(context, open: true, title: 'Class', value: _class, choices: [('', 'All classes', ''), for (final c in classes) (str(c['id']), str(c['label']), '')]);
              if (c == null || !mounted) return;
              setState(() => _class = c);
              _load();
            },
          ),
        ),
        if (r != null) TkSection(empty: _show == 'not' ? 'Everyone is cleared.' : 'Nobody here.', children: [for (final s in rows) _row(s)]),
      ],
    );
  }

  Widget _row(Map<String, dynamic> s) {
    final st = str(s['status']);
    final o = mapOf(s['override']);
    final reason = str(s['reason']);
    final left = kobo(s['balance_kobo']);
    final sub = [
      studentLine(s),
      if (o != null)
        '${str(o['reason'])} · until ${dayWords(str(o['ends_on']), weekday: false)}'
      // Why they are cleared, when it is not that they paid.
      else if (st == 'cleared' && reason != 'paid')
        clearanceReasons[reason] ?? reason,
      if (str(s['student_status']).isNotEmpty && str(s['student_status']) != 'active') '${str(s['student_status'])[0].toUpperCase()}${str(s['student_status']).substring(1)}',
    ].join('\n');
    return TkListRow(
      title: nameOr(s),
      sub: sub,
      subLines: 5,
      amountKobo: left > 0 ? left : null,
      amountSub: st == 'cleared' ? (o != null ? 'By override' : 'Cleared') : null,
      amountSubColor: TkLook.of(context).accent,
      status: st == 'cleared' ? null : (clearanceWords[st] ?? st),
      statusTone: st == 'partly_paid' ? CardTone.warn : CardTone.danger,
      // Withdraw in red words under the row, never in the middle of it.
      foot: o != null && o['in_force'] == true && _auth.schoolApprove
          ? TkInWords(label: 'Withdraw the clearance', semantics: 'Withdraw the clearance of ${nameOr(s)}', size: 15, danger: true, room: const EdgeInsets.only(left: 2, top: 6), onTap: () => _withdraw(o))
          : null,
      onTap: () => pushSchool<void>(context, StudentPage(auth: _auth, id: str(s['student_id']))).then((_) => _load()),
    );
  }
}

// --- Clear by override ---

class OverrideSheet extends StatefulWidget {
  const OverrideSheet({super.key, required this.auth, required this.student, this.term = '', this.now});
  final Auth auth;
  final Map<String, dynamic> student;

  /// The term the override clears (a published term's results); '' is the current one.
  final String term;
  final DateTime Function()? now;

  @override
  State<OverrideSheet> createState() => _OverrideSheetState();
}

class _OverrideSheetState extends State<OverrideSheet> with TkSending {
  final _reason = TextEditingController();
  DateTime? _until;

  @override
  void initState() {
    super.initState();
    _reason.addListener(() => setState(() {}));
  }

  @override
  void dispose() {
    _reason.dispose();
    super.dispose();
  }

  Future<void> _save() => sending(() async {
    await widget.auth.transport.send('POST', '$schoolApi/students/${str(widget.student['id'])}/clearance-override', body: {
      'reason': _reason.text.trim(),
      if (_until != null) 'ends_on': dayKey(_until!),
      if (widget.term.isNotEmpty) 'term_id': widget.term,
    });
    return '${nameOr(widget.student)} is cleared';
  });

  @override
  Widget build(BuildContext context) {
    final now = (widget.now ?? DateTime.now)();
    return TkFormSheet(
      fit: true,
      title: 'Clear by override',
      crumb: '${nameOr(widget.student)} · ${str(widget.student['class'])}',
      wrong: error,
      action: busy ? 'Clearing…' : 'Clear them',
      onAction: busy || _reason.text.trim().isEmpty ? null : _save,
      secondUnder: true,
      second: 'Cancel',
      onSecond: () => Navigator.of(context).pop(),
      children: [
        const TkSheetWords('They are cleared until the day you choose, whatever they owe. Your name and the reason are kept, and it can be withdrawn.'),
        TkFormGroup(
          children: [
            TkKitField(label: 'Reason', count: '${_reason.text.length} of 300', child: TkTextBox(controller: _reason, max: 300, lines: 2)),
            TkKitField(
              label: 'Until (optional)',
              field: false,
              child: TkPickBox(
                label: 'Until',
                icon: 'b-calendar',
                empty: _until == null,
                shown: _until == null ? 'The end of the term' : dayWords(dayKey(_until!)),
                onTap: () async {
                  final d = await showDatePicker(context: context, initialDate: _until ?? now, firstDate: DateTime(now.year, now.month, now.day), lastDate: now.add(const Duration(days: 366)));
                  if (d != null && mounted) setState(() => _until = d);
                },
              ),
            ),
          ],
        ),
      ],
    );
  }
}

// --- The gate ---

class GateScreen extends StatelessWidget {
  const GateScreen({super.key, required this.auth, this.onSignOut, this.now = DateTime.now});
  final Auth auth;

  /// The time each child was checked at.
  final DateTime Function() now;

  /// For someone with the gate role only: the gate is the app.
  final VoidCallback? onSignOut;

  // The open look (docs/spec/mobile-app-look.md, "The open look", "The school").
  @override
  Widget build(BuildContext context) => TkOpen(child: _GateScreenOpen(this));
}

class _GateScreenOpen extends StatefulWidget {
  const _GateScreenOpen(this.page);
  final GateScreen page;

  @override
  State<_GateScreenOpen> createState() => _GateScreenState();
}

class _GateScreenState extends State<_GateScreenOpen> {
  GateScreen get _page => widget.page;
  final _q = TextEditingController();
  Timer? _typing;
  List<Map<String, dynamic>> _hits = const [];
  Map<String, dynamic>? _answer;
  final _checked = <({String name, String klass, bool ok, String at})>[];
  String? _error;
  bool _offline = false;
  bool _busy = false;

  @override
  void initState() {
    super.initState();
    _q.addListener(() {
      _typing?.cancel();
      _typing = Timer(const Duration(milliseconds: 300), _search);
    });
  }

  @override
  void dispose() {
    _typing?.cancel();
    _q.dispose();
    super.dispose();
  }

  Future<void> _search() async {
    final q = _q.text.trim();
    if (q.length < 3) {
      if (mounted) setState(() => (_hits = const [], _error = null, _offline = false));
      return;
    }
    try {
      final r = mapOf(await _page.auth.transport.send('GET', '/v1/gate/search', query: {'q': q}));
      if (mounted && q == _q.text.trim()) setState(() => (_hits = maps(r?['students']), _error = null, _offline = false));
    } on Object catch (e) {
      if (mounted) setState(() => (_error = errorWords(e), _offline = e is Offline));
    }
  }

  Future<void> _check(Map<String, dynamic> h) async {
    setState(() => _busy = true);
    try {
      final a = mapOf(await _page.auth.transport.send('GET', '/v1/gate/students/${Uri.encodeComponent(str(h['student_id']))}'));
      // No amount ever: an answer that has one is not shown.
      if (a == null || a.keys.any((k) => k.contains('kobo') || k.contains('amount'))) throw StateError('The answer could not be read.');
      final now = _page.now().toUtc().toIso8601String();
      if (!mounted) return;
      setState(() {
        _answer = a;
        _error = null;
        _offline = false;
        _checked.insert(0, (name: str(a['name']), klass: str(a['class']), ok: str(a['status']) == 'cleared', at: lagosClock(now)));
        if (_checked.length > 20) _checked.removeLast();
        _busy = false;
      });
    } on Object catch (e) {
      if (mounted) setState(() => (_error = errorWords(e), _offline = e is Offline, _busy = false));
    }
  }

  void _again() => setState(() {
    _answer = null;
    _hits = const [];
    _q.clear();
  });

  @override
  Widget build(BuildContext context) {
    final a = _answer;
    if (a == null) return _searching();
    final ok = str(a['status']) == 'cleared';
    // The answer fills the screen; back, as the ×, checks another child.
    return PopScope(
      canPop: false,
      onPopInvokedWithResult: (did, _) {
        if (!did) _again();
      },
      child: AnnotatedRegion<SystemUiOverlayStyle>(
        value: ok ? SystemUiOverlayStyle.light : SystemUiOverlayStyle.dark,
        child: TkVerdict(
          ok: ok,
          title: ok ? 'Cleared' : 'See the bursar',
          line: ok ? 'Come in.' : 'Please see the bursar before class.',
          name: str(a['name']),
          where: str(a['class']),
          button: 'Check another child',
          onAgain: _again,
        ),
      ),
    );
  }

  Widget _searching() {
    final look = TkLook.of(context);
    final t = TkTheme.tokens(context);
    final school = _page.auth.me?.tenantName ?? 'School';
    final asked = _q.text.trim().length >= 3;
    return TkScreen(
      title: 'The gate',
      back: false,
      head: Builder(
        builder: (context) => Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Text('The gate', style: tkOpenType('The gate', size: 28, color: TkTheme.tokens(context).text)),
            Text(school, style: tkText(size: 15, lineHeight: 1.4, color: TkTheme.tokens(context).muted)),
          ],
        ),
      ),
      actions: [
        if (_page.onSignOut == null)
          TkHeadButton(icon: 'b-x', label: 'Close the gate', onTap: () => Navigator.of(context).maybePop())
        else
          Padding(padding: const EdgeInsets.only(right: 6), child: TkInWords(label: 'Sign out', size: 15.5, onTap: _page.onSignOut)),
      ],
      under: TkSearchBox(controller: _q, hint: 'Child’s name', margin: const EdgeInsets.fromLTRB(20, 8, 20, 0)),
      hero: const SizedBox(height: 26),
      children: [
        if (_offline)
          TkCallout(
            leading: TkIcon('b-cloud-off', size: 26, stroke: 1.7, color: look.orangeInk),
            title: 'You’re offline',
            sub: 'A child’s state is checked with the school, so it waits for the network.',
            color: look.orange,
          )
        else if (_error != null)
          TkErrorBox(_error!),
        if (asked && _hits.isEmpty && _error == null) const TkQuiet('No child by that name.'),
        if (_hits.isNotEmpty)
          TkSection(
            children: [
              for (final h in _hits)
                TkListRow(title: str(h['name']), sub: str(h['class']), trailing: const TkGoes(), onTap: _busy ? null : () => _check(h), semanticsLabel: 'Check ${str(h['name'])}, ${str(h['class'])}'),
            ],
          ),
        if (_checked.isNotEmpty)
          TkSection(
            title: 'Just checked',
            children: [
              for (final c in _checked)
                TkListRow(
                  title: c.name,
                  sub: '${c.klass} · ${c.at}',
                  trailing: Text(c.ok ? 'Cleared' : 'See the bursar', style: tkText(size: 15, lineHeight: 1.35).merge(tkStandOut(c.ok ? look.accent : look.orangeInk))),
                  semanticsLabel: '${c.name}, ${c.ok ? 'cleared' : 'see the bursar'}, ${c.at}',
                ),
            ],
          ),
        tkOnLine(Text('No amounts are shown at the gate. For the fees themselves, the bursar.', style: tkText(size: 14.5, lineHeight: 1.45, color: t.muted))),
      ],
    );
  }
}
