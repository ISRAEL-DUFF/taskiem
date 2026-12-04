// School results on the phone (docs/spec/school-results.md 14, step R9;
// drawn and agreed 4 December 2026): the term's classes, a class's
// results (its subjects in or waiting, its students, checking, publishing,
// families, cards, the session), and one student. Every page reads and
// sends what the web's Results pages do.

import 'dart:async';

import 'package:flutter/widgets.dart';

import '../app/auth.dart';
import '../chat/groups.dart' show askSure, pickAction, pickOneOf;
import '../chat/words.dart' show CardTone, naira;
import '../kit/forms.dart' show errorWords;
import '../kit/kit.dart';
import '../kit/list.dart' show TkLoading;
import '../kit/mobile.dart';
import '../kit/page.dart';
import '../kit/sheet.dart' show TkCta, showTkSheet;
import 'results_check.dart';
import 'results_parts.dart';
import 'results_setup.dart';
import 'results_sheets.dart';
import 'results_words.dart';
import 'school_setup.dart' show TermsPage;
import 'school_tab.dart' show pushSchool, said;
import 'school_words.dart';

// --- The term's classes ---

class ResultsPage extends StatefulWidget {
  const ResultsPage({super.key, required this.auth, this.tab = false});
  final Auth auth;

  /// A teacher's tab (no Back): their classes and subjects only.
  final bool tab;

  @override
  State<ResultsPage> createState() => _ResultsPageState();
}

class _ResultsPageState extends State<ResultsPage> {
  Map<String, dynamic>? _r;
  String? _error;
  String _term = '';
  String _show = 'all';
  bool _busy = false;

  Auth get _auth => widget.auth;

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load() async {
    try {
      final r = mapOf(await _auth.transport.send('GET', '$resultsApi/classes', query: {if (_term.isNotEmpty) 'term': _term}));
      if (mounted) setState(() => (_r = r, _error = null));
    } on Object catch (e) {
      if (mounted) setState(() => _error = errorWords(e));
    }
  }

  Future<void> _pickTerm() async {
    final terms = maps(_r?['terms']);
    final id = await pickOneOf(context, title: 'Term', icon: 'b-term', value: str(mapOf(_r?['term'])?['id']), choices: [for (final t in terms) (str(t['id']), termLabel(t), t['current'] == true ? 'Current' : '')]);
    if (id == null) return;
    setState(() => (_term = id, _r = null));
    await _load();
  }

  Future<void> _publishAll() async {
    final term = mapOf(_r?['term']);
    final n = kobo(_r?['approved']);
    final yes = await askSure(context, title: 'Publish ${count(n, 'approved class', 'approved classes')}?', body: 'Each class’s report cards are made and its families told, as each class’s own Publish does.', ok: 'Publish');
    if (!yes || !mounted) return;
    setState(() => _busy = true);
    try {
      await _auth.transport.send('POST', '$resultsApi/terms/${Uri.encodeComponent(str(term?['id']))}/publish', body: const {});
      if (mounted) said(context, 'Published');
    } on Object catch (e) {
      if (mounted) said(context, errorWords(e), error: true);
    }
    if (mounted) setState(() => _busy = false);
    await _load();
  }

  void _open(Map<String, dynamic> c) =>
      pushSchool<void>(context, ClassResultsPage(auth: _auth, term: str(mapOf(_r?['term'])?['id']), cls: str(c['class_id']), title: str(c['class']))).then((_) => _load());

  bool _toCheck(Map<String, dynamic> c) {
    final s = str(c['state']);
    return s == 'ready' || s == 'approved' || (s == 'published' && kobo(c['corrections']) > 0);
  }

  bool _todo(Map<String, dynamic> c) {
    if (widget.tab || _auth.teacherOnly) return str(c['state']) == 'collecting' || str(c['state']) == 'not_started';
    return classState(c).todo;
  }

