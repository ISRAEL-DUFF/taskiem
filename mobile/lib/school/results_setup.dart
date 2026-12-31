// Results set-up on the phone (docs/spec/school-results.md 4; step R9): the
// assessments and their marks, the grades and pass mark, the rules
// (positions, ties, a missed exam, holding results for fees), the head's
// comments by average, the school's subjects, each class's subjects and
// teachers, what teachers rate, and the report card (head, signature,
// address, a sample). The same requests as the web's set-up page; the
// server checks every rule and says what is wrong.

import 'dart:async' show unawaited;

import 'package:flutter/widgets.dart';
import 'package:image_picker/image_picker.dart' show ImagePicker, ImageSource;

import '../app/auth.dart';
import '../app/lock.dart' show stepOut;
import '../chat/approve.dart' show TkTextBox;
import '../chat/thread.dart' show ChatHeadBar;
import '../chat/words.dart' show CardTone;
import '../kit/filters.dart' show TkChoiceChips;
import '../kit/icon.dart';
import '../kit/open.dart';
import '../kit/open_money.dart';
import '../kit/open_school.dart';
import '../kit/open_stock.dart';
import '../theme/theme.dart';
import '../chat/groups.dart' show askSure, pickOneOf;
import '../kit/forms.dart' show TkSwitch, errorWords;
import '../kit/list.dart' show TkLoading;
import '../kit/mobile.dart';
import '../kit/page.dart';
import '../kit/sheet.dart' show TkCta, TkKitField, TkPickBox;
import '../theme/look.dart';
import '../kit/look.dart' show TkCallout, TkSquare;
import 'results_parts.dart';
import 'results_words.dart';
import 'school_tab.dart' show pushSchool, said, schoolSheet;
import 'school_words.dart';

/// A signature picture from the phone's photos (a test stands in for it).
Future<({List<int> bytes, String type})?> Function() pickSignature = () async {
  final x = await stepOut(() => ImagePicker().pickImage(source: ImageSource.gallery, maxWidth: 1200, imageQuality: 90));
  if (x == null) return null;
  final png = x.name.toLowerCase().endsWith('.png');
  return (bytes: await x.readAsBytes(), type: png ? 'image/png' : 'image/jpeg');
};

class ResultsSetupPage extends StatelessWidget {
  const ResultsSetupPage({super.key, required this.auth});
  final Auth auth;

  // The open look (docs/spec/mobile-app-look.md, "The open look", "The school").
  @override
  Widget build(BuildContext context) => TkOpen(child: _ResultsSetupPageOpen(this));
}

class _ResultsSetupPageOpen extends StatefulWidget {
  const _ResultsSetupPageOpen(this.page);
  final ResultsSetupPage page;

  @override
  State<_ResultsSetupPageOpen> createState() => _ResultsSetupPageState();
}

class _ResultsSetupPageState extends State<_ResultsSetupPageOpen> {
  ResultsSetupPage get _page => widget.page;
  Map<String, dynamic>? _setup;
  List<Map<String, dynamic>>? _subjects;
  List<Map<String, dynamic>>? _classes;
  Map<String, Map<String, dynamic>> _classSubjects = const {};
  Map<String, dynamic>? _cards;

  /// What this term is scored with once its first scores are in; the last
  /// session's subjects this session's classes may start from.
  Map<String, dynamic>? _inUse, _last;
  bool _starting = false;
  String? _error;

  Auth get _auth => _page.auth;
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
      if (mounted) setState(() => (_setup = mapOf(s?['setup']), _subjects = maps(subs?['subjects']), _classes = classes, _classSubjects = each, _cards = cards, _inUse = mapOf(s?['this_term']), _last = mapOf(subs?['last_session']), _error = null));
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
      setState(() => (_setup = mapOf(r?['setup']) ?? s, _inUse = mapOf(r?['this_term']), _saving = false));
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

  /// The hold switched. Turning it off sends every held result, so it asks
  /// first, with the number as it is now.
  Future<void> _hold(bool on) async {
    if (!on) {
      final Map<String, dynamic>? held;
      try {
        held = mapOf(mapOf(await _auth.transport.send('GET', '$resultsApi/setup'))?['held']);
      } on Object catch (e) {
        if (mounted) said(context, errorWords(e), error: true);
        return;
      }
      if (!mounted) return;
      if (held == null || kobo(held['results']) > 0) {
        final yes = await askSure(
          context,
          title: 'Stop holding results back?',
          body: held == null ? 'Every held result is sent to its family at once. This can’t be undone.' : releaseWords(held),
          ok: 'Send them',
          icon: 'b-send',
          cancel: 'Keep holding',
        );
        if (!yes || !mounted) return;
      }
    }
    await _put({'withhold': on});
  }

