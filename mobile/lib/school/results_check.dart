// Checking and publishing on the phone (docs/spec/school-results.md 7, 8,
// 10; step R9): comments, attendance and ratings, one student at a time or
// the class's; the head's comments; approving (and what publishing will
// do), sending back; a score changed before publishing; a correction asked
// for after it, decided by a second person; the families held or not
// reached.

import 'dart:async' show Timer, unawaited;
import 'dart:convert' show base64Encode;

import 'package:flutter/widgets.dart';

import '../api/transport.dart' show ApiError;
import '../app/auth.dart';
import '../chat/approve.dart' show TkTextBox;
import '../chat/groups.dart' show askSure, pickOneOf;
import '../chat/words.dart' show CardTone, naira;
import '../kit/boxes.dart' show TkBoxes;
import '../kit/forms.dart' show errorWords;
import '../kit/kit.dart';
import '../kit/list.dart' show TkLoading, TkSearchBox;
import '../kit/forms.dart' show TkStepper;
import '../kit/mobile.dart';
import '../kit/open.dart';
import '../kit/open_money.dart';
import '../kit/open_school.dart';
import '../kit/open_stock.dart';
import '../kit/page.dart';
import '../kit/sheet.dart' show TkCta, TkKitField, TkPickBox;
import '../theme/theme.dart';
import 'results_parts.dart';
import 'results_sheets.dart' show PickedSheet, pickWhichSheet, problemRows, takeSheet;
import 'results_words.dart';
import 'school_chasing.dart' show RemindSheet;
import 'school_clearance.dart' show OverrideSheet;
import 'school_tab.dart' show pushSchool, said, schoolSheet;
import 'school_words.dart';
import 'students_page.dart' show StudentPage;

// --- One student's comments, attendance and ratings ---

/// Pops '' when saved, the next student's id for Save and next, null when put away.
class RecordSheet extends StatefulWidget {
  const RecordSheet({super.key, required this.auth, required this.x});
  final Auth auth;

  /// The student's term (GET …/students/{id}).
  final Map<String, dynamic> x;

  @override
  State<RecordSheet> createState() => _RecordSheetState();
}

class _RecordSheetState extends State<RecordSheet> with TkSending {
  late final Map<String, dynamic> _rec = mapOf(widget.x['record']) ?? const {};

  /// Days present; null: not known, and left blank.
  late int? _days = _rec['days_present'] == null ? null : kobo(_rec['days_present']);
  late final _open = TextEditingController(text: _rec['days_open'] == null ? '' : '${kobo(_rec['days_open'])}');
  late final _comment = TextEditingController(text: str(_rec['comment']));
  late final Map<String, int> _ratings = {for (final g in maps(_rec['ratings'])) str(g['name']): kobo(g['value'])};

  @override
  void initState() {
    super.initState();
    for (final c in [_open, _comment]) {
      c.addListener(() => setState(() {}));
    }
  }

  @override
  void dispose() {
    _open.dispose();
    _comment.dispose();
    super.dispose();
  }

  /// The days the school opened: the class's once set (changed on the
  /// class's list, for everyone); typed here only while there is none, as
  /// the web does, and then this student's own.
  bool get _hasOpen => _rec['days_open'] != null;

  int? get _openDays {
    if (_hasOpen) return kobo(_rec['days_open']);
    final v = _open.text.trim();
    final n = RegExp(r'^\d{1,3}$').hasMatch(v) ? int.parse(v) : null;
    return n == null || n < 1 || n > 366 ? null : n;
  }

  bool get _openTyped => !_hasOpen && _open.text.trim().isNotEmpty;

  String get _problem {
    final open = _openDays;
    return _days != null && open != null && _days! > open ? 'Only $open days open' : '';
  }

  /// The next student's id for Save and next; '' when it only closes, or
  /// was put away while it saved: the next one is not opened then.
  Future<void> _save(bool next) => sending(() async {
    final x = widget.x;
    final r = mapOf(x['result']) ?? const {};
    await widget.auth.transport.send(
      'PUT',
      '$resultsApi/terms/${Uri.encodeComponent(str(mapOf(x['term'])?['id']))}/students/${Uri.encodeComponent(str(r['student_id']))}',
      body: {
        'days_present': _days,
        'comment': _comment.text.trim(),
        'ratings': {
          for (final e in _ratings.entries)
            if (e.value > 0) e.key: e.value,
        },
        if (_openTyped && _openDays != null) 'days_open': _openDays,
      },
    );
    final here = mounted && (ModalRoute.of(context)?.isActive ?? true);
    return next && here ? str(mapOf(x['next'])?['id']) : '';
  }, done: '${str(mapOf(widget.x['result'])?['name'])}’s record saved');

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final x = widget.x;
    final r = mapOf(x['result']) ?? const {};
    final traits = strs(x['traits']);
    final next = mapOf(x['next']);
    final open = _openDays;
    // Over the comment's 500 (words typed by voice go in whole): Save
    // waits until it is shortened, as for typed words.
    final bad = _problem.isNotEmpty || (_openTyped && _openDays == null) || _comment.text.runes.length > 500;
    return TkFormSheet(
      fit: true,
      title: str(r['name']),
      crumb: str(x['class']),
      wrong: error,
      action: busy ? 'Saving…' : (next == null ? 'Save' : 'Save, and next: ${str(next['name']).split(' ').first}'),
      onAction: busy || bad ? null : () => _save(next != null),
      secondUnder: true,
      second: next == null ? 'Cancel' : 'Save and close',
      onSecond: next == null ? () => Navigator.of(context).pop() : (busy || bad ? null : () => _save(false)),
      children: [
        if (!_hasOpen)
          TkFormGroup(
            children: [
              TkKitField(
                label: 'Days the school opened this term',
                hint: 'Not set for the class yet: set it for everyone on the class’s list.',
                error: _openTyped && _openDays == null ? 'A whole number from 1 to 366' : null,
                child: TkTextBox(controller: _open, digits: 3),
              ),
            ],
          ),
        Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            const TkQuiet('Days present'),
            TkStepper(
              label: 'Days present',
              big: true,
              value: _days ?? 0,
              mayBlank: true,
              blank: _days == null,
              max: open ?? 366,
              onChanged: (v) => setState(() => _days = v),
              onCleared: (on) => setState(() => _days = on ? null : (_days ?? 0)),
              under: Text(
                _problem.isNotEmpty ? _problem : [if (open != null) 'of $open' else 'days', if (_days == null) 'not given yet'].join(' · '),
                style: tkText(size: 14.5, lineHeight: 1.4, color: _problem.isEmpty ? t.muted : t.danger),
              ),
            ),
          ],
        ),
        TkFormGroup(
          children: [
            TkKitField(
              label: 'Class teacher’s comment',
              count: '${_comment.text.runes.length} of 500',
              child: TkTextBox(controller: _comment, lines: 3, max: 500),
            ),
          ],
        ),
        for (final trait in traits) TkOneToFive(name: trait, value: _ratings[trait] ?? 0, words: ratingWords, onPick: (v) => setState(() => _ratings[trait] = v)),
      ],
    );
  }
}

// --- The class's comments, attendance and ratings ---

class RecordsPage extends StatelessWidget {
  const RecordsPage({super.key, required this.auth, required this.path});
  final Auth auth;

