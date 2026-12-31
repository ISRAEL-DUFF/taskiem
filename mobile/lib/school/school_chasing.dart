// Chasing (docs/schools.md §11; web SchoolDebtors.tsx, SchoolFamily.tsx):
// who owes, by how late; reminders on a ladder of three; a promise to pay
// by a day; a payment plan a family asked for, decided.

import 'dart:async';
import 'dart:typed_data';

import 'package:flutter/material.dart' show showDatePicker;
import 'package:flutter/widgets.dart';

import '../app/auth.dart';
import '../app/session.dart' show uuid4;
import '../chat/approve.dart' show TkTextBox;
import '../chat/attachments.dart' show handOffFile;
import '../chat/words.dart' show naira;
import '../kit/forms.dart' show errorWords;
import '../kit/kit.dart';
import '../kit/list.dart' show TkLoading;
import '../kit/look.dart' show TkFace;
import '../kit/mobile.dart';
import '../kit/page.dart';
import '../kit/filters.dart' show TkChoiceChips;
import '../kit/open.dart';
import '../kit/open_money.dart';
import '../chat/groups.dart' show pickOneOf;
import '../kit/sheet.dart' show TkCta, TkKitField;
import '../theme/theme.dart';
import 'school_tab.dart' show AgeColumns, lateInk, pushSchool, said, schoolSheet;
import 'school_words.dart';
import 'students_page.dart' show SchoolClasses, StudentPage;

/// The CSV the server makes, handed to the phone to share (Q2).
Future<void> shareCsv(BuildContext context, Auth auth, String path, String name) async {
  try {
    final bytes = await auth.transport.bytes(path);
    await handOffFile(Uint8List.fromList(bytes), name, 'text/csv', null);
  } on Object catch (e) {
    if (context.mounted) said(context, errorWords(e), error: true);
  }
}

// --- Debtors ---

class DebtorsPage extends StatelessWidget {
  const DebtorsPage({super.key, required this.auth, this.bucket, this.klass = '', this.level = ''});
  final Auth auth;
  final String? bucket;

  /// Opened on one class (a voice answer's `class=` id).
  final String klass;

  /// Opened on a level, every arm of it ("JSS 2": JSS 2A, 2B…; a voice
  /// answer's `level=`), sent as `level=` (docs/spec/voice.md §29).
  final String level;

  // The open look (docs/spec/mobile-app-look.md, "The open look", "The school").
  @override
  Widget build(BuildContext context) => TkOpen(child: _DebtorsPageOpen(this));
}

class _DebtorsPageOpen extends StatefulWidget {
  const _DebtorsPageOpen(this.page);
  final DebtorsPage page;

  @override
  State<_DebtorsPageOpen> createState() => _DebtorsPageState();
}

class _DebtorsPageState extends State<_DebtorsPageOpen> with SchoolClasses {
  DebtorsPage get _page => widget.page;
  late String? _bucket = _page.bucket;
  String _has = '';
  late String _class = _page.klass;
  late String _level = _page.klass.isEmpty ? _page.level : '';
  Map<String, dynamic>? _r;

  /// Payment plans families asked for, not yet decided.
  List<Map<String, dynamic>> _asking = const [];
  final _chosen = <String>{};
  String? _error;
  bool _busy = false;

  /// The last time it was read: an answer to one before is dropped.
  int _asked = 0;

  Auth get _auth => _page.auth;

  @override
  void initState() {
    super.initState();
    unawaited(readClasses(_auth));
    _load();
  }

  Map<String, String> get _query => {
    if (_class.isNotEmpty) 'class': _class,
    if (_class.isEmpty && _level.isNotEmpty) 'level': _level,
    'bucket': ?_bucket,
    if (_has.isNotEmpty) 'has': _has,
  };

  Future<void> _refresh() => Future.wait([_load(), readClasses(_auth)]);