  /// The set-up as it is now for this term too, asked first: while no class
  /// of the term is approved.
  Future<void> _useThisTerm(Map<String, dynamic> x) async {
    final yes = await askSure(context, title: 'Use the new set-up for ${str(x['term'])} too?', body: termChoiceWords(x), ok: 'Use it this term', icon: 'b-term');
    if (!yes || !mounted) return;
    try {
      final r = mapOf(await _auth.transport.send('POST', '$resultsApi/setup/this-term'));
      if (!mounted) return;
      setState(() => _inUse = mapOf(r?['this_term']));
      said(context, '${str(x['term'])} uses the new set-up');
    } on Object catch (e) {
      if (mounted) said(context, errorWords(e), error: true);
    }
  }

  /// This session's classes with nothing set take the last one's subjects
  /// and teachers, asked first.
  Future<void> _fromLast(Map<String, dynamic> x) async {
    final yes = await askSure(context, title: 'Start from ${str(x['from'])}?', body: fromLastWords(x), ok: 'Start from last session', icon: 'b-school');
    if (!yes || !mounted) return;
    setState(() => _starting = true);
    try {
      await _auth.transport.send('POST', '$resultsApi/subjects/from-last-session');
      if (mounted) said(context, 'Subjects and teachers set');
    } on Object catch (e) {
      if (mounted) said(context, errorWords(e), error: true);
    }
    await _load();
    if (mounted) setState(() => _starting = false);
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
    required String add,
    required String save,
    String fine = '',
    String extraHint = '',
    List<Map<String, String>> Function(List<Map<String, String>> rows)? whole,
    bool lastStays = false,
    String Function(List<Map<String, String>> rows)? say,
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
        add: add,
        save: save,
        fine: fine,
        extraHint: extraHint,
        whole: whole,
        lastStays: lastStays,
        say: say,
        onSave: (rows, extra) => _put({
          key: [
            for (final r in rows) {for (final e in r.entries) e.key: const {'max', 'from', 'to'}.contains(e.key) ? num.tryParse(e.value.trim()) : e.value.trim()},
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
        add: 'Add a trait',
        save: 'Save what teachers rate',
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
    // Part of it saved (its name, not a class) and the sheet put away: read
    // again all the same, so the page shows what is there now.
    var part = false;
    final done = await schoolSheet(
      context,
      _SubjectSheet(
        auth: _auth,
        subject: x,
        onPart: () => part = true,
        classes: [
          for (final c in _classes ?? const <Map<String, dynamic>>[])
            if (_classSubjects[str(c['id'])] case final now?) (id: str(c['id']), label: str(c['label']), now: now),
        ],
      ),
    );
    if (done || part) await _load();
  }

  Future<void> _head() async {
    if (await schoolSheet(context, _CardSheet(auth: _auth, x: _cards ?? const {}, head: true))) await _load();
  }

  Future<void> _address() async {
    if (await schoolSheet(context, _CardSheet(auth: _auth, x: _cards ?? const {}, head: false))) await _load();
  }

  Future<void> _signature() async {
    final has = _cards?['signature'] == true;
    if (has) {
      final what = await pickOneOf(context, open: true, title: 'Signature', icon: 'b-note', choices: const [('new', 'Choose a new picture', ''), ('remove', 'Remove it', 'Cards show no signature')]);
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
      description: 'How the school scores and grades, its subjects and who teaches them, and its report card. Changed any time before a term’s first upload; after it, for the terms to come.',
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
          if (_inUse case final x?) ...[
            if (maps(x['differs']).isEmpty)
              TkQuiet(thisTermWords(x))
            else
              Column(
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: [
                  TkSection(
                    title: 'What ${str(x['term'])} uses',
                    inset: 12,
                    trailing: x['may_use'] == true ? _change('Use the new one', 'Use the new set-up for this term too', () => _useThisTerm(x)) : null,
                    children: [for (final d in maps(x['differs'])) TkListRow(title: str(d['what']), leading: const SizedBox.shrink(), sub: '${str(d['term'])}. From next term: ${str(d['now'])}', subLines: 8)],
                  ),
                  const SizedBox(height: 14),
                  TkQuiet([thisTermWords(x), str(x['why'])].where((w) => w.isNotEmpty).join(' ')),
                ],
              ),
          ],
          TkSection(
            title: 'Assessments',
            trailing: _change('Change', 'Change the assessments', () => _rows(
              'Assessments',
              'assessments',
              const [_Col('name', 'Name'), _Col('max', 'Most marks', number: true)],
              note: 'In order, the exam last: a new one goes before it. They must add up to 100.',
              lastStays: true,
              say: (rows) => examWords(rows, str(s['missed_exam'])),
              check: (rows, _) => assessmentsProblem(rows),
              most: 6,
              add: 'Add an assessment',
              save: 'Save the assessments',
              fine: 'They add up to 100',
            )),
            lead: TkMarksBar([for (final a in maps(s['assessments'])) (str(a['name']), a['max'] is num ? a['max'] as num : 0)]),
          ),
          TkSection(
            title: 'Grades',
            inset: 12,
            trailing: _change('Change', 'Change the grades', () => _rows(
              'Grades',
              'scale',
              // To is the next grade's From: only From is typed.
              const [_Col('grade', 'Grade', flex: 7), _Col('word', 'Word', flex: 15), _Col('from', 'From', number: true, flex: 8)],
              extraLabel: 'Pass mark',
              extraKey: 'pass_mark',
              extraHint: 'A score under it is shown in red.',
              note: 'From the highest down. Each runs up to the one above it, so 0 to 100 has no gaps or overlaps.',
              check: scaleProblem,
              most: 12,
              add: 'Add a grade',
              save: 'Save the grades',
              fine: '0 to 100 is covered',
              whole: scaleWhole,
            )),
            children: [
              for (final b in maps(s['scale']))
                TkListRow(
                  title: str(b['word']).isEmpty ? 'Grade ${str(b['grade'])}' : str(b['word']),
                  leading: SizedBox(
                    width: 30 * MediaQuery.textScalerOf(context).scale(10) / 10,
                    child: Text(str(b['grade']), maxLines: 1, softWrap: false, overflow: TextOverflow.visible, style: tkOpenType(str(b['grade']), size: 20, color: TkTheme.tokens(context).text)),
                  ),
                  status: '${num2(b['from'])} to ${num2(b['to'])}',
                ),
              TkListRow(title: 'Pass mark', leading: const SizedBox.shrink(), amount: num2(s['pass_mark'])),
            ],
          ),
          TkSection(
            title: 'Rules',
            inset: 12,
            children: [
              TkListRow(
                title: 'Show positions in class',
                titleLines: 2,
                leading: const SizedBox.shrink(),
                trailing: TkSwitch(label: 'Show positions in class', on: s['show_positions'] == true, onChanged: _manage ? (v) => _put({'show_positions': v}) : null),
              ),
              // Ties only matter while positions are shown.
              if (s['show_positions'] == true)
                TkListRow(
                  title: 'When two students tie',
                  titleLines: 2,
                  leading: const SizedBox.shrink(),
                  sub: tiesWords[str(s['ties'])] ?? str(s['ties']),
                  subLines: 3,
                  trailing: _manage ? const TkGoes() : null,
                  onTap: _manage
                      ? () async {
                          final v = await pickOneOf(context, open: true, title: 'When two students tie', value: str(s['ties']), choices: [for (final e in tiesWords.entries) (e.key, e.value, '')]);
                          if (v != null) await _put({'ties': v});
                        }
                      : null,
                ),
              TkListRow(
                title: 'A missed exam',
                leading: const SizedBox.shrink(),
                sub: missedWords[str(s['missed_exam'])] ?? str(s['missed_exam']),
                subLines: 3,
                trailing: _manage ? const TkGoes() : null,
                onTap: _manage
                    ? () async {
                        final v = await pickOneOf(context, open: true, title: 'A missed exam', value: str(s['missed_exam']), choices: [for (final e in missedWords.entries) (e.key, e.value, '')]);
                        if (v != null) await _put({'missed_exam': v});
                      }
                    : null,
              ),
              TkListRow(
                title: 'Hold results until fees are cleared',
                titleLines: 3,
                leading: const SizedBox.shrink(),
                sub: 'Not cleared: told to see the bursar',
                subLines: 3,
                trailing: TkSwitch(label: 'Hold results until fees are cleared', on: s['withhold'] == true, onChanged: _manage ? _hold : null),
              ),
            ],
          ),
          TkSection(
            title: 'Head’s comments by average',
            inset: 12,
            trailing: _change('Change', 'Change the head’s comments by average', () => _rows(
              'Head’s comments',
              'comment_templates',
              const [_Col('from', 'From', number: true), _Col('to', 'To', number: true), _Col('text', 'Comment', wide: true)],
              note: 'A student with no head’s comment takes the one for their average when the class is approved; the head can write their own.',
              check: (rows, _) => templatesProblem(rows),
              most: maxTemplates,
              add: 'Add a comment',
              save: 'Save the comments',
            )),
            empty: 'None: the head writes each one.',
            children: [for (final c in maps(s['comment_templates'])) TkListRow(title: '“${str(c['text'])}”', titleLines: 6, leading: const SizedBox.shrink(), status: '${num2(c['from'])} to ${num2(c['to'])}')],
          ),
          TkSection(
            title: 'Subjects',
            count: _subjects?.length,
            inset: 12,
            trailing: _change('Add', 'Add a subject', _subject),
            empty: 'No subjects yet.',
            children: [
              for (final x in _subjects ?? const <Map<String, dynamic>>[])
                TkListRow(
                  title: str(x['name']),
                  titleLines: 2,
                  leading: const SizedBox.shrink(),
                  sub: str(x['short_name']),
                  status: count(kobo(x['classes']), 'class', 'classes'),
                  onTap: _manage ? () => _subject(x) : null,
                ),
            ],
          ),
          if (_last case final x? when _manage)
            TkCallout(
              leading: TkSquare('b-school', color: TkLook.of(context).teal),
              title: 'Same as last session?',
              sub: '${count(kobo(x['classes']), 'class has', 'classes have')} no subjects yet for ${str(x['session'])}.',
              subLines: 3,
              color: TkLook.of(context).teal,
              under: true,
              button: _starting ? 'Setting…' : 'Start from ${str(x['from'])}',
              onPressed: _starting ? null : () => _fromLast(x),
            ),
          TkSection(
            title: 'Classes’ subjects and teachers',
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
                    sub: x == null ? '' : (teacher.isEmpty ? 'No class teacher' : 'Class teacher $teacher'),
                    subLines: 2,
                    subColor: x != null && teacher.isEmpty ? TkLook.of(context).orangeInk : null,
                    status: x == null ? null : count(n, 'subject'),
                    statusTone: n == 0 ? CardTone.warn : CardTone.plain,
                    onTap: () => pushSchool<void>(context, ClassSubjectsPage(auth: _auth, classId: str(c['id']), label: str(c['label']))).then((_) => _load()),
                  );
                }(),
            ],
          ),
          TkSection(
            title: 'What teachers rate, 1 to 5',
            inset: 12,
            trailing: _change('Change', 'Change what teachers rate', _ratings),
            empty: 'Nothing rated.',
            children: [for (final x in strs(s['ratings'])) TkListRow(title: x, titleLines: 2, leading: const SizedBox.shrink())],
          ),
          if (cards != null)
            TkSection(
              title: 'Report cards',
              inset: 56,
              children: [
                TkListRow(
                  title: 'Head teacher',
                  icon: 'b-person',
                  sub: str(cards['head_name']).isEmpty ? 'Not set' : [str(cards['head_name']), str(cards['head_title'])].where((x) => x.isNotEmpty).join(' · '),
                  trailing: _change('Change', 'Change the head teacher', _head),
                  alsoTaps: _manage ? _head : null,
                ),
                TkListRow(
                  title: 'Address and phone',
                  icon: 'b-pin',
                  sub: str(cards['address']).isEmpty ? 'Not set' : str(cards['address']),
                  subLines: 4,
                  trailing: _change('Change', 'Change the address', _address),
                  alsoTaps: _manage ? _address : null,
                ),
                TkListRow(
                  title: 'Signature',
                  icon: 'b-note',
                  sub: cards['signature'] == true ? 'A picture, on every card' : 'None',
                  trailing: _change(cards['signature'] == true ? 'Change' : 'Add', 'Change the signature', _signature),
                  alsoTaps: _manage ? _signature : null,
                ),
                TkListRow(
                  title: 'Next term begins',
                  icon: 'b-calendar',
                  subLines: 4,
                  sub: str(cards['next_term']).isNotEmpty
                      ? '${str(cards['next_term'])}, from Classes, terms and fees'
                      : 'Next term has no dates yet, so a card says nothing of when it begins. Add them in Classes, terms and fees.',
                ),
                TkListRow(
                  title: 'A sample card',
                  icon: 'b-eye',
                  sub: 'Your look, made-up scores',
                  trailing: TkInWords(label: 'See', semantics: 'See a sample report card', size: 15, onTap: _sample),
                  alsoTaps: _sample,
                ),
              ],
            ),
        ],
      ],
    );
  }

  void _sample() => handOffFrom(context, _auth, '$resultsApi/cards/sample', 'sample-report-card.pdf', 'application/pdf');

  /// An action in words at a section's or a row's end, for whoever sets
  /// results up.
  Widget? _change(String label, String semantics, VoidCallback onTap) => _manage ? TkInWords(label: label, semantics: semantics, size: 15, onTap: onTap) : null;
}