  /// The class's results path.
  final String path;

  // The open look (docs/spec/mobile-app-look.md, "The open look", "The school").
  @override
  Widget build(BuildContext context) => TkOpen(child: _RecordsPageOpen(this));
}

class _RecordsPageOpen extends StatefulWidget {
  const _RecordsPageOpen(this.page);
  final RecordsPage page;

  @override
  State<_RecordsPageOpen> createState() => _RecordsPageState();
}

class _RecordsPageState extends State<_RecordsPageOpen> {
  RecordsPage get _page => widget.page;
  Map<String, dynamic>? _x;
  String? _error;
  bool _editing = false;

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load() async {
    try {
      final x = mapOf(await _page.auth.transport.send('GET', '${_page.path}/records'));
      if (mounted) setState(() => (_x = x, _error = null));
    } on Object catch (e) {
      if (mounted) setState(() => _error = errorWords(e));
    }
  }

  Future<void> _edit(String id) async {
    // One at a time: a second tap while a student loads opens nothing more.
    if (_editing) return;
    _editing = true;
    try {
      await _through(id);
    } finally {
      _editing = false;
    }
  }

  Future<void> _through(String id) async {
    var student = id;
    while (mounted && student.isNotEmpty) {
      Map<String, dynamic>? x;
      try {
        x = mapOf(await _page.auth.transport.send('GET', '${_page.path}/students/${Uri.encodeComponent(student)}'));
      } on Object catch (e) {
        if (mounted) said(context, errorWords(e), error: true);
        break;
      }
      // What was saved before still shows: the list reloads below.
      if (!mounted || x == null) break;
      final next = await showTkOpenSheet<String>(context, (_) => RecordSheet(auth: _page.auth, x: x!));
      if (next == null) break;
      student = next;
    }
    await _load();
  }

  Future<void> _daysOpen(Map<String, dynamic> x) async {
    if (await schoolSheet(context, _DaysOpenSheet(auth: _page.auth, path: _page.path, cls: str(x['class']), was: x['days_open'] == null ? null : kobo(x['days_open'])))) await _load();
  }

  @override
  Widget build(BuildContext context) {
    final x = _x;
    final traits = strs(x?['traits']);
    final students = maps(x?['students']);
    final filled = mapOf(x?['filled']);
    final may = x?['may_edit'] == true && str(x?['state']) != 'approved' && str(x?['state']) != 'published';
    final first = students.where((s) => s['done'] != true).firstOrNull ?? students.firstOrNull;
    return TkPageScreen(
      title: 'Comments and attendance',
      backLabel: 'Back to the class',
      onRefresh: _load,
      description: 'Each student’s days present, the class teacher’s comment and ratings, for the report card. They can also come in as columns of the class sheet.',
      foot: may && first != null ? TkCta(label: students.every((s) => s['done'] == true) ? 'Go through again' : 'Fill in, one by one', onTap: () => _edit(str(first['student_id']))) : null,
      children: [
        if (_error != null) resultsError(_error!, _load),
        if (x == null && _error == null) const TkLoading(rows: 6, label: 'Loading the class…'),
        if (x != null) ...[
          Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              () {
                final n = kobo(filled?['students']);
                final done = kobo(filled?['done']);
                return TkPageFigure(
                  semanticsLabel: filledLine(filled),
                  label: str(x['class']),
                  end: str(x['class_teacher']).isEmpty ? '' : 'class teacher ${str(x['class_teacher'])}',
                  figure: '$done',
                  after: 'of $n done',
                  line: ['Comments ${kobo(filled?['comments'])}', if (traits.isNotEmpty) 'ratings ${kobo(filled?['ratings'])}', 'days ${kobo(filled?['days'])}'].join(' · '),
                  level: n == 0 ? 0 : done / n,
                  levelSaid: 'Done of all',
                );
              }(),
              const SizedBox(height: 8),
              TkListRow(
                title: 'Days the school opened',
                titleLines: 2,
                sub: x['days_open'] == null ? 'Not set yet: each card says days present only' : 'The same on every student’s card',
                subLines: 3,
                icon: 'b-calendar',
                amount: x['days_open'] == null ? '–' : '${kobo(x['days_open'])}',
                trailing: may ? TkInWords(label: x['days_open'] == null ? 'Set' : 'Change', semantics: 'Change the days the school opened', size: 15, onTap: () => _daysOpen(x)) : null,
                alsoTaps: may ? () => _daysOpen(x) : null,
              ),
            ],
          ),
          TkSection(
            title: 'Students',
            count: students.length,
            children: [
              for (final s in students)
                TkListRow(
                  title: str(s['name']),
                  letters: str(s['name']),
                  sub: [str(s['comment']).isEmpty ? 'No comment' : '“${str(s['comment'])}”', if (s['days_present'] != null) '${kobo(s['days_present'])} days'].join(' · '),
                  subLines: 3,
                  status: s['done'] == true ? 'Done' : 'To fill in',
                  statusTone: s['done'] == true ? CardTone.plain : CardTone.warn,
                  onTap: may ? () => _edit(str(s['student_id'])) : null,
                ),
            ],
          ),
        ],
      ],
    );
  }
}

/// The days the school opened, for the whole class (PUT …/records {days_open}).
class _DaysOpenSheet extends StatefulWidget {
  const _DaysOpenSheet({required this.auth, required this.path, required this.cls, required this.was});
  final Auth auth;
  final String path;
  final String cls;
  final int? was;

  @override
  State<_DaysOpenSheet> createState() => _DaysOpenSheetState();
}

class _DaysOpenSheetState extends State<_DaysOpenSheet> with TkSending {
  late int? _days = widget.was;

  Future<void> _save(int n) => sending(() async {
    await widget.auth.transport.send('PUT', '${widget.path}/records', body: {'days_open': n, 'students': const []});
    return 'Days open saved for ${widget.cls}';
  });

  @override
  Widget build(BuildContext context) {
    final n = _days;
    final ok = n != null && n > 0 && n != widget.was;
    return TkFormSheet(
      fit: true,
      title: 'Days the school opened',
      crumb: widget.cls,
      wrong: error,
      action: busy ? 'Saving…' : 'Save',
      onAction: busy || !ok ? null : () => _save(n),
      secondUnder: true,
      second: 'Cancel',
      onSecond: () => Navigator.of(context).pop(),
      children: [
        TkStepper(
          label: 'Days open this term',
          big: true,
          value: n ?? 0,
          mayBlank: true,
          blank: n == null,
          max: 366,
          onChanged: (v) => setState(() => _days = v),
          onCleared: (on) => setState(() => _days = on ? null : (_days ?? 0)),
          under: Text(n == null ? 'days, not set yet' : 'days this term', style: tkText(size: 14.5, lineHeight: 1.4, color: TkTheme.tokens(context).muted)),
        ),
        const TkQuiet('The same on every student’s card. Days present cannot be more.'),
      ],
    );
  }
}

// --- The head's comments ---

class HeadCommentsPage extends StatelessWidget {
  const HeadCommentsPage({super.key, required this.auth, required this.path});
  final Auth auth;
  final String path;

  // The open look (docs/spec/mobile-app-look.md, "The open look", "The school").
  @override
  Widget build(BuildContext context) => TkOpen(child: _HeadCommentsPageOpen(this));
}

