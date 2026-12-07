// Results set-up on the phone (docs/spec/school-results.md 4; step R9): the
// assessments and their marks, the grades and pass mark, the rules
// (positions, ties, a missed exam, holding results for fees), the head's
// comments by average, the school's subjects, each class's subjects and
// teachers, what teachers rate, and the report card (head, signature,
// address, a sample). The same requests as the web's set-up page; the
// server checks every rule and says what is wrong.

import 'package:flutter/widgets.dart';
import 'package:image_picker/image_picker.dart' show ImagePicker, ImageSource;

import '../app/auth.dart';
import '../app/lock.dart' show stepOut;
import '../chat/approve.dart' show TkTextBox;
import '../chat/groups.dart' show askSure, pickOneOf;
import '../kit/forms.dart' show TkSwitch, errorWords;
import '../kit/kit.dart';
import '../kit/list.dart' show TkLoading;
import '../kit/mobile.dart';
import '../kit/page.dart';
import '../kit/sheet.dart' show TkCta, TkKitField, TkPickBox, showTkSheet;
import '../theme/look.dart';
import '../kit/look.dart' show TkCallout, TkSquare;
import 'results_parts.dart';
import 'results_words.dart';
import 'school_tab.dart' show pushSchool, said;
import 'school_words.dart';

/// A signature picture from the phone's photos (a test stands in for it).
Future<({List<int> bytes, String type})?> Function() pickSignature = () async {
  final x = await stepOut(() => ImagePicker().pickImage(source: ImageSource.gallery, maxWidth: 1200, imageQuality: 90));
  if (x == null) return null;
  final png = x.name.toLowerCase().endsWith('.png');
  return (bytes: await x.readAsBytes(), type: png ? 'image/png' : 'image/jpeg');
};

class ResultsSetupPage extends StatefulWidget {
  const ResultsSetupPage({super.key, required this.auth});
  final Auth auth;

  @override
  State<ResultsSetupPage> createState() => _ResultsSetupPageState();
}

class _ResultsSetupPageState extends State<ResultsSetupPage> {
  Map<String, dynamic>? _setup;
  List<Map<String, dynamic>>? _subjects;
  List<Map<String, dynamic>>? _classes;
  Map<String, Map<String, dynamic>> _classSubjects = const {};
  Map<String, dynamic>? _cards;
  String? _error;

  Auth get _auth => widget.auth;
  bool get _manage => _auth.resultsManage;

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load() async {
    try {
      final t = _auth.transport;
      final s = mapOf(await t.send('GET', '$resultsApi/setup'));
      final subs = mapOf(await t.send('GET', '$resultsApi/subjects'));
      // The school's classes need school.read; someone who only sets
      // results up reads them from the term's results classes instead.
      final cls = _auth.can('school.read')
          ? mapOf(await t.send('GET', '$schoolApi/classes'))
          : {
              'classes': [
                for (final c in maps(mapOf(await t.send('GET', '$resultsApi/classes'))?['classes'])) {'id': c['class_id'], 'label': c['class']},
              ],
            };
      Map<String, dynamic>? cards;
      try {
        cards = mapOf(await t.send('GET', '$resultsApi/cards/setup'));
      } on Object {
        cards = null;
      }
      final classes = maps(cls?['classes']);
      final each = <String, Map<String, dynamic>>{};
      for (final c in classes) {
        try {
          final x = mapOf(await t.send('GET', '$resultsApi/classes/${Uri.encodeComponent(str(c['id']))}/subjects'));
          if (x != null) each[str(c['id'])] = x;
        } on Object {
          // A class not read is shown without its line.
        }
      }
      if (mounted) setState(() => (_setup = mapOf(s?['setup']), _subjects = maps(subs?['subjects']), _classes = classes, _classSubjects = each, _cards = cards, _error = null));
    } on Object catch (e) {
      if (mounted) setState(() => _error = errorWords(e));
    }
  }

  /// A save in flight: the set-up is saved whole, so one at a time, each
  /// from the set-up as the last one left it (two quick switches never
  /// undo each other).
  bool _saving = false;

  /// The roles the first save added, said until the page is left.
  String _roles = '';

