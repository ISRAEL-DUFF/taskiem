// Checking and publishing on the phone (docs/spec/school-results.md 7, 8,
// 10; step R9): comments, attendance and ratings, one student at a time or
// the class's; the head's comments; approving (and what publishing will
// do), sending back; a score changed before publishing; a correction asked
// for after it, decided by a second person; the families held or not
// reached.

import 'dart:async' show unawaited;
import 'dart:convert' show base64Encode;

import 'package:flutter/widgets.dart';

import '../api/transport.dart' show ApiError;
import '../app/auth.dart';
import '../chat/approve.dart' show TkTextBox;
import '../chat/groups.dart' show pickOneOf;
import '../chat/words.dart' show CardTone, naira;
import '../kit/boxes.dart' show TkBoxes;
import '../kit/forms.dart' show errorWords;
import '../kit/kit.dart';
import '../kit/list.dart' show TkLoading, TkSearchBox;
import '../kit/mobile.dart';
import '../kit/page.dart';
import '../kit/sheet.dart' show TkCta, TkKitField, TkPickBox, showTkSheet;
import '../theme/theme.dart';
import 'results_parts.dart';
import 'results_sheets.dart' show PickedSheet, pickWhichSheet, takeSheet;
import 'results_words.dart';
import 'school_chasing.dart' show RemindSheet;
import 'school_clearance.dart' show OverrideSheet;
import 'school_tab.dart' show pushSchool, said;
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

class _RecordSheetState extends State<RecordSheet> {
  late final Map<String, dynamic> _rec = mapOf(widget.x['record']) ?? const {};
  late final _days = TextEditingController(text: _rec['days_present'] == null ? '' : '${kobo(_rec['days_present'])}');
  late final _open = TextEditingController(text: _rec['days_open'] == null ? '' : '${kobo(_rec['days_open'])}');
  late final _comment = TextEditingController(text: str(_rec['comment']));
  late final Map<String, int> _ratings = {for (final g in maps(_rec['ratings'])) str(g['name']): kobo(g['value'])};
  bool _busy = false;

  @override
  void initState() {
    super.initState();
    for (final c in [_days, _open, _comment]) {
      c.addListener(() => setState(() {}));
    }
  }

  @override
  void dispose() {
    _days.dispose();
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
    final d = _days.text.trim();
    if (d.isEmpty) return '';
    final n = RegExp(r'^\d{1,3}$').hasMatch(d) ? int.parse(d) : null;
    if (n == null) return 'Type a whole number of days';
    final open = _openDays;
    if (open != null && n > open) return 'Only $open days open';
    return '';
  }

  Future<void> _save(bool next) async {
    final x = widget.x;
    final r = mapOf(x['result']) ?? const {};
    setState(() => _busy = true);
    try {
      await widget.auth.transport.send(
        'PUT',
        '$resultsApi/terms/${Uri.encodeComponent(str(mapOf(x['term'])?['id']))}/students/${Uri.encodeComponent(str(r['student_id']))}',
        body: {
          'days_present': _days.text.trim().isEmpty ? null : int.parse(_days.text.trim()),
          'comment': _comment.text.trim(),
          'ratings': {
            for (final e in _ratings.entries)
              if (e.value > 0) e.key: e.value,
          },
          if (_openTyped && _openDays != null) 'days_open': _openDays,
        },
      );
      if (!mounted) return;
      said(context, '${str(r['name'])}’s record saved');
      Navigator.of(context).pop(next ? str(mapOf(x['next'])?['id']) : '');
    } on Object catch (e) {
      if (mounted) {
        said(context, errorWords(e), error: true);
        setState(() => _busy = false);
      }
    }
  }