  @override
  Widget build(BuildContext context) {
    final r = _r;
    final classes = maps(r?['classes']);
    final published = classes.where((c) => str(c['state']) == 'published').length;
    int n(String s) => classes.where((c) => str(c['state']) == s).length;
    final collecting = n('collecting') + n('not_started');
    final shown = classes.where((c) {
      final s = str(c['state']);
      return switch (_show) {
        'check' => _toCheck(c),
        'collecting' => s == 'collecting' || s == 'not_started',
        'done' => s == 'published',
        _ => true,
      };
    }).toList();
    final todo = shown.where(_todo).toList();
    final rest = shown.where((c) => !_todo(c)).toList();
    final approved = kobo(r?['approved']);
    final teacher = widget.tab || _auth.teacherOnly;
    return TkPageScreen(
      title: 'Results',
      back: !widget.tab,
      backLabel: 'Back to School',
      onRefresh: _load,
      description: teacher
          ? 'Your classes and subjects this term. Download a subject’s template, fill in the scores, and upload it: Taskiem checks every cell and works out the totals, grades and positions.'
          : 'Each class’s results this term: sheets come in, the head checks and approves, and publishing makes the report cards and tells the families.',
      menu: [
        if (maps(r?['terms']).length > 1) ('Another term', _pickTerm),
        if (!teacher || _auth.resultsManage) ('Results set-up', () => pushSchool<void>(context, ResultsSetupPage(auth: _auth)).then((_) => _load())),
      ],
      foot: r != null && r['may_publish'] == true && approved > 0
          ? TkCta(label: _busy ? 'Publishing…' : 'Publish ${count(approved, 'approved class', 'approved classes')}', onTap: _busy ? null : _publishAll)
          : null,
      children: [
        if (_error != null) resultsError(_error!, _load),
        if (r == null && _error == null) const TkLoading(rows: 5, label: 'Loading the classes…'),
        if (r != null) ...[
          ResultsTop(
            label: termLabel(mapOf(r['term'])),
            figure: '$published of ${classes.length} published',
            note: [
              if (n('ready') > 0) '${n('ready')} to check',
              if (n('approved') > 0) '${n('approved')} to publish',
              if (collecting > 0) '$collecting collecting',
            ].join(' · '),
          ),
          if (classes.length > 3)
            TkChips<String>(
              label: 'Show',
              padding: EdgeInsets.zero,
              chips: [
                ('all', 'All ${classes.length}'),
                ('check', 'To check ${classes.where(_toCheck).length}'),
                ('collecting', 'Collecting $collecting'),
                ('done', 'Done $published'),
              ],
              on: _show,
              onPick: (v) => setState(() => _show = v),
            ),
          if (classes.isEmpty)
            TkSection(empty: teacher ? 'You aren’t named a teacher of any class this term.' : 'No classes this term yet.', children: const []),
          if (todo.isNotEmpty) TkSection(title: teacher ? 'Waiting for you' : 'Needs a look', children: [for (final c in todo) _row(c)]),
          if (rest.isNotEmpty) TkSection(title: todo.isEmpty ? 'Classes' : (teacher ? 'In' : 'Classes'), children: [for (final c in rest) _row(c)]),
          if (classes.isNotEmpty && shown.isEmpty) TkSection(empty: 'No class here.', children: const []),
        ],
      ],
    );
  }

  Widget _row(Map<String, dynamic> c) {
    final s = classState(c);
    return TkListRow(
      title: str(c['class']),
      letters: str(c['class']),
      sub: classLine(c),
      status: s.words,
      statusTone: s.todo ? CardTone.warn : CardTone.plain,
      onTap: () => _open(c),
    );
  }
}

// --- A class's results ---

class ClassResultsPage extends StatefulWidget {
  const ClassResultsPage({super.key, required this.auth, required this.term, required this.cls, this.title = ''});
  final Auth auth;
  final String term;
  final String cls;
  final String title;

  @override
  State<ClassResultsPage> createState() => _ClassResultsPageState();
}

class _ClassResultsPageState extends State<ClassResultsPage> {
  Map<String, dynamic>? _c;
  String? _error;
  String? _tab;
  bool _all = false;
  bool _allUploads = false;
  bool _busy = false;
  String? _subject;

  Auth get _auth => widget.auth;
  String get _path => classPath(widget.term, widget.cls);

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load() async {
    try {
      final c = mapOf(await _auth.transport.send('GET', _path));
      if (mounted) setState(() => (_c = c, _error = null));
    } on Object catch (e) {
      if (mounted) setState(() => _error = errorWords(e));
    }
  }

  Future<void> _go(Widget page) => pushSchool<void>(context, page).then((_) => _load());

  Future<void> _sheet(Widget sheet) async {
    final done = await showTkSheet<bool>(context, (_) => TkAppLook(child: sheet));
    if (done == true) await _load();
  }

  Future<void> _publish(Map<String, dynamic> c) async {
    final yes = await askSure(
      context,
      title: 'Publish ${str(c['class'])}?',
      body: 'The report cards are made and the families told now. A change after this needs a second person.',
      ok: 'Publish',
    );
    if (!yes || !mounted) return;
    setState(() => _busy = true);
    try {
      await _auth.transport.send('POST', '$_path/publish', body: const {});
      if (mounted) said(context, '${str(c['class'])} published');
    } on Object catch (e) {
      if (mounted) said(context, errorWords(e), error: true);
    }
    if (mounted) setState(() => _busy = false);
    await _load();
  }

  Future<void> _cards(Map<String, dynamic> c) async {
    final how = await pickAction(context, title: 'Every report card', actions: const [
      ('pdf', 'One PDF, every card', 'b-receipt', false),
      ('zip', 'A zip, a PDF each', 'b-download', false),
    ]);
    if (how == null || !mounted) return;
    final name = slugName('${str(c['class'])} report cards ${termLabel(mapOf(c['term']))}', how);
    await handOffFrom(context, _auth, '$_path/report-cards${how == 'zip' ? '?format=zip' : ''}', name, how == 'zip' ? 'application/zip' : 'application/pdf');
  }