class _HeadCommentsPageOpen extends StatefulWidget {
  const _HeadCommentsPageOpen(this.page);
  final HeadCommentsPage page;

  @override
  State<_HeadCommentsPageOpen> createState() => _HeadCommentsPageState();
}

class _HeadCommentsPageState extends State<_HeadCommentsPageOpen> {
  HeadCommentsPage get _page => widget.page;
  Map<String, dynamic>? _x;
  String? _error;
  final _drafts = <String, TextEditingController>{};
  final _was = <String, String>{};
  final _find = TextEditingController();
  bool _busy = false;

  /// The one student whose box is open (docs/spec/voice.md §31 item 5):
  /// the others are rows. Null: none open.
  String? _open;

  /// Whether the open box was opened to type in (Next, or a row tapped):
  /// focused as it is drawn, ready to type or say the next one. The
  /// microphone never starts by itself.
  bool _ready = false;
  bool _opened = false;
  final _openBox = GlobalKey();

  @override
  void initState() {
    super.initState();
    _load();
  }

  @override
  void dispose() {
    for (final c in _drafts.values) {
      c.dispose();
    }
    _find.dispose();
    super.dispose();
  }

  Future<void> _load() async {
    try {
      final x = mapOf(await _page.auth.transport.send('GET', '${_page.path}/records'));
      if (!mounted) return;
      final all = maps(x?['students']);
      for (final s in all) {
        final id = str(s['student_id']);
        // A blank stays blank: the template fills it when the class is
        // approved, and shows as the field's hint until then. Typing over
        // it makes the comment the head's own.
        final text = str(s['head_comment']);
        _was[id] = text;
        (_drafts[id] ??= TextEditingController()..addListener(() => setState(() {}))).text = text;
      }
      if (!_opened) {
        // First: the first student with no comment typed yet.
        _opened = true;
        _open = all.where((s) => str(s['head_comment']).trim().isEmpty).map((s) => str(s['student_id'])).firstOrNull;
      } else if (_open != null && !all.any((s) => str(s['student_id']) == _open)) {
        _open = null;
      }
      setState(() => (_x = x, _error = null));
    } on Object catch (e) {
      if (mounted) setState(() => _error = errorWords(e));
    }
  }

  List<String> get _changed => [
    for (final e in _drafts.entries)
      if (e.value.text.trim() != (_was[e.key] ?? '').trim()) e.key,
  ];

  /// Opens a student's box (null closes it), focused to type in, and in
  /// view. A box listening or writing is finished first (Next, a row
  /// tapped): its words go in its student's comment, never thrown away.
  Future<void> _show(String? id) async {
    final boxes = TkBoxes.of(context);
    if (boxes.busy) await boxes.settle();
    if (!mounted) return;
    setState(() => (_open = id, _ready = id != null));
    if (id == null) return;
    WidgetsBinding.instance.addPostFrameCallback((_) {
      final c = _openBox.currentContext;
      if (c != null && c.mounted) unawaited(Scrollable.ensureVisible(c, alignment: 0.2, duration: const Duration(milliseconds: 250), curve: Tk.easeOut));
    });
  }

  Future<void> _save() async {
    final ids = _changed;
    setState(() => _busy = true);
    try {
      await _page.auth.transport.send(
        'PUT',
        '${_page.path}/head-comments',
        body: {
          'students': [
            for (final id in ids) {'student_id': id, 'comment': _drafts[id]!.text.trim()},
          ],
        },
      );
      if (!mounted) return;
      said(context, 'Saved ${count(ids.length, 'comment')}');
      Navigator.of(context).pop(true);
    } on Object catch (e) {
      if (mounted) {
        said(context, errorWords(e), error: true);
        setState(() => _busy = false);
      }
    }
  }

  /// One student as a row: their comment, or where a blank one comes from.
  Widget _row(Map<String, dynamic> s, bool may) {
    final id = str(s['student_id']);
    final typed = _drafts[id]!.text.trim();
    final template = str(s['head_template']);
    return TkListRow(
      title: str(s['name']),
      letters: str(s['name']),
      sub: typed.isNotEmpty ? '“$typed”' : (template.isNotEmpty ? 'From the template: “$template”' : 'No comment yet'),
      // The comment written is the line itself.
      subLines: 3,
      amount: avg(s['average']),
      onTap: may ? () => unawaited(_show(id)) : null,
      semanticsLabel: may ? 'Open the head’s comment for ${str(s['name'])}' : null,
    );
  }

  /// The open student's box, with Use the template and Next under it.
  Widget _box(Map<String, dynamic> s, Map<String, dynamic>? next) {
    final id = str(s['student_id']);
    final c = _drafts[id]!;
    final template = str(s['head_template']);
    final first = str(next?['name']).split(' ').first;
    return Column(
      key: _openBox,
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        TkListRow(
          title: str(s['name']),
          letters: str(s['name']),
          // The class teacher's comment beside it, as the web.
          sub: str(s['comment']).isEmpty ? 'No class teacher’s comment yet' : 'Class teacher: “${str(s['comment'])}”',
          subLines: 6,
          amount: avg(s['average']),
        ),
        TkFormGroup(
          children: [
            TkKitField(
              label: 'Your comment',
              count: '${c.text.runes.length} of 500',
              child: TkTextBox(
                key: ValueKey('head-box-$id'),
                controller: c,
                lines: 2,
                max: 500,
                autofocus: _ready,
                hint: template.isEmpty ? null : template,
              ),
            ),
          ],
        ),
        tkOnLine(
          Wrap(
            alignment: WrapAlignment.spaceBetween,
            spacing: 20,
            children: [
              if (template.isNotEmpty)
                TkInWords(
                  label: 'Use the template',
                  semantics: 'Use the template for ${str(s['name'])}',
                  size: 15.5,
                  flush: true,
                  room: const EdgeInsets.symmetric(vertical: 14),
                  onTap: () async {
                    // Blank: the template fills it when the class is
                    // approved (a box listening finished first, then cleared).
                    final boxes = TkBoxes.of(context);
                    if (boxes.busy) await boxes.settle();
                    c.clear();
                    await _show(next == null ? null : str(next['student_id']));
                  },
                ),
              TkInWords(
                label: next == null ? 'Done' : 'Next: $first',
                semantics: next == null ? 'Done with the head’s comments' : 'Next: ${str(next['name'])}',
                size: 15.5,
                flush: true,
                room: const EdgeInsets.symmetric(vertical: 14),
                onTap: () => unawaited(_show(next == null ? null : str(next['student_id']))),
              ),
            ],
          ),
        ),
      ],
    );
  }

  Future<bool> _leave(int n) => askSure(context, title: 'Leave without saving?', icon: 'b-note', body: '${count(n, 'comment')} you typed ${n == 1 ? 'is' : 'are'} not saved yet, and will be lost.', ok: 'Leave without saving', cancel: 'Keep typing', danger: true);

  @override
  Widget build(BuildContext context) {
    final x = _x;
    final all = maps(x?['students']);
    final q = _find.text.trim().toLowerCase();
    // The search hides rows, never a draft: what was typed stays to save.
    final students = q.isEmpty ? all : all.where((s) => str(s['name']).toLowerCase().contains(q) || str(s['admission_number']).toLowerCase().contains(q)).toList();
    final may = x?['may_head'] == true && str(x?['state']) != 'approved' && str(x?['state']) != 'published';
    final n = _changed.length;
    // A comment over its 500 (typed by voice, in whole): Save waits.
    final over = _drafts.values.any((c) => c.text.runes.length > 500);
    return PopScope(
      // What was typed is asked about before it is left (as the web does).
      canPop: n == 0,
      onPopInvokedWithResult: (did, _) async {
        if (did || _busy || !await _leave(n) || !context.mounted) return;
        Navigator.of(context).pop();
      },
      child: TkPageScreen(
        title: 'Head’s comments',
        backLabel: 'Back to the class',
        description: 'The head’s comment on each report card, one student at a time: say it or type it, then Next. A blank one takes the set-up’s comment for the student’s average when you approve (shown in grey); typing over it makes it yours.',
        foot: may ? TkCta(label: _busy ? 'Saving…' : (n == 0 ? 'Save' : 'Save ${count(n, 'change')}'), onTap: _busy || n == 0 || over ? null : _save) : null,
        children: [
          if (_error != null) resultsError(_error!, _load),
          if (x == null && _error == null) const TkLoading(rows: 6, label: 'Loading the class…'),
          if (x != null)
            TkPageFigure(
              label: str(x['class']),
              figure: '${all.where((s) => _drafts[str(s['student_id'])]!.text.trim().isNotEmpty).length}',
              after: 'of ${all.length} written',
              line: may && all.any((s) => _drafts[str(s['student_id'])]!.text.trim().isEmpty) ? 'The rest come from your templates when you approve' : '',
            ),
          if (x != null && all.length > 8) TkSearchBox(controller: _find, hint: 'Find a student, by name or admission number', margin: EdgeInsets.zero, onChanged: (_) => setState(() {})),
          if (x != null && students.isEmpty) TkSection(empty: 'No student here by that name or number.', children: const []),
          if (x != null && students.isNotEmpty)
            TkSection(
              children: [
                for (var i = 0; i < students.length; i++)
                  if (may && str(students[i]['student_id']) == _open)
                    _box(students[i], i + 1 < students.length ? students[i + 1] : null)
                  else
                    _row(students[i], may),
              ],
            ),
        ],
      ),
    );
  }
}