class _Col {
  const _Col(this.key, this.label, {this.number = false, this.wide = false, this.flex});
  final String key;
  final String label;
  final bool number;
  final bool wide;
  final int? flex;
}

/// A list of rows to change (assessments, grades, comments, traits): each
/// row's fields with an × at its end, Add, and Save.
class _RowsPage extends StatefulWidget {
  const _RowsPage({required this.title, required this.cols, required this.rows, required this.onSave, required this.add, required this.save, this.fine = '', this.extraLabel, this.extra, this.extraHint = '', this.note, this.check, this.most, this.whole, this.lastStays = false, this.say});
  final String title;
  final List<_Col> cols;
  final List<Map<String, String>> rows;
  final String? extraLabel;
  final String? extra;
  final String extraHint;
  final String? note;

  /// "Add a grade", "Save the grades", and what is said once nothing is
  /// wrong ("0 to 100 is covered").
  final String add, save, fine;

  /// A new row goes before the last (the assessments: the last is the exam).
  final bool lastStays;

  /// What the rows mean as they stand, said under them.
  final String Function(List<Map<String, String>> rows)? say;

  /// The rows as the server takes them, from those typed (a grade's To).
  final List<Map<String, String>> Function(List<Map<String, String>> rows)? whole;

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

  List<Map<String, String>> get _typed {
    final rows = [
      for (final r in _rows) {for (final e in r.entries) e.key: e.value.text},
    ];
    return widget.whole?.call(rows) ?? rows;
  }