  @override
  Widget build(BuildContext context) {
    final c = _c;
    final title = c == null ? widget.title : str(c['class']);
    return TkPageScreen(
      title: title.isEmpty ? 'Results' : title,
      backLabel: 'Back to Results',
      onRefresh: _load,
      description: c != null && _mine(c)
          ? 'You teach ${namesLine([for (final s in _mySubjects(c)) str(s['name'])])} in ${str(c['class'])}, so you see ${_mySubjects(c).length == 1 ? 'its' : 'their'} scores only. The class teacher and those who set results up see the whole class.'
          : 'The class’s sheets in or waiting, the students’ worked-out results, and the steps to publish: the head checks and approves, then publishing makes the report cards and tells the families.',
      menu: c == null || _mine(c) ? const [] : _menu(c),
      foot: c == null ? null : (_mine(c) ? _subjectFoot(c) : _foot(c)),
      children: [
        if (_error != null) resultsError(_error!, _load),
        if (c == null && _error == null) const TkLoading(rows: 6, label: 'Loading the class…'),
        if (c != null) ...(_mine(c) ? _subjectView(c) : _body(c)),
      ],
    );
  }

  /// A subject teacher's view (`view: subjects`): their own subjects'
  /// scores only, as the web's SubjectView; the server sends no class
  /// averages or positions and refuses a student's page and the CSV.
  bool _mine(Map<String, dynamic> c) => str(c['view']) == 'subjects';

  List<Map<String, dynamic>> _mySubjects(Map<String, dynamic> c) => maps(c['subjects']).where((s) => s['may_upload'] == true).toList();

  bool _sheetsOpen(Map<String, dynamic> c) => const {'collecting', 'not_started', 'ready'}.contains(str(c['state']));

  String _mySubject(Map<String, dynamic> c) {
    final mine = _mySubjects(c);
    return mine.any((s) => str(s['subject_id']) == _subject) ? _subject! : str(mine.firstOrNull?['subject_id']);
  }

  Widget? _subjectFoot(Map<String, dynamic> c) {
    final sid = _mySubject(c);
    if (sid.isEmpty || !_sheetsOpen(c)) return null;
    final sub = _mySubjects(c).firstWhere((s) => str(s['subject_id']) == sid);
    return TkCta(label: sub['in'] == true ? 'Upload again' : 'Upload its sheet', icon: 'b-upload', onTap: () => uploadSheet(context, _auth, c, subject: sid, onSaved: _load));
  }

  List<Widget> _subjectView(Map<String, dynamic> c) {
    final mine = _mySubjects(c);
    if (mine.isEmpty) return [TkSection(empty: 'You aren’t named for a subject in ${str(c['class'])} this session.', children: const [])];
    final r = mapOf(c['results']) ?? const <String, dynamic>{};
    final sid = _mySubject(c);
    final sub = mine.firstWhere((s) => str(s['subject_id']) == sid);
    final sm = maps(r['subjects']).where((x) => str(x['subject_id']) == sid).firstOrNull;
    final assessments = maps(r['assessments']);
    final rows = [
      for (final st in maps(r['students'])) (st: st, x: maps(st['subjects']).where((x) => str(x['subject_id']) == sid).firstOrNull),
    ]..sort((a, b) {
        if ((a.x == null) != (b.x == null)) return a.x != null ? -1 : 1;
        final pa = kobo(a.x?['position']);
        final pb = kobo(b.x?['position']);
        if (pa > 0 && pb > 0 && pa != pb) return pa - pb;
        if ((pa > 0) != (pb > 0)) return pa > 0 ? -1 : 1;
        return str(a.st['name']).compareTo(str(b.st['name']));
      });
    final missed = rows.where((x) => x.x?['missed_exam'] == true).length;
    return [
      ResultsTop(
        label: '${termLabel(mapOf(c['term']))} · ${str(sub['name'])}',
        figure: sm?['average'] is num ? '${avg(sm!['average'])} class average' : 'No scores yet',
        note: [
          count(kobo(c['students']), 'student'),
          if (sm != null && kobo(sm['students']) > 0) '${kobo(sm['passed'])} passed · highest ${num2(sm['highest'])}, lowest ${num2(sm['lowest'])}',
        ].join(' · '),
        more: sub['in'] == true
            ? ['Uploaded by ${str(sub['by'])}${str(sub['at']).isEmpty ? '' : ', ${dayShort(str(sub['at']))}'}', missed == 0 ? 'no one missed the exam' : '${count(missed, 'student')} missed the exam'].join(' · ')
            : 'Waiting for its sheet',
      ),
      if (_sheetsOpen(c)) ResultsActions([('Download template', 'Download the ${str(sub['name'])} template', () => downloadTemplate(context, _auth, c, only: sid))]),
      if (mine.length > 1)
        TkChips<String>(
          label: 'Subject',
          padding: EdgeInsets.zero,
          chips: [for (final s in mine) (str(s['subject_id']), str(s['name']))],
          on: sid,
          onPick: (v) => setState(() => _subject = v),
        ),
      TkSection(
        title: 'Students',
        count: rows.length,
        empty: 'No students in the class this term.',
        children: [
          for (final (:st, :x) in rows)
            TkListRow(
              title: str(st['name']),
              letters: str(st['name']),
              sub: x == null ? 'No score yet' : scoresLine(x, assessments),
              amount: x == null ? '–' : '${num2(x['total'])} ${x['missed_exam'] == true && x['counted'] != true ? 'ABS' : str(x['grade'])}',
              status: kobo(x?['position']) > 0 ? ordinal(kobo(x!['position'])) : null,
            ),
        ],
      ),
    ];
  }

