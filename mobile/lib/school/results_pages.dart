// School results on the phone (docs/spec/school-results.md 14, step R9;
// drawn and agreed 4 December 2026): the term's classes, a class's
// results (its subjects in or waiting, its students, checking, publishing,
// families, cards, the session), and one student. Every page reads and
// sends what the web's Results pages do.

import 'dart:async';

import 'package:flutter/widgets.dart';

import '../api/transport.dart' show ApiError;
import '../app/auth.dart';
import '../chat/groups.dart' show askSure, pickAction, pickOneOf;
import '../chat/words.dart' show CardTone, naira;
import '../kit/forms.dart' show errorWords;
import '../kit/icon.dart' show TkIcon;
import '../kit/kit.dart';
import '../kit/list.dart' show TkLoading, TkSearchBox;
import '../kit/look.dart' show TkCallout, TkSquare;
import '../kit/mobile.dart';
import '../kit/page.dart';
import '../kit/sheet.dart' show TkCta, showTkSheet;
import '../theme/look.dart';
import '../theme/theme.dart';
import '../voice/voice_mic.dart' show VoiceRecorder;
import '../voice/voice_news.dart' show VoiceQuietLine;
import '../voice/voice_queue.dart' show voiceClock;
import 'results_check.dart';
import 'results_parts.dart';
import 'results_setup.dart';
import 'results_sheets.dart';
import 'results_words.dart';
import 'school_clearance.dart' show OverrideSheet;
import 'school_setup.dart' show TermsPage;
import 'school_tab.dart' show pushSchool, said;
import 'school_words.dart';
import 'score_reading.dart';

// --- The term's classes ---

class ResultsPage extends StatefulWidget {
  const ResultsPage({super.key, required this.auth, this.tab = false, this.show = 'all'});
  final Auth auth;

  /// Which classes it opens on: all, check (To check), collecting, done.
  final String show;

  /// A teacher's tab (no Back): their classes and subjects only.
  final bool tab;

  @override
  State<ResultsPage> createState() => _ResultsPageState();
}

class _ResultsPageState extends State<ResultsPage> {
  Map<String, dynamic>? _r;
  String? _error;
  String _term = '';
  late String _show = widget.show;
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
    } on ApiError catch (e) {
      // A teacher named for no class this term is refused: theirs is the empty list.
      if (e.status == 403 && _teacher && mounted) {
        setState(() => (_r = {'classes': const [], 'terms': const []}, _error = null));
      } else if (mounted) {
        setState(() => _error = errorWords(e));
      }
    } on Object catch (e) {
      if (mounted) setState(() => _error = errorWords(e));
    }
  }

  bool get _teacher => widget.tab || _auth.teacherOnly;

  Future<void> _pickTerm() async {
    final terms = maps(_r?['terms']);
    final id = await pickOneOf(
      context,
      title: 'Term',
      icon: 'b-term',
      value: str(mapOf(_r?['term'])?['id']),
      choices: [for (final t in terms) (str(t['id']), termLabel(t), t['current'] == true ? 'Current' : '')],
    );
    if (id == null) return;
    setState(() => (_term = id, _r = null));
    await _load();
  }

  Future<void> _publishAll() async {
    final term = mapOf(_r?['term']);
    final n = kobo(_r?['approved']);
    final names = [
      for (final c in maps(_r?['classes']))
        if (str(c['state']) == 'approved') str(c['class']),
    ];
    final yes = await askSure(
      context,
      title: 'Publish ${count(n, 'approved class', 'approved classes')}?',
      body: '${namesLine(names, show: 6)}: each class’s report cards are made and its families told, as each class’s own Publish does.',
      ok: 'Publish',
      icon: 'b-school',
    );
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

  /// A teacher's own sheets still to come in (`yours`); everyone else, the class's next step.
  bool _todo(Map<String, dynamic> c) {
    if (_teacher) return strs(c['yours']).isNotEmpty;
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
    final teacher = _teacher;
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
            note: [if (n('ready') > 0) '${n('ready')} to check', if (n('approved') > 0) '${n('approved')} to publish', if (collecting > 0) '$collecting collecting'].join(' · '),
          ),
          if (classes.length > 3)
            TkChips<String>(
              label: 'Show',
              padding: EdgeInsets.zero,
              chips: [('all', 'All ${classes.length}'), ('check', 'To check ${classes.where(_toCheck).length}'), ('collecting', 'Collecting $collecting'), ('done', 'Done $published')],
              on: _show,
              onPick: (v) => setState(() => _show = v),
            ),
          if (classes.isEmpty) TkSection(empty: teacher ? 'You aren’t named a teacher of any class this term.' : 'No classes this term yet.', children: const []),
          if (todo.isNotEmpty) TkSection(title: teacher ? 'Waiting for you' : 'Needs a look', children: [for (final c in todo) _row(c)]),
          if (rest.isNotEmpty) TkSection(title: todo.isEmpty || !teacher ? 'Classes' : 'Your others', children: [for (final c in rest) _row(c)]),
          if (classes.isNotEmpty && shown.isEmpty) TkSection(empty: 'No class here.', children: const []),
        ],
      ],
    );
  }

  Widget _row(Map<String, dynamic> c) {
    final s = classState(c);
    final yours = strs(c['yours']);
    final mine = _teacher && yours.isNotEmpty;
    final line = mine ? 'Your ${namesLine(yours)} waiting' : classLine(c);
    return TkListRow(
      title: str(c['class']),
      letters: str(c['class']),
      sub: line,
      // A list of subjects waiting is the line itself: two lines for it.
      subLines: mine || strs(c['waiting']).isNotEmpty ? 2 : 1,
      amountSub: count(kobo(c['students']), 'student'),
      status: mine ? 'Your sheet' : s.words,
      statusTone: mine || (s.todo && !_teacher) ? CardTone.warn : CardTone.plain,
      onTap: () => _open(c),
    );
  }
}