  String get _problem => widget.check?.call(_typed, widget.extraLabel == null ? null : _extra.text.trim()) ?? '';

  void _remove(int i) {
    final gone = _rows.removeAt(i);
    setState(() {});
    // After the row is gone from the page: its boxes still hold them now.
    WidgetsBinding.instance.addPostFrameCallback((_) {
      for (final c in gone.values) {
        c.dispose();
      }
    });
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
  Widget build(BuildContext context) => TkOpen(child: Builder(builder: _open));

  Widget _box(int i, _Col c) => TkKitField(
    label: c.label,
    count: c.wide ? '${_rows[i][c.key]!.text.runes.length} of 300' : null,
    child: c.wide ? TkTextBox(controller: _rows[i][c.key]!, lines: 2, max: 300) : TkTextBox(controller: _rows[i][c.key]!, digits: c.number ? 3 : null, max: c.number ? null : 40),
  );

  Widget _open(BuildContext context) {
    final look = TkLook.of(context);
    final t = TkTheme.tokens(context);
    final large = MediaQuery.textScalerOf(context).scale(10) > 13;
    final problem = _problem;
    final colon = problem.indexOf(': ');
    final full = widget.most != null && _rows.length >= widget.most!;
    return TkPageScreen(
      title: widget.title,
      backLabel: 'Back to Results set-up',
      description: widget.note,
      foot: TkCta(label: _busy ? 'Saving…' : widget.save, onTap: _busy || problem.isNotEmpty ? null : _save),
      children: [
        TkFormGroup(
          children: [
            for (final (i, row) in _rows.indexed) ...[
              Row(
                key: ObjectKey(row),
                crossAxisAlignment: CrossAxisAlignment.center,
                children: [
                  Expanded(
                    child: large
                        ? Column(crossAxisAlignment: CrossAxisAlignment.stretch, children: [for (final c in widget.cols.where((c) => !c.wide)) Padding(padding: const EdgeInsets.only(bottom: 8), child: _box(i, c))])
                        : Row(
                            crossAxisAlignment: CrossAxisAlignment.start,
                            children: [
                              for (final (n, c) in widget.cols.where((c) => !c.wide).indexed) ...[
                                if (n > 0) const SizedBox(width: 20),
                                Expanded(flex: c.flex ?? (c.number ? 2 : 4), child: _box(i, c)),
                              ],
                            ],
                          ),
                  ),
                  // Level with what is typed, not with the label over it.
                  Padding(padding: const EdgeInsets.only(top: 12), child: ChatHeadBar.iconButton('Remove ${[for (final c in widget.cols.where((c) => !c.number)) row[c.key]!.text.trim()].firstWhere((x) => x.isNotEmpty, orElse: () => 'row ${i + 1}')}', TkIcon('b-x', size: 20, stroke: 1.8, color: t.muted), () => _remove(i))),
                ],
              ),
              for (final c in widget.cols.where((c) => c.wide)) KeyedSubtree(key: ObjectKey((row, c.key).$1[c.key]), child: _box(i, c)),
            ],
            if (!full) TkWordsLine(top: 0, bottom: 0, TkInWords(label: widget.add, icon: 'b-plus', worded: true, size: 16, flush: true, room: const EdgeInsets.symmetric(vertical: 10), onTap: () => setState(() => _rows.insert(widget.lastStays && _rows.isNotEmpty ? _rows.length - 1 : _rows.length, _row())))),
            if (widget.extraLabel != null) TkKitField(label: widget.extraLabel!, hint: widget.extraHint.isEmpty ? null : widget.extraHint, child: TkTextBox(controller: _extra, digits: 3)),
          ],
        ),
        if (widget.say?.call(_typed) case final words?) TkQuiet(words),
        if (problem.isNotEmpty)
          TkCallout(
            leading: TkSquare('b-alert', color: look.orange),
            title: colon < 0 ? problem : problem.substring(0, colon),
            sub: colon < 0 ? '' : '${problem[colon + 2].toUpperCase()}${problem.substring(colon + 3)}',
            color: look.orange,
            subLines: 4,
          )
        else if (widget.fine.isNotEmpty)
          TkCallout(leading: TkSquare('b-check-ring', color: look.accent), title: widget.fine, sub: widget.whole == null ? '' : 'No gap and no overlap.', color: look.accent),
      ],
    );
  }
}

/// A subject: its name, its short name, and the classes that take it.
class _SubjectSheet extends StatefulWidget {
  const _SubjectSheet({required this.auth, this.subject, this.classes = const [], this.onPart});
  final Auth auth;
  final Map<String, dynamic>? subject;