  List<(String, VoidCallback)> _menu(Map<String, dynamic> c) {
    final state = str(c['state']);
    final worked = maps(mapOf(c['results'])?['students']).any((s) => kobo(s['taken']) > 0);
    return [
      if (worked) ('Download results', () => handOffFrom(context, _auth, '$_path?format=csv', slugName('${str(c['class'])} results ${termLabel(mapOf(c['term']))}', 'csv'), 'text/csv')),
      // The server allows sending back with publishing: an approver, the class approved.
      if (state == 'approved' && c['may_publish'] == true) ('Send back', () => _sheet(SendBackSheet(auth: _auth, path: _path, cls: str(c['class'])))),
      if (state == 'published' && c['may_correct'] == true) ('Ask for a correction', () => _go(CorrectionPage(auth: _auth, c: c))),
    ];
  }

  Widget? _foot(Map<String, dynamic> c) {
    final state = str(c['state']);
    if (state == 'ready' && c['may_approve'] == true) {
      return TkCta(label: 'Approve', onTap: str(c['approve_blocked']).isNotEmpty ? null : () => _sheet(ApproveSheet(auth: _auth, path: _path, c: c)));
    }
    if (state == 'approved' && c['may_publish'] == true) return TkCta(label: _busy ? 'Publishing…' : 'Publish', onTap: _busy ? null : () => _publish(c));
    if ((state == 'collecting' || state == 'not_started') && _mayUpload(c)) {
      return TkCta(label: 'Upload a sheet', icon: 'b-upload', onTap: () => uploadSheet(context, _auth, c, onSaved: _load));
    }
    return null;
  }

  bool _mayUpload(Map<String, dynamic> c) => c['may_upload_class'] == true || maps(c['subjects']).any((s) => s['may_upload'] == true);