  /// The whole set-up, with [change] made, saved as the web saves it.
  Future<bool> _put(Map<String, dynamic> change) async {
    if (_saving) {
      said(context, 'Still saving the last change: try again in a moment', error: true);
      return false;
    }
    final was = _setup;
    final s = {...?_setup, ...change};
    setState(() => (_saving = true, _setup = s));
    final body = {
      for (final k in ['assessments', 'scale', 'pass_mark', 'ratings', 'show_positions', 'ties', 'missed_exam', 'withhold', 'comment_templates']) k: s[k],
    };
    try {
      final r = mapOf(await _auth.transport.send('PUT', '$resultsApi/setup', body: body));
      if (!mounted) return false;
      setState(() => (_setup = mapOf(r?['setup']) ?? s, _saving = false));
      final roles = strs(r?['roles_added']);
      // The first save adds the results roles: said where it stays, as the web.
      if (roles.isNotEmpty) setState(() => _roles = rolesAddedLine(roles));
      said(context, 'Saved');
      return true;
    } on Object catch (e) {
      if (mounted) {
        setState(() => (_setup = was, _saving = false));
        said(context, errorWords(e), error: true);
      }
      return false;
    }
  }

  Future<void> _rows(
    String title,
    String key,
    List<_Col> cols, {
    String? extraLabel,
    String? extraKey,
    String? note,
    String Function(List<Map<String, String>> rows, String? extra)? check,
    int? most,
  }) async {
    final s = _setup;
    if (s == null) return;
    await pushSchool<void>(
      context,
      _RowsPage(
        title: title,
        cols: cols,
        rows: [
          for (final r in maps(s[key])) {for (final c in cols) c.key: r[c.key] == null ? '' : (r[c.key] is num ? num2(r[c.key]) : str(r[c.key]))},
        ],
        extraLabel: extraLabel,
        extra: extraKey == null ? null : num2(s[extraKey]),
        note: note,
        check: check,
        most: most,
        onSave: (rows, extra) => _put({
          key: [
            for (final r in rows) {for (final c in cols) c.key: c.number ? num.tryParse(r[c.key]!.trim()) : r[c.key]!.trim()},
          ],
          ?extraKey: num.tryParse(extra ?? ''),
        }),
      ),
    );
  }

  Future<void> _ratings() async {
    final s = _setup;
    if (s == null) return;
    await pushSchool<void>(
      context,
      _RowsPage(
        title: 'What teachers rate',
        cols: const [_Col('name', 'Trait')],
        rows: [
          for (final r in strs(s['ratings'])) {'name': r},
        ],
        note: 'Each is rated 1 to 5 on the report card: ${ratingWords.first} to ${ratingWords.last}.',
        check: (rows, _) => ratingsProblem([for (final r in rows) r['name']!]),
        most: 12,
        onSave: (rows, _) => _put({
          'ratings': [
            for (final r in rows)
              if (r['name']!.trim().isNotEmpty) r['name']!.trim(),
          ],
        }),
      ),
    );
  }

  Future<void> _subject([Map<String, dynamic>? x]) async {
    final done = await showTkSheet<bool>(
      context,
      (_) => TkAppLook(
        child: _SubjectSheet(auth: _auth, subject: x),
      ),
    );
    if (done == true) await _load();
  }

  Future<void> _cardsSetup() async {
    final done = await showTkSheet<bool>(
      context,
      (_) => TkAppLook(
        child: _CardSheet(auth: _auth, x: _cards ?? const {}),
      ),
    );
    if (done == true) await _load();
  }

  Future<void> _signature() async {
    final has = _cards?['signature'] == true;
    if (has) {
      final what = await pickOneOf(context, title: 'Signature', icon: 'b-note', choices: const [('new', 'Choose a new picture', ''), ('remove', 'Remove it', 'Cards show no signature')]);
      if (what == null || !mounted) return;
      if (what == 'remove') {
        try {
          await _auth.transport.send('DELETE', '$resultsApi/cards/signature');
          if (mounted) said(context, 'Signature removed');
        } on Object catch (e) {
          if (mounted) said(context, errorWords(e), error: true);
        }
        await _load();
        return;
      }
    }
    final x = await pickSignature();
    if (x == null || !mounted) return;
    if (x.bytes.length > 300 * 1024) {
      said(context, 'The picture can be up to 300 KB: crop it to the signature', error: true);
      return;
    }
    try {
      await _auth.transport.sendFile('$resultsApi/cards/signature', bytes: x.bytes, type: x.type, method: 'PUT');
      if (mounted) said(context, 'Signature saved');
    } on Object catch (e) {
      if (mounted) said(context, errorWords(e), error: true);
    }
    await _load();
  }