  /// The school's classes, each with its subjects as they are now.
  final List<({String id, String label, Map<String, dynamic> now})> classes;

  /// Something of it is saved, whatever becomes of the rest.
  final VoidCallback? onPart;

  @override
  State<_SubjectSheet> createState() => _SubjectSheetState();
}

class _SubjectSheetState extends State<_SubjectSheet> with TkSending {
  late final _name = TextEditingController(text: str(widget.subject?['name']))..addListener(() => setState(() {}));
  late final _short = TextEditingController(text: str(widget.subject?['short_name']));
  late final Set<String> _had = {
    for (final c in widget.classes)
      if (maps(c.now['subjects']).any((s) => str(s['subject_id']) == str(widget.subject?['id']))) c.id,
  };
  late final Set<String> _by = {..._had};

  /// The subject's id once it is the school's: a new one saved whose classes
  /// then failed is not added a second time.
  late String _id = str(widget.subject?['id']);

  @override
  void dispose() {
    _name.dispose();
    _short.dispose();
    super.dispose();
  }

  Future<void> _save() => sending(() async {
    final t = widget.auth.transport;
    final body = {'name': _name.text.trim(), 'short_name': _short.text.trim()};
    final r = mapOf(_id.isEmpty ? await t.send('POST', '$resultsApi/subjects', body: body) : await t.send('PUT', '$resultsApi/subjects/${Uri.encodeComponent(_id)}', body: body));
    widget.onPart?.call();
    if (_id.isEmpty) _id = str(r?['id']);
    final id = _id;
    // A class's subjects are saved whole, with their teachers as they are.
    for (final c in widget.classes) {
      if (id.isEmpty || _by.contains(c.id) == _had.contains(c.id)) continue;
      final path = '$resultsApi/classes/${Uri.encodeComponent(c.id)}/subjects';
      final now = mapOf(await t.send('GET', path)) ?? c.now;
      // Already so (changed by someone else since the page was read): left as
      // it is, with the teacher they gave it.
      if (maps(now['subjects']).any((s) => str(s['subject_id']) == id) == _by.contains(c.id)) {
        _by.contains(c.id) ? _had.add(c.id) : _had.remove(c.id);
        continue;
      }
      final teacher = str(mapOf(now['class_teacher'])?['user_id']);
      await t.send(
        'PUT',
        '$path?session=${Uri.encodeComponent(str(now['session_id']))}',
        body: {
          'class_teacher_user_id': teacher.isEmpty ? null : teacher,
          'subjects': [
            for (final s in maps(now['subjects']))
              if (str(s['subject_id']) != id) {'subject_id': str(s['subject_id']), 'teacher_user_id': str(mapOf(s['teacher'])?['user_id']).isEmpty ? null : str(mapOf(s['teacher'])?['user_id'])},
            if (_by.contains(c.id)) {'subject_id': id, 'teacher_user_id': null},
          ],
        },
      );
      _by.contains(c.id) ? _had.add(c.id) : _had.remove(c.id);
    }
    return 'Subject saved';
  });