  Future<void> _load() async {
    final n = ++_asked;
    try {
      final r = mapOf(await _auth.transport.send('GET', '$schoolApi/debtors', query: {..._query, if (_auth.mayReveal) 'reveal': 'true'}));
      if (mounted && n == _asked) setState(() => (_r = r, _error = null));
      final p = mapOf(await _auth.transport.send('GET', '$schoolApi/plans', query: {if (_auth.mayReveal) 'reveal': 'true'}));
      if (mounted && n == _asked) setState(() => _asking = maps(p?['plans']));
    } on Object catch (e) {
      if (mounted && n == _asked) setState(() => _error = errorWords(e));
    }
  }

  Future<void> _check() async {
    setState(() => _busy = true);
    try {
      final r = mapOf(await _auth.transport.send('POST', '$schoolApi/chasing/check', body: const {}));
      if (mounted) said(context, 'Checked: ${kobo(r?['promises_kept'])} promises kept, ${kobo(r?['promises_part_paid']) > 0 ? '${kobo(r?['promises_part_paid'])} part paid, ' : ''}${kobo(r?['promises_missed'])} missed, ${kobo(r?['arrears'])} plans behind');
      await _load();
    } on Object catch (e) {
      if (mounted) said(context, errorWords(e), error: true);
    }
    if (mounted) setState(() => _busy = false);
  }

  Future<void> _pickClass() async {
    if (classes.isEmpty && !await readClasses(_auth, say: true) || !mounted) return;
    final v = await pickOneOf(
      context,
      open: true,
      title: 'Class',
      value: _class,
      choices: [('', 'All classes', ''), for (final c in classes) (str(c['id']), str(c['label']), '')],
    );
    if (v == null || !mounted) return;
    setState(() {
      _class = v;
      _level = '';
      _chosen.clear();
    });
    _load();
  }

  /// Someone who may approve decides it here; anyone else sees the student.
  Future<void> _plan(Map<String, dynamic> p) async {
    if (_auth.schoolApprove) {
      await schoolSheet(context, PlanSheet(auth: _auth, plan: p));
    } else {
      await pushSchool<void>(context, StudentPage(auth: _auth, id: str(p['student_id'])));
    }
    if (mounted) await _load();
  }

  Future<void> _remind(List<Map<String, dynamic>> chosen, int rung) async {
    final done = await schoolSheet(context, RemindSheet(auth: _auth, students: chosen, balances: [for (final d in chosen) kobo(d['balance_kobo'])], rung: rung));
    if (done && mounted) {
      setState(_chosen.clear);
      await _load();
    }
  }