  List<Widget> _body(Map<String, dynamic> c) {
    final state = str(c['state']);
    final open = state == 'collecting' || state == 'not_started' || state == 'ready';
    final term = mapOf(c['term']);
    final results = mapOf(c['results']) ?? const {};
    final subjects = maps(c['subjects']);
    final inN = kobo(c['in']);
    final students = kobo(c['students']);
    final a = mapOf(c['approval']);
    final session = mapOf(c['session']);
    final tab = _tab ?? (session != null && state == 'published' ? 'session' : 'term');
    final figure = switch (state) {
      'ready' => 'Ready to check',
      'approved' => 'Approved',
      'published' => str(a?['published_at']).isEmpty ? 'Published' : 'Published ${dayShort(str(a?['published_at']))}',
      _ => subjects.isEmpty ? 'No subjects yet' : '$inN of ${count(subjects.length, 'subject')} in',
    };
    final average = results['average'];
    final note = switch (state) {
      'approved' => 'By ${str(a?['approved_by'])}${str(a?['approved_at']).isEmpty ? '' : ', ${dayShort(str(a?['approved_at']))}'} · sheets, scores, comments locked',
      'published' => ['Class average ${avg(average)}', if (str(a?['approved_by']).isNotEmpty) 'approved by ${str(a?['approved_by'])}'].join(' · '),
      'ready' => 'All ${count(subjects.length, 'subject')} in · class average ${avg(average)}',
      _ => average == null ? '' : 'Class average ${avg(average)} so far',
    };
    final sentBack = str(a?['state']) == 'sent_back' ? 'Sent back by ${str(a?['sent_back_by'])}: “${str(a?['sent_back_reason'])}”' : '';
    final allCorrections = maps(c['corrections']);
    final corrections = allCorrections.where((k) => str(k['state']) == 'waiting').toList();
    final decided = allCorrections.where((k) => str(k['state']) != 'waiting').toList();
    final records = mapOf(c['records']);
    final checking = state == 'ready' && (c['may_approve'] == true || c['may_head'] == true);
    final stand = checking ? standOuts(results, records) : const <StandOut>[];
    final missingHead = records != null && c['may_head'] == true && open && !checking ? kobo(records['students']) - kobo(records['head']) : 0;
    final blocked = str(c['approve_blocked']);
    return [
      ResultsTop(label: '${termLabel(term)} · ${count(students, 'student')}', figure: figure, note: note, more: sentBack),
      ResultsActions([
        if (open && _mayUpload(c)) ('Download template', 'Download a template', () => downloadTemplate(context, _auth, c)),
        if (open && _mayUpload(c)) ('Upload a sheet', 'Upload a sheet', () => uploadSheet(context, _auth, c, onSaved: _load)),
        if (state == 'approved' && c['may_publish'] == true)
          ('Preview a card', 'Preview a report card', () => handOffFrom(context, _auth, '$_path/report-cards/preview', 'report-card-preview.pdf', 'application/pdf')),
      ]),
      // What needs this person first.
      if (corrections.isNotEmpty || missingHead > 0 || (state == 'ready' && blocked.isNotEmpty))
        TkSection(
          title: 'Needs a look',
          children: [
            for (final k in corrections)
              TkListRow(
                title: correctionTitle(k),
                sub: '${str(k['asked_by'])} asks · ${summaryWords(mapOf(k['summary']) ?? const {})}',
                icon: 'b-note',
                subColor: null,
                trailing: k['may_decide'] == true
                    ? TkTextButton(label: 'Decide', semantics: 'Decide the correction', onTap: () => _sheet(DecideSheet(auth: _auth, k: k)))
                    : null,
                status: k['may_decide'] == true ? null : 'Waiting',
                statusTone: CardTone.warn,
              ),
            if (blocked.isNotEmpty && state == 'ready') TkListRow(title: 'Not yet approvable', sub: blocked, icon: 'b-warn', subLines: 3),
            if (missingHead > 0)
              TkListRow(
                title: 'Head’s comments',
                sub: '${count(missingHead, 'student')} take your templates by average when you approve',
                icon: 'b-note',
                trailing: TkTextButton(label: 'Write', semantics: 'Write the head’s comments', onTap: () => _go(HeadCommentsPage(auth: _auth, path: _path))),
              ),
          ],
        ),
      // What stands out as the class is checked (the web's standOuts).
      if (stand.isNotEmpty)
        TkSection(
          title: 'What stands out',
          children: [
            for (final o in stand)
              TkListRow(
                title: o.title,
                sub: o.sub,
                icon: o.danger ? 'b-warn' : (o.todo ? 'b-alert' : 'b-check'),
                subLines: 3,
                amount: o.amount.isEmpty ? null : o.amount,
                status: o.danger ? 'Most failed' : null,
                statusTone: CardTone.warn,
                trailing: o.head && c['may_head'] == true
                    ? TkTextButton(label: 'Write', semantics: 'Write the head’s comments', onTap: () => _go(HeadCommentsPage(auth: _auth, path: _path)))
                    : null,
              ),
          ],
        ),
      if (decided.isNotEmpty)
        TkSection(
          title: 'Corrections',
          count: decided.length,
          children: [
            for (final k in decided)
              TkListRow(
                title: correctionTitle(k),
                icon: 'b-note',
                subLines: 3,
                sub: [
                  '${str(k['asked_by'])} asked: “${str(k['reason'])}”',
                  '${correctionWords[str(k['state'])] ?? str(k['state'])} by ${str(k['decided_by'])}${str(k['decided_at']).isEmpty ? '' : ', ${dayShort(str(k['decided_at']))}'}',
                  if (str(k['decision_reason']).isNotEmpty) '“${str(k['decision_reason'])}”',
                ].join(' · '),
                status: correctionWords[str(k['state'])],
              ),
          ],
        ),
      if (state == 'approved' && c['families_plan'] != null)
        TkSection(
          title: 'When it is published',
          children: [
            for (final l in familiesPlan(mapOf(c['families_plan']), students)) TkListRow(title: l.title, sub: l.sub, icon: l.icon, amount: '${l.n}'),
          ],
        ),
      if (state == 'published') ..._published(c),
      if (session != null)
        TkChips<String>(
          label: 'Show the students by',
          padding: EdgeInsets.zero,
          chips: const [('term', 'This term'), ('session', 'The session')],
          on: tab,
          onPick: (v) => setState(() => _tab = v),
        ),
      if (session != null && tab == 'session') ..._session(c, session, results) else ..._students(c, results),
      _subjects(c, results, open, session: tab == 'session' ? session : null),
      if (records != null)
        TkSection(
          title: 'Comments, attendance and ratings',
          children: [
            TkListRow(
              title: filledLine(records),
              sub: 'Days present, the class teacher’s comment, ratings',
              icon: 'b-note',
              trailing: c['may_edit_records'] == true && open ? TkTextButton(label: 'Fill in', semantics: 'Fill in comments, attendance and ratings', onTap: () => _go(RecordsPage(auth: _auth, path: _path))) : null,
              // The records page answers those who type them or approve.
              onTap: c['may_edit_records'] == true || _auth.resultsApprove ? () => _go(RecordsPage(auth: _auth, path: _path)) : null,
            ),
            if (c['may_head'] == true)
              TkListRow(
                title: 'Head’s comments',
                sub: '${kobo(records['head'])} of ${kobo(records['students'])} written',
                icon: 'b-note',
                onTap: () => _go(HeadCommentsPage(auth: _auth, path: _path)),
              ),
          ],
        ),
      if (session != null && state == 'published' && _auth.can('school.manage'))
        TkSection(
          title: 'The session ends here',
          children: [
            TkListRow(
              title: 'Promote the classes',
              sub: 'Promotion stays yours: Classes, terms and fees',
              icon: 'b-term',
              trailing: TkTextButton(label: 'Promote', semantics: 'Promote the classes', onTap: () => _go(TermsPage(auth: _auth))),
            ),
          ],
        ),
      _uploads(c),
    ];
  }