  Future<void> _remove() async {
    final x = widget.subject!;
    final yes = await askSure(context, title: 'Remove ${str(x['name'])}?', body: 'Only a subject no class takes this session can be removed. Results of past sessions keep it.', ok: 'Remove subject', danger: true, icon: 'b-trash', cancel: 'Keep it');
    if (!yes || !mounted) return;
    await sending(() async {
      await widget.auth.transport.send('DELETE', '$resultsApi/subjects/${Uri.encodeComponent(str(x['id']))}');
      return 'Subject removed';
    });
  }

  @override
  Widget build(BuildContext context) {
    final x = widget.subject;
    return TkFormSheet(
      fit: true,
      title: x == null ? 'Add a subject' : str(x['name']),
      crumb: x == null ? null : 'Subjects',
      wrong: error,
      action: busy ? 'Saving…' : 'Save',
      onAction: busy || _name.text.trim().isEmpty ? null : _save,
      secondUnder: true,
      second: x == null ? 'Cancel' : 'Remove the subject',
      secondDanger: x != null,
      onSecond: x == null ? () => Navigator.of(context).pop() : (busy ? null : _remove),
      children: [
        TkFormGroup(
          children: [
            TkTwoFields(
              TkKitField(label: 'Name', child: TkTextBox(controller: _name, max: 60, hint: 'Basic Science')),
              TkKitField(label: 'Short name', child: TkTextBox(controller: _short, max: 20, hint: 'B.Sc')),
              wide: 1.7,
            ),
            const TkFieldNote('The short name is optional: as a sheet’s heading may say it.'),
          ],
        ),
        if (widget.classes.isNotEmpty)
          Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              const TkQuiet('Taken by'),
              const SizedBox(height: 8),
              tkOnLine(TkChoiceChips<String>(
                label: 'Taken by',
                chips: [for (final c in widget.classes) (c.id, c.label)],
                on: '',
                ons: _by,
                onPick: (id) => setState(() => _by.contains(id) ? _by.remove(id) : _by.add(id)),
              )),
            ],
          ),
      ],
    );
  }
}