  @override
  Widget build(BuildContext context) {
    final r = _r;
    final debtors = maps(r?['debtors']);
    final manage = _auth.schoolManage;
    final chosen = debtors.where((d) => _chosen.contains(str(d['student_id']))).toList();
    final days = chosen.fold(0, (n, d) => kobo(d['days_past_due']) > n ? kobo(d['days_past_due']) : n);
    final query = Uri(queryParameters: {..._query, 'format': 'csv'}).query;
    final totals = mapOf(r?['totals']) ?? const {};
    final overdue = buckets.skip(1).fold(0, (n, b) => n + kobo(mapOf(totals[b])?['balance_kobo']));
    final n = kobo(r?['students']);
    // The class, a choice of its own, then who, by what they said.
    const pick = '#class';
    final className = _class.isEmpty && _level.isNotEmpty ? _level : classWords(_class);
    return TkPageScreen(
      title: 'Debtors',
      backLabel: 'Back to School',
      onRefresh: _refresh,
      action: Row(
        mainAxisSize: MainAxisSize.min,
        children: [
          if (manage) TkHeadButton(icon: 'b-bolt', label: 'Check promises and plans now', onTap: _busy ? () {} : _check),
          TkHeadButton(icon: 'b-share', label: 'Share as a spreadsheet', onTap: () => shareCsv(context, _auth, '$schoolApi/debtors?$query', 'debtors.csv')),
        ],
      ),
      hero: r == null && _error != null
          ? null
          : TkMoneyTop(
              label: r == null ? 'Owed' : '$n ${n == 1 ? 'student owes' : 'students owe'}',
              end: overdue > 0 ? '${naira(overdue)} overdue' : '',
              kobo: r == null ? null : kobo(r['balance_kobo']),
              sub: r == null || _auth.mayReveal ? '' : 'names hidden',
              children: [
                if (r != null) ...[
                  const SizedBox(height: 18),
                  AgeColumns(
                    totals: totals,
                    on: _bucket,
                    onPick: (b) {
                      setState(() {
                        _bucket = _bucket == b ? null : b;
                        _chosen.clear();
                      });
                      _load();
                    },
                  ),
                ],
              ],
            ),
      foot: manage && chosen.isNotEmpty
          ? TkChosenFoot(
              words: '${chosen.length} ${chosen.length == 1 ? 'student' : 'students'} chosen',
              line: 'Reminder ${rungFor(days)}, ${rungName(rungFor(days)).toLowerCase()}',
              cta: TkCta(label: 'Send', semantics: 'Send a reminder', onTap: () => _remind(chosen, rungFor(days))),
            )
          : null,
      children: [
        TkWide(
          child: TkChips<String>(
            label: 'Show',
            opens: const {pick},
            chips: [
              if (classes.isNotEmpty || classesFailed || _level.isNotEmpty) (pick, className),
              ('', 'Everyone'),
              ('promise', 'With a promise'),
              ('missed', 'Missed or part paid'),
              ('plan', 'On a plan'),
              ('arrears', 'Behind on a plan'),
              ('none', 'Nothing yet'),
            ],
            on: _has,
            onPick: (v) {
              if (v == pick) {
                _pickClass();
                return;
              }
              setState(() {
                _has = v;
                _chosen.clear();
              });
              _load();
            },
          ),
        ),
        if (_error != null) TkErrorBox(_error!),
        if (_asking.isNotEmpty)
          TkSection(
            title: 'Asking for a payment plan',
            inset: 56,
            children: [
              for (final p in _asking)
                TkListRow(
                  title: nameOr(p),
                  titleLines: 2,
                  sub: '${str(p['class'])} · asked ${dayWords(str(p['created_at']))} · owes ${naira(kobo(p['owed_kobo']))}',
                  subLines: 3,
                  icon: 'b-plan',
                  onTap: () => _plan(p),
                ),
            ],
          ),
        if (r == null && _error == null) const TkLoading(rows: 4, label: 'Loading who owes…'),
        if (r != null)
          TkSection(
            title: _asking.isEmpty ? null : 'Who owes',
            inset: 66,
            empty: 'Nobody here owes anything.',
            children: [
              for (final d in debtors)
                _DebtorRow(
                  d: d,
                  chase: _chaseLine(d),
                  chosen: _chosen.contains(str(d['student_id'])),
                  onChoose: manage
                      ? () => setState(() {
                          final id = str(d['student_id']);
                          if (!_chosen.remove(id) && _chosen.length < 50) _chosen.add(id);
                        })
                      : null,
                  onTap: () => pushSchool<void>(context, StudentPage(auth: _auth, id: str(d['student_id']))).then((_) => _load()),
                ),
            ],
          ),
      ],
    );
  }

  String _chaseLine(Map<String, dynamic> d) {
    final last = mapOf(d['last_reminder']);
    final p = mapOf(d['promise']);
    final plan = mapOf(d['plan']);
    return [
      if (last != null) 'Reminder ${kobo(last['rung'])} · ${dayWords(str(last['at']), weekday: false)}${last['nobody'] == true ? ' (nobody reached)' : ''}',
      if (p != null) d['promise_missed'] == true ? '${last == null ? 'M' : 'm'}issed a promise' : str(p['status']) == 'part_paid' ? '${last == null ? 'P' : 'p'}aid part of a promise' : '${last == null ? 'P' : 'p'}romised by ${dayWords(str(p['promised_on']))}',
      if (plan != null) str(plan['state']) == 'arrears' ? '${last == null && p == null ? 'P' : 'p'}lan behind' : str(plan['state']) == 'settled' ? '${last == null && p == null ? 'P' : 'p'}lan paid up, more is owed' : '${last == null && p == null ? 'O' : 'o'}n a plan',
    ].join(' · ');
  }
}