  @override
  Widget build(BuildContext context) {
    final x = widget.x;
    final r = mapOf(x['result']) ?? const {};
    final traits = strs(x['traits']);
    final next = mapOf(x['next']);
    // Over the comment's 500 (words typed by voice go in whole): Save
    // waits until it is shortened, as for typed words.
    final bad = _problem.isNotEmpty || (_openTyped && _openDays == null) || _comment.text.runes.length > 500;
    return TkFormSheet(
      title: str(r['name']),
      crumb: '${str(x['class'])} · comments, attendance, ratings',
      action: _busy ? 'Saving…' : (next == null ? 'Save' : 'Save and next: ${str(next['name']).split(' ').first}'),
      onAction: _busy || bad ? null : () => _save(next != null),
      second: next == null ? 'Cancel' : 'Save',
      onSecond: next == null ? () => Navigator.of(context).pop() : (_busy || bad ? null : () => _save(false)),
      children: [
        TkFormGroup(
          children: [
            if (!_hasOpen)
              TkKitField(
                label: 'Days the school opened this term',
                hint: 'Not set for the class yet: set it for everyone on the class’s list.',
                error: _openTyped && _openDays == null ? 'A whole number from 1 to 366' : null,
                child: TkTextBox(controller: _open, digits: 3, size: 15, height: 46),
              ),
            TkKitField(
              label: _openDays == null ? 'Days present' : 'Days present (of $_openDays)',
              hint: _hasOpen ? 'The class’s days open are changed on the class’s list.' : null,
              error: _problem.isEmpty ? null : _problem,
              child: TkTextBox(controller: _days, digits: 3, size: 15, height: 46),
            ),
            TkKitField(
              label: 'Class teacher’s comment',
              count: '${_comment.text.runes.length} / 500',
              child: TkTextBox(controller: _comment, lines: 3, max: 500, size: 15, height: 92),
            ),
          ],
        ),
        if (traits.isNotEmpty)
          TkFormGroup(
            title: 'Ratings, 1 to 5 (${ratingWords.first} to ${ratingWords.last})',
            children: [
              for (final trait in traits)
                TkChips<int>(
                  label: trait,
                  padding: EdgeInsets.zero,
                  chips: [(0, trait), for (var i = 1; i <= 5; i++) (i, '$i')],
                  off: {0: trait},
                  on: _ratings[trait] ?? 0,
                  onPick: (v) => setState(() => _ratings[trait] = _ratings[trait] == v ? 0 : v),
                ),
            ],
          ),
      ],
    );
  }
}

// --- The class's comments, attendance and ratings ---

class RecordsPage extends StatefulWidget {
  const RecordsPage({super.key, required this.auth, required this.path});
  final Auth auth;

  /// The class's results path.
  final String path;

  @override
  State<RecordsPage> createState() => _RecordsPageState();
}