/// The report card's words: the head teacher ([head]), or the address and
/// phone under the school's name. Saved together, as the server keeps them.
class _CardSheet extends StatefulWidget {
  const _CardSheet({required this.auth, required this.x, required this.head});
  final Auth auth;
  final Map<String, dynamic> x;
  final bool head;

  @override
  State<_CardSheet> createState() => _CardSheetState();
}

class _CardSheetState extends State<_CardSheet> with TkSending {
  late final _name = TextEditingController(text: str(widget.x['head_name']));
  late final _title = TextEditingController(text: str(widget.x['head_title']));
  late final _address = TextEditingController(text: str(widget.x['address']))..addListener(() => setState(() {}));

  @override
  void dispose() {
    _name.dispose();
    _title.dispose();
    _address.dispose();
    super.dispose();
  }

  Future<void> _save() => sending(() async {
    // The server keeps the three together: what this sheet does not show is
    // sent back as it is now, never as it was when the page was read.
    final t = widget.auth.transport;
    final now = mapOf(await t.send('GET', '$resultsApi/cards/setup')) ?? widget.x;
    await t.send(
      'PUT',
      '$resultsApi/cards/setup',
      body: {
        'address': widget.head ? str(now['address']) : _address.text.trim(),
        'head_name': widget.head ? _name.text.trim() : str(now['head_name']),
        'head_title': widget.head ? _title.text.trim() : str(now['head_title']),
      },
    );
    return 'Report card saved';
  });

  @override
  Widget build(BuildContext context) => TkFormSheet(
    fit: true,
    title: widget.head ? 'Head teacher' : 'Address and phone',
    crumb: 'On every report card',
    wrong: error,
    action: busy ? 'Saving…' : 'Save',
    onAction: busy ? null : _save,
    secondUnder: true,
    second: 'Cancel',
    onSecond: () => Navigator.of(context).pop(),
    children: [
      TkFormGroup(
        children: widget.head
            ? [
                TkKitField(label: 'Name', child: TkTextBox(controller: _name, max: 80, hint: 'Mrs N. Eze')),
                TkKitField(label: 'Title', child: TkTextBox(controller: _title, max: 60, hint: 'Principal')),
              ]
            : [
                TkKitField(
                  label: 'Under the school’s name',
                  count: '${_address.text.runes.length} of 200',
                  child: TkTextBox(controller: _address, lines: 2, max: 200),
                ),
              ],
      ),
      const TkQuiet('The school’s name, logo and colour come from its look.'),
    ],
  );
}

// --- A class's subjects and teachers ---

class ClassSubjectsPage extends StatelessWidget {
  const ClassSubjectsPage({super.key, required this.auth, required this.classId, required this.label});
  final Auth auth;
  final String classId;
  final String label;

  // The open look (docs/spec/mobile-app-look.md, "The open look", "The school").
  @override
  Widget build(BuildContext context) => TkOpen(child: _ClassSubjectsPageOpen(this));
}

class _ClassSubjectsPageOpen extends StatefulWidget {
  const _ClassSubjectsPageOpen(this.page);
  final ClassSubjectsPage page;

  @override
  State<_ClassSubjectsPageOpen> createState() => _ClassSubjectsPageState();
}

class _ClassSubjectsPageState extends State<_ClassSubjectsPageOpen> {
  ClassSubjectsPage get _page => widget.page;
  Map<String, dynamic>? _x;
  List<Map<String, dynamic>> _all = const [];
  List<Map<String, dynamic>> _staff = const [];
  Map<String, String?> _taken = {};