/// One who owes: their name and what they owe on one line, how late and how
/// they were chased under them the row's whole width, and a round tick.
class _DebtorRow extends StatelessWidget {
  const _DebtorRow({required this.d, required this.chase, required this.chosen, this.onChoose, required this.onTap});
  final Map<String, dynamic> d;
  final String chase;
  final bool chosen;
  final VoidCallback? onChoose;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final small = tkText(size: 14, lineHeight: 1.4, color: t.muted);
    final days = kobo(d['days_past_due']);
    return Padding(
      padding: const EdgeInsets.fromLTRB(4, 14, 4, 14),
      child: Row(
        children: [
          Expanded(
            child: Semantics(
              button: true,
              label: '${nameOr(d)}, ${naira(kobo(d['balance_kobo']))}${chosen ? ', chosen' : ''}',
              onTap: onTap,
              child: MergeSemantics(
                child: TkPress(
                  onTap: onTap,
                  scale: 0.985,
                  child: Row(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      ExcludeSemantics(
                        child: TkFace(tkInitials(nameOr(d)), size: 46, name: nameOr(d)),
                      ),
                      const SizedBox(width: 16),
                      Expanded(
                        child: Column(
                          crossAxisAlignment: CrossAxisAlignment.stretch,
                          children: [
                            // A long name or amount, or large text: one under the other.
                            Wrap(
                              alignment: WrapAlignment.spaceBetween,
                              spacing: 10,
                              children: [
                                Text(nameOr(d), style: tkText(size: 16.5, weight: 500, lineHeight: 1.3, color: t.text)),
                                FittedBox(fit: BoxFit.scaleDown, alignment: Alignment.centerLeft, child: Text(naira(kobo(d['balance_kobo'])), maxLines: 1, style: tkOpenAmount(color: t.text))),
                              ],
                            ),
                            Text.rich(
                              TextSpan(
                                text: '${str(d['class'])} · ',
                                children: [TextSpan(text: lateWords(days, dueOn: str(d['due_on'])), style: days > 14 ? tkStandOut(lateInk(context, days)) : null)],
                              ),
                              style: small,
                            ),
                            if (chase.isNotEmpty) Text(chase, style: small),
                          ],
                        ),
                      ),
                    ],
                  ),
                ),
              ),
            ),
          ),
          if (onChoose != null)
            Semantics(
              checked: chosen,
              label: 'Choose ${nameOr(d)}',
              onTap: onChoose,
              excludeSemantics: true,
              child: GestureDetector(
                behavior: HitTestBehavior.opaque,
                onTap: onChoose,
                // A round tick at the row's end, as WhatsApp's (never a box).
                child: SizedBox(width: 48, height: 48, child: Align(alignment: Alignment.centerRight, child: TkRoundTick(chosen))),
              ),
            ),
        ],
      ),
    );
  }
}

String familiesWords(int n) => '$n ${n == 1 ? 'family' : 'families'}';

/// Whether a plan covers what is owed, for who approves it.
String planCovers(int owed, int plan) => plan < owed
    ? 'This plan is for ${naira(plan)}, and ${naira(owed)} is owed now: the other ${naira(owed - plan)} is outside it. Once the plan is paid up, reminders start again for what is left.'
    : (plan == owed ? 'It covers all that is owed now, ${naira(owed)}.' : 'It is for ${naira(plan)}; ${naira(owed)} is owed now.');

// --- A reminder ---

class RemindSheet extends StatefulWidget {
  const RemindSheet({super.key, required this.auth, required this.students, required this.balances, this.rung = 1});
  final Auth auth;
  final List<Map<String, dynamic>> students;
  final List<int> balances;
  final int rung;

  @override
  State<RemindSheet> createState() => _RemindSheetState();
}