  @override
  Widget build(BuildContext context) {
    final s = _setup;
    final cards = _cards;
    return TkPageScreen(
      title: 'Results set-up',
      backLabel: 'Back to Results',
      onRefresh: _load,
      description: 'How the school scores and grades, its subjects, teachers and report card.',
      learnMore: const TkLearnMore(title: 'Results set-up', paragraphs: [
        'How the school scores and grades, its subjects and who teaches them, and its report card.',
        'Changed any time before a term’s first upload; after it, for the terms to come.',
      ]),
      children: [
        if (_error != null) resultsError(_error!, _load),
        if (s == null && _error == null) const TkLoading(rows: 6, label: 'Loading the set-up…'),
        if (s != null) ...[
          if (_roles.isNotEmpty)
            TkCallout(
              leading: TkSquare('b-people', color: TkLook.of(context).teal),
              title: 'Saved',
              sub: _roles,
              subLines: 3,
              color: TkLook.of(context).teal,
            ),
          if (s['saved'] != true)
            TkCallout(
              leading: TkSquare('b-note', color: TkLook.of(context).orange),
              title: 'The usual Nigerian school settings',
              sub: _manage ? 'Not saved yet: change what your school does differently, and the first change saves them all.' : 'Not saved yet: whoever sets results up saves them.',
              subLines: 3,
              color: TkLook.of(context).orange,
            ),
          TkSection(
            title: 'Assessments',
            trailing: _manage
                ? TkTextButton(
                    label: 'Change',
                    semantics: 'Change the assessments',
                    onTap: () => _rows(
                      'Assessments',
                      'assessments',
                      const [_Col('name', 'Name'), _Col('max', 'Most marks', number: true)],
                      note: 'In order, the exam last. They must add up to 100.',
                      check: (rows, _) => assessmentsProblem(rows),
                      most: 6,
                    ),
                  )
                : null,
            children: [
              TkListRow(
                title: [for (final a in maps(s['assessments'])) str(a['name'])].join(' · '),
                sub: '${[for (final a in maps(s['assessments'])) num2(a['max'])].join(' · ')}, adding up to 100',
                icon: 'b-list',
              ),
            ],
          ),
          TkSection(
            title: 'Grades',
            trailing: _manage
                ? TkTextButton(
                    label: 'Change',
                    semantics: 'Change the grades',
                    onTap: () => _rows(
                      'Grades',
                      'scale',
                      const [_Col('from', 'From', number: true), _Col('to', 'To', number: true), _Col('grade', 'Grade'), _Col('word', 'Word')],
                      extraLabel: 'Pass mark',
                      extraKey: 'pass_mark',
                      note: 'From the highest down, 0 to 100 with no gaps or overlaps.',
                      check: scaleProblem,
                      most: 12,
                    ),
                  )
                : null,
            children: [
              for (final b in maps(s['scale'])) TkListRow(title: '${str(b['grade'])} · ${num2(b['from'])}–${num2(b['to'])}', sub: str(b['word']), icon: 'b-check-ring'),
              TkListRow(title: 'Pass mark', icon: 'b-check', amount: num2(s['pass_mark'])),
            ],
          ),
          TkSection(
            title: 'Rules',
            children: [
              TkListRow(
                title: 'Class positions',
                icon: 'b-bars',
                chevron: false,
                trailing: TkSwitch(label: 'Class positions', on: s['show_positions'] == true, onChanged: _manage ? (v) => _put({'show_positions': v}) : null),
              ),
              // Ties only matter while positions are shown.
              if (s['show_positions'] == true)
                TkListRow(
                  title: 'On a tie',
                  icon: 'b-sort',
                  sub: tiesWords[str(s['ties'])] ?? str(s['ties']),
                  onTap: _manage
                      ? () async {
                          final v = await pickOneOf(context, title: 'On a tie', value: str(s['ties']), choices: [for (final e in tiesWords.entries) (e.key, e.value, '')]);
                          if (v != null) await _put({'ties': v});
                        }
                      : null,
                ),
              TkListRow(
                title: 'A missed exam',
                icon: 'b-clock',
                sub: missedWords[str(s['missed_exam'])] ?? str(s['missed_exam']),
                onTap: _manage
                    ? () async {
                        final v = await pickOneOf(context, title: 'A missed exam', value: str(s['missed_exam']), choices: [for (final e in missedWords.entries) (e.key, e.value, '')]);
                        if (v != null) await _put({'missed_exam': v});
                      }
                    : null,
              ),
              TkListRow(
                title: 'Hold for fees',
                sub: 'Uncleared families see the bursar',
                icon: 'b-lock',
                chevron: false,
                trailing: TkSwitch(label: 'Hold results until fees are cleared', on: s['withhold'] == true, onChanged: _manage ? (v) => _put({'withhold': v}) : null),
              ),
            ],
          ),
          TkSection(
            title: 'Head’s comments',
            trailing: _manage
                ? TkTextButton(
                    label: 'Change',
                    semantics: 'Change the head’s comments by average',
                    onTap: () => _rows(
                      'Head’s comments',
                      'comment_templates',
                      const [_Col('from', 'From', number: true), _Col('to', 'To', number: true), _Col('text', 'Comment', wide: true)],
                      note: 'A student with no head’s comment takes the one for their average when the class is approved; the head can write their own.',
                      check: (rows, _) => templatesProblem(rows),
                      most: maxTemplates,
                    ),
                  )
                : null,
            empty: 'None: the head writes each one.',
            children: [for (final c in maps(s['comment_templates'])) TkListRow(title: '${num2(c['from'])}–${num2(c['to'])}', sub: str(c['text']), icon: 'b-note')],
          ),
          TkSection(
            title: 'Subjects',
            count: _subjects?.length,
            trailing: _manage ? TkTextButton(label: 'Add', semantics: 'Add a subject', onTap: _subject) : null,
            empty: 'No subjects yet.',
            children: [
              for (final x in _subjects ?? const <Map<String, dynamic>>[])
                TkListRow(
                  title: str(x['name']),
                  icon: 'b-note',
                  sub: [if (str(x['short_name']).isNotEmpty) str(x['short_name']), count(kobo(x['classes']), 'class', 'classes')].join(' · '),
                  onTap: _manage ? () => _subject(x) : null,
                ),
            ],
          ),
          TkSection(
            title: 'Subjects and teachers',
            empty: 'No classes yet: add them in Classes, terms and fees.',
            children: [
              for (final c in _classes ?? const <Map<String, dynamic>>[])
                () {
                  final x = _classSubjects[str(c['id'])];
                  final n = maps(x?['subjects']).length;
                  final teacher = str(mapOf(x?['class_teacher'])?['name']);
                  return TkListRow(
                    title: str(c['label']),
                    letters: str(c['label']),
                    sub: x == null ? '' : '${count(n, 'subject')} · ${teacher.isEmpty ? 'no class teacher' : 'class teacher $teacher'}',
                    subColor: x != null && (n == 0 || teacher.isEmpty) ? TkLook.of(context).orangeInk : null,
                    onTap: () => pushSchool<void>(context, ClassSubjectsPage(auth: _auth, classId: str(c['id']), label: str(c['label']))).then((_) => _load()),
                  );
                }(),
            ],
          ),
          TkSection(
            title: 'What teachers rate',
            trailing: _manage ? TkTextButton(label: 'Change', semantics: 'Change what teachers rate', onTap: _ratings) : null,
            empty: 'Nothing rated.',
            children: [if (strs(s['ratings']).isNotEmpty) TkListRow(title: strs(s['ratings']).join(', '), icon: 'b-check-ring', titleLines: 3)],
          ),
          if (cards != null)
            TkSection(
              title: 'Report cards',
              children: [
                TkListRow(
                  title: 'Head teacher',
                  icon: 'b-person',
                  sub: str(cards['head_name']).isEmpty ? 'Not set' : [str(cards['head_name']), str(cards['head_title'])].where((x) => x.isNotEmpty).join(' · '),
                  trailing: _manage ? TkTextButton(label: 'Change', semantics: 'Change the head teacher', onTap: _cardsSetup) : null,
                ),
                TkListRow(
                  title: 'Address and phone',
                  icon: 'b-pin',
                  sub: str(cards['address']).isEmpty ? 'Not set' : str(cards['address']),
                  trailing: _manage ? TkTextButton(label: 'Change', semantics: 'Change the address', onTap: _cardsSetup) : null,
                ),
                TkListRow(
                  title: 'Signature',
                  icon: 'b-note',
                  sub: cards['signature'] == true ? 'A picture, on every card' : 'None',
                  trailing: _manage ? TkTextButton(label: cards['signature'] == true ? 'Change' : 'Add', semantics: 'Change the signature', onTap: _signature) : null,
                ),
                TkListRow(
                  title: 'Next term begins',
                  icon: 'b-calendar',
                  subLines: 3,
                  sub: str(cards['next_term']).isNotEmpty
                      ? '${str(cards['next_term'])}, from Classes, terms and fees'
                      : 'Next term has no dates yet',
                ),
                TkListRow(
                  title: 'A sample card',
                  icon: 'b-eye',
                  sub: 'With made-up scores',
                  trailing: TkTextButton(
                    label: 'See',
                    semantics: 'See a sample report card',
                    onTap: () => handOffFrom(context, _auth, '$resultsApi/cards/sample', 'sample-report-card.pdf', 'application/pdf'),
                  ),
                ),
              ],
            ),
        ],
      ],
    );
  }
}