  List<Widget> _published(Map<String, dynamic> c) {
    final f = mapOf(c['families']);
    final cards = mapOf(c['cards']);
    final held = maps(f?['rows']).where((n) => str(n['state']) == 'held' || n['nobody'] == true).length;
    return [
      if (f != null)
        TkSection(
          title: 'Families',
          children: [
            TkListRow(title: 'Told', sub: f['withhold'] == true ? 'Sent the result, with a link to their page' : 'Results go to every family', icon: 'b-send', amount: '${kobo(f['sent']) + kobo(f['released'])}'),
            if (kobo(f['held']) > 0 || kobo(f['nobody']) > 0)
              TkListRow(
                title: kobo(f['held']) > 0 ? 'Held for fees' : 'Can’t be reached',
                sub: [if (kobo(f['held']) > 0) 'Sent once cleared', if (kobo(f['nobody']) > 0) '${kobo(f['nobody'])} can’t be reached'].join(' · '),
                icon: 'b-lock',
                trailing: TkTextButton(label: 'See $held', semantics: 'See the families held or not reached', onTap: () => _go(FamiliesPage(auth: _auth, path: _path))),
              ),
          ],
        ),
      if (cards != null && kobo(cards['made']) > 0)
        TkSection(
          title: 'Report cards',
          children: [
            TkListRow(
              title: 'Every card',
              sub: [count(kobo(cards['made']), 'card'), if (kobo(cards['remade']) > 0) '${kobo(cards['remade'])} remade after corrections'].join(' · '),
              icon: 'b-receipt',
              trailing: TkTextButton(label: 'Download', semantics: 'Download every report card', onTap: () => _cards(c)),
            ),
          ],
        ),
    ];
  }

  List<Widget> _students(Map<String, dynamic> c, Map<String, dynamic> results) {
    final list = maps(results['students']);
    final shown = _all ? list : list.take(8).toList();
    final positions = results['positions'] == true;
    return [
      TkSection(
        title: 'Students',
        count: list.length,
        empty: 'No students in the class this term.',
        children: [
          for (final st in shown)
            TkListRow(
              title: str(st['name']),
              letters: str(st['name']),
              sub: resultLine(st),
              amount: positions ? placeWords(st) : null,
              onTap: () => _go(StudentResultPage(auth: _auth, term: widget.term, cls: widget.cls, student: str(st['student_id']))),
            ),
        ],
      ),
      if (!_all && list.length > shown.length)
        Center(child: TkSmallButton(label: 'Show all ${list.length}', onPressed: () => setState(() => _all = true))),
    ];
  }

  List<Widget> _session(Map<String, dynamic> c, Map<String, dynamic> s, Map<String, dynamic> results) {
    final terms = strs(s['terms']);
    final list = maps(s['students']);
    final shown = _all ? list : list.take(8).toList();
    final thisTerm = {for (final st in maps(results['students'])) str(st['student_id']): kobo(st['position'])};
    final positions = results['positions'] == true;
    return [
      TkSection(
        title: 'Students by session average',
        count: list.length,
        empty: 'No session averages yet.',
        children: [
          for (final st in shown)
            TkListRow(
              title: str(st['name']),
              letters: str(st['name']),
              subLines: 2,
              sub: [
                sessionLine(st, terms),
                // Where they stand this term, when it is not their session place.
                if (positions && (thisTerm[str(st['student_id'])] ?? 0) > 0 && thisTerm[str(st['student_id'])] != kobo(st['position'])) '${ordinal(thisTerm[str(st['student_id'])]!)} this term',
              ].where((x) => x.isNotEmpty).join(' · '),
              amount: avg(st['average']),
              status: placeWords(st).isEmpty ? null : placeWords(st),
              onTap: () => _go(StudentResultPage(auth: _auth, term: widget.term, cls: widget.cls, student: str(st['student_id']))),
            ),
        ],
      ),
      if (!_all && list.length > shown.length)
        Center(child: TkSmallButton(label: 'Show all ${list.length}', onPressed: () => setState(() => _all = true))),
      if (!positions) TkSection(empty: 'Positions are off in Results set-up, so the session shows averages only.', children: const []),
    ];
  }

  Widget _subjects(Map<String, dynamic> c, Map<String, dynamic> results, bool open, {Map<String, dynamic>? session}) {
    final sums = {for (final s in maps(results['subjects'])) str(s['subject_id']): s};
    final sessionAvg = {for (final s in maps(session?['subjects'])) str(s['subject_id']): s['average']};
    return TkSection(
      title: 'Subjects',
      count: maps(c['subjects']).length,
      empty: 'The class has no subjects for this session yet: add them in Results set-up.',
      children: [
        for (final s in maps(c['subjects']))
          () {
            final sum = sums[str(s['subject_id'])];
            final teacher = str(mapOf(s['teacher'])?['name']);
            final inn = s['in'] == true;
            return TkListRow(
              title: str(s['name']),
              icon: inn ? 'b-check' : 'b-clock',
              sub: [
                if (inn) ...[str(s['by']), if (str(s['at']).isNotEmpty) 'in ${dayShort(str(s['at']))}'] else ...['Waiting', if (teacher.isNotEmpty) teacher],
                if (sum != null && sum['average'] != null) 'average ${avg(sum['average'])}',
                if (sum != null && kobo(sum['students']) > 0) '${kobo(sum['passed'])} of ${kobo(sum['students'])} passed',
                if (session != null && sessionAvg[str(s['subject_id'])] is num) 'session ${avg(sessionAvg[str(s['subject_id'])])}',
              ].where((x) => x.isNotEmpty).join(' · '),
              subColor: null,
              trailing: open && s['may_upload'] == true
                  ? TkTextButton(label: 'Upload', semantics: 'Upload the ${str(s['name'])} sheet', onTap: () => uploadSheet(context, _auth, c, subject: str(s['subject_id']), onSaved: _load))
                  : null,
            );
          }(),
      ],
    );
  }