class _RemindSheetState extends State<RemindSheet> with TkSending {
  late int _rung = widget.rung;
  final _key = uuid4();

  /// What sending it would do now: how many families, the words, who is
  /// left out and why.
  Map<String, dynamic>? _look;

  List<String> get _ids => [for (final s in widget.students) str(s['student_id']).isEmpty ? str(s['id']) : str(s['student_id'])];

  @override
  void initState() {
    super.initState();
    _preview();
  }

  Future<void> _preview() async {
    final rung = _rung;
    setState(() => (_look = null, error = null));
    try {
      final r = mapOf(await widget.auth.transport.send('POST', '$schoolApi/reminders/preview', query: {if (widget.auth.mayReveal) 'reveal': 'true'}, body: {'students': _ids, 'rung': rung}));
      if (mounted && rung == _rung) setState(() => _look = r);
    } on Object catch (e) {
      if (mounted && rung == _rung) setState(() => error = errorWords(e));
    }
  }

  Future<void> _send() => sending(() async {
    final r = mapOf(await widget.auth.transport.send(
      'POST',
      '$schoolApi/reminders',
      body: {
        'students': _ids,
        'rung': _rung,
      },
      headers: {'Idempotency-Key': '$_key-$_rung'},
    ));
    final skipped = kobo(r?['skipped']);
    final nobody = kobo(r?['unreached']);
    return [
      'Sent to ${familiesWords(kobo(r?['families']))}',
      if (nobody > 0) 'nobody could be reached for ${familiesWords(nobody)}',
      if (skipped > 0) '$skipped ${skipped == 1 ? 'student' : 'students'} left out',
    ].join('; ');
  });

  @override
  Widget build(BuildContext context) {
    final n = widget.students.length;
    final r = rungs.firstWhere((x) => x.n == _rung);
    final look = _look;
    final families = kobo(look?['families']);
    final nobody = kobo(look?['unreached']);
    final skipped = maps(look?['skipped']);
    final out = {for (final s in skipped) str(s['student_id'])};
    final words = str(look?['text']);
    final ids = _ids;
    return TkFormSheet(
      fit: true,
      title: 'Send a reminder',
      crumb: n == 1 ? '${nameOr(widget.students.single)} · ${str(widget.students.single['class'])}' : '$n students',
      wrong: error,
      action: busy ? 'Sending…' : (look == null ? (error == null ? 'Checking who gets it…' : 'Check again') : (families == 0 ? 'Nobody to send to' : 'Send to ${familiesWords(families)}')),
      actionIcon: families > 0 ? 'b-send' : null,
      onAction: busy ? null : (look == null ? (error == null ? null : _preview) : (families == 0 ? null : _send)),
      secondUnder: true,
      second: 'Cancel',
      onSecond: () => Navigator.of(context).pop(),
      children: [
        tkOnLine(TkChoiceChips<int>(label: 'Which reminder', chips: [for (final x in rungs) (x.n, '${x.n} ${x.name}')], on: _rung, onPick: (v) {
          setState(() => _rung = v);
          _preview();
        })),
        TkSheetWords(r.says),
        if (words.isNotEmpty) TkSheetWords('“$words”', loud: true),
        if (families > 0) const TkSheetWords('Each guardian who can be reached gets it once, on WhatsApp or Telegram if they use it with the school, else by SMS. It cannot be taken back.'),
        if (nobody > 0) TkSheetWords('${familiesWords(nobody)} cannot be reached: check the guardians’ phones.'),
        const TkOpenLine(dashed: true),
        if (skipped.isNotEmpty)
          TkSection(
            title: 'Left out',
            inset: 12,
            children: [for (final s in skipped) TkListRow(leading: const SizedBox.shrink(), title: nameOr(s), titleLines: 2, sub: str(s['reason']), subLines: 3)],
          ),
        TkFactLines([
          for (var i = 0; i < n; i++)
            if (!out.contains(ids[i])) (words: [nameOr(widget.students[i]), str(widget.students[i]['class'])].where((x) => x.isNotEmpty).join(' · '), note: '', end: naira(widget.balances[i])),
        ]),
      ],
    );
  }
}