class _Col {
  const _Col(this.key, this.label, {this.number = false, this.wide = false});
  final String key;
  final String label;
  final bool number;
  final bool wide;
}

/// A list of rows to change (assessments, grades, comments, traits): each
/// row's fields, Add and Remove, and Save.
class _RowsPage extends StatefulWidget {
  const _RowsPage({required this.title, required this.cols, required this.rows, required this.onSave, this.extraLabel, this.extra, this.note, this.check, this.most});
  final String title;
  final List<_Col> cols;
  final List<Map<String, String>> rows;
  final String? extraLabel;
  final String? extra;
  final String? note;

  /// What is wrong with the rows as typed ('' when they can be saved), the
  /// web's checks, so the school sees it before saving.
  final String Function(List<Map<String, String>> rows, String? extra)? check;

  /// The most rows the server takes.
  final int? most;
  final Future<bool> Function(List<Map<String, String>> rows, String? extra) onSave;

  @override
  State<_RowsPage> createState() => _RowsPageState();
}

class _RowsPageState extends State<_RowsPage> {
  late final List<Map<String, TextEditingController>> _rows = [for (final r in widget.rows) _row(r)];
  late final _extra = TextEditingController(text: widget.extra ?? '')..addListener(_changed);
  bool _busy = false;

  Map<String, TextEditingController> _row([Map<String, String>? r]) => {for (final c in widget.cols) c.key: TextEditingController(text: r?[c.key] ?? '')..addListener(_changed)};