// --- A score changed before publishing ---

class ScoreSheet extends StatefulWidget {
  const ScoreSheet({super.key, required this.auth, required this.x});
  final Auth auth;
  final Map<String, dynamic> x;

  @override
  State<ScoreSheet> createState() => _ScoreSheetState();
}

class _ScoreSheetState extends State<ScoreSheet> with TkSending {
  late final List<Map<String, dynamic>> _assessments = maps(widget.x['assessments']);
  late final List<Map<String, dynamic>> _subjects = maps(mapOf(widget.x['result'])?['subjects']).where((s) => strs(widget.x['score_subjects']).contains(str(s['subject_id']))).toList();
  late String _sid = str(_subjects.firstOrNull?['subject_id']);
  late ScoreEdits _edits = _editsFor(_sid);

  ScoreEdits _editsFor(String sid) {
    final s = _subjects.where((s) => str(s['subject_id']) == sid).firstOrNull;
    return ScoreEdits(_assessments, (s?['scores'] as List?) ?? const [], examWaiting: s?['exam_waiting'] == true)..addListener(_typed);
  }

  void _typed() => setState(() {});

  @override
  void dispose() {
    _edits.dispose();
    super.dispose();
  }

  Future<void> _save() => sending(() async {
    final r = mapOf(widget.x['result']) ?? const {};
    await widget.auth.transport.send(
      'PUT',
      '$resultsApi/terms/${Uri.encodeComponent(str(mapOf(widget.x['term'])?['id']))}/students/${Uri.encodeComponent(str(r['student_id']))}/scores',
      body: {'subject_id': _sid, 'scores': _edits.scores},
    );
    return 'Scores changed';
  });

  @override
  Widget build(BuildContext context) {
    final r = mapOf(widget.x['result']) ?? const {};
    final subject = _subjects.where((s) => str(s['subject_id']) == _sid).firstOrNull;
    return TkFormSheet(
      fit: true,
      title: 'Change a score',
      crumb: '${str(r['name'])} · ${str(widget.x['class'])}',
      wrong: error,
      action: busy ? 'Saving…' : (_edits.length > 1 ? 'Change the scores' : 'Change the score'),
      onAction: busy || !_edits.ok || !_edits.changed || subject == null ? null : _save,
      secondUnder: true,
      second: 'Cancel',
      onSecond: () => Navigator.of(context).pop(),
      children: [
        ScoreFields(
          edits: _edits,
          subject: str(subject?['name']),
          onSubject: _subjects.length < 2
              ? null
              : () async {
                  final id = await pickOneOf(context, open: true, title: 'Subject', value: _sid, choices: [for (final s in _subjects) (str(s['subject_id']), str(s['name']), scoresLine(s, _assessments))]);
                  if (id == null || id == _sid || !mounted) return;
                  _edits.dispose();
                  setState(() => (_sid = id, _edits = _editsFor(id)));
                },
        ),
        const TkQuiet('It is kept with your name on the class’s record.'),
      ],
    );
  }
}

/// The scores of one subject being put right: which assessments, and what
/// each should be. One to begin with; Another score adds the next.
class ScoreEdits extends ChangeNotifier {
  ScoreEdits(this.assessments, this.was, {this.examWaiting = false}) {
    // The last (the exam) first: the one most often put right.
    if (assessments.isNotEmpty) _add(assessments.length - 1);
  }
  final List<Map<String, dynamic>> assessments;
  final List<Object?> was;

  /// The exam's scores are still to come in for the class.
  final bool examWaiting;

  /// What a blank score of assessment [i] means.
  String blankWords(int i) => i != assessments.length - 1 ? 'Blank' : (examWaiting ? 'Not in yet' : 'Absent');
  final _rows = <({int which, TextEditingController to})>[];

  int get length => _rows.length;
  num _max(int i) => (assessments[i]['max'] as num?) ?? 100;
  num? wasOf(int i) => i < was.length ? was[i] as num? : null;
  bool _ok(int row) => scoreOf(_rows[row].to.text, _max(_rows[row].which)).ok;
  bool get ok => [for (var i = 0; i < _rows.length; i++) _ok(i)].every((x) => x);

  /// The whole subject's scores as they should be, one per assessment.
  List<num?> get scores {
    final out = [for (var i = 0; i < assessments.length; i++) wasOf(i)];
    for (final r in _rows) {
      out[r.which] = scoreOf(r.to.text, _max(r.which)).v;
    }
    return out;
  }

  bool get changed {
    final to = scores;
    return [for (var i = 0; i < to.length; i++) to[i] != wasOf(i)].any((x) => x);
  }

  /// Those no row is about yet.
  List<int> get left => [for (var i = 0; i < assessments.length; i++) if (!_rows.any((r) => r.which == i)) i];

  void _add(int which) => _rows.add((which: which, to: TextEditingController(text: wasOf(which) == null ? '' : num2(wasOf(which)))..addListener(notifyListeners)));

  void add() {
    if (left.isEmpty) return;
    _add(left.last);
    notifyListeners();
  }