// --- A class's results ---

class ClassResultsPage extends StatefulWidget {
  const ClassResultsPage({super.key, required this.auth, required this.term, required this.cls, this.title = '', this.now = DateTime.now, this.recorder, this.said = ''});
  final Auth auth;
  final String term;
  final String cls;
  final String title;

  /// The head's words that opened it ("approve JSS 1 results"), said over
  /// the class (V4 drawing 10); empty when opened by a tap.
  final String said;

  /// Today, for "read aloud, today 10:44".
  final DateTime Function() now;

  /// The microphone for Read the scores (a stand-in in tests).
  final VoiceRecorder Function()? recorder;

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
  final _find = TextEditingController();

  /// The assessment Read the scores is for, when one was tapped.
  String? _readFor;

  /// After Submit: the quiet line with Undo (drawing 8).
  Reading? _justIn;
  Timer? _justInGone;
  late final ReadingPlayback _play = ReadingPlayback(widget.auth)..addListener(_playing);

  void _playing() {
    if (mounted) setState(() {});
  }

  @override
  void dispose() {
    _find.dispose();
    _justInGone?.cancel();
    _play.dispose();
    super.dispose();
  }

  Auth get _auth => widget.auth;
  String get _path => classPath(widget.term, widget.cls);

  @override
  void initState() {
    super.initState();
    _load();
    // Parts of a reading left on the phone go now.
    unawaited(ReadingOutbox.of(_auth).send());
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
    final yes = await askSure(context, title: 'Publish ${str(c['class'])}?', body: 'The report cards are made and the families told now. A change after this needs a second person.', ok: 'Publish', icon: 'b-school');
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
    final how = await pickAction(context, title: 'Every report card', actions: const [('pdf', 'One PDF, every card', 'b-receipt', false), ('zip', 'A zip, a PDF each', 'b-download', false)]);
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
      foot: _justIn != null ? _undoLine(_justIn!) : (c == null ? null : (_mine(c) ? _subjectFoot(c) : _foot(c))),
      children: [
        if (_error != null) resultsError(_error!, _load),
        if (c == null && _error == null) const TkLoading(rows: 6, label: 'Loading the class…'),
        if (c != null && widget.said.trim().isNotEmpty) _youSaid(c),
        if (c != null) ...(_mine(c) ? _subjectView(c) : _body(c)),
      ],
    );
  }

  /// "You said “approve JSS 1 results”": the class the head's words opened
  /// (drawing 10). Approving is never done by voice alone: the button is.
  Widget _youSaid(Map<String, dynamic> c) {
    final look = TkLook.of(context);
    final name = str(c['class']);
    final check = str(c['state']) == 'ready' && c['may_approve'] == true;
    return TkCallout(
      leading: TkIcon('b-mic', size: 20, color: look.accent),
      title: 'You said “${widget.said.trim()}”',
      sub: check ? 'Here is $name to check. Approve it with the button when you are happy.' : 'Here is $name.',
      subLines: 3,
      color: look.chipOn,
    );
  }

  /// A subject teacher's view (`view: subjects`): their own subjects'
  /// scores only, as the web's SubjectView; the server sends no class
  /// averages or positions and refuses a student's page and the CSV.
  bool _mine(Map<String, dynamic> c) => str(c['view']) == 'subjects';

  /// The teacher's subjects: those they may upload, and (once the class is
  /// settled and no one may) those whose scores the server shows them.
  List<Map<String, dynamic>> _mySubjects(Map<String, dynamic> c) {
    final shown = {for (final s in maps(mapOf(c['results'])?['subjects'])) str(s['subject_id'])};
    return maps(c['subjects']).where((s) => s['may_upload'] == true || shown.contains(str(s['subject_id']))).toList();
  }

  bool _sheetsOpen(Map<String, dynamic> c) => const {'collecting', 'not_started', 'ready'}.contains(str(c['state']));

  String _mySubject(Map<String, dynamic> c) {
    final mine = _mySubjects(c);
    return mine.any((s) => str(s['subject_id']) == _subject) ? _subject! : str(mine.firstOrNull?['subject_id']);
  }

  /// The subject page's foot: none, its sheet's actions are links beside
  /// Read the scores (drawing 5).
  Widget? _subjectFoot(Map<String, dynamic> c) => null;

  /// How many students have a score for assessment [i] of the subject
  /// (a value, or ABS for the exam missed), and how many were absent.
  ({int n, int abs}) _scoresIn(List<({Map<String, dynamic> st, Map<String, dynamic>? x})> rows, int i, bool last) {
    var n = 0, abs = 0;
    for (final (st: _, :x) in rows) {
      final scores = (x?['scores'] as List?) ?? const [];
      if (i < scores.length && scores[i] != null) {
        n++;
      } else if (last && x?['missed_exam'] == true) {
        n++;
        abs++;
      }
    }
    return (n: n, abs: abs);
  }

  /// This subject's uploads, newest first.
  List<Map<String, dynamic>> _subjectUploads(Map<String, dynamic> c, String name) => [
    for (final u in maps(c['uploads']))
      if (str(u['subject']) == name || strs(u['subjects']).contains(name)) u,
  ];

  /// The latest reading aloud of [assessment] kept as an upload.
  Map<String, dynamic>? _readAloud(List<Map<String, dynamic>> ups, String assessment) =>
      ups.where((u) => str(u['kind']) == 'voice' && str(u['file_name']).startsWith('$assessment,')).firstOrNull;

  /// "4 of 4 · from a sheet, 1 Dec", "4 of 4 · read aloud, today 10:44", "none yet";
  /// worked out here, "4 of 4 · sheet, 1 Dec · 1 absent".
  /// The server's own count for the assessment (`subjects[].assessments`)
  /// when it sends one; else worked out from the scores and the uploads.
  String _inLine(({int n, int abs}) k, int of, Map<String, dynamic>? voice, Map<String, dynamic> sub, String assessment) {
    final told = maps(sub['assessments']).where((a) => str(a['name']) == assessment).firstOrNull;
    if (told != null) {
      final n = kobo(told['in']);
      final draft = str(told['reading_id']).isNotEmpty ? 'your draft read aloud' : '';
      if (n == 0) return draft.isEmpty ? 'none yet' : 'none yet · $draft';
      final when = str(told['at']).isEmpty ? '' : ', ${readingWhen(str(told['at']), widget.now())}';
      final from = switch (str(told['from'])) {
        'voice' => 'read aloud$when',
        'sheet' => 'from a sheet$when',
        '' => '',
        _ => 'changed$when',
      };
      return ['$n of ${kobo(told['of'])}', if (from.isNotEmpty) from, if (draft.isNotEmpty) draft].join(' · ');
    }
    if (k.n == 0) return 'none yet';
    final from = voice != null ? 'read aloud, ${readingWhen(str(voice['at']), widget.now())}' : 'sheet${str(sub['at']).isEmpty ? '' : ', ${dayShort(str(sub['at']))}'}';
    return ['${k.n} of $of', from, if (k.abs > 0) '${k.abs} absent'].join(' · ');
  }

  /// Read the scores: this person's draft opened (or the open one found);
  /// one already begun opens to its check (drawings 6 and 7).
  Future<void> _read(Map<String, dynamic> c, String subject, String assessment) async {
    Reading r;
    try {
      final res = await _auth.transport.send('POST', readingsOpenPath(widget.term, widget.cls), body: {'subject_id': subject, 'assessment': assessment});
      if (res is! Map || !mounted) return;
      r = Reading(res.cast<String, dynamic>());
    } on Object catch (e) {
      if (mounted) said(context, errorWords(e), error: true);
      return;
    }
    if (r.parts.isEmpty && r.scores == 0 && ReadingOutbox.of(_auth).waitingFor(r.id).isEmpty) {
      final read = await pushSchool<Reading>(context, ReadingScreen(auth: _auth, reading: r, recorder: widget.recorder));
      if (!mounted) return;
      if (read == null) {
        await _load();
        return;
      }
      r = read;
    }
    final out = await pushSchool<Reading>(context, ReadingCheckPage(auth: _auth, reading: r, recorder: widget.recorder));
    if (!mounted) return;
    await _load();
    if (out != null && out.state == 'submitted' && mounted) {
      _justInGone?.cancel();
      setState(() => (_justIn = out, _readFor = null));
      _justInGone = Timer(const Duration(seconds: 10), () {
        if (mounted) setState(() => _justIn = null);
      });
    }
  }

  /// Undo after Submit: the assessment put back as it was for those students.
  Future<void> _undoReading(Reading r) => _undo(r.id, r.assessment);

  Future<void> _undo(String id, String assessment) async {
    _justInGone?.cancel();
    setState(() => _justIn = null);
    try {
      await _auth.transport.send('POST', '$readingsApi/${Uri.encodeComponent(id)}/undo', body: const {});
      if (mounted) said(context, '$assessment is as it was before');
    } on Object catch (e) {
      if (mounted) said(context, errorWords(e), error: true);
    }
    await _load();
  }

  Widget _undoLine(Reading r) => VoiceQuietLine(
    text: '${r.assessment} in: ${count(r.scores, 'score')}, read aloud',
    action: 'Undo',
    onAction: () => unawaited(_undoReading(r)),
  );

  List<Widget> _subjectView(Map<String, dynamic> c) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    final mine = _mySubjects(c);
    if (mine.isEmpty) return [TkSection(empty: 'You aren’t named for a subject in ${str(c['class'])} this session.', children: const [])];
    final r = mapOf(c['results']) ?? const <String, dynamic>{};
    final sid = _mySubject(c);
    final sub = mine.firstWhere((s) => str(s['subject_id']) == sid);
    final name = str(sub['name']);
    final sm = maps(r['subjects']).where((x) => str(x['subject_id']) == sid).firstOrNull;
    final assessments = maps(r['assessments']);
    final rows = [for (final st in maps(r['students'])) (st: st, x: maps(st['subjects']).where((x) => str(x['subject_id']) == sid).firstOrNull)]
      ..sort((a, b) {
        if ((a.x == null) != (b.x == null)) return a.x != null ? -1 : 1;
        final pa = kobo(a.x?['position']);
        final pb = kobo(b.x?['position']);
        if (pa > 0 && pb > 0 && pa != pb) return pa - pb;
        if ((pa > 0) != (pb > 0)) return pa > 0 ? -1 : 1;
        return str(a.st['name']).compareTo(str(b.st['name']));
      });
    final ups = _subjectUploads(c, name);
    final ins = [for (var i = 0; i < assessments.length; i++) _scoresIn(rows, i, i == assessments.length - 1)];
    final mayRead = _sheetsOpen(c) && sub['may_upload'] == true;
    final told = {for (final a in maps(sub['assessments'])) str(a['name']): kobo(a['in'])};
    final firstNone = [for (var i = 0; i < assessments.length; i++) if ((told[str(assessments[i]['name'])] ?? ins[i].n) == 0) str(assessments[i]['name'])].firstOrNull;
    final readFor = assessments.any((a) => str(a['name']) == _readFor) ? _readFor : firstNone;
    final students = rows.length;
    return [
      Padding(
        padding: const EdgeInsets.symmetric(horizontal: 4),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Text('${termLabel(mapOf(c['term']))} · $name', style: tkText(size: 14, lineHeight: 1.35, color: t.muted)),
            if (sm?['average'] is num)
              Text(
                '${avg(sm!['average'])} class average · ${kobo(sm['passed'])} passed · highest ${num2(sm['highest'])}, lowest ${num2(sm['lowest'])}',
                style: tkText(size: 14, lineHeight: 1.35, color: t.muted),
              ),
          ],
        ),
      ),
      if (mine.length > 1)
        TkChips<String>(label: 'Subject', padding: EdgeInsets.zero, chips: [for (final s in mine) (str(s['subject_id']), str(s['name']))], on: sid, onPick: (v) => setState(() => (_subject = v, _readFor = null))),
      if (assessments.isNotEmpty)
        TkSection(
          title: 'Scores in',
          inset: 56,
          children: [
            for (var i = 0; i < assessments.length; i++)
              TkListRow(
                title: str(assessments[i]['name']),
                sub: _inLine(ins[i], students, _readAloud(ups, str(assessments[i]['name'])), sub, str(assessments[i]['name'])),
                icon: (told[str(assessments[i]['name'])] ?? ins[i].n) > 0 ? 'b-check' : 'b-note',
                square: look.lime,
                chevron: false,
                trailing: Text('out of ${num2(assessments[i]['max'])}', style: tkText(size: 15, color: t.text)),
                semanticsLabel: mayRead ? '${str(assessments[i]['name'])}: ${_inLine(ins[i], students, _readAloud(ups, str(assessments[i]['name'])), sub, str(assessments[i]['name']))}. Read it aloud' : null,
                onTap: mayRead ? () => setState(() => _readFor = str(assessments[i]['name'])) : null,
              ),
          ],
        ),
      if (mayRead) ...[
        TkSection(
          title: readFor == null ? 'Read the scores aloud' : 'Read $readFor aloud',
          children: [
            Padding(
              padding: const EdgeInsets.fromLTRB(4, 2, 4, 2),
              child: Text('Down the register: a name, then a score. “Absent” for one who missed it.', style: tkText(size: 14.5, lineHeight: 1.45, color: t.muted)),
            ),
          ],
        ),
        Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            TkCta(
              label: 'Read the scores',
              icon: 'b-mic',
              onTap: () async {
                var a = readFor;
                a ??= await pickOneOf(context, title: 'Which to read', icon: 'b-note', value: '', choices: [for (final x in assessments) (str(x['name']), str(x['name']), 'out of ${num2(x['max'])}')]);
                if (a != null && mounted) await _read(c, sid, a);
              },
            ),
            const SizedBox(height: 4),
            Wrap(
              spacing: 24,
              children: [
                TkTextButton(label: 'Upload a sheet', semantics: 'Upload the $name sheet', onTap: () => uploadSheet(context, _auth, c, subject: sid, onSaved: _load)),
                TkTextButton(label: 'Download template', semantics: 'Download the $name template', onTap: () => downloadTemplate(context, _auth, c, only: sid)),
              ],
            ),
          ],
        ),
      ],
      if (ups.isNotEmpty)
        TkSection(
          title: 'Uploads',
          inset: 56,
          children: [for (final u in ups.take(_allUploads ? ups.length : 6)) _subjectUpload(u, assessments)],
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
              sub: x == null ? 'No score yet' : _scoresSoFar(x, assessments),
              amount: x == null ? '–' : '${num2(x['total'])} ${x['missed_exam'] == true && x['counted'] != true ? 'ABS' : str(x['grade'])}',
              status: kobo(x?['position']) > 0 ? ordinal(kobo(x!['position'])) : null,
            ),
        ],
      ),
    ];
  }

  /// "CA1 8 · CA2 8": only the scores in so far (the exam missed, ABS).
  String _scoresSoFar(Map<String, dynamic> x, List<Map<String, dynamic>> assessments) {
    final scores = (x['scores'] as List?) ?? const [];
    final shown = [
      for (var i = 0; i < assessments.length; i++)
        if (i < scores.length && scores[i] != null)
          '${str(assessments[i]['name'])} ${num2(scores[i])}'
        else if (i == assessments.length - 1 && x['missed_exam'] == true)
          '${str(assessments[i]['name'])} ABS',
    ];
    return shown.isEmpty ? 'No score yet' : shown.join(' · ');
  }

  /// Undo on a reading's upload row, while the server says it may be
  /// (`can_undo`: the sheets open, nothing changed since): asked first.
  Future<void> _undoUpload(Map<String, dynamic> u) async {
    final assessment = str(u['file_name']).split(',').first.trim();
    final what = assessment.isEmpty ? 'these scores' : assessment;
    final yes = await askSure(context, title: 'Undo $what?', body: 'The scores read aloud come out: $what goes back to what it was before for those students.', ok: 'Undo scores', icon: 'undo');
    if (!yes || !mounted) return;
    await _undo(str(u['reading_id']), assessment.isEmpty ? 'It' : assessment);
  }

  /// One upload on the subject's page: a sheet, or a reading aloud with
  /// Play (only for those who may hear it: `playable`) and Undo while
  /// `can_undo`.
  Widget _subjectUpload(Map<String, dynamic> u, List<Map<String, dynamic>> assessments) {
    final voice = str(u['kind']) == 'voice';
    final reading = str(u['reading_id']);
    final play = voice && reading.isNotEmpty && u['playable'] == true;
    final undo = voice && reading.isNotEmpty && u['can_undo'] == true;
    final playing = play && _play.playing == reading;
    final when = readingWhen(str(u['at']), widget.now());
    return TkListRow(
      title: str(u['file_name']).isNotEmpty ? str(u['file_name']) : uploadTitle(u),
      icon: voice ? 'b-mic' : (str(u['kind']) == 'sheet' ? 'b-upload' : 'b-note'),
      square: TkLook.of(context).lime,
      chevron: false,
      subLines: 2,
      sub: [
        str(u['by']),
        when,
        if (voice && kobo(u['seconds']) > 0) voiceClock(kobo(u['seconds'])),
        if (play) playing ? 'Playing' : 'Play',
        if (!voice && str(u['kind']) == 'sheet') uploadChanges(maps(u['changes'])),
        if (str(u['note']).isNotEmpty) '“${str(u['note'])}”',
      ].where((x) => x.isNotEmpty).join(' · '),
      semanticsLabel: play ? '${str(u['file_name'])}, ${voiceClock(kobo(u['seconds']))}. ${playing ? 'Stop playing' : 'Play it'}' : null,
      onTap: play ? () => unawaited(playReading(context, _play, reading)) : null,
      trailing: undo ? TkTextButton(label: 'Undo', semantics: 'Undo ${str(u['file_name'])}', onTap: () => unawaited(_undoUpload(u))) : null,
    );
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
      return TkCta(
        label: 'Approve',
        onTap: str(c['approve_blocked']).isNotEmpty ? null : () => _sheet(ApproveSheet(auth: _auth, path: _path, c: c)),
      );
    }
    if (state == 'approved' && c['may_publish'] == true) return TkCta(label: _busy ? 'Publishing…' : 'Publish', onTap: _busy ? null : () => _publish(c));
    if ((state == 'collecting' || state == 'not_started') && _mayUpload(c)) {
      return TkCta(
        label: 'Upload a sheet',
        icon: 'b-upload',
        onTap: () => uploadSheet(context, _auth, c, onSaved: _load),
      );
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
    final average = results['average'];
    // Ready, approved or published with an average: the web's hero (the
    // class average; who passed every subject or who published; the top,
    // the lowest or the session's average, and who missed an exam).
    final done = (state == 'ready' || state == 'approved' || state == 'published') && average != null;
    final ranked = maps(results['students']).where((x) => x['average'] is num).toList();
    final top = ranked.firstOrNull;
    final low = ranked.fold<Map<String, dynamic>?>(null, (l, x) => l == null || (x['average'] as num) < (l['average'] as num) ? x : l);
    final missed = kobo(results['missed_exam']);
    final figure = done
        ? '${avg(average)} class average'
        : switch (state) {
            'ready' => 'Ready to check',
            'approved' => 'Approved',
            'published' => 'Published',
            _ => subjects.isEmpty ? 'No subjects yet' : '$inN of ${count(subjects.length, 'subject')} in',
          };
    String at(String k) => str(a?[k]).isEmpty ? '' : ', ${dayShort(str(a?[k]))}';
    final note = done
        ? [
            'All ${count(subjects.length, 'subject')} in',
            state == 'published' && str(a?['published_by']).isNotEmpty ? 'published by ${str(a?['published_by'])}${at('published_at')}' : '${kobo(results['passed_all'])} passed every subject',
          ].join(' · ')
        : switch (state) {
            'approved' => 'By ${str(a?['approved_by'])}${at('approved_at')} · sheets, scores, comments locked',
            'published' => str(a?['published_by']).isEmpty ? '' : 'By ${str(a?['published_by'])}${at('published_at')}',
            _ => average == null ? '' : 'Class average ${avg(average)} so far',
          };
    final more = !done
        ? ''
        : [
            if (state == 'approved') 'Approved by ${str(a?['approved_by'])}${at('approved_at')} · sheets, scores, comments locked',
            if (state != 'approved' && top != null) 'Top ${str(top['name'])}, ${avg(top['average'])}',
            if (state != 'approved' && session?['average'] is num)
              'session class average ${avg(session!['average'])}'
            else if (state == 'ready' && low != null && low != top)
              'lowest ${avg(low['average'])}',
            if (state != 'approved') missed == 0 ? 'no one missed an exam' : '${count(missed, 'student')} missed an exam',
            if (state == 'published' && str(a?['approved_by']).isNotEmpty) 'approved by ${str(a?['approved_by'])}',
          ].join(' · ');
    final sentBack = str(a?['state']) == 'sent_back';
    final allCorrections = maps(c['corrections']);
    final corrections = allCorrections.where((k) => str(k['state']) == 'waiting').toList();
    final decided = allCorrections.where((k) => str(k['state']) != 'waiting').toList();
    final records = mapOf(c['records']);
    final checking = state == 'ready' && (c['may_approve'] == true || c['may_head'] == true);
    final stand = checking ? standOuts(results) : const <StandOut>[];
    final missingHead = records != null && c['may_head'] == true && open && !checking ? kobo(records['students']) - kobo(records['head']) : 0;
    final blocked = str(c['approve_blocked']);
    return [
      if (sentBack)
        TkCallout(
          leading: TkSquare('b-alert', color: TkLook.of(context).orange),
          title: 'Sent back by ${str(a?['sent_back_by'])}${at('sent_back_at')}',
          sub: '“${str(a?['sent_back_reason'])}”',
          subLines: 6,
          color: TkLook.of(context).orange,
        ),
      if (done)
        ResultsTop(
          pill: stateWords[state],
          label: '${termLabel(term)} · ${count(students, 'student')}',
          figure: avg(average),
          unit: 'class average',
          note: [
            missed == 0 ? 'No one missed an exam' : '${count(missed, 'student')} missed an exam',
            if (state == 'approved') 'Approved by ${str(a?['approved_by'])}${at('approved_at')} · sheets, scores, comments locked',
            if (state == 'published' && str(a?['published_by']).isNotEmpty) 'Published by ${str(a?['published_by'])}${at('published_at')}',
            if (state == 'published' && str(a?['approved_by']).isNotEmpty) 'approved by ${str(a?['approved_by'])}',
          ].join(' · '),
          tiles: [
            if (top != null) (label: 'Top', ink: TkTheme.tokens(context).text, value: avg(top['average']), line: str(top['name'])),
            if (session?['average'] is num)
              (label: 'Session', ink: TkTheme.tokens(context).text, value: avg(session!['average']), line: 'class average')
            else if (low != null && low != top)
              (label: 'Lowest', ink: TkTheme.tokens(context).text, value: avg(low['average']), line: str(low['name'])),
            (label: 'Subjects in', ink: TkTheme.tokens(context).text, value: '$inN of ${subjects.length}', line: '${kobo(results['passed_all'])} passed all'),
          ],
        )
      else
        ResultsTop(label: '${termLabel(term)} · ${count(students, 'student')}', figure: figure, note: note, more: more),
      ResultsActions(buttons: true, [
        if (open && _mayUpload(c)) ('Upload a sheet', 'Upload a sheet', () => uploadSheet(context, _auth, c, onSaved: _load)),
        if (open && _mayUpload(c)) ('Download template', 'Download a template', () => downloadTemplate(context, _auth, c)),
        // The server previews for anyone who sees the whole class, once approved.
        if (state == 'approved')
          (
            'Preview a card',
            'Preview a report card',
            () => handOffFrom(context, _auth, '$_path/report-cards/preview', 'report-card-preview.pdf', 'application/pdf', done: 'A preview: it has no code and goes to no one'),
          ),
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
                // What the correction changes is the line itself.
                subLines: 2,
                icon: 'b-note',
                subColor: null,
                trailing: k['may_decide'] == true
                    ? TkTextButton(
                        label: 'Decide',
                        semantics: 'Decide the correction',
                        onTap: () => _sheet(DecideSheet(auth: _auth, k: k)),
                      )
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
                trailing: TkTextButton(
                  label: 'Write',
                  semantics: 'Write the head’s comments',
                  onTap: () => _go(HeadCommentsPage(auth: _auth, path: _path)),
                ),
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
                icon: o.todo ? 'b-warn' : 'b-check',
                amount: o.amount.isEmpty ? null : o.amount,
                amountColor: o.amount == 'ABS' ? TkLook.of(context).orangeInk : null,
                status: o.danger ? 'Most failed' : null,
                statusTone: CardTone.warn,
                trailing: o.head && c['may_head'] == true
                    ? TkTextButton(
                        label: 'Write',
                        semantics: 'Write the head’s comments',
                        onTap: () => _go(HeadCommentsPage(auth: _auth, path: _path)),
                      )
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
          children: [for (final l in familiesPlan(mapOf(c['families_plan']), students)) TkListRow(title: l.title, sub: l.sub, icon: l.icon, amount: '${l.n}')],
        ),
      if (state == 'published') ..._published(c),
      if (session != null)
        TkChips<String>(label: 'Show the students by', padding: EdgeInsets.zero, chips: const [('term', 'This term'), ('session', 'The session')], on: tab, onPick: (v) => setState(() => _tab = v)),
      if (session != null && tab == 'session') ..._session(c, session, results) else ..._students(c, results),
      _subjects(c, results, open, session: tab == 'session' ? session : null),
      if (records != null)
        TkSection(
          title: 'Comments and attendance',
          children: [
            () {
              final n = kobo(records['students']);
              final fill = c['may_edit_records'] == true && open;
              return TkListRow(
                title: 'Class teacher',
                // All done says each is in; otherwise how many of each.
                sub: kobo(records['done']) == n
                    ? (kobo(records['traits']) > 0 ? 'Comments, days present, ratings' : 'Comments, days present')
                    : ['Comments ${kobo(records['comments'])}', 'days present ${kobo(records['days'])}', if (kobo(records['traits']) > 0) 'ratings ${kobo(records['ratings'])}'].join(' · '),
                subLines: 2,
                icon: 'b-note',
                amount: '${kobo(records['done'])} of $n',
                amountSub: fill ? 'Fill in' : null,
                amountSubColor: fill ? TkLook.of(context).accent : null,
                semanticsLabel: 'Class teacher: ${filledLine(records)}${fill ? '. Fill in comments, attendance and ratings' : ''}',
                // The records page answers those who type them or approve.
                onTap: c['may_edit_records'] == true || _auth.resultsApprove ? () => _go(RecordsPage(auth: _auth, path: _path)) : null,
              );
            }(),
            if (c['may_head'] == true || checking)
              () {
                final n = kobo(records['students']);
                final left = n - kobo(records['head']);
                final write = c['may_head'] == true && open;
                return TkListRow(
                  title: 'Head’s comments',
                  sub: left == 0 ? 'Every student has one' : 'The rest from your templates',
                  icon: 'b-note',
                  amount: '${kobo(records['head'])} of $n',
                  amountSub: write ? 'Write' : null,
                  amountSubColor: write ? TkLook.of(context).accent : null,
                  semanticsLabel: 'Head’s comments: ${kobo(records['head'])} of $n written${write ? '. Write the head’s comments' : ''}',
                  onTap: c['may_head'] == true ? () => _go(HeadCommentsPage(auth: _auth, path: _path)) : null,
                );
              }(),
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
              trailing: TkTextButton(
                label: 'Promote',
                semantics: 'Promote the classes',
                onTap: () => _go(TermsPage(auth: _auth)),
              ),
            ),
          ],
        ),
      _uploads(c),
    ];
  }

  List<Widget> _published(Map<String, dynamic> c) {
    final f = mapOf(c['families']);
    final cards = mapOf(c['cards']);
    final told = f == null ? null : familiesTold(f);
    // Held, not reached, or sent since once cleared: each on the families page.
    final others = kobo(f?['held']) + kobo(f?['nobody']) + kobo(f?['released']);
    return [
      if (f != null && told != null)
        TkSection(
          title: 'Families',
          trailing: others > 0
              ? TkTextButton(
                  label: 'See them',
                  semantics: 'See the families held, not reached or sent once cleared',
                  onTap: () => _go(FamiliesPage(auth: _auth, path: _path)),
                )
              : null,
          children: [
            TkListRow(
              title: 'Told',
              sub: f['withhold'] == true ? 'The result, or see the bursar' : 'The result, with a link to their page',
              icon: 'b-send',
              amount: '${told.told} of ${told.of}',
            ),
            if (kobo(f['held']) > 0) TkListRow(title: 'Held for fees', sub: 'Told to see the bursar; sent once cleared', icon: 'b-lock', amount: '${kobo(f['held'])}'),
            if (kobo(f['released']) > 0) TkListRow(title: 'Sent once cleared', sub: 'Held at first', icon: 'b-check', amount: '${kobo(f['released'])}'),
            if (kobo(f['nobody']) > 0) TkListRow(title: 'Can’t be reached', sub: 'No guardian’s phone on file', icon: 'b-alert', amount: '${kobo(f['nobody'])}'),
          ],
        ),
      if (cards != null && kobo(cards['made']) > 0)
        TkSection(
          title: 'Report cards',
          children: [
            TkListRow(
              title: 'Every card',
              sub: [count(kobo(cards['made']), 'card'), if (kobo(cards['remade']) > 0) '${kobo(cards['remade'])} corrected'].join(' · '),
              icon: 'b-receipt',
              trailing: TkTextButton(label: 'Download', semantics: 'Download every report card', onTap: () => _cards(c)),
            ),
          ],
        ),
    ];
  }

  /// The students the search finds, by name or admission number.
  /// (The session's rows carry no admission number: [results]' do.)
  List<Map<String, dynamic>> _found(List<Map<String, dynamic>> list, Map<String, dynamic> results) {
    final q = _find.text.trim().toLowerCase();
    if (q.isEmpty) return list;
    final adm = {for (final s in maps(results['students'])) str(s['student_id']): str(s['admission_number']).toLowerCase()};
    return list.where((s) => str(s['name']).toLowerCase().contains(q) || (adm[str(s['student_id'])] ?? '').contains(q)).toList();
  }

  Widget get _searchBox => TkSearchBox(controller: _find, hint: 'Find a student, by name or admission number', margin: EdgeInsets.zero, onChanged: (_) => setState(() {}));

  List<Widget> _students(Map<String, dynamic> c, Map<String, dynamic> results) {
    final all = maps(results['students']);
    final list = _found(all, results);
    final finding = _find.text.trim().isNotEmpty;
    final shown = _all || finding ? list : list.take(8).toList();
    final positions = results['positions'] == true;
    return [
      if (all.length > 8) _searchBox,
      TkSection(
        title: 'Students',
        count: list.length,
        empty: finding ? 'No student here by that name or number.' : 'No students in the class this term.',
        children: [
          for (final st in shown)
            TkListRow(
              title: str(st['name']),
              letters: str(st['name']),
              sub: [
                str(st['admission_number']),
                if (kobo(st['taken']) == 0) 'No scores yet',
                if (kobo(st['taken']) > 0 && gradesWords(st).isNotEmpty) gradesWords(st),
                if (strs(st['missed_exam']).isNotEmpty) 'missed ${namesLine(strs(st['missed_exam']))}',
              ].where((x) => x.isNotEmpty).join(' · '),
              amount: kobo(st['taken']) > 0 && st['average'] != null ? avg(st['average']) : null,
              amountSub: positions && placeWords(st).isNotEmpty ? placeWords(st) : null,
              onTap: () => _go(StudentResultPage(auth: _auth, term: widget.term, cls: widget.cls, student: str(st['student_id']))),
            ),
        ],
      ),
      if (!_all && list.length > shown.length)
        Center(
          child: TkSmallButton(label: 'Show all ${list.length}', onPressed: () => setState(() => _all = true)),
        ),
    ];
  }

  List<Widget> _session(Map<String, dynamic> c, Map<String, dynamic> s, Map<String, dynamic> results) {
    final terms = strs(s['terms']);
    final everyone = maps(s['students']);
    final list = _found(everyone, results);
    final finding = _find.text.trim().isNotEmpty;
    final shown = _all || finding ? list : list.take(8).toList();
    final thisTerm = {for (final st in maps(results['students'])) str(st['student_id']): kobo(st['position'])};
    final positions = results['positions'] == true;
    return [
      if (everyone.length > 8) _searchBox,
      TkSection(
        title: 'Students by session average',
        count: list.length,
        empty: finding ? 'No student here by that name or number.' : 'No session averages yet.',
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
        Center(
          child: TkSmallButton(label: 'Show all ${list.length}', onPressed: () => setState(() => _all = true)),
        ),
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
              sub: [
                if (inn) ...[
                  if (s['in_class_sheet'] == true) 'from the class sheet',
                  str(s['by']),
                  if (str(s['at']).isNotEmpty) 'in ${dayShort(str(s['at']))}',
                ] else ...[
                  'Waiting',
                  teacher.isNotEmpty ? teacher : 'No teacher yet',
                ],
                if (sum != null && kobo(sum['students']) > 0) '${kobo(sum['passed'])} of ${kobo(sum['students'])} passed',
                if (session != null && sessionAvg[str(s['subject_id'])] is num) 'session ${avg(sessionAvg[str(s['subject_id'])])}',
              ].where((x) => x.isNotEmpty).join(' · '),
              subColor: null,
              icon: 'b-bars',
              amount: sum != null && sum['average'] != null ? avg(sum['average']) : null,
              amountSub: open && s['may_upload'] == true ? 'Upload' : null,
              amountSubColor: open && s['may_upload'] == true ? TkLook.of(context).accent : null,
              semanticsLabel: open && s['may_upload'] == true ? '${str(s['name'])}. Upload the ${str(s['name'])} sheet' : null,
              onTap: open && s['may_upload'] == true ? () => uploadSheet(context, _auth, c, subject: str(s['subject_id']), onSaved: _load) : null,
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
          if (str(u['kind']) == 'voice')
            _subjectUpload(u, const [])
          else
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
        if (!_allUploads && ups.length > 6)
          Center(
            child: TkSmallButton(label: 'Show all ${ups.length}', onPressed: () => setState(() => _allUploads = true)),
          ),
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
    setState(() => (_student = id, _x = null, _error = null));
    unawaited(_load());
  }

  Future<void> _edit(Map<String, dynamic> x) async {
    final next = await showTkSheet<String>(
      context,
      (_) => TkAppLook(
        child: RecordSheet(auth: _auth, x: x),
      ),
    );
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
      menu: [if (prev != null) ('Before: ${str(prev['name'])}', () => _to(str(prev['id']))), if (next != null) ('Next: ${str(next['name'])}', () => _to(str(next['id'])))],
      foot: x != null && cards.any((k) => k['current'] == true) ? TkCta(label: 'Report card', icon: 'b-receipt', onTap: () => _card(x)) : null,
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
    // Change a score: a subject this person may change that the student has.
    final changeable = maps(r['subjects']).any((s) => scoreSubjects.contains(str(s['subject_id'])));
    final missed = maps(r['subjects']).where((s) => s['missed_exam'] == true).toList();
    final zero = str(x['missed_exam_counts']) == 'zero';
    final adm = str(r['admission_number']);
    final first = str(r['name']).split(' ').first;
    final told = family == null ? null : studentFamilyWords(family, first, naira);
    final termId = str(mapOf(x['term'])?['id']);
    return [
      ResultsTop(
        label: [if (adm.isNotEmpty) adm, str(x['class']), str(mapOf(x['term'])?['name'])].join(' · '),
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
        trailing: open && changeable
            ? TkTextButton(
                label: 'Change a score',
                onTap: () => showTkSheet<bool>(
                  context,
                  (_) => TkAppLook(
                    child: ScoreSheet(auth: _auth, x: x),
                  ),
                ).then((d) => d == true ? _load() : null),
              )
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
          if (missed.isNotEmpty)
            TkListRow(
              title: 'ABS: missed the exam',
              icon: 'b-alert',
              subLines: 3,
              sub: zero
                  ? 'The exam counts as zero, as the school has set.'
                  : '${namesLine([for (final m in missed) str(m['name'])])} ${missed.length == 1 ? 'is' : 'are'} left out of this term’s average, as the school has set.',
            ),
          TkListRow(title: 'Grading', icon: 'b-bars', sub: [scaleLine(maps(x['scale'])), 'pass mark ${kobo(x['pass_mark'])}'].where((w) => w.isNotEmpty).join(' · '), subLines: 3),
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
            // Each subject's term totals ("72 (ABS)" with its exam missed) and its session average.
            for (final sub in maps(session['subjects']))
              TkListRow(
                title: str(sub['name']),
                icon: 'b-note',
                sub: [
                  for (var i = 0; i < strs(session['terms']).length; i++)
                    () {
                      final t = (sub['totals'] as List?)?.elementAtOrNull(i);
                      final abs = (sub['missed_exam'] as List?)?.elementAtOrNull(i) == true;
                      return '${termShort(strs(session['terms'])[i])} ${t == null ? '–' : '${num2(t)}${abs ? ' (ABS)' : ''}'}';
                    }(),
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
          TkListRow(
            title: 'Class teacher’s comment',
            icon: 'b-note',
            sub: str(rec['comment']).isEmpty ? 'Not written yet' : '${str(rec['comment'])}${str(rec['class_teacher']).isEmpty ? '' : ' (${str(rec['class_teacher'])})'}',
            subLines: 4,
          ),
          if (strs(x['traits']).isNotEmpty)
            TkListRow(title: 'Ratings', icon: 'b-check-ring', sub: ratings.isEmpty ? 'Not rated yet' : [for (final g in ratings) '${str(g['name'])} ${kobo(g['value'])}'].join(' · '), subLines: 3),
          // A blank one takes the template for the student's average when the class is approved.
          TkListRow(
            title: 'Head’s comment',
            icon: 'b-note',
            sub: str(rec['head_comment']).isNotEmpty
                ? str(rec['head_comment'])
                : (str(rec['head_template']).isNotEmpty ? '${str(rec['head_template']).replaceFirst(RegExp(r'\.$'), '')} · from the template' : 'Typed when the class is checked'),
            subLines: 3,
          ),
        ],
      ),
      if (cards.isNotEmpty)
        TkSection(
          title: 'Report card',
          children: [
            for (final k in cards)
              // One short line (21 December 2026), not the whole story.
              TkListRow(
                title: 'Code ${str(k['code'])}',
                icon: 'b-receipt',
                subLines: 2,
                sub: str(k['replaced_at']).isNotEmpty
                    ? 'Replaced on ${dayShort(str(k['replaced_at']))} · checks say so'
                    : [
                        k['current'] == true ? 'Current' : 'Replaced',
                        'made ${dayShort(str(k['made_at']))}${str(k['reason']) == 'correction' ? ' after a correction' : ''}',
                        if (k['average'] is num) '${avg(k['average'])} average',
                      ].join(' · '),
                trailing: TkTextButton(label: 'Share', semantics: 'Share report card ${str(k['code'])}', onTap: () => _card(x, k)),
              ),
          ],
        ),
      if (family != null && told != null)
        TkSection(
          title: 'The family',
          children: [
            TkListRow(
              title: told.title,
              icon: str(family['state']) == 'held' ? 'b-lock' : (family['nobody'] == true ? 'b-alert' : 'b-family'),
              sub: studentFamilyLine(family, naira),
              subLines: 2,
              status: str(family['state']) == 'held' ? 'Held' : (family['nobody'] == true ? 'Not reached' : 'Sent'),
              statusTone: str(family['state']) == 'held' || family['nobody'] == true ? CardTone.warn : CardTone.plain,
              // Clearing by override lets a held result go now (school.approve, as the families page).
              trailing: str(family['state']) == 'held' && _auth.can('school.approve')
                  ? TkTextButton(
                      label: 'Clear',
                      semantics: 'Clear ${str(r['name'])} by override',
                      onTap: () async {
                        final done = await showTkSheet<bool>(
                          context,
                          (_) => TkAppLook(
                            child: OverrideSheet(auth: _auth, term: termId, student: {'id': r['student_id'], 'name': r['name'], 'class': x['class']}),
                          ),
                        );
                        if (done == true) await _load();
                      },
                    )
                  : null,
            ),
          ],
        ),
    ];
  }
}