  void _changed() => setState(() {});

  List<Map<String, String>> get _typed => [
    for (final r in _rows) {for (final e in r.entries) e.key: e.value.text},
  ];

  String get _problem => widget.check?.call(_typed, widget.extraLabel == null ? null : _extra.text.trim()) ?? '';

  void _remove(int i) {
    final gone = _rows.removeAt(i);
    for (final c in gone.values) {
      c.dispose();
    }
    setState(() {});
  }

  @override
  void dispose() {
    for (final r in _rows) {
      for (final c in r.values) {
        c.dispose();
      }
    }
    _extra.dispose();
    super.dispose();
  }

  Future<void> _save() async {
    setState(() => _busy = true);
    final ok = await widget.onSave(_typed, widget.extraLabel == null ? null : _extra.text.trim());
    if (!mounted) return;
    if (ok) {
      Navigator.of(context).pop();
    } else {
      setState(() => _busy = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    final look = TkLook.of(context);
    final problem = _problem;
    final full = widget.most != null && _rows.length >= widget.most!;
    return TkPageScreen(
      title: widget.title,
      backLabel: 'Back to Results set-up',
      description: widget.note,
      foot: TkCta(label: _busy ? 'Saving…' : 'Save', onTap: _busy || problem.isNotEmpty ? null : _save),
      children: [
        if (problem.isNotEmpty)
          TkCallout(
            leading: TkSquare('b-alert', color: look.orange),
            title: problem,
            color: look.orange,
            subLines: 3,
          ),
        for (var i = 0; i < _rows.length; i++)
          TkFormGroup(
            title: '${widget.title.endsWith('s') ? widget.title.substring(0, widget.title.length - 1) : widget.title} ${i + 1}',
            children: [
              Row(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  for (final c in widget.cols.where((c) => !c.wide)) ...[
                    Expanded(
                      flex: c.number ? 2 : 3,
                      child: TkKitField(
                        label: c.label,
                        child: TkTextBox(controller: _rows[i][c.key]!, size: 15, height: 46),
                      ),
                    ),
                    if (c != widget.cols.where((c) => !c.wide).last) const SizedBox(width: 8),
                  ],
                ],
              ),
              for (final c in widget.cols.where((c) => c.wide))
                TkKitField(
                  label: c.label,
                  child: TkTextBox(controller: _rows[i][c.key]!, lines: 2, max: 500, size: 15, height: 70),
                ),
              Align(
                alignment: Alignment.centerLeft,
                child: TkTextButton(label: 'Remove', danger: true, semantics: 'Remove row ${i + 1}', onTap: () => _remove(i)),
              ),
            ],
          ),
        if (!full) ResultsActions([('Add one', 'Add a row', () => setState(() => _rows.add(_row())))]),
        if (widget.extraLabel != null)
          TkFormGroup(
            children: [
              TkKitField(
                label: widget.extraLabel!,
                child: TkTextBox(controller: _extra, digits: 3, size: 15, height: 46),
              ),
            ],
          ),
      ],
    );
  }
}

class _SubjectSheet extends StatefulWidget {
  const _SubjectSheet({required this.auth, this.subject});
  final Auth auth;
  final Map<String, dynamic>? subject;