  void drop(int row) {
    _rows.removeAt(row).to.dispose();
    notifyListeners();
  }

  void turn(int row, int which) {
    if (_rows[row].which == which) return;
    _rows[row].to.dispose();
    _rows[row] = (which: which, to: TextEditingController(text: wasOf(which) == null ? '' : num2(wasOf(which)))..addListener(notifyListeners));
    notifyListeners();
  }

  @override
  void dispose() {
    for (final r in _rows) {
      r.to.dispose();
    }
    super.dispose();
  }
}

/// [ScoreEdits] as fields: Subject and Which side by side, then Now beside
/// Should be; Another score under them.
class ScoreFields extends StatelessWidget {
  const ScoreFields({super.key, required this.edits, required this.subject, this.onSubject, this.head});
  final ScoreEdits edits;
  final String subject;
  final VoidCallback? onSubject;

  /// Over them, among the same fields (Student).
  final Widget? head;

  Widget _which(BuildContext context, int row) {
    final now = edits._rows[row].which;
    return TkKitField(
      label: 'Which',
      field: false,
      child: TkPickBox(
        label: 'Which',
        shown: str(edits.assessments[now]['name']),
        onTap: () async {
          final may = [for (var i = 0; i < edits.assessments.length; i++) if (i == now || edits.left.contains(i)) i];
          final id = await pickOneOf(context, open: true, title: 'Which', value: '$now', choices: [for (final i in may) ('$i', str(edits.assessments[i]['name']), 'out of ${num2(edits.assessments[i]['max'])}')]);
          if (id != null) edits.turn(row, int.parse(id));
        },
      ),
    );
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    return TkFormGroup(
      children: [
        ?head,
        for (final (i, x) in edits._rows.indexed) ...[
          if (i == 0)
            TkTwoFields(
              TkKitField(
                label: 'Subject',
                field: onSubject == null,
                child: onSubject == null
                    ? Container(constraints: const BoxConstraints(minHeight: 48), padding: const EdgeInsets.fromLTRB(0, 6, 0, 11), decoration: tkFieldLine(context), alignment: Alignment.centerLeft, child: Text(subject, style: tkText(size: 19, weight: 550, lineHeight: 1.4, color: t.text)))
                    : TkPickBox(label: 'Subject', shown: subject, onTap: onSubject!),
              ),
              _which(context, i),
              wide: 1.15,
            )
          else
            _which(context, i),
          TkTwoFields(
            MergeSemantics(
              child: TkKitField(
                label: 'Now',
                child: Container(
                  constraints: const BoxConstraints(minHeight: 48),
                  padding: const EdgeInsets.fromLTRB(0, 6, 0, 11),
                  decoration: tkFieldLine(context),
                  alignment: Alignment.centerLeft,
                  child: Text(edits.wasOf(x.which) == null ? edits.blankWords(x.which) : num2(edits.wasOf(x.which)), style: tkText(size: 24, weight: 700, lineHeight: 1.2, color: t.muted)),
                ),
              ),
            ),
            TkKitField(
              label: 'Should be',
              error: edits._ok(i) ? null : 'From 0 to ${num2(edits._max(x.which))}, or blank',
              child: TkTextBox(
                controller: x.to,
                decimal: true,
                figure: 24,
                hint: edits.blankWords(x.which),
                end: Text('of ${num2(edits._max(x.which))}', style: tkText(size: 16, color: t.muted)),
              ),
            ),
            wide: 1.15,
          ),
          if (i > 0) TkWordsLine(top: 0, bottom: 0, TkInWords(label: 'Leave ${str(edits.assessments[x.which]['name'])} as it is', size: 15, flush: true, room: const EdgeInsets.symmetric(vertical: 10), onTap: () => edits.drop(i))),
        ],
        if (edits.left.isNotEmpty) TkWordsLine(top: 0, bottom: 0, TkInWords(label: 'Another score', icon: 'b-plus', worded: true, size: 16, flush: true, room: const EdgeInsets.symmetric(vertical: 10), onTap: edits.add)),
      ],
    );
  }
}

// --- Approving, sending back ---

class ApproveSheet extends StatefulWidget {
  const ApproveSheet({super.key, required this.auth, required this.path, required this.c});
  final Auth auth;
  final String path;
  final Map<String, dynamic> c;

  @override
  State<ApproveSheet> createState() => _ApproveSheetState();
}

class _ApproveSheetState extends State<ApproveSheet> with TkSending {
  Future<void> _approve() => sending(() async {
    await widget.auth.transport.send('POST', '${widget.path}/approve', body: const {});
    return '${str(widget.c['class'])} approved';
  });

  @override
  Widget build(BuildContext context) {
    final c = widget.c;
    final r = mapOf(c['results']) ?? const <String, dynamic>{};
    final rec = mapOf(c['records']);
    final typed = kobo(rec?['head']);
    final missed = kobo(r['missed_exam']);
    final inn = kobo(c['in']), all = maps(c['subjects']).length;
    return TkFormSheet(
      fit: true,
      title: 'Approve ${str(c['class'])}?',
      wrong: error,
      action: busy ? 'Approving…' : 'Approve',
      onAction: busy ? null : _approve,
      secondUnder: true,
      second: 'Cancel',
      onSecond: () => Navigator.of(context).pop(),
      children: [
        TkFigureLine([
          (words: 'Students', figure: '${kobo(c['students'])}', line: missed == 0 ? 'no one missed an exam' : '$missed missed an exam'),
          (words: 'Average', figure: avg(r['average']), line: ''),
          (words: 'Subjects', figure: '$inn of $all', line: inn == all ? 'all in' : '${all - inn} not in'),
        ]),
        TkSection(
          inset: 56,
          children: [
            if (rec != null) TkListRow(title: 'Head’s comments', icon: 'b-note', sub: typed == kobo(rec['students']) ? 'All typed' : '$typed typed · the other ${kobo(rec['students']) - typed} from your templates, or blank', subLines: 3),
            for (final l in familiesPlan(mapOf(c['families_plan']), kobo(c['students']))) TkListRow(title: l.title, sub: l.sub, subLines: 3, icon: l.icon, amount: '${l.n}'),
            // The server works out who is told and who is held once the class is approved.
            if (c['families_plan'] == null) const TkListRow(title: 'Families told', sub: 'Who is told, held for fees or can’t be reached shows once it is approved', icon: 'b-send', subLines: 4),
          ],
        ),
        const TkQuiet('Sheets, scores and comments lock. You or another approver can send it back with a reason until it is published.'),
      ],
    );
  }
}

class SendBackSheet extends StatefulWidget {
  const SendBackSheet({super.key, required this.auth, required this.path, required this.cls});
  final Auth auth;
  final String path;
  final String cls;

  @override
  State<SendBackSheet> createState() => _SendBackSheetState();
}

class _SendBackSheetState extends State<SendBackSheet> with TkSending {
  late final _reason = TextEditingController()..addListener(() => setState(() {}));

  @override
  void dispose() {
    _reason.dispose();
    super.dispose();
  }

  Future<void> _send() => sending(() async {
    await widget.auth.transport.send('POST', '${widget.path}/reopen', body: {'reason': _reason.text.trim()});
    return '${widget.cls} sent back';
  });