  /// Those unticked, with who taught each: a tap by mistake loses no one.
  final _let = <String, String?>{};
  String _classTeacher = '';
  String? _error;
  bool _busy = false;
  bool _dirty = false;

  Auth get _auth => _page.auth;
  bool get _manage => _auth.resultsManage;

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load() async {
    try {
      final t = _auth.transport;
      final x = mapOf(await t.send('GET', '$resultsApi/classes/${Uri.encodeComponent(_page.classId)}/subjects'));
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
    open: true,
    title: title,
    value: value ?? '',
    searchHint: _staff.length > 8 ? 'Search the staff' : null,
    choices: [('', 'Nobody yet', ''), for (final s in _staff) (str(s['user_id']), str(s['name']), '')],
  );

  /// A subject the school does not have yet, added and taken by the class.
  Future<void> _new() async {
    if (!await schoolSheet(context, _SubjectSheet(auth: _auth))) return;
    try {
      final all = maps(mapOf(await _auth.transport.send('GET', '$resultsApi/subjects'))?['subjects']);
      if (!mounted) return;
      final had = {for (final s in _all) str(s['id'])};
      setState(() {
        for (final s in all) {
          if (had.contains(str(s['id']))) continue;
          _taken[str(s['id'])] = null;
          _dirty = true;
        }
        _all = all;
      });
    } on Object catch (e) {
      if (mounted) said(context, errorWords(e), error: true);
    }
  }

  Future<void> _teacher(Map<String, dynamic> s) async {
    final id = await _pickPerson(str(s['name']), _taken[str(s['id'])]);
    if (id != null) setState(() => (_taken[str(s['id'])] = id.isEmpty ? null : id, _dirty = true));
  }

  Future<void> _save() async {
    setState(() => _busy = true);
    try {
      await _auth.transport.send(
        'PUT',
        '$resultsApi/classes/${Uri.encodeComponent(_page.classId)}/subjects?session=${Uri.encodeComponent(str(_x?['session_id']))}',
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
    // Those it takes first, then the rest of the school's, as they opened.
    final order = {for (final s in maps(x?['subjects'])) str(s['subject_id'])};
    final list = [..._all.where((s) => order.contains(str(s['id']))), if (_manage) ..._all.where((s) => !order.contains(str(s['id'])))];
    return TkPageScreen(
      title: _page.label,
      backLabel: 'Back to Results set-up',
      description: 'The class’s subjects for the ${str(x?['session'])} session and who teaches each. A subject teacher may download and upload their subject’s sheet for this class; the class teacher fills in comments, attendance and ratings.',
      foot: _manage && x != null ? TkCta(label: _busy ? 'Saving…' : 'Save', onTap: _busy || !_dirty ? null : _save) : null,
      children: [
        if (_error != null) resultsError(_error!, _load),
        if (x == null && _error == null) const TkLoading(rows: 5, label: 'Loading the class…'),
        if (x != null) ...[
          TkQuiet('For the ${str(x['session'])} session'),
          TkFormGroup(
            children: [
              TkKitField(
                label: 'Class teacher',
                field: false,
                child: TkPickBox(
                  label: 'Class teacher',
                  empty: _name(_classTeacher).isEmpty,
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
            countWords: _all.isEmpty ? null : '${_taken.length} of ${_all.length}',
            inset: 52,
            empty: _all.isEmpty ? (_manage ? 'The school has no subjects yet.' : 'Add the school’s subjects first, in Results set-up.') : 'No subjects yet.',
            children: [
              for (final s in list)
                () {
                  final id = str(s['id']);
                  final on = _taken.containsKey(id);
                  final who = _name(_taken[id]);
                  void turn() => setState(() {
                    // Ticked again, its teacher is who it was.
                    on ? _let[id] = _taken.remove(id) : _taken[id] = _let[id];
                    _dirty = true;
                  });
                  return TkListRow(
                    title: str(s['name']),
                    titleLines: 2,
                    leading: TkRoundTick(on),
                    merge: false,
                    trailing: !on
                        ? null
                        : _manage
                        ? TkInWords(label: who.isEmpty ? 'Pick a teacher' : who, semantics: 'Choose the ${str(s['name'])} teacher${who.isEmpty ? '' : ', now $who'}', size: 15, caret: true, onTap: () => unawaited(_teacher(s)))
                        : null,
                    status: _manage || !on ? null : (who.isEmpty ? 'No teacher yet' : who),
                    semanticsLabel: '${str(s['name'])}, ${on ? 'taken' : 'not taken'}',
                    onTap: _manage ? turn : null,
                  );
                }(),
            ],
          ),
          if (_manage) tkOnLine(TkWordsLine(TkInWords(label: 'A new subject', icon: 'b-plus', worded: true, size: 16, flush: true, onTap: () => unawaited(_new())))),
        ],
      ],
    );
  }
}