// --- A promise to pay ---

class PromiseSheet extends StatefulWidget {
  const PromiseSheet({super.key, required this.auth, required this.student, required this.balance, this.now});
  final Auth auth;
  final Map<String, dynamic> student;
  final int balance;
  final DateTime Function()? now;

  @override
  State<PromiseSheet> createState() => _PromiseSheetState();
}

class _PromiseSheetState extends State<PromiseSheet> with TkSending {
  final _note = TextEditingController();
  late DateTime _day = _days.first;

  DateTime get _today {
    final n = (widget.now ?? DateTime.now)();
    return DateTime(n.year, n.month, n.day);
  }

  /// The next five school days.
  List<DateTime> get _days {
    final out = <DateTime>[];
    var d = _today.add(const Duration(days: 1));
    while (out.length < 5) {
      if (d.weekday <= 5) out.add(d);
      d = d.add(const Duration(days: 1));
    }
    return out;
  }

  @override
  void dispose() {
    _note.dispose();
    super.dispose();
  }

  Future<void> _save() => sending(() async {
    final day = dayKey(_day);
    await widget.auth.transport.send('POST', '$schoolApi/students/${str(widget.student['id'])}/promise', body: {
      'date': day,
      if (_note.text.trim().isNotEmpty) 'note': _note.text.trim(),
    });
    return 'Promise recorded for ${dayWords(day)}';
  });

  Future<void> _pick() async {
    final d = await showDatePicker(context: context, initialDate: _day, firstDate: _today, lastDate: _today.add(const Duration(days: 365)));
    if (d != null) setState(() => _day = d);
  }

  @override
  Widget build(BuildContext context) {
    final days = _days;
    final other = !days.any((d) => dayKey(d) == dayKey(_day));
    return TkFormSheet(
      fit: true,
      title: 'A promise to pay',
      crumb: '${nameOr(widget.student)} · ${str(widget.student['class'])}',
      wrong: error,
      action: busy ? 'Recording…' : 'Record the promise',
      onAction: busy ? null : _save,
      secondUnder: true,
      second: 'Cancel',
      onSecond: () => Navigator.of(context).pop(),
      children: [
        TkSheetWords('${naira(widget.balance)} is owed. If it is not all paid by the day, the promise is marked part paid or missed, and reminders carry on.'),
        TkFormGroup(
          children: [
            TkKitField(
              label: 'Promised to pay by',
              field: false,
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: [
                  TkDayBoxes(
                    label: 'Promised to pay by',
                    days: [for (final d in days) (key: dayKey(d), top: dayWords(dayKey(d)).split(' ').first, number: '${d.day}', said: dayWords(dayKey(d)))],
                    on: dayKey(_day),
                    onPick: (k) => setState(() => _day = days.firstWhere((d) => dayKey(d) == k)),
                  ),
                  // A day past these is said here, in the choice that gave it.
                  TkWordsLine(
                    top: 14,
                    bottom: 2,
                    TkInWords(label: other ? 'By ${dayWords(dayKey(_day))}' : 'Another day', semantics: other ? 'By ${dayWords(dayKey(_day))}. Another day' : 'Another day', icon: 'b-calendar', worded: true, flush: true, size: 15.5, caret: other, onTap: _pick),
                  ),
                ],
              ),
            ),
            TkKitField(label: 'Note (optional)', child: TkTextBox(controller: _note, max: 300)),
          ],
        ),
      ],
    );
  }
}

// --- A payment plan asked for ---

class PlanSheet extends StatefulWidget {
  const PlanSheet({super.key, required this.auth, required this.plan});
  final Auth auth;
  final Map<String, dynamic> plan;

  @override
  State<PlanSheet> createState() => _PlanSheetState();
}

class _PlanSheetState extends State<PlanSheet> with TkSending {
  final _note = TextEditingController();