  @override
  Widget build(BuildContext context) => TkFormSheet(
    fit: true,
    title: 'Send ${widget.cls} back?',
    wrong: error,
    action: busy ? 'Sending back…' : 'Send it back',
    onAction: busy || _reason.text.trim().isEmpty ? null : _send,
    secondUnder: true,
    second: 'Cancel',
    onSecond: () => Navigator.of(context).pop(),
    children: [
      const TkSheetWords('Sheets, scores and comments open again, so the teachers can change them. They and the class teacher see why.'),
      TkFormGroup(
        children: [TkKitField(label: 'Why', count: '${_reason.text.length} of 500', child: TkTextBox(controller: _reason, lines: 2, max: 500))],
      ),
    ],
  );
}

// --- Corrections ---

/// A correction waiting: what it changes, then Approve or Decline (a second person).
class DecideSheet extends StatefulWidget {
  const DecideSheet({super.key, required this.auth, required this.k});
  final Auth auth;
  final Map<String, dynamic> k;

  @override
  State<DecideSheet> createState() => _DecideSheetState();
}

class _DecideSheetState extends State<DecideSheet> with TkSending {
  late final _reason = TextEditingController()..addListener(() => setState(() {}));
  bool _declining = false;

  /// What approving it does, worked out by the server as the sheet opens:
  /// the new report cards and the families messaged.
  Map<String, dynamic>? _effect;
  String get _path => '$resultsApi/corrections/${Uri.encodeComponent(str(widget.k['id']))}';

  @override
  void initState() {
    super.initState();
    _check();
  }

  Future<void> _check() async {
    try {
      final r = mapOf(await widget.auth.transport.send('POST', _path, body: const {'decision': 'check', 'reason': ''}));
      if (mounted) setState(() => _effect = mapOf(r?['effect']));
    } on Object catch (e) {
      if (mounted) setState(() => error = errorWords(e));
    }
  }

  @override
  void dispose() {
    _reason.dispose();
    super.dispose();
  }

  Future<void> _decide(String decision) => sending(() async {
    final r = mapOf(await widget.auth.transport.send('POST', _path, body: {'decision': decision, 'reason': _reason.text.trim()}));
    return decision == 'approve' ? effectDone(mapOf(r?['effect'])) : 'Correction declined';
  });

  @override
  Widget build(BuildContext context) {
    final k = widget.k;
    final s = mapOf(k['summary']) ?? const {};
    final changes = maps(s['changes']);
    final records = maps(s['records']);
    // One score of one student: as it is and as it would be, large. A sheet's
    // title names no one, so its one change is a row that does.
    final one = str(k['kind']) != 'sheet' && changes.length == 1 && records.isEmpty && kobo(s['more']) == 0 ? changes.single : null;
    String stand(String when) => [
      str(one?['${when}_grade']),
      if (kobo(one?['${when}_position']) > 0) '${ordinal(kobo(one?['${when}_position']))}${one?['${when}_tied'] == true ? ' (tied)' : ''}',
    ].where((x) => x.isNotEmpty).join(' · ');
    return TkFormSheet(
      fit: true,
      title: correctionTitle(k),
      crumb: 'Asked by ${str(k['asked_by'])}, ${dayShort(str(k['asked_at']))}',
      wrong: error,
      action: busy ? 'Saving…' : (_declining ? 'Decline the correction' : 'Approve the correction'),
      onAction: busy || (_declining ? _reason.text.trim().isEmpty : _effect == null) ? null : () => _decide(_declining ? 'decline' : 'approve'),
      secondUnder: true,
      second: _declining ? 'Back' : 'Decline',
      secondDanger: !_declining,
      onSecond: () => setState(() => _declining = !_declining),
      children: [
        if (one != null) ...[
          TkNowAfter(now: one['was_total'] == null ? '–' : num2(one['was_total']), nowLine: stand('was'), after: one['now_total'] == null ? '–' : num2(one['now_total']), afterLine: stand('now')),
          const TkOpenLine(dashed: true),
        ],
        if (str(k['reason']).isNotEmpty) TkQuoted(str(k['reason']), ''),
        if (one == null) TkSection(title: 'What it changes', inset: 56, children: _changeRows(s)),
        TkQuiet([if (one != null) '${changeWords(one).split(': ').last.split(' · ').first}.', '${summaryWords(s)}.'].join(' ')),
        if (!_declining && (_effect != null || error == null)) TkQuiet(_effect == null ? 'Working out who is messaged…' : effectWords(_effect!)),
        if (_declining)
          TkFormGroup(
            children: [TkKitField(label: 'Why not', count: '${_reason.text.length} of 500', child: TkTextBox(controller: _reason, lines: 2, max: 500, autofocus: true))],
          ),
      ],
    );
  }
}

/// What a correction changes, a row each: the student, the subject's total
/// and grade, their move in the class at the end.
List<Widget> _changeRows(Map<String, dynamic> s) => [
  for (final ch in maps(s['changes']))
    () {
      final was = kobo(ch['was_position']), now = kobo(ch['now_position']);
      final moves = was > 0 && now > 0 && was != now;
      final words = changeWords(ch);
      return TkListRow(
        title: str(ch['student']),
        icon: 'b-swap',
        sub: moves ? '$words · ${totalMove(ch)}' : words,
        subLines: 5,
        amount: moves ? '${ordinal(was)} → ${ordinal(now)}' : totalMove(ch),
      );
    }(),
  if (kobo(s['more']) > 0) TkListRow(title: 'And ${kobo(s['more'])} more', sub: 'Every change is in the class’s results once approved', subLines: 3, icon: 'b-swap'),
  for (final r in maps(s['records'])) TkListRow(title: str(r['student']), icon: 'b-note', sub: strs(r['what']).join(', '), subLines: 4),
];

/// Ask for a correction to a published class: one student's scores, or a
/// corrected sheet; checked first (what it changes), then asked for.
class CorrectionPage extends StatelessWidget {
  const CorrectionPage({super.key, required this.auth, required this.c});
  final Auth auth;
  final Map<String, dynamic> c;

  // The open look (docs/spec/mobile-app-look.md, "The open look", "The school").
  @override
  Widget build(BuildContext context) => TkOpen(child: _CorrectionPageOpen(this));
}

class _CorrectionPageOpen extends StatefulWidget {
  const _CorrectionPageOpen(this.page);
  final CorrectionPage page;

  @override
  State<_CorrectionPageOpen> createState() => _CorrectionPageState();
}

class _CorrectionPageState extends State<_CorrectionPageOpen> {
  CorrectionPage get _page => widget.page;
  late final List<Map<String, dynamic>> _students = maps(mapOf(_page.c['results'])?['students']);
  late final List<Map<String, dynamic>> _assessments = maps(mapOf(_page.c['results'])?['assessments']);
  String _mode = 'score';
  late String _student = str(_students.firstOrNull?['student_id']);
  late String _subject = str(maps(_page.c['subjects']).firstOrNull?['subject_id']);
  String _sheet = '';
  PickedSheet? _file;
  late ScoreEdits _edits = _editsFor();
  final _reason = TextEditingController();
  Map<String, dynamic>? _plan;
  List<Map<String, dynamic>>? _problems;
  String? _wrong;
  int _total = 0;
  bool _busy = false;
  bool _checking = false;