class _RecordsPageState extends State<RecordsPage> {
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
      final x = mapOf(await widget.auth.transport.send('GET', '${widget.path}/records'));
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
        x = mapOf(await widget.auth.transport.send('GET', '${widget.path}/students/${Uri.encodeComponent(student)}'));
      } on Object catch (e) {
        if (mounted) said(context, errorWords(e), error: true);
        break;
      }
      // What was saved before still shows: the list reloads below.
      if (!mounted || x == null) break;
      final next = await showTkSheet<String>(
        context,
        (_) => TkAppLook(
          child: RecordSheet(auth: widget.auth, x: x!),
        ),
      );
      if (next == null) break;
      student = next;
    }
    await _load();
  }

  Future<void> _daysOpen(Map<String, dynamic> x) async {
    final done = await showTkSheet<bool>(
      context,
      (_) => TkAppLook(
        child: _DaysOpenSheet(auth: widget.auth, path: widget.path, cls: str(x['class']), was: x['days_open'] == null ? null : kobo(x['days_open'])),
      ),
    );
    if (done == true) await _load();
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
          ResultsTop(
            label: '${str(x['class'])}${str(x['class_teacher']).isEmpty ? '' : ' · class teacher ${str(x['class_teacher'])}'}',
            figure: filledLine(filled),
            note: [
              'Comments ${kobo(filled?['comments'])}',
              if (traits.isNotEmpty) 'ratings ${kobo(filled?['ratings'])}',
              'days ${kobo(filled?['days'])}',
              if (x['days_open'] != null) '${kobo(x['days_open'])} days open',
            ].join(' · '),
          ),
          TkSection(
            title: 'The class',
            children: [
              TkListRow(
                title: 'Days the school opened',
                sub: x['days_open'] == null ? 'Not set yet: each card says days present only' : 'The same on every student’s card',
                icon: 'b-calendar',
                amount: x['days_open'] == null ? '–' : '${kobo(x['days_open'])}',
                trailing: may ? TkTextButton(label: x['days_open'] == null ? 'Set' : 'Change', semantics: 'Change the days the school opened', onTap: () => _daysOpen(x)) : null,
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
                  sub: [if (s['days_present'] != null) '${kobo(s['days_present'])} days', str(s['comment']).isEmpty ? 'no comment' : str(s['comment'])].join(' · '),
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

class _DaysOpenSheetState extends State<_DaysOpenSheet> {
  late final _days = TextEditingController(text: widget.was == null ? '' : '${widget.was}')..addListener(() => setState(() {}));
  bool _busy = false;

  @override
  void dispose() {
    _days.dispose();
    super.dispose();
  }

  int? get _n {
    final v = _days.text.trim();
    final n = RegExp(r'^\d{1,3}$').hasMatch(v) ? int.parse(v) : null;
    return n == null || n < 1 || n > 366 ? null : n;
  }

  Future<void> _save(int n) async {
    setState(() => _busy = true);
    try {
      await widget.auth.transport.send('PUT', '${widget.path}/records', body: {'days_open': n, 'students': const []});
      if (!mounted) return;
      said(context, 'Days open saved for ${widget.cls}');
      Navigator.of(context).pop(true);
    } on Object catch (e) {
      if (mounted) {
        said(context, errorWords(e), error: true);
        setState(() => _busy = false);
      }
    }
  }

  @override
  Widget build(BuildContext context) {
    final n = _n;
    final typed = _days.text.trim().isNotEmpty;
    return TkFormSheet(
      title: 'Days the school opened',
      crumb: '${widget.cls} · every student’s card',
      action: _busy ? 'Saving…' : 'Save',
      onAction: _busy || n == null || n == widget.was ? null : () => _save(n),
      second: 'Cancel',
      onSecond: () => Navigator.of(context).pop(),
      children: [
        TkFormGroup(
          children: [
            TkKitField(
              label: 'Days open this term',
              hint: 'The same for the whole class: each card says days present of this.',
              error: typed && n == null ? 'A whole number from 1 to 366' : null,
              child: TkTextBox(controller: _days, digits: 3, size: 15, height: 46),
            ),
          ],
        ),
      ],
    );
  }
}

// --- The head's comments ---

class HeadCommentsPage extends StatefulWidget {
  const HeadCommentsPage({super.key, required this.auth, required this.path});
  final Auth auth;
  final String path;

  @override
  State<HeadCommentsPage> createState() => _HeadCommentsPageState();
}

class _HeadCommentsPageState extends State<HeadCommentsPage> {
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
      final x = mapOf(await widget.auth.transport.send('GET', '${widget.path}/records'));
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
      await widget.auth.transport.send(
        'PUT',
        '${widget.path}/head-comments',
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
      sub: typed.isNotEmpty ? typed : (template.isNotEmpty ? 'from the template when you approve' : 'No comment yet'),
      // The comment written is the line itself.
      subLines: typed.isNotEmpty ? 2 : 1,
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
    return Padding(
      key: _openBox,
      padding: const EdgeInsets.fromLTRB(4, 12, 4, 0),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          TkKitField(
            label: '${str(s['name'])} · ${avg(s['average'])}',
            count: '${c.text.runes.length} / 500',
            // The class teacher's comment beside it, as the web; then where a blank comes from.
            hint: [
              str(s['comment']).isEmpty ? 'No class teacher’s comment yet' : 'Class teacher: “${str(s['comment'])}”',
              if (str(s['head_comment']).isEmpty && template.isNotEmpty && c.text.trim().isEmpty) 'from the template when you approve',
            ].join(' · '),
            child: TkTextBox(
              key: ValueKey('head-box-$id'),
              controller: c,
              lines: 2,
              max: 500,
              size: 15,
              height: 70,
              autofocus: _ready,
              hint: template.isEmpty ? null : template,
            ),
          ),
          Row(
            children: [
              if (template.isNotEmpty)
                TkTextButton(
                  label: 'Use the template',
                  semantics: 'Use the template for ${str(s['name'])}',
                  onTap: () async {
                    // Blank: the template fills it when the class is
                    // approved (a box listening finished first, then cleared).
                    final boxes = TkBoxes.of(context);
                    if (boxes.busy) await boxes.settle();
                    c.clear();
                    await _show(next == null ? null : str(next['student_id']));
                  },
                ),
              const Spacer(),
              TkTextButton(
                label: next == null ? 'Done' : 'Next: $first',
                semantics: next == null ? 'Done with the head’s comments' : 'Next: ${str(next['name'])}',
                onTap: () => unawaited(_show(next == null ? null : str(next['student_id']))),
              ),
            ],
          ),
        ],
      ),
    );
  }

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
    return TkPageScreen(
      title: 'Head’s comments',
      backLabel: 'Back to the class',
      description: 'The head’s comment on each report card, one student at a time: say it or type it, then Next. A blank one takes the set-up’s comment for the student’s average when you approve (shown in grey); typing over it makes it yours.',
      foot: may ? TkCta(label: _busy ? 'Saving…' : (n == 0 ? 'Save' : 'Save ${count(n, 'change')}'), onTap: _busy || n == 0 || over ? null : _save) : null,
      children: [
        if (_error != null) resultsError(_error!, _load),
        if (x == null && _error == null) const TkLoading(rows: 6, label: 'Loading the class…'),
        if (x != null && all.length > 8) TkSearchBox(controller: _find, hint: 'Find a student, by name or admission number', margin: EdgeInsets.zero, onChanged: (_) => setState(() {})),
        if (x != null && students.isEmpty) TkSection(empty: 'No student here by that name or number.', children: const []),
        if (x != null && students.isNotEmpty)
          TkSection(
            title: '${str(x['class'])} · ${count(all.length, 'student')}',
            children: [
              for (var i = 0; i < students.length; i++)
                if (may && str(students[i]['student_id']) == _open)
                  _box(students[i], i + 1 < students.length ? students[i + 1] : null)
                else
                  _row(students[i], may),
            ],
          ),
      ],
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

class _ScoreSheetState extends State<ScoreSheet> {
  late final List<Map<String, dynamic>> _assessments = maps(widget.x['assessments']);
  late final List<Map<String, dynamic>> _subjects = maps(mapOf(widget.x['result'])?['subjects']).where((s) => strs(widget.x['score_subjects']).contains(str(s['subject_id']))).toList();
  late String _sid = str(_subjects.firstOrNull?['subject_id']);
  late List<TextEditingController> _fields = _fieldsFor(_sid);
  bool _busy = false;

  List<TextEditingController> _fieldsFor(String sid) {
    final was = (_subjects.where((s) => str(s['subject_id']) == sid).firstOrNull?['scores'] as List?) ?? const [];
    return [for (var i = 0; i < _assessments.length; i++) TextEditingController(text: i < was.length && was[i] != null ? num2(was[i]) : '')..addListener(() => setState(() {}))];
  }

  @override
  void dispose() {
    for (final c in _fields) {
      c.dispose();
    }
    super.dispose();
  }

  Future<void> _save(List<num?> scores) async {
    final r = mapOf(widget.x['result']) ?? const {};
    setState(() => _busy = true);
    try {
      await widget.auth.transport.send(
        'PUT',
        '$resultsApi/terms/${Uri.encodeComponent(str(mapOf(widget.x['term'])?['id']))}/students/${Uri.encodeComponent(str(r['student_id']))}/scores',
        body: {'subject_id': _sid, 'scores': scores},
      );
      if (!mounted) return;
      said(context, 'Scores changed');
      Navigator.of(context).pop(true);
    } on Object catch (e) {
      if (mounted) {
        said(context, errorWords(e), error: true);
        setState(() => _busy = false);
      }
    }
  }

  @override
  Widget build(BuildContext context) {
    final r = mapOf(widget.x['result']) ?? const {};
    final typed = [for (var i = 0; i < _fields.length; i++) scoreOf(_fields[i].text, (_assessments[i]['max'] as num?) ?? 100)];
    final bad = typed.any((x) => !x.ok);
    final subject = _subjects.where((s) => str(s['subject_id']) == _sid).firstOrNull;
    return TkFormSheet(
      title: 'Change a score',
      crumb: '${str(r['name'])} · before publishing',
      action: _busy ? 'Saving…' : 'Save',
      onAction: _busy || bad || subject == null ? null : () => _save([for (final x in typed) x.v]),
      second: 'Cancel',
      onSecond: () => Navigator.of(context).pop(),
      foot: subject == null ? null : 'Was ${scoresLine(subject, _assessments)}',
      children: [
        TkFormGroup(
          children: [
            if (_subjects.length > 1)
              TkKitField(
                label: 'Subject',
                field: false,
                child: TkPickBox(
                  label: 'Subject',
                  shown: str(subject?['name']),
                  onTap: () async {
                    final id = await pickOneOf(context, title: 'Subject', icon: 'b-note', value: _sid, choices: [for (final s in _subjects) (str(s['subject_id']), str(s['name']), '')]);
                    if (id == null || id == _sid) return;
                    for (final c in _fields) {
                      c.dispose();
                    }
                    setState(() => (_sid = id, _fields = _fieldsFor(id)));
                  },
                ),
              ),
            for (var i = 0; i < _fields.length; i++)
              TkKitField(
                label: '${str(_assessments[i]['name'])} (out of ${num2(_assessments[i]['max'])})',
                error: typed[i].ok ? null : 'A number from 0 to ${num2(_assessments[i]['max'])}, or blank',
                child: TkTextBox(controller: _fields[i], size: 15, height: 46, hint: i == _fields.length - 1 ? 'Blank: absent (ABS)' : 'Blank: not given'),
              ),
          ],
        ),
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

class _ApproveSheetState extends State<ApproveSheet> {
  bool _busy = false;

  Future<void> _approve() async {
    setState(() => _busy = true);
    try {
      await widget.auth.transport.send('POST', '${widget.path}/approve', body: const {});
      if (!mounted) return;
      said(context, '${str(widget.c['class'])} approved');
      Navigator.of(context).pop(true);
    } on Object catch (e) {
      if (mounted) {
        said(context, errorWords(e), error: true);
        setState(() => _busy = false);
      }
    }
  }

  @override
  Widget build(BuildContext context) {
    final c = widget.c;
    final r = mapOf(c['results']) ?? const <String, dynamic>{};
    final rec = mapOf(c['records']);
    final typed = kobo(rec?['head']);
    final missed = kobo(r['missed_exam']);
    return TkFormSheet(
      title: 'Approve ${str(c['class'])}?',
      action: _busy ? 'Approving…' : 'Approve',
      onAction: _busy ? null : _approve,
      second: 'Cancel',
      onSecond: () => Navigator.of(context).pop(),
      foot: 'Sheets, scores and comments lock. You or another approver can send it back with a reason until it is published.',
      children: [
        TkSection(
          title: 'The class',
          children: [
            TkListRow(title: 'Students', icon: 'b-people', amount: '${kobo(c['students'])}'),
            TkListRow(title: 'Class average', icon: 'b-bars', amount: avg(r['average'])),
            TkListRow(title: 'Subjects in', icon: 'b-check', amount: '${kobo(c['in'])} of ${maps(c['subjects']).length}'),
            TkListRow(title: 'Missed an exam', icon: 'b-alert', amount: missed == 0 ? 'No one' : count(missed, 'student')),
            if (rec != null) TkListRow(title: 'Head’s comments', icon: 'b-note', sub: '$typed typed · ${kobo(rec['students']) - typed} from templates'),
          ],
        ),
        TkSection(
          title: 'When it is published',
          children: [
            for (final l in familiesPlan(mapOf(c['families_plan']), kobo(c['students']))) TkListRow(title: l.title, sub: l.sub, icon: l.icon, amount: '${l.n}'),
            // The server works out who is told and who is held once the class is approved.
            if (c['families_plan'] == null) const TkListRow(title: 'Families told', sub: 'Who is told, held for fees or can’t be reached shows once it is approved', icon: 'b-send', subLines: 2),
          ],
        ),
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

class _SendBackSheetState extends State<SendBackSheet> {
  final _reason = TextEditingController();
  bool _busy = false;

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

  Future<void> _send() async {
    setState(() => _busy = true);
    try {
      await widget.auth.transport.send('POST', '${widget.path}/reopen', body: {'reason': _reason.text.trim()});
      if (!mounted) return;
      said(context, '${widget.cls} sent back');
      Navigator.of(context).pop(true);
    } on Object catch (e) {
      if (mounted) {
        said(context, errorWords(e), error: true);
        setState(() => _busy = false);
      }
    }
  }

  @override
  Widget build(BuildContext context) => TkFormSheet(
    title: 'Send ${widget.cls} back?',
    crumb: 'Sheets, scores and comments open again',
    action: _busy ? 'Sending back…' : 'Send back',
    onAction: _busy || _reason.text.trim().isEmpty ? null : _send,
    second: 'Cancel',
    onSecond: () => Navigator.of(context).pop(),
    children: [
      TkFormGroup(
        children: [
          TkKitField(
            label: 'Why',
            count: '${_reason.text.length} / 500',
            child: TkTextBox(controller: _reason, lines: 2, max: 500, size: 15, height: 70),
          ),
        ],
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

class _DecideSheetState extends State<DecideSheet> {
  final _reason = TextEditingController();
  bool _busy = false;
  bool _declining = false;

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

  Future<void> _decide(String decision) async {
    setState(() => _busy = true);
    try {
      await widget.auth.transport.send('POST', '$resultsApi/corrections/${Uri.encodeComponent(str(widget.k['id']))}', body: {'decision': decision, 'reason': _reason.text.trim()});
      if (!mounted) return;
      said(context, decision == 'approve' ? 'Correction approved' : 'Correction declined');
      Navigator.of(context).pop(true);
    } on Object catch (e) {
      if (mounted) {
        said(context, errorWords(e), error: true);
        setState(() => _busy = false);
      }
    }
  }

  @override
  Widget build(BuildContext context) {
    final k = widget.k;
    final s = mapOf(k['summary']) ?? const {};
    final changes = maps(s['changes']);
    final records = maps(s['records']);
    return TkFormSheet(
      title: correctionTitle(k),
      crumb: 'Asked by ${str(k['asked_by'])}, ${dayShort(str(k['asked_at']))}',
      action: _busy ? 'Saving…' : (_declining ? 'Decline' : 'Approve the correction'),
      onAction: _busy || (_declining && _reason.text.trim().isEmpty) ? null : () => _decide(_declining ? 'decline' : 'approve'),
      second: _declining ? 'Back' : 'Decline',
      secondDanger: !_declining,
      onSecond: () => setState(() => _declining = !_declining),
      foot: summaryWords(s),
      children: [
        if (str(k['reason']).isNotEmpty)
          TkSection(
            title: 'Why',
            children: [TkListRow(title: '“${str(k['reason'])}”', icon: 'b-note', subLines: 4)],
          ),
        TkSection(
          title: 'What changes',
          children: [
            for (final ch in changes) TkListRow(title: str(ch['student']), letters: str(ch['student']), sub: changeAndMove(ch), amount: totalMove(ch), subLines: 3),
            if (kobo(s['more']) > 0) TkListRow(title: 'And ${kobo(s['more'])} more', sub: 'Every change is in the class’s results once approved', icon: 'b-note'),
            for (final r in records) TkListRow(title: str(r['student']), letters: str(r['student']), sub: strs(r['what']).join(', ')),
          ],
        ),
        if (_declining)
          TkFormGroup(
            children: [
              TkKitField(
                label: 'Why not',
                count: '${_reason.text.length} / 500',
                child: TkTextBox(controller: _reason, lines: 2, max: 500, size: 15, height: 70),
              ),
            ],
          ),
      ],
    );
  }
}

/// Ask for a correction to a published class: one student's scores, or a
/// corrected sheet; checked first (what it changes), then asked for.
class CorrectionPage extends StatefulWidget {
  const CorrectionPage({super.key, required this.auth, required this.c});
  final Auth auth;
  final Map<String, dynamic> c;

  @override
  State<CorrectionPage> createState() => _CorrectionPageState();
}

class _CorrectionPageState extends State<CorrectionPage> {
  late final List<Map<String, dynamic>> _students = maps(mapOf(widget.c['results'])?['students']);
  late final List<Map<String, dynamic>> _assessments = maps(mapOf(widget.c['results'])?['assessments']);
  String _mode = 'score';
  late String _student = str(_students.firstOrNull?['student_id']);
  late String _subject = str(maps(widget.c['subjects']).firstOrNull?['subject_id']);
  String _sheet = '';
  PickedSheet? _file;
  late List<TextEditingController> _fields = _fieldsFor();
  final _reason = TextEditingController();
  Map<String, dynamic>? _plan;
  List<Map<String, dynamic>>? _problems;
  int _total = 0;
  bool _busy = false;

  Auth get _auth => widget.auth;
  String get _url => '$resultsApi/terms/${Uri.encodeComponent(str(mapOf(widget.c['term'])?['id']))}/corrections';

  @override
  void initState() {
    super.initState();
    _reason.addListener(_changed);
  }

  @override
  void dispose() {
    for (final c in _fields) {
      c.dispose();
    }
    _reason.dispose();
    super.dispose();
  }

  void _changed() => setState(() => (_plan = null, _problems = null));

  List<num?> _was() {
    final st = _students.where((s) => str(s['student_id']) == _student).firstOrNull;
    final x = maps(st?['subjects']).where((v) => str(v['subject_id']) == _subject).firstOrNull;
    final scores = (x?['scores'] as List?) ?? const [];
    return [for (var i = 0; i < _assessments.length; i++) i < scores.length ? scores[i] as num? : null];
  }

  List<TextEditingController> _fieldsFor() => [for (final v in _was()) TextEditingController(text: v == null ? '' : num2(v))..addListener(_changed)];

  void _refill() {
    for (final c in _fields) {
      c.dispose();
    }
    _fields = _fieldsFor();
    _changed();
  }

  Map<String, Object?> _body() => _mode == 'score'
      ? {
          'kind': 'score',
          'student_id': _student,
          'subject_id': _subject,
          'scores': [for (var i = 0; i < _fields.length; i++) scoreOf(_fields[i].text, (_assessments[i]['max'] as num?) ?? 100).v],
          'reason': _reason.text.trim(),
        }
      : {
          'kind': 'sheet',
          'class_id': str(widget.c['class_id']),
          'subject_id': _sheet.isEmpty ? null : _sheet,
          'file_name': _file?.name ?? '',
          'file': _file == null ? '' : base64Encode(_file!.bytes),
          'reason': _reason.text.trim(),
        };

  Future<void> _go() async {
    setState(() => _busy = true);
    try {
      final plan = _plan;
      if (plan == null) {
        final p = mapOf(await _auth.transport.send('POST', _url, body: _body()));
        if (mounted) setState(() => (_plan = p, _busy = false));
        return;
      }
      await _auth.transport.send('POST', _url, body: {..._body(), 'confirm': str(plan['hash'])});
      if (!mounted) return;
      said(context, 'Correction asked for: a second person decides it');
      Navigator.of(context).pop(true);
    } on ApiError catch (e) {
      final list = e.body['problems'];
      if (!mounted) return;
      if (e.body['code'] == 'sheet_unreadable' && list is List && list.isNotEmpty) {
        setState(() => (_problems = maps(list), _total = kobo(e.body['total']), _busy = false));
      } else {
        said(context, e.message, error: true);
        setState(() => _busy = false);
      }
    } on Object catch (e) {
      if (mounted) {
        said(context, errorWords(e), error: true);
        setState(() => _busy = false);
      }
    }
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final c = widget.c;
    final typed = [for (var i = 0; i < _fields.length; i++) scoreOf(_fields[i].text, (_assessments[i]['max'] as num?) ?? 100)];
    final ready = _reason.text.trim().isNotEmpty && (_mode == 'score' ? typed.every((x) => x.ok) : _file != null);
    final plan = _plan;
    final was = _was();
    final student = _students.where((s) => str(s['student_id']) == _student).firstOrNull;
    final subject = maps(c['subjects']).where((s) => str(s['subject_id']) == _subject).firstOrNull;
    return TkPageScreen(
      title: 'Ask for a correction',
      backLabel: 'Back to ${str(c['class'])}',
      description: '${str(c['class'])} is published. A correction changes it once a second person who approves results agrees; until then the published card stands.',
      foot: TkCta(label: _busy ? 'Checking…' : (plan == null ? 'Check what it changes' : 'Ask'), onTap: _busy || !ready ? null : _go),
      children: [
        TkChips<String>(
          label: 'What to change',
          padding: EdgeInsets.zero,
          chips: const [('score', 'One student’s scores'), ('sheet', 'A corrected sheet')],
          on: _mode,
          onPick: (v) => setState(() => (_mode = v, _plan = null, _problems = null)),
        ),
        TkFormGroup(
          children: [
            if (_mode == 'score') ...[
              TkKitField(
                label: 'Student',
                field: false,
                child: TkPickBox(
                  label: 'Student',
                  shown: str(student?['name']),
                  onTap: () async {
                    final id = await pickOneOf(
                      context,
                      title: 'Student',
                      icon: 'b-person',
                      value: _student,
                      searchHint: _students.length > 8 ? 'Search the class' : null,
                      choices: [for (final s in _students) (str(s['student_id']), str(s['name']), '')],
                    );
                    if (id == null) return;
                    _student = id;
                    _refill();
                  },
                ),
              ),
              TkKitField(
                label: 'Subject',
                field: false,
                child: TkPickBox(
                  label: 'Subject',
                  shown: str(subject?['name']),
                  onTap: () async {
                    final id = await pickOneOf(context, title: 'Subject', icon: 'b-note', value: _subject, choices: [for (final s in maps(c['subjects'])) (str(s['subject_id']), str(s['name']), '')]);
                    if (id == null) return;
                    _subject = id;
                    _refill();
                  },
                ),
              ),
              for (var i = 0; i < _fields.length; i++)
                TkKitField(
                  label: '${str(_assessments[i]['name'])} · was ${was[i] == null ? 'blank' : num2(was[i])}',
                  error: typed[i].ok ? null : 'A number from 0 to ${num2(_assessments[i]['max'])}, or blank',
                  child: TkTextBox(controller: _fields[i], size: 15, height: 46),
                ),
            ] else ...[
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
                    if (s != null) setState(() => (_sheet = s, _plan = null, _problems = null));
                  },
                ),
              ),
              TkKitField(
                label: 'The corrected sheet',
                field: false,
                hint: 'Excel (.xlsx) or CSV, up to 2 MB.',
                child: TkPickBox(
                  label: 'The corrected sheet',
                  shown: _file?.name ?? 'Choose a file',
                  onTap: () async {
                    final x = await takeSheet(context);
                    if (x != null) setState(() => (_file = x, _plan = null, _problems = null));
                  },
                ),
              ),
            ],
            TkKitField(
              label: 'Why',
              count: '${_reason.text.length} / 500',
              child: TkTextBox(controller: _reason, lines: 2, max: 500, size: 15, height: 70),
            ),
          ],
        ),
        if (_problems != null)
          TkSection(
            title: 'To fix in the sheet: nothing was asked for',
            children: [
              for (final p in _problems!) TkListRow(title: problemWhere(p).isEmpty ? 'The sheet' : problemWhere(p), sub: str(p['why']), subColor: t.danger, icon: 'b-alert', subLines: 3),
              if (_total > _problems!.length) TkListRow(title: 'And ${_total - _problems!.length} more', sub: 'The same kind of thing: fix those above and look again', icon: 'b-alert'),
            ],
          ),
        if (plan != null) ...[
          TkSection(
            title: 'What it changes',
            children: [
              for (final ch in maps(mapOf(plan['summary'])?['changes'])) TkListRow(title: str(ch['student']), letters: str(ch['student']), sub: changeAndMove(ch), amount: totalMove(ch), subLines: 3),
              if (kobo(mapOf(plan['summary'])?['more']) > 0)
                TkListRow(title: 'And ${kobo(mapOf(plan['summary'])?['more'])} more', sub: 'Every change is in the class’s results once approved', icon: 'b-note'),
              for (final r in maps(mapOf(plan['summary'])?['records'])) TkListRow(title: str(r['student']), letters: str(r['student']), sub: strs(r['what']).join(', ')),
              TkListRow(title: summaryWords(mapOf(plan['summary']) ?? const {}), sub: 'A second person who approves results decides', icon: 'b-check-ring'),
            ],
          ),
        ],
      ],
    );
  }
}

// --- Families held or not reached ---

class FamiliesPage extends StatefulWidget {
  const FamiliesPage({super.key, required this.auth, required this.path});
  final Auth auth;
  final String path;

  @override
  State<FamiliesPage> createState() => _FamiliesPageState();
}

class _FamiliesPageState extends State<FamiliesPage> {
  Map<String, dynamic>? _c;
  String? _error;

  Auth get _auth => widget.auth;

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load() async {
    try {
      final c = mapOf(await _auth.transport.send('GET', widget.path));
      if (mounted) setState(() => (_c = c, _error = null));
    } on Object catch (e) {
      if (mounted) setState(() => _error = errorWords(e));
    }
  }

  Future<void> _sheet(Widget sheet) async {
    final done = await showTkSheet<bool>(context, (_) => TkAppLook(child: sheet));
    if (done == true) await _load();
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
    return TkPageScreen(
      title: c == null ? 'Families' : 'Families · ${str(c['class'])}',
      backLabel: 'Back to the class',
      onRefresh: _load,
      description: 'Families the school holds results back from until fees are cleared, and those nobody could reach. Each held result goes by itself once the student is cleared: paid, on a plan in good standing, or by an override. Staff see every result, held or not.',
      children: [
        if (_error != null) resultsError(_error!, _load),
        if (c == null && _error == null) const TkLoading(rows: 5, label: 'Loading the families…'),
        if (c != null && f != null) ...[
          ResultsTop(
            label: termLabel(term),
            figure: held.isNotEmpty ? '${held.length} held for fees' : (nobody.isNotEmpty ? '${nobody.length} not reached' : 'Every family told'),
            note: '${familiesTold(f).told} of ${familiesTold(f).of} told${released.isEmpty ? '' : ' · ${released.length} sent once cleared'}',
          ),
          if (held.isNotEmpty)
            TkSection(
              title: 'Held for fees',
              children: [
                for (final n in held)
                  TkListRow(
                    title: str(n['name']),
                    letters: str(n['name']),
                    sub: noticeLine(n, naira),
                    subLines: 3,
                    trailing: _auth.can('school.approve')
                        ? TkTextButton(
                            label: 'Clear',
                            semantics: 'Clear ${str(n['name'])} by override',
                            onTap: () => _sheet(OverrideSheet(auth: _auth, term: str(mapOf(c['term'])?['id']), student: {'id': n['student_id'], 'name': n['name'], 'class': c['class']})),
                          )
                        : (_auth.can('school.manage') && kobo(n['balance_kobo']) > 0
                              ? TkTextButton(
                                  label: 'Remind',
                                  semantics: 'Remind the family',
                                  onTap: () => _sheet(
                                    RemindSheet(
                                      auth: _auth,
                                      students: [
                                        {'student_id': n['student_id'], 'name': n['name']},
                                      ],
                                      balances: [kobo(n['balance_kobo'])],
                                    ),
                                  ),
                                )
                              : null),
                    // The student's page reads the school's records (school.read).
                    onTap: _auth.can('school.read') ? () => pushSchool<void>(context, StudentPage(auth: _auth, id: str(n['student_id']))).then((_) => _load()) : null,
                  ),
              ],
            ),
          if (nobody.isNotEmpty)
            TkSection(
              title: 'Can’t be reached',
              children: [
                for (final n in nobody)
                  TkListRow(
                    title: str(n['name']),
                    letters: str(n['name']),
                    sub: noticeLine(n, naira),
                    trailing: _auth.can('school.read')
                        ? TkTextButton(
                            label: 'Add a phone',
                            semantics: 'Add a guardian’s phone',
                            onTap: () => pushSchool<void>(context, StudentPage(auth: _auth, id: str(n['student_id']))).then((_) => _load()),
                          )
                        : null,
                  ),
              ],
            ),
          if (released.isNotEmpty)
            TkSection(
              title: 'Sent since, once cleared',
              children: [for (final n in released) TkListRow(title: str(n['name']), letters: str(n['name']), sub: noticeLine(n, naira))],
            ),
          if (held.isNotEmpty)
            TkSection(
              title: 'What the family was told',
              children: const [
                TkListRow(
                  title: 'The result is ready: see the bursar',
                  sub: 'No score, grade or average goes to them until fees are cleared; then the result goes by itself.',
                  icon: 'b-whatsapp',
                  subLines: 3,
                ),
              ],
            ),
        ],
      ],
    );
  }
}