  Widget _uploads(Map<String, dynamic> c) {
    final ups = maps(c['uploads']);
    if (ups.isEmpty) return const SizedBox.shrink();
    return TkSection(
      title: 'Uploads',
      children: [
        for (final u in _allUploads ? ups : ups.take(6))
          TkListRow(
            title: uploadTitle(u),
            icon: str(u['kind']) == 'sheet' ? 'b-upload' : 'b-note',
            subLines: 2,
            sub: [
              if (str(u['file_name']).isNotEmpty) str(u['file_name']),
              str(u['by']),
              dayShort(str(u['at'])),
              if (str(u['kind']) == 'sheet') uploadChanges(maps(u['changes'])),
              if (str(u['note']).isNotEmpty) '“${str(u['note'])}”',
            ].where((x) => x.isNotEmpty).join(' · '),
          ),
        if (!_allUploads && ups.length > 6) Center(child: TkSmallButton(label: 'Show all ${ups.length}', onPressed: () => setState(() => _allUploads = true))),
      ],
    );
  }
}

// --- One student ---

class StudentResultPage extends StatefulWidget {
  const StudentResultPage({super.key, required this.auth, required this.term, required this.cls, required this.student});
  final Auth auth;
  final String term;
  final String cls;
  final String student;

  @override
  State<StudentResultPage> createState() => _StudentResultPageState();
}

class _StudentResultPageState extends State<StudentResultPage> {
  late String _student = widget.student;
  Map<String, dynamic>? _x;
  String? _error;

  Auth get _auth => widget.auth;
  String get _path => '${classPath(widget.term, widget.cls)}/students/${Uri.encodeComponent(_student)}';

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load() async {
    // Before and Next tapped quickly: only the student now shown is kept.
    final who = _student;
    try {
      final x = mapOf(await _auth.transport.send('GET', _path));
      if (mounted && who == _student) setState(() => (_x = x, _error = null));
    } on Object catch (e) {
      if (mounted && who == _student) setState(() => _error = errorWords(e));
    }
  }

  void _to(String id) {
    setState(() => (_student = id, _x = null));
    unawaited(_load());
  }

  Future<void> _edit(Map<String, dynamic> x) async {
    final next = await showTkSheet<String>(context, (_) => TkAppLook(child: RecordSheet(auth: _auth, x: x)));
    if (next == null || !mounted) return;
    if (next.isNotEmpty) {
      _to(next);
    } else {
      await _load();
    }
  }

  Future<void> _card(Map<String, dynamic> x, [Map<String, dynamic>? k]) {
    final r = mapOf(x['result']) ?? const {};
    final name = slugName('${str(r['name'])} ${termLabel(mapOf(x['term']))}', 'pdf');
    final q = k == null || k['current'] == true ? '' : '?card=${Uri.encodeComponent(str(k['id']))}';
    return handOffFrom(context, _auth, '${classPath(widget.term, widget.cls)}/students/${Uri.encodeComponent(_student)}/report-card$q', name, 'application/pdf');
  }

  @override
  Widget build(BuildContext context) {
    final x = _x;
    final r = mapOf(x?['result']);
    final cards = maps(x?['cards']);
    final next = mapOf(x?['next']);
    final prev = mapOf(x?['prev']);
    return TkPageScreen(
      title: r == null ? 'Results' : str(r['name']),
      backLabel: 'Back to the class',
      onRefresh: _load,
      description: 'The student’s subjects with each score, total and grade, worked out from the school’s own scale; their attendance, comments and ratings; and their report card once published.',
      menu: [
        if (prev != null) ('Before: ${str(prev['name'])}', () => _to(str(prev['id']))),
        if (next != null) ('Next: ${str(next['name'])}', () => _to(str(next['id']))),
      ],
      foot: x != null && cards.isNotEmpty ? TkCta(label: 'Report card', icon: 'b-receipt', onTap: () => _card(x)) : null,
      children: [
        if (_error != null) resultsError(_error!, _load),
        if (x == null && _error == null) const TkLoading(rows: 6, label: 'Loading the student…'),
        if (x != null && r != null) ..._body(x, r, cards),
      ],
    );
  }