  /// What it changes is worked out by itself a moment after the last change.
  Timer? _soon;
  int _asked = 0;

  Auth get _auth => _page.auth;
  String get _url => '$resultsApi/terms/${Uri.encodeComponent(str(mapOf(_page.c['term'])?['id']))}/corrections';

  @override
  void initState() {
    super.initState();
    // Why is not part of what it changes: typed, nothing is worked out again
    // (a corrected sheet would be sent each time).
    _reason.addListener(() => setState(() {}));
  }

  @override
  void dispose() {
    _soon?.cancel();
    _edits.dispose();
    _reason.dispose();
    super.dispose();
  }

  /// There is something to work out.
  bool get _ready => _mode == 'score' ? _edits.ok && _edits.changed : _file != null;

  bool get _why => _reason.text.trim().isNotEmpty && _reason.text.runes.length <= 500;

  /// Worked out, and it did not come back (the connection, the server).
  bool get _again => _ready && _plan == null && !_checking && _wrong != null;

  void _changed() {
    _asked++;
    _soon?.cancel();
    setState(() => (_plan = null, _problems = null, _wrong = null, _checking = false));
    if (_ready) _soon = Timer(const Duration(milliseconds: 700), _check);
  }

  ScoreEdits _editsFor() {
    final st = _students.where((s) => str(s['student_id']) == _student).firstOrNull;
    final x = maps(st?['subjects']).where((v) => str(v['subject_id']) == _subject).firstOrNull;
    return ScoreEdits(_assessments, (x?['scores'] as List?) ?? const [])..addListener(_changed);
  }

  void _refill() {
    _edits.dispose();
    _edits = _editsFor();
    _changed();
  }

  Map<String, Object?> _body() => _mode == 'score'
      ? {
          'kind': 'score',
          'student_id': _student,
          'subject_id': _subject,
          'scores': _edits.scores,
          'reason': _reason.text.trim(),
        }
      : {
          'kind': 'sheet',
          'class_id': str(_page.c['class_id']),
          'subject_id': _sheet.isEmpty ? null : _sheet,
          'file_name': _file?.name ?? '',
          'file': _file == null ? '' : base64Encode(_file!.bytes),
          'reason': _reason.text.trim(),
        };

  Future<void> _check() async {
    final n = ++_asked;
    setState(() => (_checking = true, _wrong = null));
    try {
      final p = mapOf(await _auth.transport.send('POST', _url, body: _body()));
      if (mounted && n == _asked) setState(() => (_plan = p, _checking = false));
    } on Object catch (e) {
      if (!mounted || n != _asked) return;
      final list = e is ApiError ? e.body['problems'] : null;
      if (e is ApiError && e.body['code'] == 'sheet_unreadable' && list is List && list.isNotEmpty) {
        setState(() => (_problems = maps(list), _total = kobo(e.body['total']), _checking = false));
      } else {
        setState(() => (_wrong = errorWords(e), _checking = false));
      }
    }
  }

  Future<void> _go() async {
    final plan = _plan;
    if (plan == null || _busy) return;
    setState(() => (_busy = true, _wrong = null));
    try {
      await _auth.transport.send('POST', _url, body: {..._body(), 'confirm': str(plan['hash'])});
      if (!mounted) return;
      said(context, 'Correction asked for: a second person decides it');
      Navigator.of(context).pop(true);
    } on Object catch (e) {
      if (!mounted) return;
      // Refused as it stands (someone changed the class meanwhile): worked
      // out again before it is asked for again.
      if (e is ApiError && e.status == 409) _plan = null;
      setState(() => (_wrong = errorWords(e), _busy = false));
    }
  }

  @override
  Widget build(BuildContext context) {
    final c = _page.c;
    final plan = _plan;
    final student = _students.where((s) => str(s['student_id']) == _student).firstOrNull;
    final subject = maps(c['subjects']).where((s) => str(s['subject_id']) == _subject).firstOrNull;
    final why = TkKitField(
      label: 'Why',
      count: '${_reason.text.length} of 500',
      child: TkTextBox(controller: _reason, lines: 2, max: 500),
    );
    return TkPageScreen(
      title: 'Ask for a correction',
      backLabel: 'Back to ${str(c['class'])}',
      description: '${str(c['class'])} is published. A correction changes it once a second person who approves results agrees; until then the published card stands.',
      foot: TkCta(
        label: _busy ? 'Asking…' : (_checking ? 'Working out what it changes…' : (_again ? 'Try again' : 'Ask for the correction')),
        onTap: _again ? _check : (_busy || plan == null || !_why ? null : _go),
      ),
      children: [
        TkQuiet('${str(c['class'])} is published. Another person approves the change; then new cards go out.'),
        TkWide(
          child: TkChips<String>(
            label: 'What to change',
            chips: const [('score', 'Scores'), ('sheet', 'A corrected sheet')],
            on: _mode,
            onPick: (v) {
              _mode = v;
              _changed();
            },
          ),
        ),
        if (_mode == 'score')
          ScoreFields(
            edits: _edits,
            head: TkKitField(
              label: 'Student',
              field: false,
              child: TkPickBox(
                label: 'Student',
                shown: str(student?['name']),
                onTap: () async {
                  final id = await pickOneOf(
                    context,
                    open: true,
                    title: 'Student',
                    value: _student,
                    searchHint: _students.length > 8 ? 'Search the class' : null,
                    choices: [for (final s in _students) (str(s['student_id']), str(s['name']), str(s['admission_number']))],
                  );
                  if (id == null || !mounted) return;
                  _student = id;
                  _refill();
                },
              ),
            ),
            subject: str(subject?['name']),
            onSubject: () async {
              final id = await pickOneOf(context, open: true, title: 'Subject', value: _subject, choices: [for (final s in maps(c['subjects'])) (str(s['subject_id']), str(s['name']), '')]);
              if (id == null || !mounted) return;
              _subject = id;
              _refill();
            },
          )
        else
          TkFormGroup(
            children: [
              TkKitField(
                label: 'Which sheet',
                field: false,
                child: TkPickBox(
                  label: 'Which sheet',
                  shown: _sheet.isEmpty ? 'The class sheet' : str(maps(c['subjects']).where((s) => str(s['subject_id']) == _sheet).firstOrNull?['name']),
                  onTap: () async {
                    final s = await pickWhichSheet(context, {
                      ...c,
                      'may_upload_class': true,
                      'subjects': [
                        for (final x in maps(c['subjects'])) {...x, 'may_upload': true},
                      ],
                    }, value: _sheet);
                    if (s == null || !mounted) return;
                    _sheet = s;
                    _changed();
                  },
                ),
              ),
              TkKitField(
                label: 'The corrected sheet',
                field: false,
                hint: 'Excel (.xlsx) or CSV, up to 2 MB.',
                child: TkPickBox(
                  label: 'The corrected sheet',
                  empty: _file == null,
                  shown: _file?.name ?? 'Choose a file',
                  onTap: () async {
                    final x = await takeSheet(context);
                    if (x == null || !mounted) return;
                    _file = x;
                    _changed();
                  },
                ),
              ),
            ],
          ),
        TkFormGroup(children: [why]),
        if (_wrong != null) TkWrong(_wrong!),
        if (_problems != null)
          TkSection(
            title: 'To fix in the sheet',
            inset: 56,
            children: [
              ...problemRows(_problems!, _total),
              const Padding(padding: EdgeInsets.only(top: 12), child: TkQuiet('Nothing was asked for. Fix them in the sheet, then choose it again.')),
            ],
          ),
        if (plan != null)
          Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              TkSection(title: 'What it changes', inset: 56, children: _changeRows(mapOf(plan['summary']) ?? const {})),
              const SizedBox(height: 8),
              TkQuiet('${summaryWords(mapOf(plan['summary']) ?? const {})}. A second person who approves results decides.'),
            ],
          ),
      ],
    );
  }
}