  @override
  State<_SubjectSheet> createState() => _SubjectSheetState();
}

class _SubjectSheetState extends State<_SubjectSheet> {
  late final _name = TextEditingController(text: str(widget.subject?['name']));
  late final _short = TextEditingController(text: str(widget.subject?['short_name']));
  bool _busy = false;

  @override
  void initState() {
    super.initState();
    _name.addListener(() => setState(() {}));
  }

  @override
  void dispose() {
    _name.dispose();
    _short.dispose();
    super.dispose();
  }

  Future<void> _run(Future<void> Function() f, String done) async {
    setState(() => _busy = true);
    try {
      await f();
      if (!mounted) return;
      said(context, done);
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
    final x = widget.subject;
    final body = {'name': _name.text.trim(), 'short_name': _short.text.trim()};
    final t = widget.auth.transport;
    return TkFormSheet(
      title: x == null ? 'Add a subject' : 'Change ${str(x['name'])}',
      action: _busy ? 'Saving…' : 'Save',
      onAction: _busy || _name.text.trim().isEmpty
          ? null
          : () => _run(() => x == null ? t.send('POST', '$resultsApi/subjects', body: body) : t.send('PUT', '$resultsApi/subjects/${Uri.encodeComponent(str(x['id']))}', body: body), 'Subject saved'),
      second: x == null ? 'Cancel' : 'Remove',
      secondDanger: x != null,
      onSecond: x == null
          ? () => Navigator.of(context).pop()
          : () async {
              final yes = await askSure(context, title: 'Remove ${str(x['name'])}?', body: 'Only a subject no class has, with no scores, can be removed.', ok: 'Remove', danger: true);
              if (yes) await _run(() => t.send('DELETE', '$resultsApi/subjects/${Uri.encodeComponent(str(x['id']))}'), 'Subject removed');
            },
      children: [
        TkFormGroup(
          children: [
            TkKitField(
              label: 'Name',
              child: TkTextBox(controller: _name, max: 80, size: 15, height: 46, hint: 'Basic Science'),
            ),
            TkKitField(
              label: 'Short name (optional)',
              hint: 'As a sheet’s heading may say it.',
              child: TkTextBox(controller: _short, max: 20, size: 15, height: 46, hint: 'B.Sc'),
            ),
          ],
        ),
      ],
    );
  }
}

class _CardSheet extends StatefulWidget {
  const _CardSheet({required this.auth, required this.x});
  final Auth auth;
  final Map<String, dynamic> x;