  @override
  void dispose() {
    _note.dispose();
    super.dispose();
  }

  /// How many parts the bursar approves: the family's own count unless
  /// changed (2, 3 or 4, as drawn).
  late int _parts = maps(widget.plan['instalments']).length;

  /// The parts as approved: the family's when the count is theirs; else
  /// the same total split evenly (what is left over on the last), on the
  /// family's days, two weeks apart past their last.
  List<Map<String, dynamic>> get _instalments {
    final asked = maps(widget.plan['instalments']);
    if (_parts == asked.length || asked.isEmpty) return asked;
    final total = asked.fold(0, (n, i) => n + kobo(i['amount_kobo']));
    final each = total ~/ _parts;
    final days = [for (final i in asked) DateTime.parse(str(i['due_on']))];
    DateTime dayOf(int k) {
      if (_parts < asked.length) return k == _parts - 1 ? days.last : days[k];
      return k < days.length ? days[k] : DateTime(days.last.year, days.last.month, days.last.day + 14 * (k - days.length + 1));
    }

    return [
      for (var k = 0; k < _parts; k++) {'amount_kobo': k == _parts - 1 ? total - each * (_parts - 1) : each, 'due_on': dayKey(dayOf(k))},
    ];
  }

  Future<void> _decide(String d) async {
    if (d == 'declined' && _note.text.trim().isEmpty) {
      setState(() => error = 'To decline, write the family why in the note.');
      return;
    }
    await sending(() async {
      await widget.auth.transport.send('POST', '$schoolApi/plans/${str(widget.plan['id'])}', body: {
        'decision': d,
        if (_note.text.trim().isNotEmpty) 'note': _note.text.trim(),
        if (d == 'approved' && _parts != maps(widget.plan['instalments']).length) 'instalments': _instalments,
      });
      return d == 'approved' ? 'Plan approved; the family is told' : 'Plan declined; the family is told';
    });
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final p = widget.plan;
    final asked = maps(p['instalments']).length;
    final message = str(p['message']);
    return TkFormSheet(
      fit: true,
      title: 'A payment plan asked for',
      crumb: [nameOr(p), str(p['class'])].where((x) => x.isNotEmpty).join(' · '),
      wrong: error,
      action: busy ? 'Saving…' : 'Approve the plan',
      onAction: busy ? null : () => _decide('approved'),
      secondUnder: true,
      secondDanger: true,
      second: 'Decline',
      onSecond: busy ? null : () => _decide('declined'),
      children: [
        tkOnLine(
          Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              if (message.isNotEmpty) Text('“$message”', style: tkOpenType(message, size: 19, lineHeight: 1.4, color: t.text)),
              if (message.isNotEmpty) const SizedBox(height: 6),
              Text('From the family page · $asked ${asked == 1 ? 'instalment' : 'instalments'} · ${nearDayWords(str(p['created_at']))} ${lagosClock(str(p['created_at']))}', style: tkText(size: 14, lineHeight: 1.4, color: t.muted)),
            ],
          ),
        ),
        // The parts the bursar approves, 2, 3 or 4, then each by its day.
        TkFormGroup(
          children: [
            TkKitField(
              label: 'In how many parts',
              field: false,
              child: TkChoiceChips<int>(label: 'In how many parts', chips: [for (final n in {2, 3, 4, asked}.toList()..sort()) (n, '$n')], on: _parts, onPick: (v) => setState(() => _parts = v)),
            ),
          ],
        ),
        TkRail(ahead: true, steps: [for (final i in _instalments) (title: 'by ${dayWords(str(i['due_on']))}', line: '', amount: naira(kobo(i['amount_kobo'])))]),
        if (p['owed_kobo'] != null) TkSheetWords(planCovers(kobo(p['owed_kobo']), _instalments.fold(0, (n, i) => n + kobo(i['amount_kobo'])))),
        TkFormGroup(children: [TkKitField(label: 'Note to the family (needed to decline)', child: TkTextBox(controller: _note, max: 300))]),
      ],
    );
  }
}