// --- Families held or not reached ---

class FamiliesPage extends StatelessWidget {
  const FamiliesPage({super.key, required this.auth, required this.path});
  final Auth auth;
  final String path;

  // The open look (docs/spec/mobile-app-look.md, "The open look", "The school").
  @override
  Widget build(BuildContext context) => TkOpen(child: _FamiliesPageOpen(this));
}

class _FamiliesPageOpen extends StatefulWidget {
  const _FamiliesPageOpen(this.page);
  final FamiliesPage page;

  @override
  State<_FamiliesPageOpen> createState() => _FamiliesPageState();
}

class _FamiliesPageState extends State<_FamiliesPageOpen> {
  FamiliesPage get _page => widget.page;
  Map<String, dynamic>? _c;
  String? _error;
  String? _show;

  Auth get _auth => _page.auth;

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load() async {
    try {
      final c = mapOf(await _auth.transport.send('GET', _page.path));
      if (mounted) setState(() => (_c = c, _error = null));
    } on Object catch (e) {
      if (mounted) setState(() => _error = errorWords(e));
    }
  }

  Future<void> _sheet(Widget sheet) async {
    if (await schoolSheet(context, sheet)) await _load();
  }

  @override
  Widget build(BuildContext context) {
    final c = _c;
    final f = mapOf(c?['families']);
    final rows = maps(f?['rows']);
    final held = rows.where((n) => str(n['state']) == 'held').toList();
    final nobody = rows.where((n) => n['nobody'] == true && str(n['state']) != 'held').toList();
    final released = rows.where((n) => str(n['state']) == 'released' && n['nobody'] != true).toList();
    final term = mapOf(c?['term']);
    final told = f == null ? null : familiesTold(f);
    final tabs = [
      if (held.isNotEmpty) ('held', 'Held ${held.length}'),
      if (nobody.isNotEmpty) ('nobody', 'Not reached ${nobody.length}'),
      if (released.isNotEmpty) ('released', 'Sent once cleared ${released.length}'),
    ];
    // Cleared or reached since: the tab it was on may be gone.
    final on = tabs.any((x) => x.$1 == _show) ? _show! : tabs.firstOrNull?.$1;
    final said = [if (held.isNotEmpty) '${held.length} held for fees', if (nobody.isNotEmpty) '${nobody.length} not reached', if (released.isNotEmpty) '${released.length} sent once cleared'];
    return TkPageScreen(
      title: 'Families',
      backLabel: 'Back to the class',
      onRefresh: _load,
      description: 'Families the school holds results back from until fees are cleared, and those nobody could reach. Each held result goes by itself once the student is cleared: paid, on a plan in good standing, or by an override. Staff see every result, held or not.',
      children: [
        if (_error != null) resultsError(_error!, _load),
        if (c == null && _error == null) const TkLoading(rows: 5, label: 'Loading the families…'),
        if (c != null && f != null) ...[
          TkPageFigure(
            label: [str(c['class']), str(term?['name'])].where((x) => x.isNotEmpty).join(' · '),
            figure: '${told!.told}',
            after: 'of ${told.of} told',
            line: said.isEmpty ? 'Every family has the result' : said.join(' · '),
          ),
          if (tabs.length > 1) TkWide(child: TkChips<String>(label: 'Show', chips: tabs, on: on!, onPick: (v) => setState(() => _show = v))),
          if (on != null)
            TkSection(
              title: tabs.length > 1 ? null : const {'held': 'Held for fees', 'nobody': 'Not reached', 'released': 'Sent once cleared'}[on],
              children: [for (final n in on == 'held' ? held : (on == 'nobody' ? nobody : released)) _row(n, on, c)],
            ),
          if (on == 'held' && held.any((n) => n['nobody'] != true))
            Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                const TkSection(title: 'What they were told', children: []),
                const SizedBox(height: 10),
                // The server's own words (resultWords, held).
                TkQuoted('${str(held.firstWhere((n) => n['nobody'] != true)['name'])}’s ${str(term?['name'])} result is ready. Please see the bursar to collect it. Your family page shows the fees.', ''),
                const SizedBox(height: 8),
                const TkQuiet('No score, grade or average goes to them until they are cleared. Then the result goes by itself.'),
              ],
            ),
        ],
      ],
    );
  }

  Widget _row(Map<String, dynamic> n, String on, Map<String, dynamic> c) {
    final name = str(n['name']);
    final owed = kobo(n['balance_kobo']);
    final how = channelWords(mapOf(n['channels']));
    void open() => pushSchool<void>(context, StudentPage(auth: _auth, id: str(n['student_id']))).then((_) => _load());
    // The student's page reads the school's records (school.read).
    final may = _auth.can('school.read');
    if (on != 'held') {
      return TkListRow(
        title: name,
        letters: name,
        sub: noticeLine(n, naira),
        subLines: 4,
        foot: on == 'nobody' && n['no_phone'] == true && may ? TkInWords(label: 'Add a phone', semantics: 'Add a guardian’s phone for $name', size: 15, room: const EdgeInsets.symmetric(vertical: 9), onTap: open) : null,
        onTap: may ? open : null,
      );
    }
    final line = [
      if (owed == 0) str(n['reason']) == 'no_invoice' ? 'Not invoiced yet' : 'Not cleared',
      if (str(n['plan_state']) == 'arrears') 'On a plan that is behind',
      n['nobody'] == true ? 'No guardian could be reached' : 'Told ${dayShort(str(n['told_at']))} to see the bursar${how.isEmpty ? '' : ', $how'}',
    ].join(' · ');
    final acts = [
      if (_auth.can('school.approve'))
        ('Clear', 'Clear $name by override', () => _sheet(OverrideSheet(auth: _auth, term: str(mapOf(c['term'])?['id']), student: {'id': n['student_id'], 'name': n['name'], 'class': c['class']}))),
      if (_auth.can('school.manage') && owed > 0)
        (
          'Remind',
          'Remind the family of $name',
          () => _sheet(
            RemindSheet(
              auth: _auth,
              students: [
                {'student_id': n['student_id'], 'name': n['name']},
              ],
              balances: [owed],
            ),
          ),
        ),
    ];
    return TkListRow(
      title: name,
      letters: name,
      sub: line,
      subLines: 4,
      amountKobo: owed > 0 ? owed : null,
      foot: acts.isEmpty ? null : Wrap(spacing: 22, children: [for (final (label, semantics, go) in acts) TkInWords(label: label, semantics: semantics, size: 15, room: const EdgeInsets.symmetric(vertical: 9), onTap: go)]),
      onTap: may ? open : null,
    );
  }
}