  @override
  State<_CardSheet> createState() => _CardSheetState();
}

class _CardSheetState extends State<_CardSheet> {
  late final _name = TextEditingController(text: str(widget.x['head_name']));
  late final _title = TextEditingController(text: str(widget.x['head_title']));
  late final _address = TextEditingController(text: str(widget.x['address']));
  bool _busy = false;

  @override
  void dispose() {
    _name.dispose();
    _title.dispose();
    _address.dispose();
    super.dispose();
  }

  Future<void> _save() async {
    setState(() => _busy = true);
    try {
      await widget.auth.transport.send('PUT', '$resultsApi/cards/setup', body: {'address': _address.text.trim(), 'head_name': _name.text.trim(), 'head_title': _title.text.trim()});
      if (!mounted) return;
      said(context, 'Report card saved');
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
    title: 'The report card',
    crumb: 'The school’s name, logo and colour come from its look',
    action: _busy ? 'Saving…' : 'Save',
    onAction: _busy ? null : _save,
    second: 'Cancel',
    onSecond: () => Navigator.of(context).pop(),
    children: [
      TkFormGroup(
        children: [
          TkKitField(
            label: 'Head teacher',
            child: TkTextBox(controller: _name, max: 80, size: 15, height: 46, hint: 'Mrs N. Eze'),
          ),
          TkKitField(
            label: 'Their title',
            child: TkTextBox(controller: _title, max: 60, size: 15, height: 46, hint: 'Principal'),
          ),
          TkKitField(
            label: 'Address and phone',
            child: TkTextBox(controller: _address, lines: 2, max: 200, size: 15, height: 70),
          ),
        ],
      ),
    ],
  );
}

// --- A class's subjects and teachers ---

class ClassSubjectsPage extends StatefulWidget {
  const ClassSubjectsPage({super.key, required this.auth, required this.classId, required this.label});
  final Auth auth;
  final String classId;
  final String label;

  @override
  State<ClassSubjectsPage> createState() => _ClassSubjectsPageState();
}

class _ClassSubjectsPageState extends State<ClassSubjectsPage> {
  Map<String, dynamic>? _x;
  List<Map<String, dynamic>> _all = const [];
  List<Map<String, dynamic>> _staff = const [];
  Map<String, String?> _taken = {};
  String _classTeacher = '';
  String? _error;
  bool _busy = false;
  bool _dirty = false;

  Auth get _auth => widget.auth;
  bool get _manage => _auth.resultsManage;

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load() async {
    try {
      final t = _auth.transport;
      final x = mapOf(await t.send('GET', '$resultsApi/classes/${Uri.encodeComponent(widget.classId)}/subjects'));
      final all = maps(mapOf(await t.send('GET', '$resultsApi/subjects'))?['subjects']);
      final staff = _manage ? maps(mapOf(await t.send('GET', '$resultsApi/staff'))?['staff']) : <Map<String, dynamic>>[];
      if (!mounted) return;
      setState(() {
        _x = x;
        _all = all;
        _staff = staff;
        _taken = {for (final s in maps(x?['subjects'])) str(s['subject_id']): str(mapOf(s['teacher'])?['user_id']).isEmpty ? null : str(mapOf(s['teacher'])?['user_id'])};
        _classTeacher = str(mapOf(x?['class_teacher'])?['user_id']);
        _error = null;
        _dirty = false;
      });
    } on Object catch (e) {
      if (mounted) setState(() => _error = errorWords(e));
    }
  }

  String _name(String? id) {
    if (id == null || id.isEmpty) return '';
    final p = _staff.where((s) => str(s['user_id']) == id).firstOrNull;
    if (p != null) return str(p['name']);
    for (final s in maps(_x?['subjects'])) {
      if (str(mapOf(s['teacher'])?['user_id']) == id) return str(mapOf(s['teacher'])?['name']);
    }
    if (str(mapOf(_x?['class_teacher'])?['user_id']) == id) return str(mapOf(_x?['class_teacher'])?['name']);
    return '';
  }

  Future<String?> _pickPerson(String title, String? value) => pickOneOf(
    context,
    title: title,
    icon: 'b-person',
    value: value ?? '',
    searchHint: _staff.length > 8 ? 'Search the staff' : null,
    choices: [('', 'Nobody yet', ''), for (final s in _staff) (str(s['user_id']), str(s['name']), '')],
  );