  List<Widget> _body(Map<String, dynamic> x, Map<String, dynamic> r, List<Map<String, dynamic>> cards) {
    final assessments = maps(x['assessments']);
    final positions = x['positions'] == true;
    final of = kobo(x['of']);
    final counted = kobo(r['counted']);
    final passed = kobo(r['passed']);
    final rec = mapOf(x['record']) ?? const {};
    final state = str(x['state']);
    final open = state != 'approved' && state != 'published';
    final ratings = maps(rec['ratings']).where((g) => kobo(g['value']) > 0).toList();
    final session = mapOf(x['session']);
    final family = mapOf(x['family']);
    final daysOpen = rec['days_open'];
    final scoreSubjects = strs(x['score_subjects']);
    return [
      ResultsTop(
        label: '${str(x['class'])} · ${str(mapOf(x['term'])?['name'])}',
        figure: r['average'] == null ? 'No average yet' : '${avg(r['average'])} average',
        note: [
          if (positions && kobo(r['position']) > 0) '${ordinal(kobo(r['position']))}${r['tied'] == true ? ' (tied)' : ''} of $of',
          if (counted > 0) passed == counted ? 'all $counted passed' : '$passed of $counted passed',
          if (counted > 0) '${num2(r['total'])} of ${counted * 100}',
        ].join(' · '),
      ),
      TkSection(
        title: 'Subjects',
        count: maps(r['subjects']).length,
        // score_subjects is what this person may change (a teacher their own subjects).
        trailing: open && scoreSubjects.isNotEmpty
            ? TkTextButton(label: 'Change a score', onTap: () => showTkSheet<bool>(context, (_) => TkAppLook(child: ScoreSheet(auth: _auth, x: x))).then((d) => d == true ? _load() : null))
            : null,
        children: [
          for (final s in maps(r['subjects']))
            TkListRow(
              title: str(s['name']),
              icon: 'b-note',
              sub: [scoresLine(s, assessments), if (positions && kobo(s['position']) > 0) ordinal(kobo(s['position']))].join(' · '),
              amount: s['missed_exam'] == true && s['counted'] != true ? 'ABS' : num2(s['total']),
              status: str(s['grade']).isEmpty ? null : str(s['grade']),
              statusTone: s['passed'] == false && s['counted'] == true ? CardTone.warn : CardTone.plain,
            ),
        ],
      ),
      if (session != null)
        TkSection(
          title: 'The session',
          children: [
            TkListRow(
              title: 'Session average',
              icon: 'b-term',
              sub: sessionLine(session, strs(session['terms'])),
              amount: avg(session['average']),
              status: kobo(session['position']) > 0 ? '${ordinal(kobo(session['position']))}${session['tied'] == true ? ' (tied)' : ''} of ${kobo(session['of'])}' : null,
            ),
            // Each subject's term totals (ABS for a missed exam) and its session average.
            for (final sub in maps(session['subjects']))
              TkListRow(
                title: str(sub['name']),
                icon: 'b-note',
                sub: [
                  for (var i = 0; i < strs(session['terms']).length; i++)
                    if ((sub['totals'] as List?)?.elementAtOrNull(i) != null || ((sub['missed_exam'] as List?)?.elementAtOrNull(i) == true))
                      '${termShort(strs(session['terms'])[i])} ${(sub['missed_exam'] as List?)?.elementAtOrNull(i) == true ? 'ABS' : num2((sub['totals'] as List)[i])}',
                ].join(' · '),
                amount: avg(sub['average']),
              ),
          ],
        ),
      TkSection(
        title: 'Comments, attendance and ratings',
        trailing: x['may_edit'] == true && open ? TkTextButton(label: 'Edit', semantics: 'Edit comments, attendance and ratings', onTap: () => _edit(x)) : null,
        children: [
          TkListRow(
            title: 'Days present',
            icon: 'b-calendar',
            sub: daysOpen == null ? 'School days not set yet' : 'Of ${kobo(daysOpen)} school days',
            amount: rec['days_present'] == null ? '–' : '${kobo(rec['days_present'])}',
          ),
          TkListRow(title: 'Class teacher’s comment', icon: 'b-note', sub: str(rec['comment']).isEmpty ? 'Not written yet' : str(rec['comment']), subLines: 4),
          if (strs(x['traits']).isNotEmpty)
            TkListRow(
              title: 'Ratings',
              icon: 'b-check-ring',
              sub: ratings.isEmpty ? 'Not rated yet' : [for (final g in ratings) '${str(g['name'])} ${kobo(g['value'])}'].join(' · '),
              subLines: 3,
            ),
          TkListRow(title: 'Head’s comment', icon: 'b-note', sub: str(rec['head_comment']).isEmpty ? 'Not written yet' : str(rec['head_comment']), subLines: 4),
        ],
      ),
      if (cards.isNotEmpty)
        TkSection(
          title: 'Report card',
          children: [
            for (final k in cards)
              TkListRow(
                title: k['current'] == true ? (str(k['reason']) == 'correction' ? 'Corrected card' : '${str(mapOf(x['term'])?['name'])} card') : 'Earlier card',
                icon: 'b-receipt',
                sub: ['Made ${dayShort(str(k['made_at']))}', 'code ${str(k['code'])}', if (k['current'] != true && str(k['replaced_at']).isNotEmpty) 'replaced ${dayShort(str(k['replaced_at']))}'].join(' · '),
                trailing: TkTextButton(label: 'Share', semantics: 'Share the report card', onTap: () => _card(x, k)),
              ),
          ],
        ),
      if (family != null)
        TkSection(
          title: 'The family',
          children: [
            TkListRow(
              title: str(family['state']) == 'held' ? 'Held: fees not cleared' : (family['nobody'] == true ? 'Not reached' : 'Told'),
              icon: str(family['state']) == 'held' ? 'b-lock' : 'b-family',
              sub: noticeLine(family, naira),
              subLines: 3,
            ),
          ],
        ),
    ];
  }
}