  Future<void> _save() async {
    setState(() => _busy = true);
    try {
      await _auth.transport.send(
        'PUT',
        '$resultsApi/classes/${Uri.encodeComponent(widget.classId)}/subjects?session=${Uri.encodeComponent(str(_x?['session_id']))}',
        body: {
          'class_teacher_user_id': _classTeacher.isEmpty ? null : _classTeacher,
          'subjects': [
            for (final s in _all)
              if (_taken.containsKey(str(s['id']))) {'subject_id': str(s['id']), 'teacher_user_id': _taken[str(s['id'])]},
          ],
        },
      );
      if (!mounted) return;
      said(context, 'Class saved');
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
    final x = _x;
    final taken = _all.where((s) => _taken.containsKey(str(s['id']))).toList();
    final left = _all.where((s) => !_taken.containsKey(str(s['id']))).toList();
    return TkPageScreen(
      title: widget.label,
      backLabel: 'Back to Results set-up',
      description: 'The class’s subjects this session and who teaches each.',
      learnMore: const TkLearnMore(title: 'Subjects and teachers', paragraphs: [
        'The class’s subjects for the session and who teaches each.',
        'A subject teacher may download and upload their subject’s sheet for this class; the class teacher fills in comments, attendance and ratings.',
      ]),
      foot: _manage && x != null ? TkCta(label: _busy ? 'Saving…' : 'Save', onTap: _busy || !_dirty ? null : _save) : null,
      children: [
        if (_error != null) resultsError(_error!, _load),
        if (x == null && _error == null) const TkLoading(rows: 5, label: 'Loading the class…'),
        if (x != null) ...[
          TkFormGroup(
            title: '${str(x['session'])} session',
            children: [
              TkKitField(
                label: 'Class teacher',
                field: false,
                child: TkPickBox(
                  label: 'Class teacher',
                  shown: _name(_classTeacher).isEmpty ? 'Nobody yet' : _name(_classTeacher),
                  onTap: () async {
                    if (!_manage) return;
                    final id = await _pickPerson('Class teacher', _classTeacher);
                    if (id != null) setState(() => (_classTeacher = id, _dirty = true));
                  },
                ),
              ),
            ],
          ),
          TkSection(
            title: 'Subjects',
            count: taken.length,
            trailing: _manage && left.isNotEmpty
                ? TkTextButton(
                    label: 'Add',
                    semantics: 'Add a subject to the class',
                    onTap: () async {
                      final id = await pickOneOf(context, title: 'Add a subject', icon: 'b-note', choices: [for (final s in left) (str(s['id']), str(s['name']), '')]);
                      if (id != null) setState(() => (_taken[id] = null, _dirty = true));
                    },
                  )
                : null,
            empty: _all.isEmpty ? 'Add the school’s subjects first, in Results set-up.' : 'No subjects yet: Add.',
            children: [
              for (final s in taken)
                () {
                  final who = _name(_taken[str(s['id'])]);
                  return TkListRow(
                    title: str(s['name']),
                    icon: 'b-note',
                    sub: who.isEmpty ? 'No teacher yet' : who,
                    subColor: who.isEmpty ? TkLook.of(context).orangeInk : null,
                    trailing: _manage
                        ? TkTextButton(
                            label: who.isEmpty ? 'Pick' : 'Change',
                            semantics: 'Choose the ${str(s['name'])} teacher',
                            onTap: () async {
                              final id = await pickOneOf(
                                context,
                                title: str(s['name']),
                                icon: 'b-person',
                                value: _taken[str(s['id'])] ?? '',
                                searchHint: _staff.length > 8 ? 'Search the staff' : null,
                                choices: [('', 'Nobody yet', ''), for (final p in _staff) (str(p['user_id']), str(p['name']), ''), ('-', 'Take it off the class', '')],
                              );
                              if (id == null) return;
                              setState(() {
                                if (id == '-') {
                                  _taken.remove(str(s['id']));
                                } else {
                                  _taken[str(s['id'])] = id.isEmpty ? null : id;
                                }
                                _dirty = true;
                              });
                            },
                          )
                        : null,
                  );
                }(),
            ],
          ),
        ],
      ],
    );
  }
}
